package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	frameworkprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
	"github.com/rixlhq/terraform-provider-netcup/internal/providerdata"
)

func TestProviderUnknownSettings(t *testing.T) {
	for _, env := range []string{"NETCUP_CLOUDDNS_API_KEY", "NETCUP_CLOUDDNS_BASE_URL", "NETCUP_SCP_ACCESS_TOKEN", "NETCUP_SCP_REFRESH_TOKEN", "NETCUP_SCP_BASE_URL"} {
		t.Setenv(env, "")
	}
	unknown := tftypes.UnknownValue

	for name, test := range map[string]struct {
		settings     map[string]any
		errors       int
		warnings     int
		wantSCP      bool
		wantCloudDNS bool
	}{
		"only credential unknown": {
			settings: map[string]any{"scp_refresh_token": unknown},
			errors:   1,
		},
		"other API usable": {
			settings: map[string]any{"scp_refresh_token": unknown, "clouddns_api_key": "key"},
			warnings: 1, wantCloudDNS: true,
		},
		"one known SCP credential is enough": {
			settings: map[string]any{"scp_access_token": unknown, "scp_refresh_token": "refresh"},
			wantSCP:  true,
		},
		"credentials are not sent to the default host when the base URL is unknown": {
			settings: map[string]any{"scp_refresh_token": "refresh", "scp_base_url": unknown},
			errors:   1,
		},
		"unused unknown base URL": {
			settings:     map[string]any{"scp_base_url": unknown, "clouddns_api_key": "key"},
			wantCloudDNS: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			response := configureProvider(t, test.settings)
			checkUnknownSettingDiagnostics(t, response.Diagnostics, test.errors, test.warnings)
			data, ok := response.ResourceData.(*providerdata.Data)
			if !ok {
				data = &providerdata.Data{}
			}
			if (data.SCP != nil) != test.wantSCP || (data.CloudDNS != nil) != test.wantCloudDNS {
				t.Errorf("SCP client: %v, CloudDNS client: %v", data.SCP != nil, data.CloudDNS != nil)
			}
		})
	}
}

func checkUnknownSettingDiagnostics(t *testing.T, diags diag.Diagnostics, wantErrors, wantWarnings int) {
	t.Helper()
	if diags.ErrorsCount() != wantErrors || diags.WarningsCount() != wantWarnings {
		t.Errorf("want %d errors and %d warnings: %v", wantErrors, wantWarnings, diags)
	}
	for _, d := range diags {
		if _, ok := d.(diag.DiagnosticWithPath); !ok || d.Summary() != "Unknown Provider Setting" {
			t.Errorf("unexpected diagnostic: %v", d)
		}
	}
}

// configureProvider configures the provider with the given settings; every
// other setting is null.
func configureProvider(t *testing.T, settings map[string]any) frameworkprovider.ConfigureResponse {
	t.Helper()
	ctx := t.Context()
	p := provider.New("test")()
	var schemaResponse frameworkprovider.SchemaResponse
	p.Schema(ctx, frameworkprovider.SchemaRequest{}, &schemaResponse)

	values := make(map[string]tftypes.Value, len(schemaResponse.Schema.Attributes))
	for name := range schemaResponse.Schema.Attributes {
		values[name] = stringValue(settings[name])
	}
	var response frameworkprovider.ConfigureResponse
	p.Configure(ctx, frameworkprovider.ConfigureRequest{Config: tfsdk.Config{
		Raw:    tftypes.NewValue(schemaResponse.Schema.Type().TerraformType(ctx), values),
		Schema: schemaResponse.Schema,
	}}, &response)
	return response
}
