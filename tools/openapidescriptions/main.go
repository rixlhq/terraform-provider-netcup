// Command openapidescriptions enriches generated SCP data source schemas with MarkdownDescription from the OpenAPI spec.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"go/format"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type operationRef struct {
	path   string
	method string
}

type openAPISpec struct {
	Paths map[string]map[string]json.RawMessage `json:"paths"`
}

type openAPIOperation struct {
	Summary     string `json:"summary"`
	Description string `json:"description"`
	Deprecated  bool   `json:"deprecated"`
}

const (
	scpDir             = "internal/provider/scp"
	openAPIURL         = "https://www.servercontrolpanel.de/scp-core/api/v1/openapi"
	httpTimeout        = 30 * time.Second
	methodGet          = "get"
	deprecationMessage = "Netcup is removing the underlying SCP endpoint GET /api/v1/maintenance by 31.12.2026. This data source will be removed in a future major version."
)

var (
	schemaHeaderRe = regexp.MustCompile(`(return schema\.Schema\{\n)(?:\s*DeprecationMessage:[^,\n]+,\n)?(?:\s*MarkdownDescription:[^,\n]+,\n)?(\s*)Attributes:`)

	dataSourceOps = map[string]operationRef{
		"scpmaintenance":                {path: "/api/v1/maintenance", method: methodGet},
		"scprdnsipv4":                   {path: "/api/v1/rdns/ipv4/{ip}", method: methodGet},
		"scprdnsipv6":                   {path: "/api/v1/rdns/ipv6/{ip}", method: methodGet},
		"scpserver":                     {path: "/api/v1/servers/{serverId}", method: methodGet},
		"scpserverdisk":                 {path: "/api/v1/servers/{serverId}/disks/{diskName}", method: methodGet},
		"scpserverdisks":                {path: "/api/v1/servers/{serverId}/disks", method: methodGet},
		"scpserverdisksupporteddrivers": {path: "/api/v1/servers/{serverId}/disks/supported-drivers", method: methodGet},
		"scpservergpudriver":            {path: "/api/v1/servers/{serverId}/gpu-driver", method: methodGet},
		"scpserverguestagent":           {path: "/api/v1/servers/{serverId}/guest-agent", method: methodGet},
		"scpserverguestagentstatus":     {path: "/api/v1/servers/{serverId}/guest-agent/status", method: methodGet},
		"scpserverimageflavours":        {path: "/api/v1/servers/{serverId}/imageflavours", method: methodGet},
		"scpserverinterface":            {path: "/api/v1/servers/{serverId}/interfaces/{mac}", method: methodGet},
		"scpserverinterfaces":           {path: "/api/v1/servers/{serverId}/interfaces", method: methodGet},
		"scpserveriso":                  {path: "/api/v1/servers/{serverId}/iso", method: methodGet},
		"scpserverisoimages":            {path: "/api/v1/servers/{serverId}/isoimages", method: methodGet},
		"scpserverlogs":                 {path: "/api/v1/servers/{serverId}/logs", method: methodGet},
		"scpserverrescuesystem":         {path: "/api/v1/servers/{serverId}/rescuesystem", method: methodGet},
		"scpservers":                    {path: "/api/v1/servers", method: methodGet},
		"scpserversnapshot":             {path: "/api/v1/servers/{serverId}/snapshots/{name}", method: methodGet},
		"scpserversnapshots":            {path: "/api/v1/servers/{serverId}/snapshots", method: methodGet},
		"scptask":                       {path: "/api/v1/tasks/{uuid}", method: methodGet},
		"scptasks":                      {path: "/api/v1/tasks", method: methodGet},
		"scpuser":                       {path: "/api/v1/users/{userId}", method: methodGet},
		"scpuserfailoveripsv4":          {path: "/api/v1/users/{userId}/failoverips/v4", method: methodGet},
		"scpuserfailoveripsv6":          {path: "/api/v1/users/{userId}/failoverips/v6", method: methodGet},
		"scpuserfirewallpolicies":       {path: "/api/v1/users/{userId}/firewall-policies", method: methodGet},
		"scpuserfirewallpolicy":         {path: "/api/v1/users/{userId}/firewall-policies/{id}", method: methodGet},
		"scpuserimage":                  {path: "/api/v1/users/{userId}/images/{key}", method: methodGet},
		"scpuserimagepart":              {path: "/api/v1/users/{userId}/images/{key}/{uploadId}/parts/{partNumber}", method: methodGet},
		"scpuserimages":                 {path: "/api/v1/users/{userId}/images", method: methodGet},
		"scpuseriso":                    {path: "/api/v1/users/{userId}/isos/{key}", method: methodGet},
		"scpuserisopart":                {path: "/api/v1/users/{userId}/isos/{key}/{uploadId}/parts/{partNumber}", method: methodGet},
		"scpuserisos":                   {path: "/api/v1/users/{userId}/isos", method: methodGet},
		"scpuserlogs":                   {path: "/api/v1/users/{userId}/logs", method: methodGet},
		"scpusersshkeys":                {path: "/api/v1/users/{userId}/ssh-keys", method: methodGet},
		"scpuservlan":                   {path: "/api/v1/users/{userId}/vlans/{vlanId}", method: methodGet},
		"scpuservlans":                  {path: "/api/v1/users/{userId}/vlans", method: methodGet},
		"scpvlan":                       {path: "/api/v1/vlans/{vlanId}", method: methodGet},
	}
)

