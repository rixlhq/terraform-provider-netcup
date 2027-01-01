package main

import (
	"bytes"
	"fmt"
	"maps"
	"sort"
	"strings"
)

type DriftReport struct {
	HasDrift        bool
	BaselineVersion string
	LiveVersion     string

	AddedEndpoints   []string
	RemovedEndpoints []string
	ChangedEndpoints []EndpointChange

	AddedSchemas   []string
	RemovedSchemas []string
	ChangedSchemas []SchemaChange

	OtherChanges []string

	// api selects the report heading and marker; empty means SCP.
	api string

	normalizedBase string
	normalizedLive string
}

type EndpointChange struct {
	Endpoint string
	Details  []string
}

type SchemaChange struct {
	Schema  string
	Details []string
}

const (
	keyPaths      = "paths"
	keyComponents = "components"
	keySchemas    = "schemas"
	keyDeprecated = "deprecated"
	keyDesc       = "description"
	keySummary    = "summary"
	keyParams     = "parameters"
	keyReqBody    = "requestBody"
	keyResponses  = "responses"
)

var httpMethods = map[string]bool{
	"get":     true,
	"put":     true,
	"post":    true,
	"delete":  true,
	"options": true,
	"head":    true,
	"patch":   true,
	"trace":   true,
}

// diffSpecs compares a baseline and live OpenAPI spec while ignoring info.version and key order.
func diffSpecs(baselineRaw, liveRaw []byte) (DriftReport, error) {
	baseObj, baseVersion, err := parseSpec(baselineRaw)
	if err != nil {
		return DriftReport{}, fmt.Errorf("parse baseline spec: %w", err)
	}
	liveObj, liveVersion, err := parseSpec(liveRaw)
	if err != nil {
		return DriftReport{}, fmt.Errorf("parse live spec: %w", err)
	}

	stripInfoVersion(baseObj)
	stripInfoVersion(liveObj)

	baseNorm, err := marshalCanonical(baseObj)
	if err != nil {
		return DriftReport{}, fmt.Errorf("normalize baseline spec: %w", err)
	}
	liveNorm, err := marshalCanonical(liveObj)
	if err != nil {
		return DriftReport{}, fmt.Errorf("normalize live spec: %w", err)
	}

	report := DriftReport{
		BaselineVersion: baseVersion,
		LiveVersion:     liveVersion,
		normalizedBase:  string(baseNorm),
		normalizedLive:  string(liveNorm),
	}
	if bytes.Equal(baseNorm, liveNorm) {
		return report, nil
	}

	report.HasDrift = true
	diffPaths(asObjectOrEmpty(baseObj[keyPaths]), asObjectOrEmpty(liveObj[keyPaths]), &report)
	diffComponentSchemas(baseObj, liveObj, &report)
	diffOtherSections(baseObj, liveObj, &report)
	ensureNonEmptyDetails(&report)
	return report, nil
}

func diffPaths(basePaths, livePaths map[string]any, report *DriftReport) {
	baseOps := collectOperations(basePaths)
	liveOps := collectOperations(livePaths)

	for _, key := range sortedUnionKeys(baseOps, liveOps) {
		baseOp, inBase := baseOps[key]
		liveOp, inLive := liveOps[key]
		switch {
		case !inBase && inLive:
			report.AddedEndpoints = append(report.AddedEndpoints, key)
		case inBase && !inLive:
			report.RemovedEndpoints = append(report.RemovedEndpoints, key)
		case !jsonEqual(baseOp, liveOp):
			details := diffOperation(baseOp, liveOp)
			if len(details) > 0 {
				report.ChangedEndpoints = append(report.ChangedEndpoints, EndpointChange{
					Endpoint: key,
					Details:  details,
				})
			}
		}
	}
}

func collectOperations(paths map[string]any) map[string]map[string]any {
	ops := make(map[string]map[string]any)
	for path, rawItem := range paths {
		item, ok := asObject(rawItem)
		if !ok {
			continue
		}
		pathParams := item[keyParams]
		for method, rawOp := range item {
			if !httpMethods[strings.ToLower(method)] {
				continue
			}
			op, ok := asObject(rawOp)
			if !ok {
				continue
			}
			if pathParams != nil && op[keyParams] == nil {
				clone := cloneMap(op)
				clone[keyParams] = pathParams
				op = clone
			}
			ops[strings.ToUpper(method)+" "+path] = op
		}
	}
	return ops
}

