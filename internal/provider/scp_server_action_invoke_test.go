package provider_test

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// invokeConfig triggers the action once, when terraform_data is created.
func invokeConfig(attrs string) string {
	return `
action "netcup_scp_server_action" "test" {
  config {
    server_id = 12345
    ` + attrs + `
  }
}

resource "terraform_data" "test" {
  lifecycle {
    action_trigger {
      events  = [after_create]
      actions = [action.netcup_scp_server_action.test]
    }
  }
}
`
}

func runInvokeSteps(t *testing.T, steps ...resource.TestStep) {
	t.Helper()
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_14_0)},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

func TestAccScpServerActionInvoke_success(t *testing.T) {
	rec, config := serverActionRecorder(t)
	runInvokeSteps(t, resource.TestStep{Config: config + invokeConfig(`
    action = "image_setup"
    body   = jsonencode({ additionalUserPassword = "Action-pass1" })
`)})

	want := `POST /servers/12345/image {"additionalUserPassword":"Action-pass1"}`
	if writes := rec.recorded(); len(writes) != 1 || writes[0] != want {
		t.Fatalf("writes = %q, want only %q", writes, want)
	}
}

func TestAccScpServerActionInvoke_arguments(t *testing.T) {
	rec, config := serverActionRecorder(t)
	runInvokeSteps(t, resource.TestStep{Config: config + invokeConfig(`
    action    = "snapshot_revert"
    arguments = { snapshot_name = "before-upgrade" }
`)})

	want := "POST /servers/12345/snapshots/before-upgrade/revert"
	if writes := rec.recorded(); len(writes) != 1 || writes[0] != want {
		t.Fatalf("writes = %q, want only %q", writes, want)
	}
}

func TestAccScpServerActionInvoke_apiError(t *testing.T) {
	_, config := newSCPRecorder(t, "", func(_ *scpRecorder, w http.ResponseWriter, _ *http.Request, _ string) {
		w.WriteHeader(http.StatusConflict)
		_, _ = io.WriteString(w, `{"code":"error.server.locked","message":"Server is locked"}`)
	})
	runInvokeSteps(t, resource.TestStep{
		Config:      config + invokeConfig(`action = "rescue_activate"`),
		ExpectError: regexp.MustCompile(`(?s)SCP Action Failed.*Server\s+is\s+locked`),
	})
}

func TestAccScpServerActionInvoke_withoutSCPCredentials(t *testing.T) {
	t.Setenv("NETCUP_SCP_ACCESS_TOKEN", "")
	t.Setenv("NETCUP_SCP_REFRESH_TOKEN", "")
	provider := `
provider "netcup" {
  clouddns_api_key = "cloud-key"
}
`
	runInvokeSteps(t, resource.TestStep{
		Config:      provider + invokeConfig(`action = "start"`),
		ExpectError: regexp.MustCompile(strings.ReplaceAll("SCP client is not configured", " ", `\s+`)),
	})
}
