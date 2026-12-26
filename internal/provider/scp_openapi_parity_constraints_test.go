package provider_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scpcommon"
)

type resourceConstraintTarget struct {
	schemaName string
	propName   string
	resource   func() resource.Resource
	nestedAttr string
	tfAttr     string
}

const (
	bogusEnumValue     = "__INVALID__"
	propDescription    = "description"
	schemaFirewallRule = "FirewallRule"
)

var (
	resourceConstraintTargets = []resourceConstraintTarget{
		{"FirewallPolicySave", "name", provider.NewScpUserFirewallPolicyResource, "", "name"},
		{"FirewallPolicySave", propDescription, provider.NewScpUserFirewallPolicyResource, "", propDescription},
		{schemaFirewallRule, "action", provider.NewScpUserFirewallPolicyResource, "rules", "action"},
		{schemaFirewallRule, "direction", provider.NewScpUserFirewallPolicyResource, "rules", "direction"},
		{schemaFirewallRule, "protocol", provider.NewScpUserFirewallPolicyResource, "rules", "protocol"},
		{schemaFirewallRule, propDescription, provider.NewScpUserFirewallPolicyResource, "rules", propDescription},
		{schemaFirewallRule, "sourcePorts", provider.NewScpUserFirewallPolicyResource, "rules", "source_ports"},
		{schemaFirewallRule, "destinationPorts", provider.NewScpUserFirewallPolicyResource, "rules", "destination_ports"},
		{"ServerStatePatch", "state", provider.NewScpServerResource, "", "state"},
		{"ServerOsOptimizationPatch", "os_optimization", provider.NewScpServerResource, "", "os_optimization"},
		{"ServerBootorderPatch", "bootorder", provider.NewScpServerResource, "", "bootorder"},
		{"ServerNicknamePatch", "nickname", provider.NewScpServerResource, "", "nickname"},
		{"ServerCreateNicVlan", "networkDriver", provider.NewScpServerInterfaceResource, "", "network_driver"},
		{"ServerInterfaceUpdate", "driver", provider.NewScpServerInterfaceResource, "", "network_driver"},
		{"UserSave", "apiIpLoginRestrictions", provider.NewScpUserResource, "", "api_ip_login_restrictions"},
		{"UserSave", "password", provider.NewScpUserResource, "", "password"},
		{"UserSave", "oldPassword", provider.NewScpUserResource, "", "old_password"},
		{"UserSave", "soapWebservicePassword", provider.NewScpUserResource, "", "soap_webservice_password"},
		{"SSHKey", "name", provider.NewScpUserSshKeyResource, "", "name"},
		{"SSHKey", "key", provider.NewScpUserSshKeyResource, "", "key"},
		{"VLanSave", "name", provider.NewScpUserVlanResource, "", "name"},
		{"ServerSnapshotCreate", "name", provider.NewScpServerSnapshotResource, "", "name"},
		{"ServerSnapshotCreate", propDescription, provider.NewScpServerSnapshotResource, "", propDescription},
		{"SetRdnsIpv4", "rdns", provider.NewScpRdnsResource, "", "rdns"},
		{"SetRdnsIpv6", "rdns", provider.NewScpRdnsResource, "", "rdns"},
	}

	// relaxedConstraintAllowlist documents intentional validator relaxations relative to OpenAPI constraints.
	relaxedConstraintAllowlist = map[string]string{
		"ServerCreateNicVlan.networkDriver": "network_driver uses OneOfCaseInsensitive to accept lowercase and uppercase driver names",
		"ServerInterfaceUpdate.driver":      "network_driver uses OneOfCaseInsensitive to accept lowercase and uppercase driver names",
		"FirewallRule.sourcePorts":          "accepts comma-separated ports/ranges per live SCP API responses (issue #52)",
		"FirewallRule.destinationPorts":     "accepts comma-separated ports/ranges per live SCP API responses (issue #52)",
	}
)

func TestSCPOpenAPIConstraintParity(t *testing.T) {
	t.Parallel()

	spec := loadParitySpec(t)
	checkQueryParamConstraints(t, spec)
	checkResourceFieldConstraints(t, spec)
}

