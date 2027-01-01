package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type providerSetting struct {
	name  string
	value types.String
}

// unknownSettings returns the settings whose value Terraform does not know yet
// and that keep an API client from being created. Any one of the credentials is
// enough, so an unknown one only matters while none is known. An unknown base
// URL always matters: falling back to the default would send the credentials to
// another host than the configured one.
func unknownSettings(baseURL providerSetting, credentials ...providerSetting) []string {
	var unknown []string
	known := false
	for _, credential := range credentials {
		known = known || isConfigured(credential.value)
		if credential.value.IsUnknown() {
			unknown = append(unknown, credential.name)
		}
	}
	if known {
		unknown = nil
	}
	if baseURL.value.IsUnknown() && (known || len(unknown) > 0) {
		unknown = append(unknown, baseURL.name)
	}
	return unknown
}

func unknownSCPSettings(data NetcupProviderModel) []string {
	return unknownSettings(
		providerSetting{"scp_base_url", data.SCPBaseURL},
		providerSetting{"scp_access_token", data.SCPAccessToken},
		providerSetting{"scp_refresh_token", data.SCPRefreshToken},
	)
}

func unknownCloudDNSSettings(data NetcupProviderModel) []string {
	return unknownSettings(
		providerSetting{"clouddns_base_url", data.CloudDNSBaseURL},
		providerSetting{"clouddns_api_key", data.CloudDNSAPIKey},
	)
}

// unknownSettingDiagnostics explains which settings are not known yet. That is
// only a warning while the other API is usable, because the configuration may
// not need this one before apply.
func unknownSettingDiagnostics(data NetcupProviderModel, usable bool) diag.Diagnostics {
	var diags diag.Diagnostics
	for _, name := range append(unknownCloudDNSSettings(data), unknownSCPSettings(data)...) {
		summary := "Unknown Provider Setting"
		detail := fmt.Sprintf("The value of %s depends on something that is only known after apply, so the provider cannot use that API yet. "+
			"Use a value that is known during planning, set the matching environment variable, or first apply what the value depends on with -target.", name)
		if usable {
			diags.AddAttributeWarning(path.Root(name), summary, detail)
		} else {
			diags.AddAttributeError(path.Root(name), summary, detail)
		}
	}
	return diags
}
