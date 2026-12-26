package main

import "fmt"

const (
	keySchema  = "schema"
	keyContent = "content"
)

func diffParameters(baseRaw, liveRaw any) []string {
	baseParams := indexParameters(baseRaw)
	liveParams := indexParameters(liveRaw)

	var details []string
	for _, key := range sortedUnionKeys(baseParams, liveParams) {
		baseParam, inBase := baseParams[key]
		liveParam, inLive := liveParams[key]
		switch {
		case !inBase && inLive:
			details = append(details, fmt.Sprintf("Parameter `%s` added", key))
		case inBase && !inLive:
			details = append(details, fmt.Sprintf("Parameter `%s` removed", key))
		case !jsonEqual(baseParam, liveParam):
			label := fmt.Sprintf("Parameter `%s`", key)
			details = append(details, diffParameter(label, baseParam, liveParam)...)
		}
	}
	return details
}

func indexParameters(raw any) map[string]map[string]any {
	params := make(map[string]map[string]any)
	slice, ok := asSlice(raw)
	if !ok {
		return params
	}
	for _, entry := range slice {
		param, ok := asObject(entry)
		if !ok {
			continue
		}
		params[parameterKey(param)] = param
	}
	return params
}

func parameterKey(param map[string]any) string {
	if ref := asString(param["$ref"]); ref != "" {
		return ref
	}
	return asString(param["in"]) + ":" + asString(param["name"])
}

func diffParameter(label string, baseParam, liveParam map[string]any) []string {
	details := make([]string, 0, 4)
	details = append(details, diffDeprecation(label, baseParam, liveParam)...)
	if asBool(baseParam[keyRequired]) != asBool(liveParam[keyRequired]) {
		details = append(details, fmt.Sprintf("%s required changed: %t -> %t", label, asBool(baseParam[keyRequired]), asBool(liveParam[keyRequired])))
	}
	details = append(details, diffTextFieldWithLabel(label+" "+keyDesc, keyDesc, baseParam, liveParam)...)
	for _, item := range diffSchema(baseParam[keySchema], liveParam[keySchema]) {
		details = append(details, fmt.Sprintf("%s schema: %s", label, item))
	}

	handled := map[string]bool{
		keyDeprecated: true,
		keyRequired:   true,
		keyDesc:       true,
		keySchema:     true,
	}
	details = append(details, diffUnhandledKeys(label, baseParam, liveParam, handled)...)
	return details
}

func diffRequestBody(baseRaw, liveRaw any) []string {
	if jsonEqual(baseRaw, liveRaw) {
		return nil
	}
	if baseRaw == nil {
		return []string{"Request body added"}
	}
	if liveRaw == nil {
		return []string{"Request body removed"}
	}
	baseBody, okBase := asObject(baseRaw)
	liveBody, okLive := asObject(liveRaw)
	if !okBase || !okLive {
		return []string{"Request body changed"}
	}

	details := make([]string, 0, 2)
	if asBool(baseBody[keyRequired]) != asBool(liveBody[keyRequired]) {
		details = append(details, fmt.Sprintf("Request body required changed: %t -> %t", asBool(baseBody[keyRequired]), asBool(liveBody[keyRequired])))
	}
	details = append(details, diffContent("Request body", baseBody[keyContent], liveBody[keyContent])...)
	if len(details) == 0 {
		details = append(details, "Request body changed")
	}
	return details
}

func diffResponses(baseRaw, liveRaw any) []string {
	baseResp := asObjectOrEmpty(baseRaw)
	liveResp := asObjectOrEmpty(liveRaw)

	var details []string
	for _, code := range sortedUnionKeys(baseResp, liveResp) {
		baseEntry, inBase := baseResp[code]
		liveEntry, inLive := liveResp[code]
		switch {
		case !inBase && inLive:
			details = append(details, fmt.Sprintf("Response `%s` added", code))
		case inBase && !inLive:
			details = append(details, fmt.Sprintf("Response `%s` removed", code))
		case !jsonEqual(baseEntry, liveEntry):
			details = append(details, diffResponse(code, baseEntry, liveEntry)...)
		}
	}
	return details
}

func diffResponse(code string, baseRaw, liveRaw any) []string {
	baseObj, okBase := asObject(baseRaw)
	liveObj, okLive := asObject(liveRaw)
	if !okBase || !okLive {
		return []string{fmt.Sprintf("Response `%s` changed", code)}
	}
	label := fmt.Sprintf("Response `%s`", code)
	details := make([]string, 0, 2)
	details = append(details, diffTextFieldWithLabel(label+" "+keyDesc, keyDesc, baseObj, liveObj)...)
	details = append(details, diffContent(label, baseObj[keyContent], liveObj[keyContent])...)
	if len(details) == 0 {
		details = append(details, label+" changed")
	}
	return details
}

func diffContent(prefix string, baseRaw, liveRaw any) []string {
	baseContent := asObjectOrEmpty(baseRaw)
	liveContent := asObjectOrEmpty(liveRaw)

	var details []string
	for _, mediaType := range sortedUnionKeys(baseContent, liveContent) {
		baseMedia, inBase := baseContent[mediaType]
		liveMedia, inLive := liveContent[mediaType]
		switch {
		case !inBase && inLive:
			details = append(details, fmt.Sprintf("%s content `%s` added", prefix, mediaType))
		case inBase && !inLive:
			details = append(details, fmt.Sprintf("%s content `%s` removed", prefix, mediaType))
		case !jsonEqual(baseMedia, liveMedia):
			baseSchema := asObjectOrEmpty(baseMedia)[keySchema]
			liveSchema := asObjectOrEmpty(liveMedia)[keySchema]
			schemaDiff := diffSchema(baseSchema, liveSchema)
			if len(schemaDiff) == 0 {
				details = append(details, fmt.Sprintf("%s content `%s` changed", prefix, mediaType))
				continue
			}
			for _, item := range schemaDiff {
				details = append(details, fmt.Sprintf("%s `%s`: %s", prefix, mediaType, item))
			}
		}
	}
	return details
}
