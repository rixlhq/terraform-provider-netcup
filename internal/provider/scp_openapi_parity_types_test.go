package provider_test

import (
	"context"
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scpcommon"
)

// excludedTypeParityFields lists attributes where OpenAPI JSON types intentionally differ from Terraform schema types.
var excludedTypeParityFields = map[string]string{}

func TestSCPOpenAPITypeParity(t *testing.T) {
	t.Parallel()

	spec := loadParitySpec(t)
	ctx := context.Background()
	p := provider.New("test")()

	for _, factory := range p.DataSources(ctx) {
		ds := factory()
		var meta datasource.MetadataResponse
		ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		if !strings.HasPrefix(meta.TypeName, "netcup_scp_") || meta.TypeName == "netcup_scp_server_metrics" {
			continue
		}
		path, ok := scpDataSourcePaths[meta.TypeName]
		if !ok {
			continue
		}
		op, ok := loadOperation(t, spec, http.MethodGet, path, meta.TypeName)
		if !ok {
			continue
		}
		var resp datasource.SchemaResponse
		ds.Schema(ctx, datasource.SchemaRequest{}, &resp)
		checkDataSourceTypeParity(t, meta.TypeName, spec, op, resp.Schema)
	}
}

func checkDataSourceTypeParity(t *testing.T, dsName string, spec paritySpec, op parityOperation, schema dschema.Schema) {
	t.Helper()
	paramSchemas := collectParamSchemas(op)
	respSchema, isArray := extract200Schema(spec, op)
	if isArray {
		for name, ps := range paramSchemas {
			if attr, ok := schema.Attributes[name]; ok {
				checkAttrType(t, dsName+"."+name, spec, ps, attr)
			}
		}
		containerName := strings.TrimPrefix(dsName, "netcup_")
		containerAttr, ok := schema.Attributes[containerName]
		if !ok {
			return
		}
		itemProps, _ := collectSchemaProps(spec, respSchema)
		if nested := nestedAttrsOf(containerAttr); nested != nil {
			compareObjectTypes(t, dsName+"."+containerName, spec, itemProps, nested)
		}
		return
	}
	expected, _ := collectSchemaProps(spec, respSchema)
	maps.Copy(expected, paramSchemas)
	compareObjectTypes(t, dsName, spec, expected, schema.Attributes)
}

func collectParamSchemas(op parityOperation) map[string]paritySchema {
	out := make(map[string]paritySchema, len(op.Parameters))
	for _, p := range op.Parameters {
		if p.In != "query" && p.In != "path" {
			continue
		}
		out[scpcommon.TerraformIdentifier(p.Name)] = p.Schema
	}
	return out
}

func compareObjectTypes(t *testing.T, prefix string, spec paritySpec, expected map[string]paritySchema, actual map[string]dschema.Attribute) {
	t.Helper()
	for name, propSchema := range expected {
		full := prefix + "." + name
		if _, excluded := excludedOpenAPIFields[full]; excluded {
			continue
		}
		attr, ok := actual[name]
		if !ok {
			continue
		}
		checkAttrType(t, full, spec, propSchema, attr)
		childSchema := resolveSchema(spec, propSchema)
		if childSchema.isArray() && childSchema.Items != nil {
			childSchema = resolveSchema(spec, *childSchema.Items)
		}
		childProps, _ := collectSchemaProps(spec, childSchema)
		if len(childProps) > 0 {
			if nested := nestedAttrsOf(attr); nested != nil {
				compareObjectTypes(t, full, spec, childProps, nested)
			}
		}
	}
}

func checkAttrType(t *testing.T, full string, spec paritySpec, ps paritySchema, attr dschema.Attribute) {
	t.Helper()
	if _, excluded := excludedTypeParityFields[full]; excluded {
		return
	}
	resolved := resolveSchema(spec, ps)
	jsonTypes := nonNullJSONTypes(spec, resolved)
	if len(jsonTypes) == 0 {
		return
	}
	for _, jt := range jsonTypes {
		if isCompatibleTFType(jt, attr) {
			return
		}
	}
	t.Errorf("%s has incompatible type: OpenAPI %v vs Terraform %T", full, jsonTypes, attr)
}

func nonNullJSONTypes(spec paritySpec, s paritySchema) []string {
	var out []string
	for _, jt := range s.jsonTypes() {
		if jt != "null" {
			out = append(out, jt)
		}
	}
	if len(out) == 0 && (len(s.Properties) > 0 || len(s.AllOf) > 0) {
		return []string{"object"}
	}
	if len(out) == 0 {
		for _, sub := range s.AnyOf {
			out = append(out, nonNullJSONTypes(spec, resolveSchema(spec, sub))...)
		}
		for _, sub := range s.OneOf {
			out = append(out, nonNullJSONTypes(spec, resolveSchema(spec, sub))...)
		}
	}
	return out
}

func isCompatibleTFType(jsonType string, attr dschema.Attribute) bool {
	switch jsonType {
	case "string":
		_, ok := attr.(dschema.StringAttribute)
		return ok
	case "integer":
		switch attr.(type) {
		case dschema.Int64Attribute, dschema.NumberAttribute:
			return true
		}
	case "number":
		switch attr.(type) {
		case dschema.NumberAttribute, dschema.Float64Attribute, dschema.Int64Attribute:
			return true
		}
	case "boolean":
		_, ok := attr.(dschema.BoolAttribute)
		return ok
	case "array":
		switch attr.(type) {
		case dschema.ListAttribute, dschema.SetAttribute, dschema.ListNestedAttribute, dschema.SetNestedAttribute:
			return true
		}
	case "object":
		switch attr.(type) {
		case dschema.SingleNestedAttribute, dschema.MapAttribute, dschema.MapNestedAttribute:
			return true
		}
	}
	return false
}
