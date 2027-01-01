package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestProviderCredentials(t *testing.T) {
	tests := map[string]struct {
		cloudKey     any
		accessToken  any
		refreshToken any
		wantErr      bool
	}{
		"CloudDNS key only configures provider": {cloudKey: "cloud-key"},
		"refresh token only configures SCP": {
			refreshToken: "refresh-token",
		},
		"access token only configures SCP": {
			accessToken: "access-token",
		},
		"no credentials": {wantErr: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			response := configureProvider(t, map[string]any{
				"clouddns_api_key":  test.cloudKey,
				"scp_access_token":  test.accessToken,
				"scp_refresh_token": test.refreshToken,
			})
			if response.Diagnostics.HasError() != test.wantErr {
				t.Fatalf("provider configuration error = %v, want %v: %v", response.Diagnostics.HasError(), test.wantErr, response.Diagnostics)
			}
		})
	}
}

func stringValue(value any) tftypes.Value {
	if value == nil {
		return tftypes.NewValue(tftypes.String, nil)
	}
	return tftypes.NewValue(tftypes.String, value)
}
