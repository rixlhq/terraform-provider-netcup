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

func TestAccScpServer_basic(t *testing.T) {
	server, _ := newScpServerMockServer(t)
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
				Config: scpServerConfig(providerConfig, "server1", "server-one", "HDD", "02:00:00+02:00", "ON", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("netcup_scp_server.test", "server_id", "12345"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "hostname", "server1"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "nickname", "server-one"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "autostart", "true"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "uefi", "true"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "vsock", "false"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "bootorder.0", "HDD"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "name", "test-server"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "cpu_topology.socket_count", "1"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "backup_time", "02:00:00+02:00"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "state", "ON"),
				),
			},
			{
				Config: scpServerConfig(providerConfig, "server2", "server-two", "CDROM", "03:00:00+02:00", "OFF", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("netcup_scp_server.test", "hostname", "server2"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "nickname", "server-two"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "vsock", "true"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "bootorder.0", "CDROM"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "backup_time", "03:00:00+02:00"),
					resource.TestCheckResourceAttr("netcup_scp_server.test", "state", "OFF"),
				),
			},
		},
	})
}

func scpServerConfig(providerConfig, hostname, nickname, firstBoot, backupTime, state string, vsock bool) string {
	return providerConfig + fmt.Sprintf(`
resource "netcup_scp_server" "test" {
  server_id        = 12345
  hostname         = %q
  nickname         = %q
  autostart        = true
  uefi             = true
  vsock            = %t
  bootorder        = [%q, "NETWORK"]
  os_optimization  = "LINUX"
  keyboard_layout  = "de"
  backup_time      = %q
  state            = %q
  cpu_topology = {
    socket_count           = 1
    cores_per_socket_count = 2
  }
}
`, hostname, nickname, vsock, firstBoot, backupTime, state)
}

type scpServerMock struct {
	mu            sync.Mutex
	hostname      string
	nickname      string
	autostart     bool
	uefi          bool
	vsock         bool
	bootOrder     []any
	osOpt         string
	keyboard      string
	socketCount   int64
	coresPerSock  int64
	backupTime    string
	state         string
	notFound      bool
	rootPasswords []string
}

func (m *scpServerMock) applyPatch(payload map[string]any) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if v, ok := payload["hostname"].(string); ok {
		m.hostname = v
	}
	if v, ok := payload["nickname"].(string); ok {
		m.nickname = v
	}
	if v, ok := payload["autostart"].(bool); ok {
		m.autostart = v
	}
	if v, ok := payload["uefi"].(bool); ok {
		m.uefi = v
	}
	if v, ok := payload["vsock"].(bool); ok {
		if m.state != "OFF" {
			return fmt.Errorf("vsock can only be changed while state is OFF (got %s)", m.state)
		}
		m.vsock = v
	}
	if v, ok := payload["bootorder"].([]any); ok {
		m.bootOrder = v
	}
	if v, ok := payload["osOptimization"].(string); ok {
		m.osOpt = v
	}
	if v, ok := payload["keyboardLayout"].(string); ok {
		m.keyboard = v
	}
	if v, ok := payload["backupTime"].(string); ok {
		m.backupTime = v
	}
	if v, ok := payload["state"].(string); ok {
		m.state = v
	}
	if v, ok := payload["rootPassword"].(string); ok {
		m.rootPasswords = append(m.rootPasswords, v)
	}
	if v, ok := payload["cpuTopology"].(map[string]any); ok {
		if n, ok := v["socketCount"].(json.Number); ok {
			m.socketCount, _ = n.Int64()
		}
		if n, ok := v["coresPerSocketCount"].(json.Number); ok {
			m.coresPerSock, _ = n.Int64()
		}
	}
	return nil
}

func (m *scpServerMock) handlePatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload map[string]any
	dec := json.NewDecoder(r.Body)
	dec.UseNumber()
	if err := dec.Decode(&payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer func() { _ = r.Body.Close() }()

	if err := m.applyPatch(payload); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (m *scpServerMock) handleGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "not allowed", http.StatusMethodNotAllowed)
		return
	}

	m.mu.Lock()
	if m.notFound {
		m.mu.Unlock()
		http.NotFound(w, r)
		return
	}
	resp := map[string]any{
		"name":           "test-server",
		"hostname":       m.hostname,
		"nickname":       m.nickname,
		"autostart":      m.autostart,
		"uefi":           m.uefi,
		"bootorder":      m.bootOrder,
		"osOptimization": m.osOpt,
		"keyboardLayout": m.keyboard,
		"serverLiveInfo": map[string]any{
			"sockets":        m.socketCount,
			"coresPerSocket": m.coresPerSock,
			"backupTime":     m.backupTime,
			"state":          m.state,
			"vsock":          m.vsock,
		},
		"disabled":           false,
		"rescueSystemActive": false,
		"snapshotAllowed":    true,
	}
	m.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func newScpServerMockServer(t *testing.T) (*httptest.Server, *scpServerMock) {
	t.Helper()

	mock := &scpServerMock{
		hostname:     "server1",
		nickname:     "server-one",
		autostart:    true,
		uefi:         true,
		bootOrder:    []any{"HDD", "NETWORK"},
		osOpt:        "LINUX",
		keyboard:     "de",
		socketCount:  1,
		coresPerSock: 2,
		backupTime:   "02:00:00+02:00",
		state:        "ON",
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/scp-core/api/v1/servers/12345", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			mock.handleGet(w, r)
		case http.MethodPatch:
			mock.handlePatch(w, r)
		default:
			http.Error(w, "not allowed", http.StatusMethodNotAllowed)
		}
	})

	return httptest.NewServer(mux), mock
}
