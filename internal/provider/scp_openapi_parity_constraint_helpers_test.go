package provider_test

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func assertRelaxedConstraint(t *testing.T, tfPath string, ps paritySchema, attr rschema.Attribute) {
	t.Helper()
	strAttr, ok := attr.(rschema.StringAttribute)
	if !ok {
		t.Errorf("%s expected StringAttribute for relaxed constraint", tfPath)
		return
	}
	switch {
	case strings.HasSuffix(tfPath, ".network_driver"):
		assertStringValidatorCases(t, tfPath, strAttr.Validators, ps.Enum, []string{bogusEnumValue})
		for _, v := range ps.Enum {
			assertStringValidatorCases(t, tfPath, strAttr.Validators, []string{strings.ToLower(v)}, nil)
		}
	case strings.HasSuffix(tfPath, "_ports"):
		assertStringValidatorCases(t, tfPath, strAttr.Validators, []string{"80", "443", "80,443,8000-8080"}, []string{bogusEnumValue, "65536"})
	}
}

func assertAutoResourceAttrConstraint(t *testing.T, tfPath string, spec paritySpec, ps paritySchema, attr rschema.Attribute) {
	t.Helper()
	if listAttr, ok := attr.(rschema.ListAttribute); ok {
		assertListConstraints(t, tfPath, spec, ps, listAttr)
		return
	}
	strAttr, ok := attr.(rschema.StringAttribute)
	if !ok {
		return
	}
	if len(ps.Enum) > 0 {
		assertStringValidatorCases(t, tfPath, strAttr.Validators, ps.Enum, []string{bogusEnumValue})
	}
	if ps.MaxLength != nil {
		assertStringValidatorCases(t, tfPath, strAttr.Validators,
			[]string{strings.Repeat("a", *ps.MaxLength)},
			[]string{strings.Repeat("a", *ps.MaxLength+1)})
	}
	if ps.Pattern != "" {
		assertPatternBehavior(t, tfPath, ps.Pattern, strAttr.Validators)
	}
}

func assertPatternBehavior(t *testing.T, tfPath, pattern string, validators []validator.String) {
	t.Helper()
	if hasConfigLevelPatternValidation(tfPath) {
		return
	}
	if len(validators) == 0 {
		t.Errorf("%s has OpenAPI pattern %q but no validators", tfPath, pattern)
		return
	}
	if pattern == `\S` {
		assertStringValidatorCases(t, tfPath, validators, []string{"value"}, []string{"   "})
		return
	}
	switch tfPath {
	case "netcup_scp_user.language":
		assertStringValidatorCases(t, tfPath, validators, []string{"en", "de"}, []string{"fr"})
	case "netcup_scp_server_snapshot.name":
		assertStringValidatorCases(t, tfPath, validators, []string{"snap-1"}, []string{"a/b", ".", ".."})
	}
}

func hasConfigLevelPatternValidation(tfPath string) bool {
	// rDNS ip and rdns are validated in validateScpRdnsConfig (resource-level ConfigValidator).
	return tfPath == "netcup_scp_rdns.ip" || tfPath == "netcup_scp_rdns.rdns"
}

func assertListConstraints(t *testing.T, tfPath string, spec paritySpec, ps paritySchema, listAttr rschema.ListAttribute) {
	t.Helper()
	if ps.MinItems != nil && *ps.MinItems > 0 {
		emptyReq := validator.ListRequest{Path: path.Root(tfPath), ConfigValue: types.ListValueMust(types.StringType, nil)}
		var emptyResp validator.ListResponse
		for _, v := range listAttr.Validators {
			v.ValidateList(t.Context(), emptyReq, &emptyResp)
		}
		if !emptyResp.Diagnostics.HasError() {
			t.Errorf("%s must reject empty list (minItems %d)", tfPath, *ps.MinItems)
		}
	}
	if ps.Items != nil {
		itemSchema := resolveSchema(spec, *ps.Items)
		if len(itemSchema.Enum) > 0 {
			assertListEnumConstraint(t, tfPath, listAttr.Validators, itemSchema.Enum)
		}
	}
}

func assertListEnumConstraint(t *testing.T, key string, validators []validator.List, allowed []string) {
	t.Helper()
	for _, v := range allowed {
		req := validator.ListRequest{Path: path.Root(key), ConfigValue: types.ListValueMust(types.StringType, []attr.Value{types.StringValue(v)})}
		var vresp validator.ListResponse
		for _, val := range validators {
			val.ValidateList(t.Context(), req, &vresp)
		}
		if vresp.Diagnostics.HasError() {
			t.Errorf("%s must accept enum value %q: %v", key, v, vresp.Diagnostics)
		}
	}
	badReq := validator.ListRequest{Path: path.Root(key), ConfigValue: types.ListValueMust(types.StringType, []attr.Value{types.StringValue(bogusEnumValue)})}
	var badResp validator.ListResponse
	for _, val := range validators {
		val.ValidateList(t.Context(), badReq, &badResp)
	}
	if !badResp.Diagnostics.HasError() {
		t.Errorf("%s must reject bogus enum value %q", key, bogusEnumValue)
	}
}
