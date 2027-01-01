package provider

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var scpServerResourceSchema = schema.Schema{
	MarkdownDescription: "Manages mutable attributes of an existing netcup SCP virtual server. Servers cannot be created or deleted through the SCP API; this resource adopts an existing server by `server_id` and applies patches.",
	Attributes: map[string]schema.Attribute{
		attrServerID: schema.Int64Attribute{
			Required: true,
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.RequiresReplace(),
			},
			Description: "Id of the server to manage.",
		},
		"hostname": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Server hostname.",
		},
		"nickname": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "User-defined nickname for the server.",
			Validators: []validator.String{
				scpMaxLenValidator(),
			},
		},
		"autostart": schema.BoolAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Whether the server should start automatically.",
		},
		"uefi": schema.BoolAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Whether UEFI is enabled.",
		},
		"vsock": schema.BoolAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Whether the vsock device required for apps should be attached. The server must be powered off when changing this attribute.",
		},
		"bootorder": schema.ListAttribute{
			Optional:    true,
			Computed:    true,
			ElementType: types.StringType,
			Description: "Boot order as a list of values such as HDD, CDROM, NETWORK.",
			Validators: []validator.List{
				listvalidator.SizeAtLeast(1),
				listvalidator.ValueStringsAre(stringvalidator.OneOf("HDD", "CDROM", "NETWORK")),
			},
		},
		"os_optimization": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "OS optimization (LINUX, WINDOWS, BSD, LINUX_LEGACY, UNKNOWN).",
			Validators: []validator.String{
				stringvalidator.OneOf("LINUX", "WINDOWS", "BSD", "LINUX_LEGACY", "UNKNOWN"),
			},
		},
		"keyboard_layout": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Keyboard layout used by the virtual console.",
		},
		"cpu_topology": schema.SingleNestedAttribute{
			Optional: true,
			Computed: true,
			Attributes: map[string]schema.Attribute{
				"socket_count": schema.Int64Attribute{
					Optional:    true,
					Computed:    true,
					Description: "Number of CPU sockets.",
				},
				"cores_per_socket_count": schema.Int64Attribute{
					Optional:    true,
					Computed:    true,
					Description: "Number of CPU cores per socket.",
				},
			},
			Description: "CPU topology configuration.",
		},
		"backup_time": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Daily backup start time as local time with UTC offset (HH:mm:ss+HH:mm, e.g. 01:30:00+02:00). Negative offsets are not supported.",
		},
		"state": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Power state of the server (ON, OFF, SUSPENDED).",
			Validators: []validator.String{
				stringvalidator.OneOf(serverStateOn, serverStateOff, serverStateSuspended),
			},
		},
		"name": schema.StringAttribute{
			Computed:    true,
			Description: "Server name as returned by the SCP API.",
		},
		"disabled": schema.BoolAttribute{
			Computed:    true,
			Description: "Whether the server is disabled.",
		},
		"rescue_system_active": schema.BoolAttribute{
			Computed:    true,
			Description: "Whether the rescue system is active.",
		},
		"snapshot_allowed": schema.BoolAttribute{
			Computed:    true,
			Description: "Whether snapshots are allowed for this server.",
		},
		attrRootPasswordWO: schema.StringAttribute{
			Optional:    true,
			Sensitive:   true,
			WriteOnly:   true,
			Description: "Write-only root password to set on the server via ServerSetRootPasswordPatch. Never stored in Terraform state. Requires root_password_wo_version to trigger updates when changed (Terraform / OpenTofu >= 1.11).",
			Validators: []validator.String{
				stringvalidator.LengthAtLeast(1),
				stringvalidator.AlsoRequires(path.MatchRoot(attrRootPasswordWOVersion)),
			},
		},
		attrRootPasswordWOVersion: schema.Int64Attribute{
			Optional:    true,
			Description: "Trigger version for root_password_wo. Change this value to re-apply root_password_wo without storing the password in Terraform state.",
			Validators: []validator.Int64{
				int64validator.AlsoRequires(path.MatchRoot(attrRootPasswordWO)),
			},
		},
	},
}
