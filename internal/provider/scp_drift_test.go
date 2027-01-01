package provider_test

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

const (
	failoverOn100 = `[{"id":5,"ip":"192.0.2.1","cidrSuffix":32,"editable":true,"server":{"id":100,"name":"a"}}]`
	failoverOn200 = `[{"id":5,"ip":"192.0.2.1","cidrSuffix":32,"editable":true,"server":{"id":200,"name":"b"}}]`
	failoverUnset = `[{"id":5,"ip":"192.0.2.1","cidrSuffix":32,"editable":true,"server":null}]`
	rdnsPresent   = `{"rdns":"host.example.com"}`
)

func TestAccScpUserSshKey_deletedOutsideTerraform(t *testing.T) {
	const key = `{"id":7,"name":"n","key":"ssh-ed25519 AAA"}`
	rec, config := newSCPRecorder(t, "["+key+"]", func(rec *scpRecorder, w http.ResponseWriter, r *http.Request, body string) {
		if r.Method == http.MethodPost {
			_, _ = io.WriteString(w, key)
			return
		}
		serveRemote(rec, w, r, body)
	})
	expectDrift(t, rec, config+`
resource "netcup_scp_user_ssh_key" "test" {
  user_id = 1
  name    = "n"
  key     = "ssh-ed25519 AAA"
}
`, `[]`)
}

func TestAccScpFailoverIpV4_movedOutsideTerraform(t *testing.T) {
	for name, remote := range map[string]string{"other server": failoverOn200, "unrouted": failoverUnset} {
		t.Run(name, func(t *testing.T) {
			rec, config := newSCPRecorder(t, failoverOn100, func(rec *scpRecorder, w http.ResponseWriter, r *http.Request, body string) {
				if r.Method == http.MethodPatch {
					_, _ = io.WriteString(w, strings.Trim(failoverOn100, "[]"))
					return
				}
				serveRemote(rec, w, r, body)
			})
			expectDrift(t, rec, config+`
resource "netcup_scp_failover_ip_v4" "test" {
  user_id        = 1
  failover_ip_id = 5
  server_id      = 100
}
`, remote)
		})
	}
}

func rdnsRecorder(t *testing.T) (*scpRecorder, string) {
	t.Helper()
	return newSCPRecorder(t, rdnsPresent, func(rec *scpRecorder, w http.ResponseWriter, r *http.Request, body string) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		serveRemote(rec, w, r, body)
	})
}

func rdnsConfig(ip string) string {
	return `
resource "netcup_scp_rdns" "test" {
  ip_version = "ipv4"
  ip         = "` + ip + `"
  rdns       = "host.example.com"
}
`
}

func TestAccScpRdns_clearedOutsideTerraform(t *testing.T) {
	rec, config := rdnsRecorder(t)
	expectDrift(t, rec, config+rdnsConfig("192.0.2.1"), `{"rdns":null}`)
}

func TestAccScpRdns_changingIPDeletesOldEntry(t *testing.T) {
	rec, config := rdnsRecorder(t)
	runSCPSteps(t,
		resource.TestStep{Config: config + rdnsConfig("192.0.2.1")},
		resource.TestStep{Config: config + rdnsConfig("192.0.2.2")},
	)
	if writes := rec.recorded(); !slices.Contains(writes, "DELETE /rdns/ipv4/192.0.2.1") {
		t.Fatalf("old rDNS entry was not deleted: %v", writes)
	}
}