func main() {
	spec, err := loadOpenAPI(context.Background(), openAPIURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	updated, err := updateSchemas(scpDir, spec)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	if _, err := fmt.Fprintf(os.Stdout, "updated %d generated data source schemas\n", updated); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func loadOpenAPI(ctx context.Context, url string) (openAPISpec, error) {
	var spec openAPISpec
	reqCtx, cancel := context.WithTimeout(ctx, httpTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return spec, fmt.Errorf("create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return spec, fmt.Errorf("fetch openapi spec: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "warn: close response body: %v\n", closeErr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return spec, fmt.Errorf("unexpected status %s fetching openapi spec", resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(&spec); err != nil {
		return spec, fmt.Errorf("decode openapi spec: %w", err)
	}
	return spec, nil
}

func updateSchemas(root string, spec openAPISpec) (int, error) {
	pkgs := make([]string, 0, len(dataSourceOps))
	for pkg := range dataSourceOps {
		pkgs = append(pkgs, pkg)
	}
	sort.Strings(pkgs)

	updated := 0
	for _, pkg := range pkgs {
		ref := dataSourceOps[pkg]
		rawOp, ok := spec.Paths[ref.path][ref.method]
		if !ok {
			continue
		}
		var op openAPIOperation
		if err := json.Unmarshal(rawOp, &op); err != nil {
			return updated, fmt.Errorf("decode operation %s %s: %w", ref.method, ref.path, err)
		}
		summary := operationSummary(op)
		if summary == "" {
			continue
		}

		schemaFile, err := findSchemaFile(filepath.Join(root, pkg))
		if err != nil {
			return updated, err
		}
		if schemaFile == "" {
			_, _ = fmt.Fprintf(os.Stdout, "warn: no generated schema for %s\n", pkg)
			continue
		}

		changed, err := patchSchemaFile(schemaFile, summary, op.Deprecated)
		if err != nil {
			return updated, err
		}
		if changed {
			_, _ = fmt.Fprintf(os.Stdout, "updated %s\n", filepath.ToSlash(schemaFile))
			updated++
		}
	}
	return updated, nil
}

func operationSummary(op openAPIOperation) string {
	text := op.Summary
	if text == "" {
		text = op.Description
	}
	return strings.Join(strings.Fields(text), " ")
}

func findSchemaFile(pkgDir string) (string, error) {
	matches, err := filepath.Glob(filepath.Join(pkgDir, "*_data_source_gen.go"))
	if err != nil {
		return "", fmt.Errorf("glob %s: %w", pkgDir, err)
	}
	if len(matches) == 0 {
		return "", nil
	}
	sort.Strings(matches)
	return matches[0], nil
}

func patchSchemaFile(path, description string, deprecated bool) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, fmt.Errorf("read %s: %w", path, err)
	}
	content := string(raw)
	loc := schemaHeaderRe.FindStringSubmatchIndex(content)
	if loc == nil {
		return false, nil
	}

	prefix := content[loc[2]:loc[3]]
	indent := content[loc[4]:loc[5]]
	var depBlock string
	if deprecated {
		depBlock = fmt.Sprintf("%sDeprecationMessage: %q,\n", indent, deprecationMessage)
	}
	replacement := fmt.Sprintf("%s%s%sMarkdownDescription: %q,\n%sAttributes:", prefix, depBlock, indent, description, indent)
	newContent := content[:loc[0]] + replacement + content[loc[1]:]
	formatted, err := format.Source([]byte(newContent))
	if err != nil {
		return false, fmt.Errorf("format %s: %w", path, err)
	}
	if string(formatted) == content {
		return false, nil
	}

	if err := os.WriteFile(path, formatted, 0o644); err != nil {
		return false, fmt.Errorf("write %s: %w", path, err)
	}
	return true, nil
}
