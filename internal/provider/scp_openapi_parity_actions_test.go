package provider_test

import (
	"strings"
	"testing"

	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

// synthesizedBodyActions lists actions whose Go bodyBuilder constructs the JSON body from
// the action name or structured arguments instead of requiring the caller's raw body string.
var synthesizedBodyActions = map[string]string{
	"start":              "synthesizes {\"state\":\"ON\"}",
	"stop":               "synthesizes {\"state\":\"OFF\"}",
	"reset":              "synthesizes {\"state\":\"ON\"}",
	"powercycle":         "synthesizes {\"state\":\"ON\"}",
	"suspend":            "synthesizes {\"state\":\"SUSPENDED\"}",
	"disk_driver_update": "synthesizes {\"driver\":...} from arguments.driver or body",
}

func TestSCPOpenAPIActionSpecParity(t *testing.T) {
	t.Parallel()

	spec := loadParitySpec(t)
	for _, act := range provider.ExportActionSpecOperations() {
		method := strings.ToUpper(act.Method)
		path := actionFmtPathToOpenAPI(act.Action, act.Path)
		op, ok := loadOperation(t, spec, method, path, "netcup_scp_server_action("+act.Action+")")
		if !ok {
			continue
		}
		hasBody := len(op.RequestBody.Content) > 0
		if !hasBody && act.RequiresEmptyArgs {
			t.Errorf("action %q rejects empty body, but OpenAPI %s %s has no requestBody", act.Action, method, path)
		}
		if hasBody && op.RequestBody.Required && !act.RequiresEmptyArgs {
			if _, ok := synthesizedBodyActions[act.Action]; !ok {
				t.Errorf("action %q accepts empty body, but OpenAPI %s %s marks requestBody required", act.Action, method, path)
			}
		}
	}
}
