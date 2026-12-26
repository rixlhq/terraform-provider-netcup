package provider_test

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

type apiOperation struct {
	method string
	path   string
}

var (
	actionSpecEntryRe = regexp.MustCompile(`method:\s*(methodDelete|"[A-Z]+"),\s*\n\s*path:\s*"([^"]+)"`)

	metricsPaths = []string{
		"/api/v1/servers/{serverId}/metrics/cpu",
		"/api/v1/servers/{serverId}/metrics/disk",
		"/api/v1/servers/{serverId}/metrics/network",
		"/api/v1/servers/{serverId}/metrics/network/packet",
	}

	scpResourceOps = map[string][]apiOperation{
		parityResServer: {
			{method: "GET", path: "/api/v1/servers/{serverId}"},
			{method: "PATCH", path: "/api/v1/servers/{serverId}"},
		},
		"netcup_scp_server_snapshot": {
			{method: "POST", path: "/api/v1/servers/{serverId}/snapshots"},
			{method: "GET", path: "/api/v1/servers/{serverId}/snapshots/{name}"},
			{method: parityMethodDelete, path: "/api/v1/servers/{serverId}/snapshots/{name}"},
		},
		"netcup_scp_server_interface": {
			{method: "POST", path: "/api/v1/servers/{serverId}/interfaces"},
			{method: "GET", path: "/api/v1/servers/{serverId}/interfaces/{mac}"},
			{method: "PUT", path: "/api/v1/servers/{serverId}/interfaces/{mac}"},
			{method: parityMethodDelete, path: "/api/v1/servers/{serverId}/interfaces/{mac}"},
		},
		"netcup_scp_server_interface_firewall": {
			{method: "GET", path: "/api/v1/servers/{serverId}/interfaces/{mac}/firewall"},
			{method: "PUT", path: "/api/v1/servers/{serverId}/interfaces/{mac}/firewall"},
		},
		parityResUser: {
			{method: "GET", path: "/api/v1/users/{userId}"},
			{method: "PUT", path: "/api/v1/users/{userId}"},
		},
		parityResFirewallPol: {
			{method: "POST", path: "/api/v1/users/{userId}/firewall-policies"},
			{method: "GET", path: "/api/v1/users/{userId}/firewall-policies/{id}"},
			{method: "PUT", path: "/api/v1/users/{userId}/firewall-policies/{id}"},
			{method: parityMethodDelete, path: "/api/v1/users/{userId}/firewall-policies/{id}"},
		},
		"netcup_scp_user_ssh_key": {
			{method: "GET", path: "/api/v1/users/{userId}/ssh-keys"},
			{method: "POST", path: "/api/v1/users/{userId}/ssh-keys"},
			{method: parityMethodDelete, path: "/api/v1/users/{userId}/ssh-keys/{id}"},
		},
		"netcup_scp_user_vlan": {
			{method: "GET", path: "/api/v1/users/{userId}/vlans/{vlanId}"},
			{method: "PUT", path: "/api/v1/users/{userId}/vlans/{vlanId}"},
		},
		"netcup_scp_failover_ip_v4": {
			{method: "PATCH", path: "/api/v1/users/{userId}/failoverips/v4/{id}"},
		},
		"netcup_scp_failover_ip_v6": {
			{method: "PATCH", path: "/api/v1/users/{userId}/failoverips/v6/{id}"},
		},
		"netcup_scp_rdns": {
			{method: "POST", path: "/api/v1/rdns/ipv4"},
			{method: "GET", path: "/api/v1/rdns/ipv4/{ip}"},
			{method: parityMethodDelete, path: "/api/v1/rdns/ipv4/{ip}"},
			{method: "POST", path: "/api/v1/rdns/ipv6"},
			{method: "GET", path: "/api/v1/rdns/ipv6/{ip}"},
			{method: parityMethodDelete, path: "/api/v1/rdns/ipv6/{ip}"},
		},
		"netcup_scp_user_image_upload": {
			{method: "POST", path: "/api/v1/users/{userId}/images/{key}"},
			{method: "PUT", path: "/api/v1/users/{userId}/images/{key}/{uploadId}"},
			{method: parityMethodDelete, path: "/api/v1/users/{userId}/images/{key}"},
		},
		"netcup_scp_user_iso_upload": {
			{method: "POST", path: "/api/v1/users/{userId}/isos/{key}"},
			{method: "PUT", path: "/api/v1/users/{userId}/isos/{key}/{uploadId}"},
			{method: parityMethodDelete, path: "/api/v1/users/{userId}/isos/{key}"},
		},
	}

	// excludedOpenAPIOperations lists SCP OpenAPI operations intentionally not exposed by the provider.
	excludedOpenAPIOperations = map[apiOperation]string{
		{method: "GET", path: "/api/ping"}:               "health-check utility endpoint",
		{method: "GET", path: "/api/v1/openapi"}:         "OpenAPI specification endpoint",
		{method: "GET", path: "/api/v1/encryption-keys"}: "JWKS utility endpoint; no request schema uses JWE secret yet",
		{method: "POST", path: "/api/v1/openapi/mcp"}:    "MCP server utility endpoint",
		{method: "GET", path: "/api/v1/maintenance"}:     "deprecated by Netcup (31.12.2026) and removed in v3.0.0",
	}
)

