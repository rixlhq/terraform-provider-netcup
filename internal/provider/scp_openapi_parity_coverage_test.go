package provider_test

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

type openAPIOp struct {
	method string
	path   string
}

var (
	supportedHTTPMethods = map[string]bool{
		"get":    true,
		"post":   true,
		"put":    true,
		"patch":  true,
		"delete": true,
	}

	scpMetricsPaths = map[string]string{
		"cpu":            "/api/v1/servers/{serverId}/metrics/cpu",
		"disk":           "/api/v1/servers/{serverId}/metrics/disk",
		"network":        "/api/v1/servers/{serverId}/metrics/network",
		"network_packet": "/api/v1/servers/{serverId}/metrics/network/packet",
	}

	scpResourceOperations = map[string][]openAPIOp{
		"netcup_scp_rdns": {
			{http.MethodPost, "/api/v1/rdns/ipv4"},
			{http.MethodDelete, "/api/v1/rdns/ipv4/{ip}"},
			{http.MethodPost, "/api/v1/rdns/ipv6"},
			{http.MethodDelete, "/api/v1/rdns/ipv6/{ip}"},
		},
		"netcup_scp_server": {
			{http.MethodPatch, "/api/v1/servers/{serverId}"},
		},
		"netcup_scp_server_snapshot": {
			{http.MethodPost, "/api/v1/servers/{serverId}/snapshots"},
			{http.MethodDelete, "/api/v1/servers/{serverId}/snapshots/{name}"},
		},
		"netcup_scp_server_interface": {
			{http.MethodPost, "/api/v1/servers/{serverId}/interfaces"},
			{http.MethodPut, "/api/v1/servers/{serverId}/interfaces/{mac}"},
			{http.MethodDelete, "/api/v1/servers/{serverId}/interfaces/{mac}"},
		},
		"netcup_scp_server_interface_firewall": {
			{http.MethodGet, "/api/v1/servers/{serverId}/interfaces/{mac}/firewall"},
			{http.MethodPut, "/api/v1/servers/{serverId}/interfaces/{mac}/firewall"},
		},
		"netcup_scp_user": {
			{http.MethodPut, "/api/v1/users/{userId}"},
		},
		"netcup_scp_user_firewall_policy": {
			{http.MethodPost, "/api/v1/users/{userId}/firewall-policies"},
			{http.MethodPut, "/api/v1/users/{userId}/firewall-policies/{id}"},
			{http.MethodDelete, "/api/v1/users/{userId}/firewall-policies/{id}"},
		},
		"netcup_scp_user_ssh_key": {
			{http.MethodPost, "/api/v1/users/{userId}/ssh-keys"},
			{http.MethodDelete, "/api/v1/users/{userId}/ssh-keys/{id}"},
		},
		"netcup_scp_user_vlan": {
			{http.MethodPut, "/api/v1/users/{userId}/vlans/{vlanId}"},
		},
		"netcup_scp_failover_ip_v4": {
			{http.MethodPatch, "/api/v1/users/{userId}/failoverips/v4/{id}"},
		},
		"netcup_scp_failover_ip_v6": {
			{http.MethodPatch, "/api/v1/users/{userId}/failoverips/v6/{id}"},
		},
		"netcup_scp_user_image_upload": {
			{http.MethodPost, "/api/v1/users/{userId}/images/{key}"},
			{http.MethodPut, "/api/v1/users/{userId}/images/{key}/{uploadId}"},
			{http.MethodDelete, "/api/v1/users/{userId}/images/{key}"},
		},
		"netcup_scp_user_iso_upload": {
			{http.MethodPost, "/api/v1/users/{userId}/isos/{key}"},
			{http.MethodPut, "/api/v1/users/{userId}/isos/{key}/{uploadId}"},
			{http.MethodDelete, "/api/v1/users/{userId}/isos/{key}"},
		},
	}

	scpTaskActionOperations = []openAPIOp{
		{http.MethodPut, "/api/v1/tasks/{uuid}:cancel"},
	}

	// excludedOpenAPIOperations lists baseline OpenAPI operations intentionally not exposed as Terraform objects.
	excludedOpenAPIOperations = map[openAPIOp]string{
		{http.MethodGet, "/api/ping"}:               "health check endpoint; not a manageable resource or data source",
		{http.MethodGet, "/api/v1/encryption-keys"}: "internal API encryption keys endpoint",
		{http.MethodGet, "/api/v1/maintenance"}:     "deprecated in OpenAPI spec",
		{http.MethodGet, "/api/v1/openapi"}:         "OpenAPI schema metadata endpoint",
		{http.MethodPost, "/api/v1/openapi/mcp"}:    "MCP server endpoint; not part of provider API",
	}
)

