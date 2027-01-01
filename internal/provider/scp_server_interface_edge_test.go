package provider_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccScpServerInterface_sparseAPI covers a task result without a speed, a
// driver spelled differently from the API, and an interface that is already
// gone on destroy.
func TestAccScpServerInterface_sparseAPI(t *testing.T) {
	const iface = `{"mac":"00:11:22:33:44:55","driver":"VIRTIO","vlanId":3,"vlanInterface":true}`
	_, config := newSCPRecorder(t, iface, func(rec *scpRecorder, w http.ResponseWriter, r *http.Request, body string) {
		switch r.Method {
		case http.MethodPost:
			w.WriteHeader(http.StatusAccepted)
			_, _ = io.WriteString(w, `{"uuid":"u","state":"FINISHED","result":`+iface+`}`)
		case http.MethodDelete:
			w.WriteHeader(http.StatusNotFound)
		default:
			serveRemote(rec, w, r, body)
		}
	})
	runSCPSteps(t, resource.TestStep{
		Config: config + `
resource "netcup_scp_server_interface" "test" {
  server_id      = 1
  vlan_id        = 3
  network_driver = "virtio"
}
`,
		Check: resource.TestCheckNoResourceAttr("netcup_scp_server_interface.test", "speed_in_mbits"),
	})
}

func TestAccScpServerInterfaceFirewall_keepsUnsetPolicies(t *testing.T) {
	const remote = `{"active":true,"consistent":true,"copiedPolicies":[{"id":1}],"userPolicies":[{"id":10}],"ingressImplicitRule":"DROP_ALL","egressImplicitRule":"ACCEPT_ALL"}`
	rec, config := newSCPRecorder(t, remote, func(rec *scpRecorder, w http.ResponseWriter, r *http.Request, body string) {
		if r.Method == http.MethodPut {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		serveRemote(rec, w, r, body)
	})
	runSCPSteps(t, resource.TestStep{Config: config + `
resource "netcup_scp_server_interface_firewall" "test" {
  server_id = 1
  mac       = "00:11:22:33:44:55"
  active    = true
}
`})
	writes := rec.recorded()
	if len(writes) != 2 {
		t.Fatalf("expected create and destroy, got %v", writes)
	}
	if want := `"copiedPolicies":[{"id":1}],"userPolicies":[{"id":10}]`; !strings.Contains(writes[0], want) {
		t.Errorf("create detached existing policies: %s", writes[0])
	}
	if want := `"active":false,"copiedPolicies":[],"userPolicies":[]`; !strings.Contains(writes[1], want) {
		t.Errorf("destroy must disable the firewall and detach policies: %s", writes[1])
	}
}
