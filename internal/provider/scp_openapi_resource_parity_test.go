package provider_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scpcommon"
)

var (
	// excludedResourceRequestFields maps OpenAPI request fields mapped differently in Terraform.
	excludedResourceRequestFields = map[string]string{
		"netcup_scp_server.root_password":                    "replaced by write-only root_password_wo and root_password_wo_version",
		"netcup_scp_user.id":                                 "mapped via user_id path parameter",
		"netcup_scp_user_ssh_key.created_at":                 "server-assigned timestamp, computed on read",
		"netcup_scp_user_image_upload.completed_parts.e_tag": "snake_case alias exposed as completed_parts.etag",
		"netcup_scp_user_iso_upload.completed_parts.e_tag":   "snake_case alias exposed as completed_parts.etag",
	}

	// optionalRequiredResourceFields lists OpenAPI-required request fields intentionally Optional in Terraform.
	optionalRequiredResourceFields = map[string]string{
		"netcup_scp_server_interface_firewall.copied_policies": "mapped via copied_policy_ids (Optional, defaults to empty list)",
		"netcup_scp_server_interface_firewall.user_policies":   "mapped via user_policy_ids (Optional, defaults to empty list)",
	}

	// renamedResourceRequestFields maps OpenAPI snake_case names to Terraform attribute names.
	renamedResourceRequestFields = map[string]string{
		"netcup_scp_server_interface.driver":                   "network_driver",
		"netcup_scp_server_interface_firewall.copied_policies": "copied_policy_ids",
		"netcup_scp_server_interface_firewall.user_policies":   "user_policy_ids",
		"netcup_scp_user_image_upload.e_tag":                   "etag",
		"netcup_scp_user_iso_upload.e_tag":                     "etag",
	}
)

func TestSCPOpenAPIResourceParity(t *testing.T) {
	t.Parallel()

	spec := loadParitySpec(t)
	ctx := context.Background()
	p := provider.New("test")()

	seen := make(map[string]bool, len(scpResourceOps))
	for _, factory := range p.Resources(ctx) {
		res := factory()
		var meta resource.MetadataResponse
		res.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		ops, ok := scpResourceOps[meta.TypeName]
		if !ok {
			continue
		}
		seen[meta.TypeName] = true
		var resp resource.SchemaResponse
		res.Schema(ctx, resource.SchemaRequest{}, &resp)
		checkResourceWriteOps(t, meta.TypeName, spec, ops, resp.Schema)
	}
	for name := range scpResourceOps {
		if !seen[name] {
			t.Errorf("scpResourceOps references unregistered resource %s", name)
		}
	}
}

func TestSCPOpenAPIMetricsParity(t *testing.T) {
	t.Parallel()

	spec := loadParitySpec(t)
	ctx := context.Background()
	ds := provider.NewScpServerMetricsDataSource()
	var resp datasource.SchemaResponse
	ds.Schema(ctx, datasource.SchemaRequest{}, &resp)

	for _, path := range metricsPaths {
		op, ok := loadGetOperation(t, spec, path, "netcup_scp_server_metrics")
		if !ok {
			continue
		}
		for _, param := range op.Parameters {
			if param.Name == "hours" && param.Schema.Maximum != nil {
				assertInt64ParamBounds(t, ctx, "netcup_scp_server_metrics", "hours", resp.Schema.Attributes["hours"], 1, *param.Schema.Maximum)
			}
		}
	}
	assertStringEnumAttr(t, ctx, "netcup_scp_server_metrics.metric", resp.Schema.Attributes["metric"], []string{"cpu", "disk", "network", "network_packet"}, true)
}

func checkResourceWriteOps(t *testing.T, resName string, spec paritySpec, ops []apiOperation, schema rschema.Schema) {
	t.Helper()
	for _, opRef := range ops {
		if opRef.method != "POST" && opRef.method != "PUT" && opRef.method != "PATCH" {
			continue
		}
		rawOp := spec.Paths[opRef.path][strings.ToLower(opRef.method)]
		var op parityOperation
		if err := json.Unmarshal(rawOp, &op); err != nil {
			t.Errorf("decode %s %s for %s: %v", opRef.method, opRef.path, resName, err)
			continue
		}
		for _, content := range op.RequestBody.Content {
			checkResourceBodySchema(t, resName, opRef, spec, content.Schema, schema.Attributes)
		}
	}
}

func checkResourceBodySchema(t *testing.T, resName string, opRef apiOperation, spec paritySpec, bodySchema paritySchema, attrs map[string]rschema.Attribute) {
	t.Helper()
	resolved := resolveSchema(spec, bodySchema)
	if resolved.hasType("array") && resolved.Items != nil {
		// Multipart completion submits an array under completed_parts.
		if completed, ok := attrs["completed_parts"].(rschema.ListNestedAttribute); ok {
			itemProps, _ := collectSchemaProps(spec, *resolved.Items)
			checkResourceFieldPresence(t, resName+".completed_parts", resName, opRef, itemProps, nil, completed.NestedObject.Attributes)
		} else {
			t.Errorf("%s missing completed_parts for array body %s %s", resName, opRef.method, opRef.path)
		}
		return
	}
	props, _ := collectSchemaProps(spec, bodySchema)
	checkResourceFieldPresence(t, resName, resName, opRef, props, resolved.Required, attrs)
}

func checkResourceFieldPresence(t *testing.T, prefix, resName string, opRef apiOperation, props map[string]paritySchema, required []string, attrs map[string]rschema.Attribute) {
	t.Helper()
	reqSet := make(map[string]bool, len(required))
	for _, r := range required {
		reqSet[scpcommon.TerraformIdentifier(r)] = true
	}
	for name := range props {
		full := prefix + "." + name
		if _, excluded := excludedResourceRequestFields[full]; excluded {
			continue
		}
		tfName := name
		if alias, ok := renamedResourceRequestFields[resName+"."+name]; ok {
			tfName = alias
		}
		attr, ok := attrs[tfName]
		if !ok {
			t.Errorf("%s (%s %s) missing OpenAPI request field %q (tf %q)", prefix, opRef.method, opRef.path, name, tfName)
			continue
		}
		if reqSet[name] && !attr.IsRequired() {
			if _, ok := optionalRequiredResourceFields[resName+"."+name]; !ok {
				t.Errorf("%s.%s is required in OpenAPI (%s %s) but not Required in Terraform", prefix, tfName, opRef.method, opRef.path)
			}
		}
	}
}
