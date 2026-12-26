package scpclient_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rixlhq/terraform-provider-netcup/internal/scpclient"
)

func TestNewSetsNonZeroDefaultTimeout(t *testing.T) {
	t.Parallel()

	c := scpclient.New("token", "", "https://scp.invalid", nil)
	if got := c.HTTPClientTimeoutForTest(); got <= 0 {
		t.Fatalf("default HTTP client timeout = %v, want > 0", got)
	}
}

func TestClientRejectsRedirects(t *testing.T) {
	t.Parallel()

	var targetCalled atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		targetCalled.Store(true)
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/leak", http.StatusFound)
	}))
	defer redirector.Close()

	callerClient := redirector.Client()
	var callerCheckCalled bool
	callerClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		callerCheckCalled = true
		return nil
	}

	c := scpclient.New("secret-token", "", redirector.URL, callerClient)
	_, err := c.Get(t.Context(), "/api/v1/servers", nil)
	if err == nil {
		t.Fatal("expected redirect error, got nil")
	}
	var apiErr *scpclient.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusFound {
		t.Fatalf("expected 302 APIError, got %v", err)
	}
	if targetCalled.Load() {
		t.Fatal("redirect target was contacted; bearer token could have leaked")
	}
	if callerCheckCalled {
		t.Fatal("caller's CheckRedirect should not have been called or mutated")
	}
}

func TestPollTaskEscapesUUID(t *testing.T) {
	t.Parallel()

	var gotEscapedPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", jsonContentType)
		switch r.URL.Path {
		case "/api/v1/users/123/action":
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"uuid":"task/1?extra=true","state":"PENDING"}`))
		default:
			gotEscapedPath = r.URL.EscapedPath()
			_, _ = w.Write([]byte(`{"uuid":"task/1?extra=true","state":"FINISHED","result":{"ok":true}}`))
		}
	}))
	defer server.Close()

	c := scpclient.New("token", "", server.URL, server.Client())
	res, err := c.Put(t.Context(), "/api/v1/users/123/action", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if string(res) != `{"ok":true}` {
		t.Fatalf("result = %s, want {\"ok\":true}", res)
	}
	const want = "/api/v1/tasks/task%2F1%3Fextra=true"
	if gotEscapedPath != want {
		t.Fatalf("escaped path = %q, want %q", gotEscapedPath, want)
	}
}

func TestTooManyRequestsRetrySafeMethods(t *testing.T) {
	t.Parallel()

	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int64
			c := scpclient.New("token", "", "https://scp.invalid", &http.Client{
				Transport: retryTransport(func(_ *http.Request) (*http.Response, error) {
					if calls.Add(1) == 1 {
						resp := retryResponse(http.StatusTooManyRequests, `{"error":"rate limited"}`)
						return resp, nil
					}
					return retryResponse(http.StatusOK, `{}`), nil
				}),
			})
			if err := sendRequest(t, c, method, nil); err != nil {
				t.Fatalf("%s failed: %v", method, err)
			}
			if got := calls.Load(); got != 2 {
				t.Fatalf("calls = %d, want 2", got)
			}
		})
	}
}

func TestTooManyRequestsRespectsRetryAfter(t *testing.T) {
	t.Parallel()

	var calls atomic.Int64
	c := scpclient.New("token", "", "https://scp.invalid", &http.Client{
		Transport: retryTransport(func(_ *http.Request) (*http.Response, error) {
			if calls.Add(1) == 1 {
				resp := retryResponse(http.StatusTooManyRequests, `{"error":"rate limited"}`)
				resp.Header.Set("Retry-After", "1")
				return resp, nil
			}
			return retryResponse(http.StatusOK, `{}`), nil
		}),
	})
	start := time.Now()
	if err := sendRequest(t, c, http.MethodGet, nil); err != nil {
		t.Fatalf("GET failed: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 900*time.Millisecond {
		t.Fatalf("retry waited only %v, expected Retry-After ~1s", elapsed)
	}
	if got := calls.Load(); got != 2 {
		t.Fatalf("calls = %d, want 2", got)
	}
}

func TestTooManyRequestsNotRetriedOnUnsafeMethods(t *testing.T) {
	t.Parallel()

	for _, method := range []string{http.MethodPost, http.MethodPatch} {
		t.Run(method, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int64
			c := scpclient.New("token", "", "https://scp.invalid", &http.Client{
				Transport: retryTransport(func(_ *http.Request) (*http.Response, error) {
					calls.Add(1)
					return retryResponse(http.StatusTooManyRequests, `{"error":"rate limited"}`), nil
				}),
			})
			err := sendRequest(t, c, method, []byte(`{}`))
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			var apiErr *scpclient.APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusTooManyRequests {
				t.Fatalf("expected 429 APIError, got %v", err)
			}
			if got := calls.Load(); got != 1 {
				t.Fatalf("calls = %d, want 1", got)
			}
		})
	}
}
