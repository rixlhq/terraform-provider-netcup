package provider_test

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider"
	"github.com/rixlhq/terraform-provider-netcup/internal/provider/scpcommon"
)

type constraintCheck struct {
	resName   string
	schemaRef string
	field     string
	tfAttr    string
	listElem  bool
	caseFold  bool
}

var (
	resourceConstraintChecks = []constraintCheck{
		{resName: parityResFirewallPol, schemaRef: "FirewallPolicySave", field: "name", tfAttr: "name"},
		{resName: parityResFirewallPol, schemaRef: "FirewallPolicySave", field: parityFieldDescription, tfAttr: parityFieldDescription},
		{resName: parityResFirewallPol, schemaRef: "FirewallRule", field: "action", tfAttr: "rules.action"},
		{resName: parityResFirewallPol, schemaRef: "FirewallRule", field: "direction", tfAttr: "rules.direction"},
		{resName: parityResFirewallPol, schemaRef: "FirewallRule", field: "protocol", tfAttr: "rules.protocol"},
		{resName: parityResFirewallPol, schemaRef: "FirewallRule", field: parityFieldDescription, tfAttr: "rules.description"},
		{resName: "netcup_scp_user_ssh_key", schemaRef: "SSHKey", field: "name", tfAttr: "name"},
		{resName: "netcup_scp_user_ssh_key", schemaRef: "SSHKey", field: "key", tfAttr: "key"},
		{resName: "netcup_scp_user_vlan", schemaRef: "VLanSave", field: "name", tfAttr: "name"},
		{resName: "netcup_scp_server_snapshot", schemaRef: "ServerSnapshotCreate", field: "name", tfAttr: "name"},
		{resName: "netcup_scp_server_snapshot", schemaRef: "ServerSnapshotCreate", field: parityFieldDescription, tfAttr: parityFieldDescription},
		{resName: parityResUser, schemaRef: "UserSave", field: "apiIpLoginRestrictions", tfAttr: "api_ip_login_restrictions"},
		{resName: parityResUser, schemaRef: "UserSave", field: "password", tfAttr: "password"},
		{resName: parityResUser, schemaRef: "UserSave", field: "oldPassword", tfAttr: "old_password"},
		{resName: parityResUser, schemaRef: "UserSave", field: "soapWebservicePassword", tfAttr: "soap_webservice_password"},
		{resName: "netcup_scp_rdns", schemaRef: "SetRdnsIpv4", field: "rdns", tfAttr: "rdns"},
		{resName: parityResServer, schemaRef: "ServerNicknamePatch", field: "nickname", tfAttr: "nickname"},
		{resName: parityResServer, schemaRef: "ServerOsOptimizationPatch", field: "os_optimization", tfAttr: "os_optimization"},
		{resName: parityResServer, schemaRef: "ServerStatePatch", field: "state", tfAttr: "state"},
		{resName: parityResServer, schemaRef: "ServerBootorderPatch", field: "bootorder", tfAttr: "bootorder", listElem: true},
		// network_driver intentionally accepts lowercase values for backwards compatibility.
		{resName: "netcup_scp_server_interface", schemaRef: "ServerCreateNicVlan", field: "networkDriver", tfAttr: "network_driver", caseFold: true},
	}
)

func TestSCPOpenAPITypeParity(t *testing.T) {
	t.Parallel()

	spec := loadParitySpec(t)
	ctx := context.Background()
	p := provider.New("test")()

	for _, factory := range p.DataSources(ctx) {
		ds := factory()
		var meta datasource.MetadataResponse
		ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		path, ok := scpDataSourcePaths[meta.TypeName]
		if !ok {
			continue
		}
		op, ok := loadGetOperation(t, spec, path, meta.TypeName)
		if !ok {
			continue
		}
		var resp datasource.SchemaResponse
		ds.Schema(ctx, datasource.SchemaRequest{}, &resp)
		checkDataSourceTypes(t, meta.TypeName, spec, op, resp.Schema)
	}
}

func TestSCPOpenAPIConstraintParity(t *testing.T) {
	t.Parallel()

	spec := loadParitySpec(t)
	ctx := context.Background()
	p := provider.New("test")()

	checkDataSourceParamConstraints(t, ctx, spec, p.DataSources(ctx))
	checkResourceSchemaConstraints(t, ctx, spec, p.Resources(ctx))
}

