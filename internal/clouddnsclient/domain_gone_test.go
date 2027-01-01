package clouddnsclient_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rixlhq/terraform-provider-netcup/internal/clouddnsclient"
)

func TestCloudDNSRevisions404(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name, domains string
		gone          bool
	}{
		{"domain gone", "", true},
		{"only another domain", `{"success":true,"result":[{"id":7,"fqdn":"example.org"}]}`, true},
		{"domain exists", `{"success":true,"result":[{"id":42,"fqdn":"example.com"}]}`, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v1/domain" && test.domains != "" {
					reply(t, w, test.domains)
					return
				}
				w.WriteHeader(http.StatusNotFound)
				reply(t, w, failedReply)
			}))
			defer server.Close()
			c, err := clouddnsclient.New("key", server.URL, nil)
			if err != nil {
				t.Fatal(err)
			}
			revisions, err := c.Revisions(t.Context(), 42)
			if errors.Is(err, clouddnsclient.ErrDomainNotFound) != test.gone || (!test.gone && err != nil) || len(revisions) != 0 {
				t.Fatalf("revisions=%+v error=%v", revisions, err)
			}
		})
	}
}
