package provider_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

func TestScpUserResource_SecureModeDeprecated(t *testing.T) {
	t.Parallel()
	var resp fwresource.SchemaResponse
	provider.NewScpUserResource().Schema(context.Background(), fwresource.SchemaRequest{}, &resp)
	attr, ok := resp.Schema.Attributes["secure_mode"]
	if !ok {
		t.Fatal("secure_mode attribute missing")
	}
	dep := attr.GetDeprecationMessage()
	if !strings.Contains(dep, "passwordless_mode") || !strings.Contains(dep, "Removed") {
		t.Fatalf("unexpected deprecation message: %q", dep)
	}
}

func TestAccScpUser_basic(t *testing.T) {
	mock, server := newScpUserMockServer(t)
	defer server.Close()

	providerConfig := fmt.Sprintf(`
provider "netcup" {
  scp_access_token = "mock-token"
  scp_base_url     = "%s/scp-core"
}
`, server.URL)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: scpUserConfig(providerConfig, "de", "Europe/Berlin", true, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("netcup_scp_user.test", "user_id", "12345"),
					resource.TestCheckResourceAttr("netcup_scp_user.test", "language", "de"),
					resource.TestCheckResourceAttr("netcup_scp_user.test", "time_zone", "Europe/Berlin"),
					resource.TestCheckResourceAttr("netcup_scp_user.test", "show_nickname", "true"),
					resource.TestCheckResourceAttr("netcup_scp_user.test", "username", "max"),
					resource.TestCheckResourceAttr("netcup_scp_user.test", "id", "12345"),
				),
			},
			{
				Config: scpUserConfig(providerConfig, "en", "UTC", false, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("netcup_scp_user.test", "language", "en"),
					resource.TestCheckResourceAttr("netcup_scp_user.test", "time_zone", "UTC"),
					resource.TestCheckResourceAttr("netcup_scp_user.test", "show_nickname", "false"),
					resource.TestCheckResourceAttr("netcup_scp_user.test", "passwordless_mode", "true"),
				),
			},
		},
	})

	if mock.sawSecureMode() {
		t.Fatal("PUT /api/v1/users/{userId} must not include deprecated secureMode field")
	}
}

func scpUserConfig(providerConfig, lang, tz string, show, passless bool) string {
	return providerConfig + fmt.Sprintf(`
resource "netcup_scp_user" "test" {
  user_id           = 12345
  language          = %q
  time_zone         = %q
  show_nickname     = %t
  passwordless_mode = %t
}
`, lang, tz, show, passless)
}

type scpUserMock struct {
	mu            sync.Mutex
	language      string
	timeZone      string
	showNick      bool
	passless      bool
	gotSecureMode bool
}

type scpUserSavePayload struct {
	Language         string `json:"language"`
	TimeZone         string `json:"timeZone"`
	ShowNickname     bool   `json:"showNickname"`
	PasswordlessMode bool   `json:"passwordlessMode"`
}

func (m *scpUserMock) sawSecureMode() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.gotSecureMode
}

func (m *scpUserMock) updateState(p scpUserSavePayload, hasSecureMode bool) scpUserSavePayload {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.language = p.Language
	m.timeZone = p.TimeZone
	m.showNick = p.ShowNickname
	m.passless = p.PasswordlessMode
	if hasSecureMode {
		m.gotSecureMode = true
	}
	return scpUserSavePayload{
		Language:         m.language,
		TimeZone:         m.timeZone,
		ShowNickname:     m.showNick,
		PasswordlessMode: m.passless,
	}
}

func (m *scpUserMock) current() scpUserSavePayload {
	m.mu.Lock()
	defer m.mu.Unlock()
	return scpUserSavePayload{
		Language:         m.language,
		TimeZone:         m.timeZone,
		ShowNickname:     m.showNick,
		PasswordlessMode: m.passless,
	}
}

func (m *scpUserMock) handleUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "not allowed", http.StatusMethodNotAllowed)
		return
	}

	var raw map[string]any
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer func() { _ = r.Body.Close() }()

	_, hasSecureMode := raw["secureMode"]
	encoded, err := json.Marshal(raw)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var payload scpUserSavePayload
	if err := json.Unmarshal(encoded, &payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	state := m.updateState(payload, hasSecureMode)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]any{
		"id":               12345,
		"username":         "max",
		"firstname":        "Max",
		"lastname":         "M",
		"email":            "max@example.com",
		"language":         state.Language,
		"timeZone":         state.TimeZone,
		"showNickname":     state.ShowNickname,
		"passwordlessMode": state.PasswordlessMode,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (m *scpUserMock) handleRead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "not allowed", http.StatusMethodNotAllowed)
		return
	}

	state := m.current()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{
		"id":               12345,
		"username":         "max",
		"firstname":        "Max",
		"lastname":         "M",
		"email":            "max@example.com",
		"language":         state.Language,
		"timeZone":         state.TimeZone,
		"showNickname":     state.ShowNickname,
		"passwordlessMode": state.PasswordlessMode,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func newScpUserMockServer(t *testing.T) (*scpUserMock, *httptest.Server) {
	t.Helper()

	mock := &scpUserMock{
		language: "de",
		timeZone: "Europe/Berlin",
		showNick: true,
		passless: false,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/scp-core/api/v1/users/12345", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			mock.handleUpdate(w, r)
			return
		}
		mock.handleRead(w, r)
	})

	return mock, httptest.NewServer(mux)
}
