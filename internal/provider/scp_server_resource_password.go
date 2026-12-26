package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	attrRootPasswordWO        = "root_password_wo"
	attrRootPasswordWOVersion = "root_password_wo_version"
)

func buildRootPasswordPatch(rootPassword types.String, planVersion, stateVersion types.Int64) []byte {
	if !int64Changed(planVersion, stateVersion) {
		return nil
	}
	if rootPassword.IsNull() || rootPassword.IsUnknown() {
		return nil
	}
	body, err := json.Marshal(map[string]any{"rootPassword": rootPassword.ValueString()})
	if err != nil {
		return nil
	}
	return body
}

func int64Changed(a, b types.Int64) bool {
	if a.IsUnknown() || a.IsNull() {
		return false
	}
	if !b.IsNull() && !b.IsUnknown() && a.ValueInt64() == b.ValueInt64() {
		return false
	}
	return true
}

func setRootPasswordVersionState(ctx context.Context, state *tfsdk.State, version types.Int64) diag.Diagnostics {
	if version.IsNull() || version.IsUnknown() {
		return nil
	}
	return state.SetAttribute(ctx, path.Root(attrRootPasswordWOVersion), version)
}
