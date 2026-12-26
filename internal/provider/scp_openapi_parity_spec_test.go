package provider_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scpcommon"
)

type paritySpec struct {
	Paths      map[string]map[string]json.RawMessage `json:"paths"`
	Components struct {
		Schemas map[string]paritySchema `json:"schemas"`
	} `json:"components"`
}

type parityOperation struct {
	Deprecated  bool              `json:"deprecated"`
	Parameters  []parityParameter `json:"parameters"`
	RequestBody struct {
		Required bool `json:"required"`
		Content  map[string]struct {
			Schema paritySchema `json:"schema"`
		} `json:"content"`
	} `json:"requestBody"`
	Responses map[string]struct {
		Content map[string]struct {
			Schema paritySchema `json:"schema"`
		} `json:"content"`
	} `json:"responses"`
}

type parityParameter struct {
	Name       string       `json:"name"`
	In         string       `json:"in"`
	Required   bool         `json:"required"`
	Deprecated bool         `json:"deprecated"`
	Schema     paritySchema `json:"schema"`
}

type paritySchema struct {
	Ref        string                  `json:"$ref"`
	Type       json.RawMessage         `json:"type"`
	Format     string                  `json:"format"`
	Deprecated bool                    `json:"deprecated"`
	Required   []string                `json:"required"`
	Enum       []string                `json:"enum"`
	Pattern    string                  `json:"pattern"`
	MaxLength  *int                    `json:"maxLength"`
	MinLength  *int                    `json:"minLength"`
	Minimum    *int64                  `json:"minimum"`
	Maximum    *int64                  `json:"maximum"`
	MinItems   *int                    `json:"minItems"`
	Properties map[string]paritySchema `json:"properties"`
	Items      *paritySchema           `json:"items"`
	AllOf      []paritySchema          `json:"allOf"`
	AnyOf      []paritySchema          `json:"anyOf"`
	OneOf      []paritySchema          `json:"oneOf"`
}

func (s paritySchema) jsonTypes() []string {
	if len(s.Type) == 0 {
		return nil
	}
	var single string
	if err := json.Unmarshal(s.Type, &single); err == nil {
		return []string{single}
	}
	var multi []string
	if err := json.Unmarshal(s.Type, &multi); err == nil {
		return multi
	}
	return nil
}

func (s paritySchema) isArray() bool {
	return slices.Contains(s.jsonTypes(), "array")
}

func loadOperation(t *testing.T, spec paritySpec, method, path, owner string) (parityOperation, bool) {
	t.Helper()
	pathItem, ok := spec.Paths[path]
	if !ok {
		t.Errorf("OpenAPI spec missing path %s for %s", path, owner)
		return parityOperation{}, false
	}
	rawOp, ok := pathItem[strings.ToLower(method)]
	if !ok {
		t.Errorf("OpenAPI spec missing %s %s for %s", strings.ToUpper(method), path, owner)
		return parityOperation{}, false
	}
	var op parityOperation
	if err := json.Unmarshal(rawOp, &op); err != nil {
		t.Errorf("decode %s %s for %s: %v", strings.ToUpper(method), path, owner, err)
		return parityOperation{}, false
	}
	if rawParams, hasParams := pathItem["parameters"]; hasParams {
		var pathParams []parityParameter
		if err := json.Unmarshal(rawParams, &pathParams); err != nil {
			t.Errorf("decode path parameters for %s: %v", path, err)
			return parityOperation{}, false
		}
		combined := make([]parityParameter, 0, len(pathParams)+len(op.Parameters))
		combined = append(combined, pathParams...)
		combined = append(combined, op.Parameters...)
		op.Parameters = combined
	}
	return op, true
}

func collectOperationParams(path string, op parityOperation) (map[string]bool, map[string]bool) {
	params := make(map[string]bool)
	deprecated := make(map[string]bool)
	for _, m := range pathParamRe.FindAllStringSubmatch(path, -1) {
		params[scpcommon.TerraformIdentifier(m[1])] = true
	}
	for _, p := range op.Parameters {
		if p.In != "query" && p.In != "path" {
			continue
		}
		name := scpcommon.TerraformIdentifier(p.Name)
		params[name] = true
		if p.Deprecated {
			deprecated[name] = true
		}
	}
	return params, deprecated
}

func extract200Schema(spec paritySpec, op parityOperation) (paritySchema, bool) {
	resp, ok := op.Responses["200"]
	if !ok {
		return paritySchema{}, false
	}
	content, ok := resp.Content["application/json"]
	if !ok {
		for _, c := range resp.Content {
			content = c
			break
		}
	}
	resolved := resolveSchema(spec, content.Schema)
	if resolved.isArray() && resolved.Items != nil {
		return resolveSchema(spec, *resolved.Items), true
	}
	return resolved, false
}

func extractRequestBodySchema(spec paritySpec, op parityOperation) (paritySchema, bool) {
	if len(op.RequestBody.Content) == 0 {
		return paritySchema{}, false
	}
	for _, ct := range []string{"application/json", "application/merge-patch+json"} {
		if c, ok := op.RequestBody.Content[ct]; ok {
			return resolveSchema(spec, c.Schema), true
		}
	}
	for _, c := range op.RequestBody.Content {
		return resolveSchema(spec, c.Schema), true
	}
	return paritySchema{}, false
}

func resolveSchema(spec paritySpec, s paritySchema) paritySchema {
	seen := make(map[string]bool)
	for strings.HasPrefix(s.Ref, "#/components/schemas/") {
		name := strings.TrimPrefix(s.Ref, "#/components/schemas/")
		if seen[name] {
			break
		}
		seen[name] = true
		next, ok := spec.Components.Schemas[name]
		if !ok {
			break
		}
		dep := s.Deprecated || next.Deprecated
		s = next
		s.Deprecated = dep
	}
	return s
}

func collectSchemaProps(spec paritySpec, s paritySchema) (map[string]paritySchema, map[string]bool) {
	props, dep, _ := collectSchemaPropsAndRequired(spec, s)
	return props, dep
}

func collectSchemaPropsAndRequired(spec paritySpec, s paritySchema) (map[string]paritySchema, map[string]bool, map[string]bool) {
	visiting := make(map[string]bool)
	props := make(map[string]paritySchema)
	deprecated := make(map[string]bool)
	required := make(map[string]bool)
	mergeSchema(spec, s, props, deprecated, required, visiting)
	return props, deprecated, required
}

func mergeSchema(spec paritySpec, s paritySchema, props map[string]paritySchema, dep, req, visiting map[string]bool) {
	if strings.HasPrefix(s.Ref, "#/components/schemas/") {
		if visiting[s.Ref] {
			return
		}
		visiting[s.Ref] = true
		defer delete(visiting, s.Ref)
	}
	resolved := resolveSchema(spec, s)
	for _, r := range resolved.Required {
		req[scpcommon.TerraformIdentifier(r)] = true
	}
	for k, v := range resolved.Properties {
		name := scpcommon.TerraformIdentifier(k)
		props[name] = v
		if v.Deprecated || resolveSchema(spec, v).Deprecated {
			dep[name] = true
		}
	}
	for _, sub := range resolved.AllOf {
		mergeSchema(spec, sub, props, dep, req, visiting)
	}
	for _, sub := range resolved.AnyOf {
		mergeSchema(spec, sub, props, dep, req, visiting)
	}
	for _, sub := range resolved.OneOf {
		mergeSchema(spec, sub, props, dep, req, visiting)
	}
}
