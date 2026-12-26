package main

import (
	"fmt"
	"sort"
	"strings"
)

const (
	keyProps    = "properties"
	keyRequired = "required"
	keyEnum     = "enum"
)

var constraintKeys = []string{
	"type",
	"format",
	"nullable",
	"default",
	"minimum",
	"maximum",
	"exclusiveMinimum",
	"exclusiveMaximum",
	"multipleOf",
	"minLength",
	"maxLength",
	"pattern",
	"minItems",
	"maxItems",
	"uniqueItems",
	"minProperties",
	"maxProperties",
	"additionalProperties",
	"$ref",
}

func diffSchema(baseRaw, liveRaw any) []string {
	if jsonEqual(baseRaw, liveRaw) {
		return nil
	}
	baseSchema, okBase := asObject(baseRaw)
	liveSchema, okLive := asObject(liveRaw)
	if !okBase || !okLive {
		return []string{fmt.Sprintf("schema changed: `%s` -> `%s`", compactJSON(baseRaw), compactJSON(liveRaw))}
	}

	details := make([]string, 0, 6)
	details = append(details, diffDeprecation("", baseSchema, liveSchema)...)
	details = append(details, diffTextField(keyDesc, baseSchema, liveSchema)...)
	details = append(details, diffConstraints(baseSchema, liveSchema)...)
	details = append(details, diffEnum(baseSchema[keyEnum], liveSchema[keyEnum])...)
	details = append(details, diffRequiredSet(baseSchema[keyRequired], liveSchema[keyRequired])...)
	details = append(details, diffProperties(baseSchema[keyProps], liveSchema[keyProps])...)

	handled := buildSchemaHandledKeys()
	details = append(details, diffUnhandledKeys("", baseSchema, liveSchema, handled)...)
	return details
}

func buildSchemaHandledKeys() map[string]bool {
	handled := map[string]bool{
		keyDeprecated: true,
		keyDesc:       true,
		keyEnum:       true,
		keyRequired:   true,
		keyProps:      true,
	}
	for _, key := range constraintKeys {
		handled[key] = true
	}
	return handled
}

func diffConstraints(baseSchema, liveSchema map[string]any) []string {
	var details []string
	for _, key := range constraintKeys {
		baseVal, inBase := baseSchema[key]
		liveVal, inLive := liveSchema[key]
		switch {
		case !inBase && inLive:
			details = append(details, fmt.Sprintf("constraint `%s` added: `%s`", key, compactJSON(liveVal)))
		case inBase && !inLive:
			details = append(details, fmt.Sprintf("constraint `%s` removed (was `%s`)", key, compactJSON(baseVal)))
		case inBase && inLive && !jsonEqual(baseVal, liveVal):
			details = append(details, fmt.Sprintf("constraint `%s` changed: `%s` -> `%s`", key, compactJSON(baseVal), compactJSON(liveVal)))
		}
	}
	return details
}

func diffEnum(baseRaw, liveRaw any) []string {
	if jsonEqual(baseRaw, liveRaw) {
		return nil
	}
	if baseRaw == nil {
		return []string{fmt.Sprintf("enum added: `%s`", compactJSON(liveRaw))}
	}
	if liveRaw == nil {
		return []string{fmt.Sprintf("enum removed (was `%s`)", compactJSON(baseRaw))}
	}
	added, removed := diffStringSets(sliceAsJSONStrings(baseRaw), sliceAsJSONStrings(liveRaw))
	details := make([]string, 0, 2)
	if len(added) > 0 {
		details = append(details, "enum values added: "+formatBacktickList(added))
	}
	if len(removed) > 0 {
		details = append(details, "enum values removed: "+formatBacktickList(removed))
	}
	if len(details) == 0 {
		details = append(details, fmt.Sprintf("enum order changed: `%s` -> `%s`", compactJSON(baseRaw), compactJSON(liveRaw)))
	}
	return details
}

