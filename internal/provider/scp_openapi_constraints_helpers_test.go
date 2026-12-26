package provider_test

import (
	"context"
	"strings"
	"testing"

	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func assertDSAttrTypeCompatible(t *testing.T, full string, spec paritySchema, attr dschema.Attribute) {
	t.Helper()
	switch {
	case spec.hasType("boolean"):
		if _, ok := attr.(dschema.BoolAttribute); !ok {
			t.Errorf("%s: OpenAPI boolean expected BoolAttribute, got %T", full, attr)
		}
	case spec.hasType("integer"):
		_, isInt := attr.(dschema.Int64Attribute)
		_, isNum := attr.(dschema.NumberAttribute)
		if !isInt && !isNum {
			t.Errorf("%s: OpenAPI integer expected Int64Attribute or NumberAttribute, got %T", full, attr)
		}
	case spec.hasType("number"):
		_, isNum := attr.(dschema.NumberAttribute)
		_, isFloat := attr.(dschema.Float64Attribute)
		_, isInt := attr.(dschema.Int64Attribute)
		if !isNum && !isFloat && !isInt {
			t.Errorf("%s: OpenAPI number expected NumberAttribute, Float64Attribute, or Int64Attribute, got %T", full, attr)
		}
	case spec.hasType("string"):
		if _, ok := attr.(dschema.StringAttribute); !ok {
			t.Errorf("%s: OpenAPI string expected StringAttribute, got %T", full, attr)
		}
	case spec.hasType("array"):
		assertDSArrayAttr(t, full, attr)
	case spec.hasType("object"):
		assertDSObjectAttr(t, full, attr)
	}
}

func assertDSArrayAttr(t *testing.T, full string, attr dschema.Attribute) {
	t.Helper()
	switch attr.(type) {
	case dschema.ListAttribute, dschema.SetAttribute, dschema.ListNestedAttribute, dschema.SetNestedAttribute:
	default:
		t.Errorf("%s: OpenAPI array expected list/set attribute, got %T", full, attr)
	}
}

func assertDSObjectAttr(t *testing.T, full string, attr dschema.Attribute) {
	t.Helper()
	switch attr.(type) {
	case dschema.SingleNestedAttribute, dschema.MapAttribute, dschema.MapNestedAttribute:
	default:
		t.Errorf("%s: OpenAPI object expected nested/map attribute, got %T", full, attr)
	}
}

func assertInt64ParamBounds(t *testing.T, ctx context.Context, obj, field string, attr dschema.Attribute, minVal, maxVal int64) {
	t.Helper()
	intAttr, ok := attr.(dschema.Int64Attribute)
	if !ok {
		t.Errorf("%s.%s expected Int64Attribute", obj, field)
		return
	}
	if !int64ValidatorsReject(ctx, intAttr.Validators, maxVal+1) {
		t.Errorf("%s.%s must reject %d (maximum %d)", obj, field, maxVal+1, maxVal)
	}
	if minVal >= 0 && !int64ValidatorsReject(ctx, intAttr.Validators, minVal-1) {
		t.Errorf("%s.%s must reject %d (minimum %d)", obj, field, minVal-1, minVal)
	}
	if int64ValidatorsReject(ctx, intAttr.Validators, minVal) {
		t.Errorf("%s.%s must accept minimum %d", obj, field, minVal)
	}
	if int64ValidatorsReject(ctx, intAttr.Validators, maxVal) {
		t.Errorf("%s.%s must accept maximum %d", obj, field, maxVal)
	}
}

func int64ValidatorsReject(ctx context.Context, validators []validator.Int64, val int64) bool {
	var resp validator.Int64Response
	for _, v := range validators {
		v.ValidateInt64(ctx, validator.Int64Request{ConfigValue: types.Int64Value(val)}, &resp)
	}
	return resp.Diagnostics.HasError()
}

func assertStringEnumAttr(t *testing.T, ctx context.Context, full string, attr any, allowed []string, caseSensitive bool) {
	t.Helper()
	var validators []validator.String
	switch a := attr.(type) {
	case dschema.StringAttribute:
		validators = a.Validators
	case rschema.StringAttribute:
		validators = a.Validators
	default:
		t.Errorf("%s expected StringAttribute, got %T", full, attr)
		return
	}
	for _, val := range allowed {
		if stringValidatorsReject(ctx, validators, val) {
			t.Errorf("%s must accept OpenAPI enum value %q", full, val)
		}
		if !caseSensitive && stringValidatorsReject(ctx, validators, strings.ToLower(val)) {
			t.Errorf("%s must accept lowercase value %q", full, strings.ToLower(val))
		}
	}
	if !stringValidatorsReject(ctx, validators, "__INVALID__") {
		t.Errorf("%s must reject invalid enum value", full)
	}
}

func stringValidatorsReject(ctx context.Context, validators []validator.String, val string) bool {
	var resp validator.StringResponse
	for _, v := range validators {
		v.ValidateString(ctx, validator.StringRequest{ConfigValue: types.StringValue(val)}, &resp)
	}
	return resp.Diagnostics.HasError()
}

func lookupSchemaProp(spec paritySpec, schemaRef, field string) paritySchema {
	s := resolveSchema(spec, spec.Components.Schemas[schemaRef])
	return resolveSchema(spec, s.Properties[field])
}

func lookupResourceAttr(attrs map[string]rschema.Attribute, dotted string) rschema.Attribute {
	parts := strings.Split(dotted, ".")
	current := attrs
	for i, part := range parts {
		attr, ok := current[part]
		if !ok {
			return nil
		}
		if i == len(parts)-1 {
			return attr
		}
		nested := nestedResourceAttrsOf(attr)
		if nested == nil {
			return nil
		}
		current = nested
	}
	return nil
}

func nestedResourceAttrsOf(attr rschema.Attribute) map[string]rschema.Attribute {
	switch a := attr.(type) {
	case rschema.SingleNestedAttribute:
		return a.Attributes
	case rschema.ListNestedAttribute:
		return a.NestedObject.Attributes
	case rschema.SetNestedAttribute:
		return a.NestedObject.Attributes
	case rschema.MapNestedAttribute:
		return a.NestedObject.Attributes
	default:
		return nil
	}
}

func applyResourceConstraintCheck(t *testing.T, ctx context.Context, spec paritySpec, chk constraintCheck, fieldSchema paritySchema, attr rschema.Attribute) {
	t.Helper()
	full := chk.resName + "." + chk.tfAttr
	if chk.listElem {
		listAttr, ok := attr.(rschema.ListAttribute)
		if !ok {
			t.Errorf("%s expected ListAttribute", full)
			return
		}
		var emptyResp validator.ListResponse
		emptyList, _ := types.ListValue(types.StringType, nil)
		for _, v := range listAttr.Validators {
			v.ValidateList(ctx, validator.ListRequest{ConfigValue: emptyList}, &emptyResp)
		}
		if fieldSchema.MinItems != nil && *fieldSchema.MinItems > 0 && !emptyResp.Diagnostics.HasError() {
			t.Errorf("%s must reject empty list (minItems %d)", full, *fieldSchema.MinItems)
		}
		if fieldSchema.Items != nil {
			itemSchema := resolveSchema(spec, *fieldSchema.Items)
			if len(itemSchema.Enum) > 0 {
				checkListElemEnum(t, ctx, full, listAttr.Validators, itemSchema.Enum)
			}
		}
		return
	}
	if len(fieldSchema.Enum) > 0 {
		assertStringEnumAttr(t, ctx, full, attr, fieldSchema.Enum, !chk.caseFold)
	}
	if fieldSchema.MaxLength != nil {
		strAttr, ok := attr.(rschema.StringAttribute)
		if !ok {
			t.Errorf("%s expected StringAttribute for maxLength check", full)
			return
		}
		over := strings.Repeat("a", *fieldSchema.MaxLength+1)
		if !stringValidatorsReject(ctx, strAttr.Validators, over) {
			t.Errorf("%s must reject string of length %d (maxLength %d)", full, len(over), *fieldSchema.MaxLength)
		}
	}
}

func checkListElemEnum(t *testing.T, ctx context.Context, full string, validators []validator.List, allowed []string) {
	t.Helper()
	for _, val := range allowed {
		listVal, _ := types.ListValueFrom(ctx, types.StringType, []string{val})
		var resp validator.ListResponse
		for _, v := range validators {
			v.ValidateList(ctx, validator.ListRequest{ConfigValue: listVal}, &resp)
		}
		if resp.Diagnostics.HasError() {
			t.Errorf("%s must accept enum element %q", full, val)
		}
	}
	badVal, _ := types.ListValueFrom(ctx, types.StringType, []string{"__INVALID__"})
	var badResp validator.ListResponse
	for _, v := range validators {
		v.ValidateList(ctx, validator.ListRequest{ConfigValue: badVal}, &badResp)
	}
	if !badResp.Diagnostics.HasError() {
		t.Errorf("%s must reject invalid enum element", full)
	}
}