func checkDataSourceTypes(t *testing.T, dsName string, spec paritySpec, op parityOperation, schema dschema.Schema) {
	t.Helper()
	respSchema, isArray := extract200Schema(spec, op)
	if isArray {
		containerName := strings.TrimPrefix(dsName, "netcup_")
		containerAttr, ok := schema.Attributes[containerName]
		if !ok {
			return
		}
		itemProps, _ := collectSchemaProps(spec, respSchema)
		if nested := nestedAttrsOf(containerAttr); nested != nil {
			compareObjectTypes(t, dsName+"."+containerName, spec, itemProps, nested)
		}
		return
	}
	expected, _ := collectSchemaProps(spec, respSchema)
	compareObjectTypes(t, dsName, spec, expected, schema.Attributes)
}

func compareObjectTypes(t *testing.T, prefix string, spec paritySpec, expected map[string]paritySchema, actual map[string]dschema.Attribute) {
	t.Helper()
	for name, prop := range expected {
		full := prefix + "." + name
		if _, excluded := excludedOpenAPIFields[full]; excluded {
			continue
		}
		attr, ok := actual[name]
		if !ok {
			continue
		}
		resolved := resolveSchema(spec, prop)
		assertDSAttrTypeCompatible(t, full, resolved, attr)
		child := resolved
		if child.hasType("array") && child.Items != nil {
			child = resolveSchema(spec, *child.Items)
		}
		childProps, _ := collectSchemaProps(spec, child)
		if len(childProps) > 0 {
			if nested := nestedAttrsOf(attr); nested != nil {
				compareObjectTypes(t, full, spec, childProps, nested)
			}
		}
	}
}

func checkDataSourceParamConstraints(t *testing.T, ctx context.Context, spec paritySpec, factories []func() datasource.DataSource) {
	t.Helper()
	for _, factory := range factories {
		ds := factory()
		var meta datasource.MetadataResponse
		ds.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		path, ok := scpDataSourcePaths[meta.TypeName]
		if !ok {
			continue
		}
		op, ok := loadGetOperation(t, spec, path, meta.TypeName)
		if !ok {
			continue
		}
		var resp datasource.SchemaResponse
		ds.Schema(ctx, datasource.SchemaRequest{}, &resp)
		for _, param := range op.Parameters {
			if param.In != "query" {
				continue
			}
			tfName := scpcommon.TerraformIdentifier(param.Name)
			attr, exists := resp.Schema.Attributes[tfName]
			if !exists {
				continue
			}
			paramSchema := resolveSchema(spec, param.Schema)
			if paramSchema.Minimum != nil && paramSchema.Maximum != nil {
				assertInt64ParamBounds(t, ctx, meta.TypeName, tfName, attr, *paramSchema.Minimum, *paramSchema.Maximum)
			}
			if len(paramSchema.Enum) > 0 {
				assertStringEnumAttr(t, ctx, meta.TypeName+"."+tfName, attr, paramSchema.Enum, true)
			}
		}
	}
}

func checkResourceSchemaConstraints(t *testing.T, ctx context.Context, spec paritySpec, factories []func() resource.Resource) {
	t.Helper()
	schemas := make(map[string]rschema.Schema, len(factories))
	for _, factory := range factories {
		res := factory()
		var meta resource.MetadataResponse
		res.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: testProviderType}, &meta)
		var resp resource.SchemaResponse
		res.Schema(ctx, resource.SchemaRequest{}, &resp)
		schemas[meta.TypeName] = resp.Schema
	}
	for _, chk := range resourceConstraintChecks {
		rs, ok := schemas[chk.resName]
		if !ok {
			t.Errorf("constraint check references unregistered resource %s", chk.resName)
			continue
		}
		fieldSchema := lookupSchemaProp(spec, chk.schemaRef, chk.field)
		attr := lookupResourceAttr(rs.Attributes, chk.tfAttr)
		if attr == nil {
			t.Errorf("%s missing attribute %s for constraint check", chk.resName, chk.tfAttr)
			continue
		}
		applyResourceConstraintCheck(t, ctx, spec, chk, fieldSchema, attr)
	}
}