func diffRequiredSet(baseRaw, liveRaw any) []string {
	if jsonEqual(baseRaw, liveRaw) {
		return nil
	}
	added, removed := diffStringSets(sliceAsStrings(baseRaw), sliceAsStrings(liveRaw))
	details := make([]string, 0, 2)
	if len(added) > 0 {
		details = append(details, "required fields added: "+formatBacktickList(added))
	}
	if len(removed) > 0 {
		details = append(details, "required fields removed: "+formatBacktickList(removed))
	}
	return details
}

func diffProperties(baseRaw, liveRaw any) []string {
	baseProps := asObjectOrEmpty(baseRaw)
	liveProps := asObjectOrEmpty(liveRaw)

	var details []string
	for _, name := range sortedUnionKeys(baseProps, liveProps) {
		baseProp, inBase := baseProps[name]
		liveProp, inLive := liveProps[name]
		switch {
		case !inBase && inLive:
			details = append(details, fmt.Sprintf("Property `%s` added", name))
		case inBase && !inLive:
			details = append(details, fmt.Sprintf("Property `%s` removed", name))
		case !jsonEqual(baseProp, liveProp):
			for _, item := range diffSchema(baseProp, liveProp) {
				details = append(details, fmt.Sprintf("Property `%s`: %s", name, item))
			}
		}
	}
	return details
}

func diffDeprecation(label string, baseObj, liveObj map[string]any) []string {
	baseDep := asBool(baseObj[keyDeprecated])
	liveDep := asBool(liveObj[keyDeprecated])
	if baseDep == liveDep {
		return nil
	}
	prefix := ""
	if label != "" {
		prefix = label + " "
	}
	if liveDep {
		return []string{prefix + "marked deprecated"}
	}
	return []string{prefix + "no longer deprecated"}
}

func diffTextField(key string, baseObj, liveObj map[string]any) []string {
	return diffTextFieldWithLabel(key, key, baseObj, liveObj)
}

func diffTextFieldWithLabel(label, key string, baseObj, liveObj map[string]any) []string {
	if jsonEqual(baseObj[key], liveObj[key]) {
		return nil
	}
	return []string{label + " changed"}
}

func diffUnhandledKeys(label string, baseObj, liveObj map[string]any, handled map[string]bool) []string {
	var details []string
	for _, key := range sortedUnionKeys(baseObj, liveObj) {
		if handled[key] || jsonEqual(baseObj[key], liveObj[key]) {
			continue
		}
		if label != "" {
			details = append(details, fmt.Sprintf("%s `%s` changed", label, key))
		} else {
			details = append(details, fmt.Sprintf("`%s` changed", key))
		}
	}
	return details
}

func sliceAsStrings(raw any) []string {
	slice, ok := asSlice(raw)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(slice))
	for _, item := range slice {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func sliceAsJSONStrings(raw any) []string {
	slice, ok := asSlice(raw)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(slice))
	for _, item := range slice {
		out = append(out, compactJSON(item))
	}
	return out
}

func diffStringSets(baseItems, liveItems []string) ([]string, []string) {
	baseSet := make(map[string]struct{}, len(baseItems))
	liveSet := make(map[string]struct{}, len(liveItems))
	for _, item := range baseItems {
		baseSet[item] = struct{}{}
	}
	for _, item := range liveItems {
		liveSet[item] = struct{}{}
	}

	var added []string
	for item := range liveSet {
		if _, ok := baseSet[item]; !ok {
			added = append(added, item)
		}
	}
	var removed []string
	for item := range baseSet {
		if _, ok := liveSet[item]; !ok {
			removed = append(removed, item)
		}
	}
	sort.Strings(added)
	sort.Strings(removed)
	return added, removed
}

func formatBacktickList(items []string) string {
	quoted := make([]string, len(items))
	for i, item := range items {
		quoted[i] = "`" + item + "`"
	}
	return strings.Join(quoted, ", ")
}
