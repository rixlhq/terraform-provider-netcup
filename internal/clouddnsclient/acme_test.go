package clouddnsclient_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rixlhq/terraform-provider-netcup/internal/clouddnsclient"
)

const challengeValue = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJ_-01234"

func TestCloudDNSDeleteACMEChallenge(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, body string
		status     int
		fails      bool
	}{
		{"no content", "", http.StatusNoContent, false},
		{"already gone", failedReply, http.StatusNotFound, false},
		{"server error", failedReply, http.StatusServiceUnavailable, true},
		{"empty 200", "", http.StatusOK, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != http.MethodDelete || !strings.HasSuffix(r.URL.EscapedPath(), "/v1/domain/42/acme/challenge/a%2Fb/"+challengeValue) {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.EscapedPath())
				}
				w.WriteHeader(test.status)
				if test.body != "" {
					reply(t, w, test.body)
				}
			}))
			defer server.Close()
			c, err := clouddnsclient.New("key", server.URL, nil)
			if err != nil {
				t.Fatal(err)
			}
			c.SetRetryBackoff(time.Millisecond)
			err = c.DeleteACMEChallenge(t.Context(), 42, "a/b", challengeValue)
			if (err != nil) != test.fails || calls.Load() != 1 {
				t.Fatalf("requests=%d error=%v", calls.Load(), err)
			}
		})
	}
}

func TestCloudDNSReadACMEChallenge(t *testing.T) {
	t.Parallel()
	c := staticClient(t, `{"success":true,"result":[]}`)
	if _, err := c.ACMEChallenge(t.Context(), 42, "@", challengeValue); !errors.Is(err, clouddnsclient.ErrChallengeNotFound) {
		t.Fatalf("error=%v", err)
	}
}