func checkQueryParamConstraints(t *testing.T, spec paritySpec) {
	t.Helper()
	p := provider.New("test")()
	for _, factory := range p.DataSources(t.Context()) {
		ds := factory()
		var meta datasource.MetadataResponse
		ds.Metadata(t.Context(), datasource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		path, ok := scpDataSourcePaths[meta.TypeName]
		if !ok {
			continue
		}
		op, ok := loadOperation(t, spec, http.MethodGet, path, meta.TypeName)
		if !ok {
			continue
		}
		var resp datasource.SchemaResponse
		ds.Schema(t.Context(), datasource.SchemaRequest{}, &resp)
		for _, param := range op.Parameters {
			if param.In != "query" {
				continue
			}
			ps := resolveSchema(spec, param.Schema)
			tfName := scpcommon.TerraformIdentifier(param.Name)
			attr, ok := resp.Schema.Attributes[tfName]
			if !ok {
				continue
			}
			assertDSParamConstraint(t, meta.TypeName+"."+tfName, ps, attr)
		}
	}
}

func assertDSParamConstraint(t *testing.T, label string, ps paritySchema, attr dschema.Attribute) {
	t.Helper()
	if len(ps.Enum) > 0 {
		strAttr, ok := attr.(dschema.StringAttribute)
		if !ok {
			t.Errorf("%s expected StringAttribute for enum constraint", label)
			return
		}
		assertStringValidatorCases(t, label, strAttr.Validators, ps.Enum, []string{bogusEnumValue})
	}
	if ps.Minimum != nil && ps.Maximum != nil {
		intAttr, ok := attr.(dschema.Int64Attribute)
		if !ok {
			t.Errorf("%s expected Int64Attribute for range constraint", label)
			return
		}
		assertInt64Bounds(t, t.Context(), label, intAttr.Validators, *ps.Minimum, *ps.Maximum)
	}
}

func checkResourceFieldConstraints(t *testing.T, spec paritySpec) {
	t.Helper()
	for _, target := range resourceConstraintTargets {
		comp, ok := spec.Components.Schemas[target.schemaName]
		if !ok {
			t.Errorf("baseline/scp.json missing component schema %s", target.schemaName)
			continue
		}
		rawProp, ok := comp.Properties[target.propName]
		if !ok {
			t.Errorf("baseline/scp.json schema %s missing property %s", target.schemaName, target.propName)
			continue
		}
		ps := resolveSchema(spec, rawProp)
		key := target.schemaName + "." + target.propName
		attrs := resolveResourceAttrs(t, key, target)
		if attrs == nil {
			continue
		}
		attr, ok := attrs[target.tfAttr]
		if !ok {
			t.Errorf("%s Terraform attr %q not found", key, target.tfAttr)
			continue
		}
		if _, relaxed := relaxedConstraintAllowlist[key]; relaxed {
			assertRelaxedConstraint(t, key, ps, attr)
			continue
		}
		assertResourceAttrConstraint(t, key, spec, ps, attr)
	}
}

func resolveResourceAttrs(t *testing.T, key string, target resourceConstraintTarget) map[string]rschema.Attribute {
	t.Helper()
	attrs := resourceSchema(t, target.resource()).Attributes
	if target.nestedAttr == "" {
		return attrs
	}
	nested := resourceNestedAttrsOf(attrs[target.nestedAttr])
	if nested == nil {
		t.Errorf("%s nested attr %q not found", key, target.nestedAttr)
	}
	return nested
}

func assertRelaxedConstraint(t *testing.T, key string, ps paritySchema, attr rschema.Attribute) {
	t.Helper()
	strAttr, ok := attr.(rschema.StringAttribute)
	if !ok {
		t.Errorf("%s expected StringAttribute for relaxed constraint", key)
		return
	}
	switch key {
	case "ServerCreateNicVlan.networkDriver", "ServerInterfaceUpdate.driver":
		assertStringValidatorCases(t, key, strAttr.Validators, ps.Enum, []string{bogusEnumValue})
		for _, v := range ps.Enum {
			assertStringValidatorCases(t, key, strAttr.Validators, []string{strings.ToLower(v)}, nil)
		}
	case "FirewallRule.sourcePorts", "FirewallRule.destinationPorts":
		assertStringValidatorCases(t, key, strAttr.Validators, []string{"80", "443", "80,443,8000-8080"}, []string{bogusEnumValue, "65536"})
	}
}

func assertResourceAttrConstraint(t *testing.T, key string, spec paritySpec, ps paritySchema, attr rschema.Attribute) {
	t.Helper()
	if listAttr, ok := attr.(rschema.ListAttribute); ok && ps.Items != nil {
		itemSchema := resolveSchema(spec, *ps.Items)
		if len(itemSchema.Enum) > 0 {
			assertListEnumConstraint(t, key, listAttr.Validators, itemSchema.Enum)
		}
		return
	}
	strAttr, ok := attr.(rschema.StringAttribute)
	if !ok {
		t.Errorf("%s expected StringAttribute or ListAttribute, got %T", key, attr)
		return
	}
	if len(ps.Enum) > 0 {
		assertStringValidatorCases(t, key, strAttr.Validators, ps.Enum, []string{bogusEnumValue})
	}
	if ps.MaxLength != nil {
		assertStringValidatorCases(t, key, strAttr.Validators,
			[]string{strings.Repeat("a", *ps.MaxLength)},
			[]string{strings.Repeat("a", *ps.MaxLength+1)})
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
