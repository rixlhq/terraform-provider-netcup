package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type scpUserArtifactUploadModel struct {
	ID             types.String             `tfsdk:"id"`
	UserID         types.Int64              `tfsdk:"user_id"`
	Key            types.String             `tfsdk:"key"`
	Multipart      types.Bool               `tfsdk:"multipart"`
	UploadID       types.String             `tfsdk:"upload_id"`
	PresignedURL   types.String             `tfsdk:"presigned_url"`
	CompletedParts []scpS3CompletedPartItem `tfsdk:"completed_parts"`
	Completed      types.Bool               `tfsdk:"completed"`
}

type scpS3CompletedPartItem struct {
	PartNumber types.Int64  `tfsdk:"part_number"`
	ETag       types.String `tfsdk:"etag"`
}

type scpS3UploadResponse struct {
	UploadID     string `json:"uploadId"`
	PresignedURL string `json:"presignedUrl"`
}

type scpS3CompletedPartPayload struct {
	ETag       string `json:"ETag"`
	PartNumber int64  `json:"partNumber"`
}

func scpUserArtifactUploadSchema(label, kind string) schema.Schema {
	return schema.Schema{
		MarkdownDescription: fmt.Sprintf(
			"Prepares and completes uploads for a custom user %s (`%s`) and deletes it on destroy. Binary contents are uploaded out-of-band directly to S3 using the returned presigned URL(s); this resource never stores binary payloads in Terraform state.",
			label, kind,
		),
		Attributes: scpUserArtifactUploadAttrs(label),
	}
}

func scpUserArtifactUploadAttrs(label string) map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:      true,
			Description:   "Terraform identifier in the form `{user_id}/{key}`.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"user_id": schema.Int64Attribute{
			Required:      true,
			Description:   "ID of the SCP user owning the " + label + ".",
			PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
		},
		"key": schema.StringAttribute{
			Required:      true,
			Description:   "Object key (name) of the custom " + label + ".",
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			Validators:    scpNonBlankValidators(scpMaxStringLen),
		},
		"multipart": schema.BoolAttribute{
			Optional:      true,
			Computed:      true,
			Default:       booldefault.StaticBool(true),
			Description:   "If true (default), initiates a multipart upload and returns `upload_id`. If false, returns a single-part sensitive `presigned_url`.",
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
		},
		"upload_id": schema.StringAttribute{
			Optional:      true,
			Computed:      true,
			Description:   "Multipart upload session ID returned by the SCP API (or supplied when completing an existing multipart upload).",
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"presigned_url": schema.StringAttribute{
			Computed:      true,
			Sensitive:     true,
			Description:   "Presigned S3 URL for single-part uploads (`multipart = false`). Marked sensitive because it acts as a bearer credential.",
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		},
		"completed_parts": scpCompletedPartsAttr(),
		"completed": schema.BoolAttribute{
			Computed:    true,
			Description: "Whether the " + label + " upload has been finalized and is present in SCP.",
		},
	}
}

func scpCompletedPartsAttr() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Optional:    true,
		Description: "Ordered list of uploaded multipart parts (`part_number` and `etag`). Setting or updating this completes the multipart upload.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"part_number": schema.Int64Attribute{
					Required:    true,
					Description: "1-based part number.",
					Validators:  []validator.Int64{int64validator.AtLeast(1)},
				},
				"etag": schema.StringAttribute{
					Required:    true,
					Description: "ETag returned by S3 when uploading the part.",
					Validators:  scpNonBlankValidators(scpMaxStringLen),
				},
			},
		},
	}
}

func artifactBasePath(kind string, userID int64, key string) string {
	return fmt.Sprintf("/api/v1/users/%s/%s/%s", strconv.FormatInt(userID, 10), kind, url.PathEscape(key))
}

func artifactUploadID(userID int64, key string) string {
	return fmt.Sprintf("%d/%s", userID, key)
}

func encodeCompletedParts(items []scpS3CompletedPartItem) ([]byte, error) {
	payload := make([]scpS3CompletedPartPayload, 0, len(items))
	for _, item := range items {
		payload = append(payload, scpS3CompletedPartPayload{
			ETag:       item.ETag.ValueString(),
			PartNumber: item.PartNumber.ValueInt64(),
		})
	}
	return json.Marshal(payload)
}

func applyUploadResponse(data *scpUserArtifactUploadModel, body []byte) error {
	var parsed scpS3UploadResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return fmt.Errorf("decode S3Upload response: %w", err)
	}
	if parsed.UploadID != "" {
		data.UploadID = types.StringValue(parsed.UploadID)
	} else {
		data.UploadID = types.StringNull()
	}
	if parsed.PresignedURL != "" {
		data.PresignedURL = types.StringValue(parsed.PresignedURL)
	} else {
		data.PresignedURL = types.StringNull()
	}
	return nil
}

func validateCompletedPartsUploadID(_ context.Context, data scpUserArtifactUploadModel, hasExistingUpload bool) error {
	if len(data.CompletedParts) == 0 {
		return nil
	}
	if !hasExistingUpload && (data.UploadID.IsNull() || data.UploadID.IsUnknown() || data.UploadID.ValueString() == "") {
		return errors.New("upload_id must be specified when completed_parts is set during creation")
	}
	return nil
}
