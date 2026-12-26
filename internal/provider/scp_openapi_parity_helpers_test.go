package provider_test

import (
	"context"
	"strings"
	"testing"

	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func checkDataSourceParity(t *testing.T, ctx context.Context, dsName, path string, spec paritySpec, op parityOperation, schema dschema.Schema) {
	t.Helper()

	if op.Deprecated && schema.DeprecationMessage == "" {
		t.Errorf("%s wraps deprecated GET %s but has empty DeprecationMessage", dsName, path)
	}

	paramAttrs, depParams := collectOperationParams(path, op)
	respSchema, isArray := extract200Schema(spec, op)
	if isArray {
		checkArrayDataSource(t, dsName, spec, paramAttrs, depParams, respSchema, schema)
	} else {
		expected, depFields := collectSchemaProps(spec, respSchema, nil)
		for k := range paramAttrs {
			expected[k] = paritySchema{}
		}
		for k := range depParams {
			depFields[k] = true
		}
		compareObjectAttrs(t, dsName, spec, expected, depFields, schema.Attributes)
	}

	checkLimitValidator(t, ctx, dsName, schema.Attributes)
}

func checkArrayDataSource(t *testing.T, dsName string, spec paritySpec, paramAttrs, depParams map[string]bool, itemSchema paritySchema, schema dschema.Schema) {
	t.Helper()
	containerName := strings.TrimPrefix(dsName, "netcup_")
	for param := range paramAttrs {
		attr, ok := schema.Attributes[param]
		if !ok {
			t.Errorf("%s missing OpenAPI parameter attribute %q", dsName, param)
			continue
		}
		if depParams[param] && attr.GetDeprecationMessage() == "" {
			t.Errorf("%s.%s is deprecated in OpenAPI but missing DeprecationMessage", dsName, param)
		}
	}
	for attrName := range schema.Attributes {
		if paramAttrs[attrName] || attrName == containerName {
			continue
		}
		if _, ok := syntheticSchemaAttrs[dsName+"."+attrName]; ok {
			continue
		}
		t.Errorf("%s has unexpected attribute %q missing from OpenAPI", dsName, attrName)
	}
	containerAttr, ok := schema.Attributes[containerName]
	if !ok {
		return
	}
	itemProps, itemDep := collectSchemaProps(spec, itemSchema, nil)
	if len(itemProps) == 0 {
		return
	}
	nested := nestedAttrsOf(containerAttr)
	if nested == nil {
		t.Errorf("%s.%s expected nested object attributes", dsName, containerName)
		return
	}
	compareObjectAttrs(t, dsName+"."+containerName, spec, itemProps, itemDep, nested)
}

func compareObjectAttrs(t *testing.T, prefix string, spec paritySpec, expected map[string]paritySchema, dep map[string]bool, actual map[string]dschema.Attribute) {
	t.Helper()
	for name, propSchema := range expected {
		full := prefix + "." + name
		if _, excluded := excludedOpenAPIFields[full]; excluded {
			continue
		}
		attr, ok := actual[name]
		if !ok {
			t.Errorf("%s missing OpenAPI field %q", prefix, name)
			continue
		}
		if dep[name] && attr.GetDeprecationMessage() == "" {
			t.Errorf("%s is deprecated in OpenAPI but missing DeprecationMessage", full)
		}
		childSchema := resolveSchema(spec, propSchema)
		if childSchema.hasType("array") && childSchema.Items != nil {
			childSchema = resolveSchema(spec, *childSchema.Items)
		}
		childProps, childDep := collectSchemaProps(spec, childSchema, nil)
		if len(childProps) > 0 {
			if nested := nestedAttrsOf(attr); nested != nil {
				compareObjectAttrs(t, full, spec, childProps, childDep, nested)
			}
		}
	}
	for name := range actual {
		full := prefix + "." + name
		if _, ok := expected[name]; ok {
			continue
		}
		if _, ok := syntheticSchemaAttrs[full]; ok {
			continue
		}
		t.Errorf("%s has unexpected extra attribute %q missing from OpenAPI", prefix, name)
	}
}

func nestedAttrsOf(attr dschema.Attribute) map[string]dschema.Attribute {
	switch a := attr.(type) {
	case dschema.SingleNestedAttribute:
		return a.Attributes
	case dschema.ListNestedAttribute:
		return a.NestedObject.Attributes
	case dschema.SetNestedAttribute:
		return a.NestedObject.Attributes
	case dschema.MapNestedAttribute:
		return a.NestedObject.Attributes
	default:
		return nil
	}
}

func checkLimitValidator(t *testing.T, ctx context.Context, dsName string, attrs map[string]dschema.Attribute) {
	t.Helper()
	attr, ok := attrs["limit"]
	if !ok {
		return
	}
	intAttr, ok := attr.(dschema.Int64Attribute)
	if !ok {
		t.Errorf("%s.limit expected Int64Attribute", dsName)
		return
	}
	var overResp validator.Int64Response
	for _, v := range intAttr.Validators {
		v.ValidateInt64(ctx, validator.Int64Request{ConfigValue: types.Int64Value(201)}, &overResp)
	}
	if !overResp.Diagnostics.HasError() {
		t.Errorf("%s.limit must reject 201 (maximum 200)", dsName)
	}
	var okResp validator.Int64Response
	for _, v := range intAttr.Validators {
		v.ValidateInt64(ctx, validator.Int64Request{ConfigValue: types.Int64Value(200)}, &okResp)
	}
	if okResp.Diagnostics.HasError() {
		t.Errorf("%s.limit must accept 200: %v", dsName, okResp.Diagnostics.Errors())
	}
}
