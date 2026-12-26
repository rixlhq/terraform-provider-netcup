package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

const keyInfo = "info"

var errSpecNotObject = errors.New("openapi spec root must be a JSON object")

// parseSpec decodes raw OpenAPI JSON preserving exact numbers and extracts info.version.
func parseSpec(raw []byte) (map[string]any, string, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()

	var root any
	if err := dec.Decode(&root); err != nil {
		return nil, "", fmt.Errorf("decode json: %w", err)
	}

	obj, ok := root.(map[string]any)
	if !ok {
		return nil, "", errSpecNotObject
	}

	version := ""
	if info, ok := asObject(obj[keyInfo]); ok {
		if v, ok := info["version"].(string); ok {
			version = v
		}
	}
	return obj, version, nil
}

// normalizeSpec strips info.version and returns canonical JSON with sorted object keys.
func normalizeSpec(raw []byte) ([]byte, string, error) {
	obj, version, err := parseSpec(raw)
	if err != nil {
		return nil, "", err
	}
	stripInfoVersion(obj)
	canonical, err := marshalCanonical(obj)
	if err != nil {
		return nil, "", err
	}
	return canonical, version, nil
}

func stripInfoVersion(obj map[string]any) {
	if info, ok := asObject(obj[keyInfo]); ok {
		delete(info, "version")
	}
}

func marshalCanonical(value any) ([]byte, error) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal canonical json: %w", err)
	}
	return append(data, '\n'), nil
}

func compactJSON(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprintf("<%v>", value)
	}
	return string(data)
}

func asObject(value any) (map[string]any, bool) {
	if value == nil {
		return nil, false
	}
	obj, ok := value.(map[string]any)
	return obj, ok
}

func asSlice(value any) ([]any, bool) {
	if value == nil {
		return nil, false
	}
	slice, ok := value.([]any)
	return slice, ok
}

func asBool(value any) bool {
	b, ok := value.(bool)
	return ok && b
}

func asString(value any) string {
	s, ok := value.(string)
	return stringOrEmpty(s, ok)
}

func stringOrEmpty(s string, ok bool) string {
	if !ok {
		return ""
	}
	return s
}

func jsonEqual(a, b any) bool {
	return compactJSON(a) == compactJSON(b)
}
