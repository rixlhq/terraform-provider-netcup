package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccScpUserFirewallPolicy_updateReadsBackComputedFields reproduces #52:
// the update endpoint returns a 202 task whose result only carries the id,
// while the read-back supplies the Optional+Computed rule fields (e.g.
// number_of_effective_rules) that plan as unknown. The update must read back
// rather than trust the partial task result, or Terraform rejects the state
// with "invalid result object after apply".
func TestAccScpUserFirewallPolicy_updateReadsBackComputedFields(t *testing.T) {
	server := newIssue52PolicyMockServer(t)
	defer server.Close()

	providerConfig := fmt.Sprintf(`
provider "netcup" {
  scp_access_token = "mock-token"
  scp_base_url     = "%s/scp-core"
}
`, server.URL)

	config := func(desc string) string {
		return providerConfig + fmt.Sprintf(`
resource "netcup_scp_user_firewall_policy" "test" {
  user_id     = 12345
  name        = "test-policy"
  description = %q
  rules = [
    {
      action            = "DROP"
      protocol          = "TCP"
      direction         = "EGRESS"
      destination_ports = "465,587"
      description       = "SMTP egress blocked"
    },
    {
      action    = "ACCEPT"
      protocol  = "TCP"
      direction = "EGRESS"
    },
    {
      action    = "ACCEPT"
      protocol  = "UDP"
      direction = "EGRESS"
    },
  ]
}
`, desc)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("first")},
			{Config: config("second")},
			{Config: config("second"), PlanOnly: true},
		},
	})
}

// issue52PolicyMock mimics the live SCP firewall-policy API: POST returns the
// full resource, PUT returns a 202 task whose result is only the id, and GET
// returns the full resource with sources/destinations as [] and
// numberOfEffectiveRules always present.
type issue52PolicyMock struct {
	mu   sync.Mutex
	desc string
}

func newIssue52PolicyMockServer(t *testing.T) *httptest.Server {
	t.Helper()
	mock := &issue52PolicyMock{desc: "first"}

	mux := http.NewServeMux()
	mux.HandleFunc("/scp-core/api/v1/users/12345/firewall-policies", mock.handleCreate)
	mux.HandleFunc("/scp-core/api/v1/users/12345/firewall-policies/1", mock.handleReadOrUpdate)

	return httptest.NewServer(mux)
}

func (m *issue52PolicyMock) setDescription(payload map[string]any) {
	if d, ok := payload["description"].(string); ok {
		m.mu.Lock()
		m.desc = d
		m.mu.Unlock()
	}
}

func (m *issue52PolicyMock) description() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.desc
}

func (m *issue52PolicyMock) handleCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "not allowed", http.StatusMethodNotAllowed)
		return
	}
	var payload map[string]any
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	m.setDescription(payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	writeTestJSON(w, m.response())
}

func (m *issue52PolicyMock) handleReadOrUpdate(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		writeTestJSON(w, m.response())
	case http.MethodPut:
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		m.setDescription(payload)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		writeTestJSON(w, map[string]any{
			"uuid":   "task-fw-1",
			"state":  taskStateFinished,
			"result": map[string]any{"id": 1},
		})
	case http.MethodDelete:
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "not allowed", http.StatusMethodNotAllowed)
	}
}

func (m *issue52PolicyMock) response() map[string]any {
	return map[string]any{
		"id":          1,
		"name":        "test-policy",
		"description": m.description(),
		"rules": []any{
			issue52Rule("DROP", "TCP", "EGRESS", "465,587", "SMTP egress blocked"),
			issue52Rule("ACCEPT", "TCP", "EGRESS", nil, nil),
			issue52Rule("ACCEPT", "UDP", "EGRESS", nil, nil),
		},
	}
}

func issue52Rule(action, protocol, direction string, destinationPorts, description any) map[string]any {
	return map[string]any{
		"action":                 action,
		"protocol":               protocol,
		"direction":              direction,
		"destinationPorts":       destinationPorts,
		"description":            description,
		"sources":                []any{},
		"destinations":           []any{},
		"sourcePorts":            nil,
		"numberOfEffectiveRules": 1,
	}
}

func writeTestJSON(w http.ResponseWriter, v any) {
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
