package provider_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func serverActionRecorder(t *testing.T) (*scpRecorder, string) {
	t.Helper()
	return newSCPRecorder(t, "{}", serveRemote)
}

func writeOnlyActionConfig(password, run string) string {
	return `
resource "netcup_scp_server_action" "test" {
  server_id = 12345
  action    = "image_setup"
  body_wo   = jsonencode({ additionalUserPassword = "` + password + `" })
  triggers  = { run = "` + run + `" }
}
`
}

func TestAccScpServerAction_writeOnlyBody(t *testing.T) {
	rec, config := serverActionRecorder(t)
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_11_0)},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config + writeOnlyActionConfig("First-pass1", "1"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckNoResourceAttr("netcup_scp_server_action.test", "body_wo"),
					resource.TestCheckNoResourceAttr("netcup_scp_server_action.test", "body"),
				),
			},
			// A new write-only value alone is invisible to Terraform.
			{Config: config + writeOnlyActionConfig("Second-pass1", "1"), PlanOnly: true},
			{Config: config + writeOnlyActionConfig("Second-pass1", "2")},
		},
	})

	writes := rec.recorded()
	want := []string{
		`POST /servers/12345/image {"additionalUserPassword":"First-pass1"}`,
		`POST /servers/12345/image {"additionalUserPassword":"Second-pass1"}`,
	}
	if strings.Join(writes, "\n") != strings.Join(want, "\n") {
		t.Fatalf("writes = %q, want %q", writes, want)
	}
}

// TestAccScpServerAction_writeOnlyBodyUpdate covers an in-place update, where
// the body again has to come from the configuration.
func TestAccScpServerAction_writeOnlyBodyUpdate(t *testing.T) {
	rec, config := serverActionRecorder(t)
	step := func(driver string) resource.TestStep {
		return resource.TestStep{Config: config + `
resource "netcup_scp_server_action" "test" {
  server_id = 12345
  action    = "disk_driver_update"
  arguments = { note = "` + driver + `" }
  body_wo   = "` + driver + `"
}
`}
	}
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_11_0)},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    []resource.TestStep{step("VIRTIO"), step("SCSI")},
	})

	writes := rec.recorded()
	if len(writes) != 2 || !strings.Contains(writes[1], `{"driver":"SCSI"}`) {
		t.Fatalf("unexpected writes: %q", writes)
	}
}

func TestAccScpServerAction_writeOnlyBodyConflicts(t *testing.T) {
	_, config := serverActionRecorder(t)
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_11_0)},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: config + `
resource "netcup_scp_server_action" "test" {
  server_id = 12345
  action    = "image_setup"
  body      = "{}"
  body_wo   = "{}"
}
`,
			ExpectError: regexp.MustCompile(`Invalid Attribute Combination`),
		}},
	})
}
