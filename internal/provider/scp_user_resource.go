package provider

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var scpUserResourceSchema = schema.Schema{
	MarkdownDescription: "Updates an existing netcup SCP user account. Users cannot be created or deleted through the API; this resource adopts the user by `user_id` and applies `UserSave` fields.",
	Attributes: map[string]schema.Attribute{
		attrUserID: schema.Int64Attribute{
			MarkdownDescription: "ID of the user account.",
			Required:            true,
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.RequiresReplace(),
			},
		},
		"id": schema.Int64Attribute{
			MarkdownDescription: "User ID echoed from the API.",
			Computed:            true,
		},
		"username": schema.StringAttribute{
			MarkdownDescription: "Username of the account.",
			Computed:            true,
		},
		"firstname": schema.StringAttribute{
			MarkdownDescription: "First name.",
			Computed:            true,
		},
		"lastname": schema.StringAttribute{
			MarkdownDescription: "Last name.",
			Computed:            true,
		},
		"email": schema.StringAttribute{
			MarkdownDescription: "Email address.",
			Computed:            true,
		},
		"company": schema.StringAttribute{
			MarkdownDescription: "Company name.",
			Optional:            true,
			Computed:            true,
		},
		"language": schema.StringAttribute{
			MarkdownDescription: "Account language (`en` or `de`).",
			Required:            true,
			Validators: []validator.String{
				stringvalidator.OneOf("en", "de"),
			},
		},
		"time_zone": schema.StringAttribute{
			MarkdownDescription: "Account time zone.",
			Required:            true,
			Validators: []validator.String{
				stringvalidator.RegexMatches(scpNonBlankRe, scpNonBlankMsg),
			},
		},
		"show_nickname": schema.BoolAttribute{
			MarkdownDescription: "Whether to show the server nickname.",
			Optional:            true,
			Computed:            true,
		},
		"passwordless_mode": schema.BoolAttribute{
			MarkdownDescription: "Whether passwordless mode is enabled.",
			Optional:            true,
			Computed:            true,
		},
		"secure_mode": schema.BoolAttribute{
			MarkdownDescription: "Whether secure mode is enabled.",
			DeprecationMessage:  "Removed from the SCP REST API User and UserSave schemas; this attribute is no longer sent on updates and only passwordless_mode remains.",
			Optional:            true,
			Computed:            true,
		},
		"api_ip_login_restrictions": schema.StringAttribute{
			MarkdownDescription: "Comma-separated list of IP addresses allowed for API login.",
			Optional:            true,
			Computed:            true,
			Validators: []validator.String{
				scpMaxLenValidator(),
			},
		},
		"password": schema.StringAttribute{
			MarkdownDescription: "New password for the account.",
			Optional:            true,
			Sensitive:           true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
			Validators: []validator.String{
				scpMaxLenValidator(),
			},
		},
		"old_password": schema.StringAttribute{
			MarkdownDescription: "Old password, required when changing the password.",
			Optional:            true,
			Sensitive:           true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
			Validators: []validator.String{
				scpMaxLenValidator(),
			},
		},
		"soap_webservice_password": schema.StringAttribute{
			MarkdownDescription: "Password for the SOAP web service.",
			Optional:            true,
			Sensitive:           true,
			Validators: []validator.String{
				scpMaxLenValidator(),
			},
		},
	},
}

var scpUserResourceSpec = scpCrudResourceSpec{
	typeName:      "scp_user",
	createPath:    "/api/v1/users/{user_id}",
	readPath:      "/api/v1/users/{user_id}",
	updatePath:    "/api/v1/users/{user_id}",
	createMethod:  "PUT",
	readMethod:    "GET",
	updateMethod:  "PUT",
	noDelete:      true,
	pathParams:    []string{attrUserID},
	bodyExclude:   []string{attrUserID, "id", "username", "firstname", "lastname", "email", "company", "secure_mode"},
	importIDAttrs: []string{attrUserID},
}

// NewScpUserResource returns an update-only resource for an SCP user account.
func NewScpUserResource() resource.Resource {
	return &scpCrudResource{
		schema: scpUserResourceSchema,
		spec:   scpUserResourceSpec,
	}
}
