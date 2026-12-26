package provider_test

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

func TestScpResourceValidators_Strings(t *testing.T) {
	t.Parallel()
	checkMaxLenCases(t)
	checkSnapshotNameCases(t)
	checkUserLanguageAndTimeZone(t)
}

func checkMaxLenCases(t *testing.T) {
	t.Helper()
	long255, long256 := strings.Repeat("a", 255), strings.Repeat("a", 256)
	long4096, long4097 := strings.Repeat("k", 4096), strings.Repeat("k", 4097)
	cases := []struct {
		name  string
		res   resource.Resource
		attr  string
		valid []string
		bad   []string
	}{
		{"snapshot_desc", provider.NewScpServerSnapshotResource(), "description", []string{"", long255}, []string{long256}},
		{"fw_name", provider.NewScpUserFirewallPolicyResource(), "name", []string{"allow", long255}, []string{"", "  ", long256}},
		{"fw_desc", provider.NewScpUserFirewallPolicyResource(), "description", []string{"", long255}, []string{long256}},
		{"ssh_name", provider.NewScpUserSshKeyResource(), "name", []string{"laptop", long255}, []string{"", "\t", long256}},
		{"ssh_key", provider.NewScpUserSshKeyResource(), "key", []string{"ssh-ed25519 AAAA", long4096}, []string{"", " ", long4097}},
		{"vlan_name", provider.NewScpUserVlanResource(), "name", []string{"", long255}, []string{long256}},
		{"server_nick", provider.NewScpServerResource(), "nickname", []string{"", long255}, []string{long256}},
		{"user_api_ip", provider.NewScpUserResource(), "api_ip_login_restrictions", []string{"", long255}, []string{long256}},
		{"user_pw", provider.NewScpUserResource(), "password", []string{"", long255}, []string{long256}},
		{"user_old_pw", provider.NewScpUserResource(), "old_password", []string{"", long255}, []string{long256}},
		{"user_soap_pw", provider.NewScpUserResource(), "soap_webservice_password", []string{"", long255}, []string{long256}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			attr := resourceStringAttr(t, tc.res, tc.attr)
			assertStringValidatorCases(t, tc.attr, attr.Validators, tc.valid, tc.bad)
		})
	}
}

func checkSnapshotNameCases(t *testing.T) {
	t.Helper()
	attr := resourceStringAttr(t, provider.NewScpServerSnapshotResource(), "name")
	valid := []string{"snap-1", "...", ".hidden", strings.Repeat("a", 255)}
	bad := []string{"", ".", "..", "a/b", `a\b`, "a\nb", "a\x7fb", strings.Repeat("a", 256)}
	assertStringValidatorCases(t, "name", attr.Validators, valid, bad)
}

func checkUserLanguageAndTimeZone(t *testing.T) {
	t.Helper()
	langAttr := resourceStringAttr(t, provider.NewScpUserResource(), "language")
	assertStringValidatorCases(t, "language", langAttr.Validators, []string{"en", "de"}, []string{"", "fr", "EN"})
	tzAttr := resourceStringAttr(t, provider.NewScpUserResource(), "time_zone")
	assertStringValidatorCases(t, "time_zone", tzAttr.Validators, []string{"UTC", "Europe/Berlin"}, []string{"", "   "})
}

func TestScpResourceValidators_NestedAndList(t *testing.T) {
	t.Parallel()
	fwSchema := resourceSchema(t, provider.NewScpUserFirewallPolicyResource())
	rulesAttr, ok := fwSchema.Attributes["rules"].(schema.ListNestedAttribute)
	if !ok {
		t.Fatalf("rules expected ListNestedAttribute, got %T", fwSchema.Attributes["rules"])
	}
	descAttr, ok := rulesAttr.NestedObject.Attributes["description"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("rules.description expected StringAttribute, got %T", rulesAttr.NestedObject.Attributes["description"])
	}
	assertStringValidatorCases(t, "description", descAttr.Validators, []string{"", strings.Repeat("r", 255)}, []string{strings.Repeat("r", 256)})

	srvSchema := resourceSchema(t, provider.NewScpServerResource())
	bootAttr, ok := srvSchema.Attributes["bootorder"].(schema.ListAttribute)
	if !ok {
		t.Fatalf("bootorder expected ListAttribute, got %T", srvSchema.Attributes["bootorder"])
	}
	for _, tc := range []struct {
		elems   []attr.Value
		wantErr bool
	}{
		{[]attr.Value{}, true},
		{[]attr.Value{types.StringValue("HDD")}, false},
	} {
		val := types.ListValueMust(types.StringType, tc.elems)
		var vresp validator.ListResponse
		req := validator.ListRequest{Path: path.Root("bootorder"), ConfigValue: val}
		for _, v := range bootAttr.Validators {
			v.ValidateList(context.Background(), req, &vresp)
		}
		if vresp.Diagnostics.HasError() != tc.wantErr {
			t.Fatalf("bootorder len=%d hasError=%v, want %v", len(tc.elems), vresp.Diagnostics.HasError(), tc.wantErr)
		}
	}
}

func resourceSchema(t *testing.T, r resource.Resource) schema.Schema {
	t.Helper()
	var resp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &resp)
	return resp.Schema
}

func resourceStringAttr(t *testing.T, r resource.Resource, name string) schema.StringAttribute {
	t.Helper()
	s := resourceSchema(t, r)
	attr, ok := s.Attributes[name].(schema.StringAttribute)
	if !ok {
		t.Fatalf("%s expected StringAttribute, got %T", name, s.Attributes[name])
	}
	return attr
}

func assertStringValidatorCases(t *testing.T, name string, validators []validator.String, valid, bad []string) {
	t.Helper()
	check := func(val string, wantErr bool) {
		var vresp validator.StringResponse
		req := validator.StringRequest{Path: path.Root(name), ConfigValue: types.StringValue(val)}
		for _, v := range validators {
			v.ValidateString(context.Background(), req, &vresp)
		}
		if vresp.Diagnostics.HasError() != wantErr {
			t.Fatalf("%s=%q (len=%d) hasError=%v, want %v (%v)", name, val, len(val), vresp.Diagnostics.HasError(), wantErr, vresp.Diagnostics)
		}
	}
	for _, s := range valid {
		check(s, false)
	}
	for _, s := range bad {
		check(s, true)
	}
}
