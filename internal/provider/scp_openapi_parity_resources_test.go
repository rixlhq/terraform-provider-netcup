package provider_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
)

type resourceWriteTarget struct {
	op             openAPIOp
	arrayContainer string
}

var (
	scpResourceWriteSpecs = map[string][]resourceWriteTarget{
		"netcup_scp_server": {
			{op: openAPIOp{http.MethodPatch, "/api/v1/servers/{serverId}"}},
		},
		"netcup_scp_server_snapshot": {
			{op: openAPIOp{http.MethodPost, "/api/v1/servers/{serverId}/snapshots"}},
		},
		"netcup_scp_server_interface": {
			{op: openAPIOp{http.MethodPost, "/api/v1/servers/{serverId}/interfaces"}},
			{op: openAPIOp{http.MethodPut, "/api/v1/servers/{serverId}/interfaces/{mac}"}},
		},
		"netcup_scp_server_interface_firewall": {
			{op: openAPIOp{http.MethodPut, "/api/v1/servers/{serverId}/interfaces/{mac}/firewall"}},
		},
		"netcup_scp_user": {
			{op: openAPIOp{http.MethodPut, "/api/v1/users/{userId}"}},
		},
		"netcup_scp_user_firewall_policy": {
			{op: openAPIOp{http.MethodPost, "/api/v1/users/{userId}/firewall-policies"}},
			{op: openAPIOp{http.MethodPut, "/api/v1/users/{userId}/firewall-policies/{id}"}},
		},
		"netcup_scp_user_ssh_key": {
			{op: openAPIOp{http.MethodPost, "/api/v1/users/{userId}/ssh-keys"}},
		},
		"netcup_scp_user_vlan": {
			{op: openAPIOp{http.MethodPut, "/api/v1/users/{userId}/vlans/{vlanId}"}},
		},
		"netcup_scp_failover_ip_v4": {
			{op: openAPIOp{http.MethodPatch, "/api/v1/users/{userId}/failoverips/v4/{id}"}},
		},
		"netcup_scp_failover_ip_v6": {
			{op: openAPIOp{http.MethodPatch, "/api/v1/users/{userId}/failoverips/v6/{id}"}},
		},
		"netcup_scp_rdns": {
			{op: openAPIOp{http.MethodPost, "/api/v1/rdns/ipv4"}},
			{op: openAPIOp{http.MethodPost, "/api/v1/rdns/ipv6"}},
		},
		"netcup_scp_user_image_upload": {
			{op: openAPIOp{http.MethodPut, "/api/v1/users/{userId}/images/{key}/{uploadId}"}, arrayContainer: "completed_parts"},
		},
		"netcup_scp_user_iso_upload": {
			{op: openAPIOp{http.MethodPut, "/api/v1/users/{userId}/isos/{key}/{uploadId}"}, arrayContainer: "completed_parts"},
		},
	}

	// resourceFieldAliases maps normalized OpenAPI request field names to intentional Terraform attribute names.
	resourceFieldAliases = map[string]string{
		"netcup_scp_server.root_password":                      "root_password_wo",
		"netcup_scp_server_interface.driver":                   "network_driver",
		"netcup_scp_server_interface_firewall.copied_policies": "copied_policy_ids",
		"netcup_scp_server_interface_firewall.user_policies":   "user_policy_ids",
		"netcup_scp_user_image_upload.completed_parts.e_tag":   "etag",
		"netcup_scp_user_iso_upload.completed_parts.e_tag":     "etag",
	}

	// excludedResourceOpenAPIFields lists OpenAPI request body properties intentionally absent from Terraform schemas.
	excludedResourceOpenAPIFields = map[string]string{
		// Empty: all OpenAPI request properties are mapped directly or via resourceFieldAliases.
	}

	// optionalRequiredResourceFields lists OpenAPI required request properties that are intentionally not Required in Terraform.
	optionalRequiredResourceFields = map[string]string{
		"netcup_scp_server.bootorder":                          "PATCH oneOf branch on update-only adoption resource; Optional+Computed",
		"netcup_scp_server.backup_time":                        "PATCH oneOf branch on update-only adoption resource; Optional+Computed",
		"netcup_scp_server.vsock":                              "PATCH oneOf branch on update-only adoption resource; Optional+Computed",
		"netcup_scp_server_interface_firewall.copied_policies": "Optional+Computed; provider sends empty slice [] when omitted",
		"netcup_scp_server_interface_firewall.user_policies":   "Optional+Computed; provider sends empty slice [] when omitted",
	}
)

