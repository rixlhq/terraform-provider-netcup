package provider_test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// scpRecorder is a mock SCP API that records writes as "METHOD path body" and
// delegates responses to a handler. Handlers run one at a time.
type scpRecorder struct {
	mu     sync.Mutex
	writes []string
	// remote is the JSON the handler serves; tests change it to simulate
	// modifications made outside Terraform.
	remote string
}

func newSCPRecorder(t *testing.T, remote string, handle func(rec *scpRecorder, w http.ResponseWriter, r *http.Request, body string)) (*scpRecorder, string) {
	t.Helper()
	rec := &scpRecorder{remote: remote}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		rec.mu.Lock()
		defer rec.mu.Unlock()
		if r.Method != http.MethodGet {
			path := strings.TrimPrefix(r.URL.Path, "/scp-core/api/v1")
			rec.writes = append(rec.writes, strings.TrimSpace(r.Method+" "+path+" "+string(body)))
		}
		w.Header().Set("Content-Type", "application/json")
		handle(rec, w, r, string(body))
	}))
	t.Cleanup(server.Close)
	return rec, fmt.Sprintf(`
provider "netcup" {
  scp_access_token = "mock-token"
  scp_base_url     = "%s/scp-core"
}
`, server.URL)
}

// serveRemote answers every request with the current remote JSON.
func serveRemote(rec *scpRecorder, w http.ResponseWriter, _ *http.Request, _ string) {
	_, _ = io.WriteString(w, rec.remote)
}

// newSCPReadMock serves fixed JSON documents by API path.
func newSCPReadMock(t *testing.T, documents map[string]string) string {
	t.Helper()
	_, config := newSCPRecorder(t, "", func(_ *scpRecorder, w http.ResponseWriter, r *http.Request, _ string) {
		document, ok := documents[strings.TrimPrefix(r.URL.Path, "/scp-core/api/v1")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if _, err := w.Write([]byte(document)); err != nil {
			t.Error(err)
		}
	})
	return config
}

func (rec *scpRecorder) setRemote(remote string) func() {
	return func() {
		rec.mu.Lock()
		defer rec.mu.Unlock()
		rec.remote = remote
	}
}

func (rec *scpRecorder) recorded() []string {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	return append([]string(nil), rec.writes...)
}

func runSCPSteps(t *testing.T, steps ...resource.TestStep) {
	t.Helper()
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: steps})
}

// expectDrift applies config, changes the remote object, and requires the next
// plan to propose a change.
func expectDrift(t *testing.T, rec *scpRecorder, config, remote string) {
	t.Helper()
	runSCPSteps(t,
		resource.TestStep{Config: config},
		resource.TestStep{PreConfig: rec.setRemote(remote), Config: config, PlanOnly: true, ExpectNonEmptyPlan: true},
	)
}
