package provider_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

var invalidActionRe = regexp.MustCompile(`(?s)Invalid Attribute Value Match.*"restart"`)

func TestScpServerAction_acceptsEverySupportedAction(t *testing.T) {
	t.Parallel()
	operations := provider.ExportActionSpecOperations()
	valid := make([]string, 0, len(operations))
	for _, op := range operations {
		valid = append(valid, op.Action)
	}
	assertStringValidatorCases(t, "action",
		resourceStringAttr(t, provider.NewScpServerActionResource(), "action").Validators,
		valid, []string{"", "restart", "START"})
}

// A typo has to fail while planning, before anything else is changed.
func TestAccScpServerAction_rejectsUnknownActionInPlan(t *testing.T) {
	rec, config := serverActionRecorder(t)
	runSCPSteps(t, resource.TestStep{
		Config: config + `
resource "netcup_scp_server_action" "test" {
  server_id = 12345
  action    = "restart"
}
`,
		PlanOnly:    true,
		ExpectError: invalidActionRe,
	})
	if writes := rec.recorded(); len(writes) != 0 {
		t.Fatalf("unexpected writes: %q", writes)
	}
}

func TestAccScpServerActionInvoke_rejectsUnknownActionInPlan(t *testing.T) {
	_, config := serverActionRecorder(t)
	runInvokeSteps(t, resource.TestStep{
		Config:      config + invokeConfig(`action = "restart"`),
		PlanOnly:    true,
		ExpectError: invalidActionRe,
	})
}
