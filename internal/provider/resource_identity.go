package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// Identity attributes in the order in which they form the import ID.
var (
	serverIdentity          = []string{attrServerID}
	serverInterfaceIdentity = []string{attrServerID, "mac"}
	artifactIdentity        = []string{attrUserID, "key"}
	acmeChallengeIdentity   = []string{attrDomainID, "scope", "value"}
	// A record is identified by its content, because the API assigns a new
	// record identifier whenever a revision replaces the record.
	cloudDNSRecordIdentity = []string{attrDomainID, "name", "type", "rdata"}

	_ resource.ResourceWithIdentity = &scpCrudResource{}
	_ resource.ResourceWithIdentity = &ScpServerResource{}
	_ resource.ResourceWithIdentity = &ScpServerInterfaceResource{}
	_ resource.ResourceWithIdentity = &ScpServerInterfaceFirewallResource{}
	_ resource.ResourceWithIdentity = &scpUserArtifactUploadResource{}
	_ resource.ResourceWithIdentity = &cloudDNSRecordResource{}
	_ resource.ResourceWithIdentity = &cloudDNSACMEChallengeResource{}
)

// identitySchema builds an identity from attributes of the resource schema. The
// identity of a resource consists of the attributes that form its import ID.
func identitySchema(attributes map[string]schema.Attribute, names []string) identityschema.Schema {
	identity := make(map[string]identityschema.Attribute, len(names))
	for _, name := range names {
		description := attributes[name].GetMarkdownDescription()
		if description == "" {
			description = attributes[name].GetDescription()
		}
		switch attributes[name].(type) {
		case schema.Int64Attribute:
			identity[name] = identityschema.Int64Attribute{RequiredForImport: true, Description: description}
		default:
			identity[name] = identityschema.StringAttribute{RequiredForImport: true, Description: description}
		}
	}
	return identityschema.Schema{Attributes: identity}
}

// saveIdentity copies the identity attributes from state. Defer it in every
// method that writes state, so that no return path misses it. It does nothing
// when the resource was removed or the state is not complete yet.
func saveIdentity(ctx context.Context, identity *tfsdk.ResourceIdentity, state *tfsdk.State, diags *diag.Diagnostics) {
	if identity == nil || state.Raw.IsNull() {
		return
	}
	identityType, ok := identity.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		diags.AddError("Identity Error", "The identity schema is not an object.")
		return
	}
	var attrs map[string]tftypes.Value
	if err := state.Raw.As(&attrs); err != nil {
		diags.AddError("Identity Error", err.Error())
		return
	}
	values := make(map[string]tftypes.Value, len(identityType.AttributeTypes))
	for name := range identityType.AttributeTypes {
		if attrs[name].IsNull() || !attrs[name].IsFullyKnown() {
			return
		}
		values[name] = attrs[name]
	}
	identity.Raw = tftypes.NewValue(identityType, values)
}

// importID returns the import ID, composing it from the named identity
// attributes when an import block uses identity instead of id.
func importID(req resource.ImportStateRequest, names []string) (string, error) {
	if req.ID != "" || req.Identity == nil {
		return req.ID, nil
	}
	var attrs map[string]tftypes.Value
	if err := req.Identity.Raw.As(&attrs); err != nil {
		return "", fmt.Errorf("read identity: %w", err)
	}
	parts := make([]string, 0, len(names))
	for _, name := range names {
		part, err := primitiveString(attrs[name])
		if err != nil {
			return "", fmt.Errorf("identity attribute %q: %w", name, err)
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, "/"), nil
}

func (r *scpCrudResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identitySchema(r.schema.Attributes, r.spec.importIDAttrs)
}

func (r *ScpServerResource) IdentitySchema(ctx context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = resourceIdentitySchema(ctx, r, serverIdentity)
}

func (r *ScpServerInterfaceResource) IdentitySchema(ctx context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = resourceIdentitySchema(ctx, r, serverInterfaceIdentity)
}

func (r *ScpServerInterfaceFirewallResource) IdentitySchema(ctx context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = resourceIdentitySchema(ctx, r, serverInterfaceIdentity)
}

func (r *scpUserArtifactUploadResource) IdentitySchema(ctx context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = resourceIdentitySchema(ctx, r, artifactIdentity)
}

func (r *cloudDNSRecordResource) IdentitySchema(ctx context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = resourceIdentitySchema(ctx, r, cloudDNSRecordIdentity)
}

func (r *cloudDNSACMEChallengeResource) IdentitySchema(ctx context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = resourceIdentitySchema(ctx, r, acmeChallengeIdentity)
}

func resourceIdentitySchema(ctx context.Context, r resource.Resource, names []string) identityschema.Schema {
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)
	return identitySchema(resp.Schema.Attributes, names)
}
