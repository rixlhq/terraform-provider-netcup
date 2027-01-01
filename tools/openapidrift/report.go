package main

import (
	"fmt"
	"strings"
)

const (
	maxSectionItems = 40
	maxDetailItems  = 15
)

func summaryLine(report DriftReport) string {
	liveVer := displayVersion(report.LiveVersion)
	if !report.HasDrift {
		return fmt.Sprintf("No OpenAPI drift detected (live version %s).", liveVer)
	}
	parts := []string{
		fmt.Sprintf("%d added endpoint(s)", len(report.AddedEndpoints)),
		fmt.Sprintf("%d removed endpoint(s)", len(report.RemovedEndpoints)),
		fmt.Sprintf("%d changed endpoint(s)", len(report.ChangedEndpoints)),
		fmt.Sprintf("%d added schema(s)", len(report.AddedSchemas)),
		fmt.Sprintf("%d removed schema(s)", len(report.RemovedSchemas)),
		fmt.Sprintf("%d changed schema(s)", len(report.ChangedSchemas)),
	}
	if len(report.OtherChanges) > 0 {
		parts = append(parts, fmt.Sprintf("%d other change(s)", len(report.OtherChanges)))
	}
	return fmt.Sprintf("OpenAPI drift detected (live version %s): %s.", liveVer, strings.Join(parts, ", "))
}

func renderMarkdown(report DriftReport) string {
	// run rejects unknown APIs before any report is rendered.
	profile, err := lookupProfile(report.api)
	if err != nil {
		profile = apiProfiles()[apiSCP]
	}
	var b strings.Builder
	b.WriteString(profile.marker + "\n")
	fmt.Fprintf(&b, "<!-- openapi-drift-fingerprint:%s -->\n", reportFingerprint(report))
	fmt.Fprintf(&b, "## Netcup %s OpenAPI Drift Report\n\n", profile.displayName)
	fmt.Fprintf(&b, "- **Live spec version:** `%s`\n", displayVersion(report.LiveVersion))
	if report.BaselineVersion != "" {
		fmt.Fprintf(&b, "- **Baseline spec version:** `%s`\n", report.BaselineVersion)
	}
	fmt.Fprintf(&b, "- **Status:** %s\n\n", summaryLine(report))
	if !report.HasDrift {
		b.WriteString("Version-only bumps (`info.version`) and JSON key ordering differences are ignored.\n")
		return b.String()
	}

	writeListSection(&b, "Added Endpoints", report.AddedEndpoints, true)
	writeListSection(&b, "Removed Endpoints", report.RemovedEndpoints, true)
	writeEndpointChanges(&b, report.ChangedEndpoints)
	writeListSection(&b, "Added Component Schemas", report.AddedSchemas, true)
	writeListSection(&b, "Removed Component Schemas", report.RemovedSchemas, true)
	writeSchemaChanges(&b, report.ChangedSchemas)
	writeListSection(&b, "Other Changes", report.OtherChanges, false)

	b.WriteString("---\n")
	b.WriteString("To refresh the committed baseline after reviewing and updating the provider:\n\n")
	b.WriteString("```shell\n")
	fmt.Fprintf(&b, "go run ./tools/openapidrift%s --update-baseline\n", apiFlag(report.api))
	b.WriteString("```\n")
	return b.String()
}

// apiFlag returns the --api argument needed to reproduce a run, if any.
func apiFlag(api string) string {
	if api == "" || api == apiSCP {
		return ""
	}
	return " --api " + api
}

func writeListSection(b *strings.Builder, heading string, items []string, code bool) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintf(b, "### %s (%d)\n\n", heading, len(items))
	shown := min(len(items), maxSectionItems)
	for i := range shown {
		if code {
			fmt.Fprintf(b, "- `%s`\n", items[i])
		} else {
			fmt.Fprintf(b, "- %s\n", items[i])
		}
	}
	if len(items) > shown {
		fmt.Fprintf(b, "- ... and %d more\n", len(items)-shown)
	}
	b.WriteString("\n")
}

func writeEndpointChanges(b *strings.Builder, changes []EndpointChange) {
	if len(changes) == 0 {
		return
	}
	fmt.Fprintf(b, "### Changed Endpoints (%d)\n\n", len(changes))
	shown := min(len(changes), maxSectionItems)
	for i := range shown {
		fmt.Fprintf(b, "- `%s`\n", changes[i].Endpoint)
		writeNestedDetails(b, changes[i].Details)
	}
	if len(changes) > shown {
		fmt.Fprintf(b, "- ... and %d more\n", len(changes)-shown)
	}
	b.WriteString("\n")
}

func writeSchemaChanges(b *strings.Builder, changes []SchemaChange) {
	if len(changes) == 0 {
		return
	}
	fmt.Fprintf(b, "### Changed Component Schemas (%d)\n\n", len(changes))
	shown := min(len(changes), maxSectionItems)
	for i := range shown {
		fmt.Fprintf(b, "- `%s`\n", changes[i].Schema)
		writeNestedDetails(b, changes[i].Details)
	}
	if len(changes) > shown {
		fmt.Fprintf(b, "- ... and %d more\n", len(changes)-shown)
	}
	b.WriteString("\n")
}

func writeNestedDetails(b *strings.Builder, details []string) {
	shown := min(len(details), maxDetailItems)
	for i := range shown {
		fmt.Fprintf(b, "  - %s\n", details[i])
	}
	if len(details) > shown {
		fmt.Fprintf(b, "  - ... and %d more detail(s)\n", len(details)-shown)
	}
}

func displayVersion(version string) string {
	if version == "" {
		return "unknown"
	}
	return version
}
