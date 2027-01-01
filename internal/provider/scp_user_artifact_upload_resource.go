package provider

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/terraform-provider-netcup/internal/providerdata"
	"github.com/rixlhq/terraform-provider-netcup/internal/scpclient"
)

var (
	_ resource.Resource                = &scpUserArtifactUploadResource{}
	_ resource.ResourceWithImportState = &scpUserArtifactUploadResource{}
)

type scpUserArtifactUploadResource struct {
	client   *scpclient.Client
	typeName string
	kind     string
	label    string
}

// NewScpUserImageUploadResource returns a resource that prepares, completes, and
// deletes custom user disk images via /api/v1/users/{userId}/images/{key}.
func NewScpUserImageUploadResource() resource.Resource {
	return &scpUserArtifactUploadResource{
		typeName: "scp_user_image_upload",
		kind:     "images",
		label:    "image",
	}
}

// NewScpUserIsoUploadResource returns a resource that prepares, completes, and
// deletes custom user ISOs via /api/v1/users/{userId}/isos/{key}.
func NewScpUserIsoUploadResource() resource.Resource {
	return &scpUserArtifactUploadResource{
		typeName: "scp_user_iso_upload",
		kind:     "isos",
		label:    "ISO",
	}
}

func (r *scpUserArtifactUploadResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.typeName
}

func (r *scpUserArtifactUploadResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = scpUserArtifactUploadSchema(r.label, r.kind)
}

func (r *scpUserArtifactUploadResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	pd, ok := req.ProviderData.(*providerdata.Data)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *providerdata.Data, got %T", req.ProviderData))
		return
	}
	r.client = pd.SCP
}

func (r *scpUserArtifactUploadResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	defer saveIdentity(ctx, resp.Identity, &resp.State, &resp.Diagnostics)
	var data scpUserArtifactUploadModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !r.requireClient(&resp.Diagnostics) {
		return
	}
	if err := validateCompletedPartsUploadID(ctx, data, false); err != nil {
		resp.Diagnostics.AddError("Validation Error", err.Error())
		return
	}

	if len(data.CompletedParts) > 0 {
		if err := r.completeUpload(ctx, &data); err != nil {
			resp.Diagnostics.AddError("SCP API Error", err.Error())
			return
		}
		if data.PresignedURL.IsUnknown() {
			data.PresignedURL = types.StringNull()
		}
	} else {
		if err := r.prepareUpload(ctx, &data); err != nil {
			resp.Diagnostics.AddError("SCP API Error", err.Error())
			return
		}
	}

	data.ID = types.StringValue(artifactUploadID(data.UserID.ValueInt64(), data.Key.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *scpUserArtifactUploadResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	defer saveIdentity(ctx, resp.Identity, &resp.State, &resp.Diagnostics)
	var state scpUserArtifactUploadModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !r.requireClient(&resp.Diagnostics) {
		return
	}

	path := artifactBasePath(r.kind, state.UserID.ValueInt64(), state.Key.ValueString())
	_, err := r.client.Get(ctx, path, nil)
	if err != nil {
		if scpclient.IsNotFound(err) {
			if state.Completed.ValueBool() {
				resp.State.RemoveResource(ctx)
				return
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
		resp.Diagnostics.AddError("SCP API Read Error", err.Error())
		return
	}

	state.Completed = types.BoolValue(true)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *scpUserArtifactUploadResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	defer saveIdentity(ctx, resp.Identity, &resp.State, &resp.Diagnostics)
	var plan, state scpUserArtifactUploadModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !r.requireClient(&resp.Diagnostics) {
		return
	}

	if plan.UploadID.IsNull() || plan.UploadID.IsUnknown() || plan.UploadID.ValueString() == "" {
		plan.UploadID = state.UploadID
	}
	if plan.PresignedURL.IsUnknown() {
		plan.PresignedURL = state.PresignedURL
	}
	plan.ID = state.ID
	plan.Completed = state.Completed

	if len(plan.CompletedParts) > 0 {
		if err := r.completeUpload(ctx, &plan); err != nil {
			resp.Diagnostics.AddError("SCP API Error", err.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *scpUserArtifactUploadResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state scpUserArtifactUploadModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !r.requireClient(&resp.Diagnostics) {
		return
	}

	path := artifactBasePath(r.kind, state.UserID.ValueInt64(), state.Key.ValueString())
	if _, err := r.client.Delete(ctx, path); err != nil && !scpclient.IsNotFound(err) {
		resp.Diagnostics.AddError("SCP API Error", err.Error())
		return
	}
	resp.State.RemoveResource(ctx)
}

func (r *scpUserArtifactUploadResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	defer saveIdentity(ctx, resp.Identity, &resp.State, &resp.Diagnostics)
	id, err := importID(req, artifactIdentity)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Import Identity", err.Error())
		return
	}
	if !r.requireClient(&resp.Diagnostics) {
		return
	}

	parts := strings.SplitN(id, "/", 2)
	if len(parts) != 2 || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid Import ID", fmt.Sprintf("Expected {user_id}/{key}, got %q.", id))
		return
	}
	userID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Import ID", fmt.Sprintf("user_id must be an integer: %s", err))
		return
	}

	path := artifactBasePath(r.kind, userID, parts[1])
	if _, err := r.client.Get(ctx, path, nil); err != nil {
		resp.Diagnostics.AddError("SCP API Error", err.Error())
		return
	}

	state := scpUserArtifactUploadModel{
		ID:           types.StringValue(artifactUploadID(userID, parts[1])),
		UserID:       types.Int64Value(userID),
		Key:          types.StringValue(parts[1]),
		Multipart:    types.BoolValue(true),
		UploadID:     types.StringNull(),
		PresignedURL: types.StringNull(),
		Completed:    types.BoolValue(true),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *scpUserArtifactUploadResource) prepareUpload(ctx context.Context, data *scpUserArtifactUploadModel) error {
	multipart := true
	if !data.Multipart.IsNull() && !data.Multipart.IsUnknown() {
		multipart = data.Multipart.ValueBool()
	}
	path := fmt.Sprintf("%s?multipart=%t", artifactBasePath(r.kind, data.UserID.ValueInt64(), data.Key.ValueString()), multipart)
	body, err := r.client.Post(ctx, path, nil)
	if err != nil {
		return err
	}
	if err := applyUploadResponse(data, body); err != nil {
		return err
	}
	data.Completed = types.BoolValue(false)
	return nil
}

func (r *scpUserArtifactUploadResource) completeUpload(ctx context.Context, data *scpUserArtifactUploadModel) error {
	if data.UploadID.IsNull() || data.UploadID.IsUnknown() || data.UploadID.ValueString() == "" {
		return fmt.Errorf("upload_id is required to complete multipart %s upload", r.label)
	}
	payload, err := encodeCompletedParts(data.CompletedParts)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("%s/%s", artifactBasePath(r.kind, data.UserID.ValueInt64(), data.Key.ValueString()), url.PathEscape(data.UploadID.ValueString()))
	if _, err := r.client.Put(ctx, path, payload); err != nil {
		return err
	}
	data.Completed = types.BoolValue(true)
	return nil
}

func (r *scpUserArtifactUploadResource) requireClient(diags interface{ AddError(summary, detail string) }) bool {
	if r.client == nil {
		diags.AddError("Missing SCP Client", "Configure the provider with scp_access_token or scp_refresh_token to use this resource.")
		return false
	}
	return true
}