func TestSCPOpenAPIOperationCoverage(t *testing.T) {
	t.Parallel()

	spec := loadParitySpec(t)
	allOps := collectAllSpecOps(spec)
	covered := make(map[openAPIOp][]string)

	recordDataSourceCoverage(t, covered)
	recordResourceCoverage(t, covered)
	recordActionCoverage(t, allOps, covered)

	for op := range covered {
		if !allOps[op] {
			t.Errorf("mapped operation %s %s (%s) does not exist in baseline/scp.json", op.method, op.path, strings.Join(covered[op], ", "))
		}
		if reason, excluded := excludedOpenAPIOperations[op]; excluded {
			t.Errorf("operation %s %s is both mapped (%s) and excluded (%s)", op.method, op.path, strings.Join(covered[op], ", "), reason)
		}
	}
	for op := range excludedOpenAPIOperations {
		if !allOps[op] {
			t.Errorf("excludedOpenAPIOperations entry %s %s no longer exists in baseline/scp.json", op.method, op.path)
		}
	}

	assertNoUncoveredOps(t, allOps, covered)
}

func collectAllSpecOps(spec paritySpec) map[openAPIOp]bool {
	ops := make(map[openAPIOp]bool)
	for path, item := range spec.Paths {
		for method := range item {
			if supportedHTTPMethods[strings.ToLower(method)] {
				ops[openAPIOp{method: strings.ToUpper(method), path: path}] = true
			}
		}
	}
	return ops
}

func recordDataSourceCoverage(t *testing.T, covered map[openAPIOp][]string) {
	t.Helper()
	ctx := context.Background()
	p := provider.New("test")()
	seen := make(map[string]bool, len(scpDataSourcePaths))
	for _, factory := range p.DataSources(ctx) {
		ds := factory()
		var meta datasource.MetadataResponse
		ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		if !strings.HasPrefix(meta.TypeName, "netcup_scp_") || meta.TypeName == "netcup_scp_server_metrics" {
			continue
		}
		path, ok := scpDataSourcePaths[meta.TypeName]
		if !ok {
			t.Errorf("registered data source %s missing from scpDataSourcePaths", meta.TypeName)
			continue
		}
		seen[meta.TypeName] = true
		op := openAPIOp{method: http.MethodGet, path: path}
		covered[op] = append(covered[op], meta.TypeName)
	}
	for name := range scpDataSourcePaths {
		if !seen[name] {
			t.Errorf("scpDataSourcePaths references unregistered data source %s", name)
		}
	}
	for metric, path := range scpMetricsPaths {
		op := openAPIOp{method: http.MethodGet, path: path}
		covered[op] = append(covered[op], "netcup_scp_server_metrics("+metric+")")
	}
}

func recordResourceCoverage(t *testing.T, covered map[openAPIOp][]string) {
	t.Helper()
	ctx := context.Background()
	p := provider.New("test")()
	seen := make(map[string]bool, len(scpResourceOperations))
	for _, factory := range p.Resources(ctx) {
		r := factory()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		if !strings.HasPrefix(meta.TypeName, "netcup_scp_") ||
			meta.TypeName == "netcup_scp_server_action" ||
			meta.TypeName == "netcup_scp_task_action" {
			continue
		}
		ops, ok := scpResourceOperations[meta.TypeName]
		if !ok {
			t.Errorf("registered resource %s missing from scpResourceOperations", meta.TypeName)
			continue
		}
		seen[meta.TypeName] = true
		for _, op := range ops {
			covered[op] = append(covered[op], meta.TypeName)
		}
	}
	for name := range scpResourceOperations {
		if !seen[name] {
			t.Errorf("scpResourceOperations references unregistered resource %s", name)
		}
	}
}

func recordActionCoverage(t *testing.T, allOps map[openAPIOp]bool, covered map[openAPIOp][]string) {
	t.Helper()
	for _, act := range provider.ExportActionSpecOperations() {
		op := openAPIOp{method: strings.ToUpper(act.Method), path: actionFmtPathToOpenAPI(act.Action, act.Path)}
		if !allOps[op] {
			t.Errorf("actionSpecs[%q] translates to %s %s which is missing from baseline/scp.json", act.Action, op.method, op.path)
		}
		covered[op] = append(covered[op], "netcup_scp_server_action("+act.Action+")")
	}
	for _, op := range scpTaskActionOperations {
		covered[op] = append(covered[op], "netcup_scp_task_action")
	}
}

func actionFmtPathToOpenAPI(action, fmtPath string) string {
	path := strings.Replace(fmtPath, "%d", "{serverId}", 1)
	if !strings.Contains(path, "%s") {
		return path
	}
	switch action {
	case "snapshot_revert", "snapshot_export", "snapshot_delete":
		return strings.Replace(path, "%s", "{name}", 1)
	case "disk_format":
		return strings.Replace(path, "%s", "{diskName}", 1)
	case "firewall_reapply", "firewall_restore":
		return strings.Replace(path, "%s", "{mac}", 1)
	default:
		return path
	}
}

func assertNoUncoveredOps(t *testing.T, allOps map[openAPIOp]bool, covered map[openAPIOp][]string) {
	t.Helper()
	var missing []openAPIOp
	for op := range allOps {
		if _, ok := covered[op]; ok {
			continue
		}
		if _, ok := excludedOpenAPIOperations[op]; ok {
			continue
		}
		missing = append(missing, op)
	}
	sort.Slice(missing, func(i, j int) bool {
		if missing[i].path != missing[j].path {
			return missing[i].path < missing[j].path
		}
		return missing[i].method < missing[j].method
	})
	for _, op := range missing {
		t.Errorf("uncovered OpenAPI operation: %s %s", op.method, op.path)
	}
}