func TestSCPOpenAPIOperationCoverage(t *testing.T) {
	t.Parallel()

	spec := loadParitySpec(t)
	specOps := collectSpecOperations(spec)
	covered := collectCoveredOperations(t, specOps)

	for op := range specOps {
		if covered[op] {
			continue
		}
		if _, excluded := excludedOpenAPIOperations[op]; excluded {
			continue
		}
		t.Errorf("OpenAPI operation %s %s is not mapped to any provider object or excludedOpenAPIOperations", op.method, op.path)
	}
	for op := range excludedOpenAPIOperations {
		if !specOps[op] {
			t.Errorf("excludedOpenAPIOperations references removed operation %s %s", op.method, op.path)
		}
	}
}

func collectSpecOperations(spec paritySpec) map[apiOperation]bool {
	ops := make(map[apiOperation]bool)
	for path, item := range spec.Paths {
		for method := range item {
			upper := strings.ToUpper(method)
			switch upper {
			case "GET", "POST", "PUT", "PATCH", parityMethodDelete:
				ops[apiOperation{method: upper, path: path}] = true
			}
		}
	}
	return ops
}

func collectCoveredOperations(t *testing.T, specOps map[apiOperation]bool) map[apiOperation]bool {
	t.Helper()
	covered := make(map[apiOperation]bool)
	mark := func(source string, op apiOperation) {
		if !specOps[op] {
			t.Errorf("%s maps non-existent OpenAPI operation %s %s", source, op.method, op.path)
		}
		covered[op] = true
	}

	for dsName, path := range scpDataSourcePaths {
		mark(dsName, apiOperation{method: "GET", path: path})
	}
	for _, path := range metricsPaths {
		mark("netcup_scp_server_metrics", apiOperation{method: "GET", path: path})
	}
	for resName, ops := range scpResourceOps {
		for _, op := range ops {
			mark(resName, op)
		}
	}
	mark("netcup_scp_task_action", apiOperation{method: "PUT", path: "/api/v1/tasks/{uuid}:cancel"})
	for _, op := range parseServerActionOps(t, specOps) {
		covered[op] = true
	}
	return covered
}

func parseServerActionOps(t *testing.T, specOps map[apiOperation]bool) []apiOperation {
	t.Helper()
	raw, err := os.ReadFile("scp_server_action_specs.go")
	if err != nil {
		t.Fatalf("read scp_server_action_specs.go: %v", err)
	}
	matches := actionSpecEntryRe.FindAllStringSubmatch(string(raw), -1)
	if len(matches) == 0 {
		t.Fatal("no action specs parsed from scp_server_action_specs.go")
	}
	ops := make([]apiOperation, 0, len(matches))
	for _, m := range matches {
		method := strings.Trim(m[1], `"`)
		if method == "methodDelete" {
			method = parityMethodDelete
		}
		norm := normalizeActionPath(m[2])
		resolved, ok := findSpecPath(specOps, method, norm)
		if !ok {
			t.Errorf("netcup_scp_server_action maps non-existent OpenAPI operation %s %s", method, m[2])
			continue
		}
		ops = append(ops, resolved)
	}
	return ops
}

func normalizeActionPath(p string) string {
	p = strings.ReplaceAll(p, "%d", "{X}")
	p = strings.ReplaceAll(p, "%s", "{X}")
	return pathParamRe.ReplaceAllString(p, "{X}")
}

func findSpecPath(specOps map[apiOperation]bool, method, normPath string) (apiOperation, bool) {
	for op := range specOps {
		if op.method != method {
			continue
		}
		if pathParamRe.ReplaceAllString(op.path, "{X}") == normPath {
			return op, true
		}
	}
	return apiOperation{}, false
}
