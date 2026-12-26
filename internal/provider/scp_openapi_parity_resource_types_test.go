package provider_test

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

// excludedResourceTypeParityFields lists resource attributes whose Terraform type intentionally
// differs from the raw OpenAPI request schema type.
var excludedResourceTypeParityFields = map[string]string{
	// Provider accepts flat policy ID lists rather than nested {id} identifier objects.
	"netcup_scp_server_interface_firewall.copied_policies": "flat list of policy IDs mapped to identifier objects",
	"netcup_scp_server_interface_firewall.user_policies":   "flat list of policy IDs mapped to identifier objects",
}

func TestSCPOpenAPIResourceTypeParity(t *testing.T) {
	t.Parallel()

	spec := loadParitySpec(t)
	ctx := context.Background()
	p := provider.New("test")()

	for _, factory := range p.Resources(ctx) {
		r := factory()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		targets, ok := scpResourceWriteSpecs[meta.TypeName]
		if !ok {
			continue
		}
		var resp resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &resp)
		for _, target := range targets {
			checkResourceWriteTypes(t, spec, meta.TypeName, target, resp.Schema.Attributes)
		}
	}
}

func checkResourceWriteTypes(t *testing.T, spec paritySpec, resName string, target resourceWriteTarget, attrs map[string]rschema.Attribute) {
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
		container, ok := attrs[target.arrayContainer]
		if !ok {
			return
		}
		nested := resourceNestedAttrsOf(container)
		if nested == nil {
			return
		}
		attrs = nested
		prefix = resName + "." + target.arrayContainer
	}
	props, _, _ := collectSchemaPropsAndRequired(spec, bodySchema)
	compareResourceTypes(t, spec, prefix, props, attrs)
}

func compareResourceTypes(t *testing.T, spec paritySpec, prefix string, props map[string]paritySchema, attrs map[string]rschema.Attribute) {
	t.Helper()
	for propName, propSchema := range props {
		full := prefix + "." + propName
		if _, excluded := excludedResourceOpenAPIFields[full]; excluded {
			continue
		}
		if _, excluded := excludedResourceTypeParityFields[full]; excluded {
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
		checkResourceAttrType(t, full, spec, propSchema, attr)
		childSchema := resolveSchema(spec, propSchema)
		if childSchema.isArray() && childSchema.Items != nil {
			childSchema = resolveSchema(spec, *childSchema.Items)
		}
		childProps, _, _ := collectSchemaPropsAndRequired(spec, childSchema)
		if len(childProps) > 0 {
			if nested := resourceNestedAttrsOf(attr); nested != nil {
				compareResourceTypes(t, spec, full, childProps, nested)
			}
		}
	}
}

func checkResourceAttrType(t *testing.T, full string, spec paritySpec, ps paritySchema, attr rschema.Attribute) {
	t.Helper()
	resolved := resolveSchema(spec, ps)
	jsonTypes := nonNullJSONTypes(spec, resolved)
	if len(jsonTypes) == 0 {
		return
	}
	for _, jt := range jsonTypes {
		if isCompatibleResourceTFType(jt, attr) {
			return
		}
	}
	t.Errorf("%s has incompatible type: OpenAPI %v vs Terraform %T", full, jsonTypes, attr)
}

func isCompatibleResourceTFType(jsonType string, attr rschema.Attribute) bool {
	switch jsonType {
	case "string":
		_, ok := attr.(rschema.StringAttribute)
		return ok
	case "integer":
		switch attr.(type) {
		case rschema.Int64Attribute, rschema.NumberAttribute:
			return true
		}
	case "number":
		switch attr.(type) {
		case rschema.NumberAttribute, rschema.Float64Attribute, rschema.Int64Attribute:
			return true
		}
	case "boolean":
		_, ok := attr.(rschema.BoolAttribute)
		return ok
	case "array":
		switch attr.(type) {
		case rschema.ListAttribute, rschema.SetAttribute, rschema.ListNestedAttribute, rschema.SetNestedAttribute:
			return true
		}
	case "object":
		switch attr.(type) {
		case rschema.SingleNestedAttribute, rschema.MapAttribute, rschema.MapNestedAttribute:
			return true
		}
	}
	return false
}