func diffOperation(baseOp, liveOp map[string]any) []string {
	details := make([]string, 0, 6)
	details = append(details, diffDeprecation("", baseOp, liveOp)...)
	details = append(details, diffTextField(keySummary, baseOp, liveOp)...)
	details = append(details, diffTextField(keyDesc, baseOp, liveOp)...)
	details = append(details, diffParameters(baseOp[keyParams], liveOp[keyParams])...)
	details = append(details, diffRequestBody(baseOp[keyReqBody], liveOp[keyReqBody])...)
	details = append(details, diffResponses(baseOp[keyResponses], liveOp[keyResponses])...)

	handled := map[string]bool{
		keyDeprecated: true,
		keySummary:    true,
		keyDesc:       true,
		keyParams:     true,
		keyReqBody:    true,
		keyResponses:  true,
	}
	details = append(details, diffUnhandledKeys("", baseOp, liveOp, handled)...)
	return details
}

func diffComponentSchemas(baseObj, liveObj map[string]any, report *DriftReport) {
	baseSchemas := nestedObject(baseObj, keyComponents, keySchemas)
	liveSchemas := nestedObject(liveObj, keyComponents, keySchemas)

	for _, name := range sortedUnionKeys(baseSchemas, liveSchemas) {
		baseRaw, inBase := baseSchemas[name]
		liveRaw, inLive := liveSchemas[name]
		switch {
		case !inBase && inLive:
			report.AddedSchemas = append(report.AddedSchemas, name)
		case inBase && !inLive:
			report.RemovedSchemas = append(report.RemovedSchemas, name)
		case !jsonEqual(baseRaw, liveRaw):
			details := diffSchema(baseRaw, liveRaw)
			if len(details) > 0 {
				report.ChangedSchemas = append(report.ChangedSchemas, SchemaChange{
					Schema:  name,
					Details: details,
				})
			}
		}
	}
}

func diffOtherSections(baseObj, liveObj map[string]any, report *DriftReport) {
	for _, key := range sortedUnionKeys(baseObj, liveObj) {
		if key == keyPaths || key == keyComponents {
			continue
		}
		if !jsonEqual(baseObj[key], liveObj[key]) {
			report.OtherChanges = append(report.OtherChanges, fmt.Sprintf("Top-level `%s` changed", key))
		}
	}

	baseComp := asObjectOrEmpty(baseObj[keyComponents])
	liveComp := asObjectOrEmpty(liveObj[keyComponents])
	for _, key := range sortedUnionKeys(baseComp, liveComp) {
		if key == keySchemas {
			continue
		}
		if !jsonEqual(baseComp[key], liveComp[key]) {
			report.OtherChanges = append(report.OtherChanges, fmt.Sprintf("`components.%s` changed", key))
		}
	}
}

func ensureNonEmptyDetails(report *DriftReport) {
	if len(report.AddedEndpoints) == 0 &&
		len(report.RemovedEndpoints) == 0 &&
		len(report.ChangedEndpoints) == 0 &&
		len(report.AddedSchemas) == 0 &&
		len(report.RemovedSchemas) == 0 &&
		len(report.ChangedSchemas) == 0 &&
		len(report.OtherChanges) == 0 {
		report.OtherChanges = append(report.OtherChanges, "Normalized OpenAPI document differs from baseline")
	}
}

func nestedObject(root map[string]any, keys ...string) map[string]any {
	cur := root
	for _, key := range keys {
		next, ok := asObject(cur[key])
		if !ok {
			return map[string]any{}
		}
		cur = next
	}
	return cur
}

func asObjectOrEmpty(value any) map[string]any {
	if obj, ok := asObject(value); ok {
		return obj
	}
	return map[string]any{}
}

func cloneMap(src map[string]any) map[string]any {
	dst := make(map[string]any, len(src))
	maps.Copy(dst, src)
	return dst
}

func sortedUnionKeys[V any](a, b map[string]V) []string {
	seen := make(map[string]struct{}, len(a)+len(b))
	for k := range a {
		seen[k] = struct{}{}
	}
	for k := range b {
		seen[k] = struct{}{}
	}
	keys := make([]string, 0, len(seen))
	for k := range seen {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
