package clouddnsclient_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rixlhq/terraform-provider-netcup/internal/clouddnsclient"
)

const (
	okList      = `{"success":true,"result":[{"id":1,"fqdn":"example.com"}]}`
	failedReply = `{"success":false,"errors":[{"code":"unavailable","message":"try later"}],"result":null}`
)

// failingClient returns a client whose server fails the first failures requests.
func failingClient(t *testing.T, failures int32, status int, retryAfter string) (*clouddnsclient.Client, *atomic.Int32) {
	t.Helper()
	calls := &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) > failures {
			reply(t, w, okList)
			return
		}
		if retryAfter != "" {
			w.Header().Set("Retry-After", retryAfter)
		}
		w.WriteHeader(status)
		reply(t, w, failedReply)
	}))
	t.Cleanup(server.Close)
	c, err := clouddnsclient.New("key", server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	c.SetRetryBackoff(time.Millisecond)
	return c, calls
}

func TestCloudDNSRetryReads(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name             string
		status           int
		failures, wanted int32
		fails            bool
	}{
		{"503 then success", http.StatusServiceUnavailable, 2, 3, false},
		{"429 then success", http.StatusTooManyRequests, 1, 2, false},
		{"persistent 502", http.StatusBadGateway, 100, 4, true},
		{"no retry on 400", http.StatusBadRequest, 100, 1, true},
		{"no retry on 403", http.StatusForbidden, 100, 1, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			c, calls := failingClient(t, test.failures, test.status, "")
			_, err := c.Domains(t.Context())
			if (err != nil) != test.fails {
				t.Fatalf("error=%v", err)
			}
			var apiErr *clouddnsclient.APIError
			if test.fails && (!errors.As(err, &apiErr) || apiErr.StatusCode != test.status) {
				t.Fatalf("lost API error: %v", err)
			}
			if calls.Load() != test.wanted {
				t.Fatalf("requests=%d, want %d", calls.Load(), test.wanted)
			}
		})
	}
}

func TestCloudDNSRetryTransportError(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			panic(http.ErrAbortHandler)
		}
		reply(t, w, okList)
	}))
	t.Cleanup(server.Close)
	c, err := clouddnsclient.New("key", server.URL, &http.Client{Transport: &http.Transport{DisableKeepAlives: true}})
	if err != nil {
		t.Fatal(err)
	}
	c.SetRetryBackoff(time.Millisecond)
	if _, err := c.Domains(t.Context()); err != nil || calls.Load() != 2 {
		t.Fatalf("requests=%d error=%v", calls.Load(), err)
	}
}

func TestCloudDNSNoWriteRetry(t *testing.T) {
	t.Parallel()
	c, calls := failingClient(t, 100, http.StatusServiceUnavailable, "")
	record := clouddnsclient.RecordInput{Name: "www", Type: "A", RData: "192.0.2.1", TTL: 300}
	if _, err := c.ChangeRecords(t.Context(), 42, []clouddnsclient.RecordInput{record}, nil); err == nil {
		t.Fatal("expected error")
	}
	if calls.Load() != 1 {
		t.Fatalf("POST requests=%d, want one", calls.Load())
	}
}

func TestCloudDNSRetryAfter(t *testing.T) {
	t.Parallel()
	c, _ := failingClient(t, 1, http.StatusTooManyRequests, "1")
	start := time.Now()
	if _, err := c.Domains(t.Context()); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed < time.Second {
		t.Fatalf("retried after %s, want at least 1s", elapsed)
	}
	for value, want := range map[string]time.Duration{
		"": 0, "nonsense": 0, "-5": 0, "2": 2 * time.Second, "86400": 30 * time.Second,
		"9223372036854775807": 30 * time.Second, "Mon, 02 Jan 2006 15:04:05 GMT": 0, "Fri, 01 Jan 2100 00:00:00 GMT": 30 * time.Second,
	} {
		if got := clouddnsclient.ParseRetryAfter(value); got != want {
			t.Errorf("Retry-After %q = %s, want %s", value, got, want)
		}
	}
}

func TestCloudDNSRetryCancelled(t *testing.T) {
	t.Parallel()
	c, calls := failingClient(t, 100, http.StatusServiceUnavailable, "30")
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	if _, err := c.Domains(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error=%v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("requests=%d, want one", calls.Load())
	}
}
