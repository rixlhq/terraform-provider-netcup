package provider_test

import (
	"context"
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

const (
	testProviderType       = "netcup"
	parityResServer        = "netcup_scp_server"
	parityResUser          = "netcup_scp_user"
	parityResFirewallPol   = "netcup_scp_user_firewall_policy"
	parityMethodDelete     = "DELETE"
	parityFieldDescription = "description"
)

var (
	pathParamRe = regexp.MustCompile(`\{([^}]+)\}`)

	scpDataSourcePaths = map[string]string{
		"netcup_scp_rdns_ipv4":                     "/api/v1/rdns/ipv4/{ip}",
		"netcup_scp_rdns_ipv6":                     "/api/v1/rdns/ipv6/{ip}",
		parityResServer:                            "/api/v1/servers/{serverId}",
		"netcup_scp_server_disk":                   "/api/v1/servers/{serverId}/disks/{diskName}",
		"netcup_scp_server_disks":                  "/api/v1/servers/{serverId}/disks",
		"netcup_scp_server_disk_supported_drivers": "/api/v1/servers/{serverId}/disks/supported-drivers",
		"netcup_scp_server_gpu_driver":             "/api/v1/servers/{serverId}/gpu-driver",
		"netcup_scp_server_guest_agent":            "/api/v1/servers/{serverId}/guest-agent",
		"netcup_scp_server_guest_agent_status":     "/api/v1/servers/{serverId}/guest-agent/status",
		"netcup_scp_server_imageflavours":          "/api/v1/servers/{serverId}/imageflavours",
		"netcup_scp_server_interface":              "/api/v1/servers/{serverId}/interfaces/{mac}",
		"netcup_scp_server_interfaces":             "/api/v1/servers/{serverId}/interfaces",
		"netcup_scp_server_iso":                    "/api/v1/servers/{serverId}/iso",
		"netcup_scp_server_isoimages":              "/api/v1/servers/{serverId}/isoimages",
		"netcup_scp_server_logs":                   "/api/v1/servers/{serverId}/logs",
		"netcup_scp_server_rescuesystem":           "/api/v1/servers/{serverId}/rescuesystem",
		"netcup_scp_servers":                       "/api/v1/servers",
		"netcup_scp_server_snapshot":               "/api/v1/servers/{serverId}/snapshots/{name}",
		"netcup_scp_server_snapshots":              "/api/v1/servers/{serverId}/snapshots",
		"netcup_scp_task":                          "/api/v1/tasks/{uuid}",
		"netcup_scp_tasks":                         "/api/v1/tasks",
		parityResUser:                              "/api/v1/users/{userId}",
		"netcup_scp_user_failoverips_v4":           "/api/v1/users/{userId}/failoverips/v4",
		"netcup_scp_user_failoverips_v6":           "/api/v1/users/{userId}/failoverips/v6",
		"netcup_scp_user_firewall_policies":        "/api/v1/users/{userId}/firewall-policies",
		parityResFirewallPol:                       "/api/v1/users/{userId}/firewall-policies/{id}",
		"netcup_scp_user_image":                    "/api/v1/users/{userId}/images/{key}",
		"netcup_scp_user_image_part":               "/api/v1/users/{userId}/images/{key}/{uploadId}/parts/{partNumber}",
		"netcup_scp_user_images":                   "/api/v1/users/{userId}/images",
		"netcup_scp_user_iso":                      "/api/v1/users/{userId}/isos/{key}",
		"netcup_scp_user_iso_part":                 "/api/v1/users/{userId}/isos/{key}/{uploadId}/parts/{partNumber}",
		"netcup_scp_user_isos":                     "/api/v1/users/{userId}/isos",
		"netcup_scp_user_logs":                     "/api/v1/users/{userId}/logs",
		"netcup_scp_user_ssh_keys":                 "/api/v1/users/{userId}/ssh-keys",
		"netcup_scp_user_vlan":                     "/api/v1/users/{userId}/vlans/{vlanId}",
		"netcup_scp_user_vlans":                    "/api/v1/users/{userId}/vlans",
		"netcup_scp_vlan":                          "/api/v1/vlans/{vlanId}",
	}

	// excludedOpenAPIFields lists OpenAPI fields intentionally omitted from Terraform schemas.
	excludedOpenAPIFields = map[string]string{
		"netcup_scp_server.snapshot_count": "deprecated in OpenAPI and removed from provider schema",
	}

	// syntheticSchemaAttrs lists Terraform-only attributes not directly present in OpenAPI responses/params.
	syntheticSchemaAttrs = map[string]string{
		"netcup_scp_server_disk_supported_drivers.supported_drivers": "wrapper for top-level string array response",
	}
)

func TestSCPOpenAPIParity(t *testing.T) {
	t.Parallel()

	spec := loadParitySpec(t)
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
			t.Errorf("data source %s is missing from scpDataSourcePaths", meta.TypeName)
			continue
		}
		seen[meta.TypeName] = true
		op, ok := loadGetOperation(t, spec, path, meta.TypeName)
		if !ok {
			continue
		}
		var resp datasource.SchemaResponse
		ds.Schema(ctx, datasource.SchemaRequest{}, &resp)
		checkDataSourceParity(t, ctx, meta.TypeName, path, spec, op, resp.Schema)
	}
	for name := range scpDataSourcePaths {
		if !seen[name] {
			t.Errorf("scpDataSourcePaths references unregistered data source %s", name)
		}
	}
}

func loadParitySpec(t *testing.T) paritySpec {
	t.Helper()
	raw, err := os.ReadFile("../../tools/openapidrift/baseline/scp.json")
	if err != nil {
		t.Fatalf("read baseline OpenAPI spec: %v", err)
	}
	var spec paritySpec
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("decode baseline OpenAPI spec: %v", err)
	}
	return spec
}

func loadGetOperation(t *testing.T, spec paritySpec, path, dsName string) (parityOperation, bool) {
	t.Helper()
	pathItem := spec.Paths[path]
	rawOp, ok := pathItem["get"]
	if !ok {
		t.Errorf("OpenAPI spec missing GET %s for %s", path, dsName)
		return parityOperation{}, false
	}
	var op parityOperation
	if err := json.Unmarshal(rawOp, &op); err != nil {
		t.Errorf("decode GET %s for %s: %v", path, dsName, err)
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
