package provider_test

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// expectCleanImport requires that importing into the configured resource does
// not plan a change.
func expectCleanImport(t *testing.T, config, address, id string) {
	t.Helper()
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_5_0)},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:           config + fmt.Sprintf("\nimport {\n  to = %s\n  id = %q\n}\n", address, id),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionNoop)}},
		}},
	})
}

// The API accepts ON, OFF, and SUSPENDED but reports other names.
func TestAccScpServer_powerStates(t *testing.T) {
	for live, state := range map[string]string{"RUNNING": "ON", "SHUTOFF": "OFF", "PMSUSPENDED": "SUSPENDED", "PAUSED": "SUSPENDED"} {
		t.Run(live, func(t *testing.T) {
			config := newSCPReadMock(t, map[string]string{"/servers/12345": fmt.Sprintf(`{"id": 12345, "name": "v1", "serverLiveInfo": {"state": %q}}`, live)})
			expectCleanImport(t, config+fmt.Sprintf("resource \"netcup_scp_server\" \"test\" {\n  server_id = 12345\n  state = %q\n}\n", state), "netcup_scp_server.test", "12345")
		})
	}
}

func TestAccScpServer_powerChange(t *testing.T) {
	const remote = `{"id": 12345, "name": "v1", "serverLiveInfo": {"state": "%s"}}`
	rec, config := newSCPRecorder(t, fmt.Sprintf(remote, "RUNNING"), func(rec *scpRecorder, w http.ResponseWriter, r *http.Request, body string) {
		if r.Method == http.MethodPatch {
			rec.remote = fmt.Sprintf(remote, map[bool]string{true: "RUNNING", false: "SHUTOFF"}[strings.Contains(body, `"ON"`)])
			_, _ = io.WriteString(w, "{}")
			return
		}
		_, _ = io.WriteString(w, rec.remote)
	})
	server := func(state string) string {
		return config + fmt.Sprintf("resource \"netcup_scp_server\" \"test\" {\n  server_id = 12345\n  state = %q\n}\n", state)
	}
	check := func(state string) resource.TestStep {
		return resource.TestStep{Config: server(state), Check: resource.TestCheckResourceAttr("netcup_scp_server.test", "state", state)}
	}
	runSCPSteps(t, check("ON"), check("OFF"), check("ON"))
	want := `[PATCH /servers/12345 {"state":"OFF"} PATCH /servers/12345 {"state":"ON"}]`
	if got := fmt.Sprint(rec.recorded()); got != want {
		t.Errorf("writes = %s, want %s", got, want)
	}
}