func TestSCPOpenAPIResourceParity(t *testing.T) {
	t.Parallel()

	spec := loadParitySpec(t)
	ctx := context.Background()
	p := provider.New("test")()

	seen := make(map[string]bool, len(scpResourceWriteSpecs))
	for _, factory := range p.Resources(ctx) {
		r := factory()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		if !strings.HasPrefix(meta.TypeName, "netcup_scp_") ||
			meta.TypeName == "netcup_scp_server_action" ||
			meta.TypeName == "netcup_scp_task_action" {
			continue
		}
		targets, ok := scpResourceWriteSpecs[meta.TypeName]
		if !ok {
			t.Errorf("registered resource %s missing from scpResourceWriteSpecs", meta.TypeName)
			continue
		}
		seen[meta.TypeName] = true
		var resp resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &resp)
		for _, target := range targets {
			checkResourceWriteTarget(t, spec, meta.TypeName, target, resp.Schema.Attributes)
		}
	}
	for name := range scpResourceWriteSpecs {
		if !seen[name] {
			t.Errorf("scpResourceWriteSpecs references unregistered resource %s", name)
		}
	}
}

func checkResourceWriteTarget(t *testing.T, spec paritySpec, resName string, target resourceWriteTarget, attrs map[string]rschema.Attribute) {
	t.Helper()
	op, ok := loadOperation(t, spec, target.op.method, target.op.path, resName)
	if !ok {
		return
	}
	bodySchema, ok := extractRequestBodySchema(spec, op)
	if !ok {
		t.Errorf("%s %s %s has no requestBody schema", resName, target.op.method, target.op.path)
		return
	}
	prefix := resName
	if target.arrayContainer != "" {
		if !bodySchema.isArray() || bodySchema.Items == nil {
			t.Errorf("%s %s %s expected array requestBody schema", resName, target.op.method, target.op.path)
			return
		}
		bodySchema = resolveSchema(spec, *bodySchema.Items)
		container, ok := attrs[target.arrayContainer]
		if !ok {
			t.Errorf("%s missing array container attribute %q", resName, target.arrayContainer)
			return
		}
		nested := resourceNestedAttrsOf(container)
		if nested == nil {
			t.Errorf("%s.%s expected nested attributes", resName, target.arrayContainer)
			return
		}
		attrs = nested
		prefix = resName + "." + target.arrayContainer
	}
	props, _, required := collectSchemaPropsAndRequired(spec, bodySchema, nil)
	compareResourceProps(t, spec, prefix, props, required, attrs)
}

func compareResourceProps(t *testing.T, spec paritySpec, prefix string, props map[string]paritySchema, required map[string]bool, attrs map[string]rschema.Attribute) {
	t.Helper()
	for propName, propSchema := range props {
		full := prefix + "." + propName
		if _, excluded := excludedResourceOpenAPIFields[full]; excluded {
			continue
		}
		tfName := propName
		if alias, ok := resourceFieldAliases[full]; ok {
			tfName = alias
		}
		attr, ok := attrs[tfName]
		if !ok {
			t.Errorf("%s missing OpenAPI request field %q (expected attr %q)", prefix, propName, tfName)
			continue
		}
		if required[propName] && !attr.IsRequired() {
			if _, allowed := optionalRequiredResourceFields[full]; !allowed {
				t.Errorf("%s.%s (attr %q) is required in OpenAPI but not Required in Terraform", prefix, propName, tfName)
			}
		}
		childSchema := resolveSchema(spec, propSchema)
		if childSchema.isArray() && childSchema.Items != nil {
			childSchema = resolveSchema(spec, *childSchema.Items)
		}
		childProps, _, childReq := collectSchemaPropsAndRequired(spec, childSchema, nil)
		if len(childProps) > 0 {
			if nested := resourceNestedAttrsOf(attr); nested != nil {
				compareResourceProps(t, spec, full, childProps, childReq, nested)
			}
		}
	}
}

func resourceNestedAttrsOf(attr rschema.Attribute) map[string]rschema.Attribute {
	switch a := attr.(type) {
	case rschema.SingleNestedAttribute:
		return a.Attributes
	case rschema.ListNestedAttribute:
		return a.NestedObject.Attributes
	case rschema.SetNestedAttribute:
		return a.NestedObject.Attributes
	case rschema.MapNestedAttribute:
		return a.NestedObject.Attributes
	default:
		return nil
	}
}
