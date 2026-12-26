package provider_test

import (
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scpcommon"
)

const bogusEnumValue = "__INVALID__"

// relaxedConstraintAllowlist documents intentional validator relaxations relative to OpenAPI constraints.
var relaxedConstraintAllowlist = map[string]string{
	"netcup_scp_server_interface.network_driver":              "uses OneOfCaseInsensitive to accept lowercase and uppercase driver names",
	"netcup_scp_user_firewall_policy.rules.source_ports":      "accepts comma-separated ports/ranges per live SCP API responses (issue #52)",
	"netcup_scp_user_firewall_policy.rules.destination_ports": "accepts comma-separated ports/ranges per live SCP API responses (issue #52)",
}

func TestSCPOpenAPIConstraintParity(t *testing.T) {
	t.Parallel()

	spec := loadParitySpec(t)
	checkQueryParamConstraints(t, spec)
	checkAutoResourceConstraints(t, spec)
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
			if param.In != "query" && param.In != "path" {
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
	if ps.Pattern != "" {
		strAttr, ok := attr.(dschema.StringAttribute)
		if !ok {
			return
		}
		if len(strAttr.Validators) == 0 {
			t.Errorf("%s has OpenAPI pattern %q but no validators", label, ps.Pattern)
		}
	}
}

func checkAutoResourceConstraints(t *testing.T, spec paritySpec) {
	t.Helper()
	p := provider.New("test")()
	for _, factory := range p.Resources(t.Context()) {
		r := factory()
		var meta resource.MetadataResponse
		r.Metadata(t.Context(), resource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		targets, ok := scpResourceWriteSpecs[meta.TypeName]
		if !ok {
			continue
		}
		var resp resource.SchemaResponse
		r.Schema(t.Context(), resource.SchemaRequest{}, &resp)
		for _, target := range targets {
			walkResourceWriteConstraints(t, spec, meta.TypeName, target, resp.Schema.Attributes)
		}
	}
}

func walkResourceWriteConstraints(t *testing.T, spec paritySpec, resName string, target resourceWriteTarget, attrs map[string]rschema.Attribute) {
	t.Helper()
	op, ok := loadOperation(t, spec, target.op.method, target.op.path, resName)
	if !ok {
		return
	}
	bodySchema, ok := extractRequestBodySchema(spec, op)
	if !ok {
		return
	}
	prefix := resName
	if target.arrayContainer != "" {
		if !bodySchema.isArray() || bodySchema.Items == nil {
			return
		}
		bodySchema = resolveSchema(spec, *bodySchema.Items)
		nested := resourceNestedAttrsOf(attrs[target.arrayContainer])
		if nested == nil {
			return
		}
		attrs = nested
		prefix = resName + "." + target.arrayContainer
	}
	props, _, _ := collectSchemaPropsAndRequired(spec, bodySchema)
	compareResourceConstraints(t, spec, prefix, props, attrs)
}

func compareResourceConstraints(t *testing.T, spec paritySpec, prefix string, props map[string]paritySchema, attrs map[string]rschema.Attribute) {
	t.Helper()
	for propName, propSchema := range props {
		full := prefix + "." + propName
		if _, excluded := excludedResourceOpenAPIFields[full]; excluded {
			continue
		}
		tfName := propName
		if alias, ok := resourceFieldAliases[full]; ok {
			tfName = alias
		}
		attr, ok := attrs[tfName]
		if !ok {
			continue
		}
		tfPath := prefix + "." + tfName
		ps := resolveSchema(spec, propSchema)
		if _, relaxed := relaxedConstraintAllowlist[tfPath]; relaxed {
			assertRelaxedConstraint(t, tfPath, ps, attr)
		} else {
			assertAutoResourceAttrConstraint(t, tfPath, spec, ps, attr)
		}
		childSchema := ps
		if childSchema.isArray() && childSchema.Items != nil {
			childSchema = resolveSchema(spec, *childSchema.Items)
		}
		childProps, _, _ := collectSchemaPropsAndRequired(spec, childSchema)
		if len(childProps) > 0 {
			if nested := resourceNestedAttrsOf(attr); nested != nil {
				compareResourceConstraints(t, spec, full, childProps, nested)
			}
		}
	}
}
