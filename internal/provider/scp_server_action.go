package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/action/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/terraform-provider-netcup/internal/providerdata"
	"github.com/rixlhq/terraform-provider-netcup/internal/scpclient"
)

var _ action.ActionWithConfigure = &scpServerAction{}

// NewScpServerAction returns the Terraform action counterpart of the
// netcup_scp_server_action resource.
func NewScpServerAction() action.Action {
	return &scpServerAction{}
}

type scpServerAction struct {
	client *scpclient.Client
}

type scpServerActionModel struct {
	ServerID  types.Int64  `tfsdk:"server_id"`
	Action    types.String `tfsdk:"action"`
	Arguments types.Map    `tfsdk:"arguments"`
	Body      types.String `tfsdk:"body"`
}

func (a *scpServerAction) Metadata(_ context.Context, req action.MetadataRequest, resp *action.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scp_server_action"
}

func (a *scpServerAction) Schema(_ context.Context, _ action.SchemaRequest, resp *action.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Runs a one-off action against an existing netcup SCP virtual server, such as start, stop, reset, snapshots, ISO attach or image setup, and waits for it to finish. Requires Terraform >= 1.14.",
		Attributes: map[string]schema.Attribute{
			attrServerID: schema.Int64Attribute{
				Required:    true,
				Description: "Id of the server to run the action on.",
			},
			"action": schema.StringAttribute{
				Required:    true,
				Description: "Action to execute. Supported: start, stop, reset, powercycle, suspend, rescue_activate, rescue_deactivate, iso_attach, iso_detach, snapshot_create, snapshot_revert, snapshot_export, snapshot_delete, snapshot_dryrun, disk_format, disk_driver_update, image_setup, user_image_setup, storage_optimize, firewall_reapply, firewall_restore.",
			},
			"arguments": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "String arguments used to build the request path or query, e.g. snapshot_name, disk_name, mac, state_option, driver.",
			},
			attrBody: schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "JSON request body for actions that require one (`snapshot_create`, `image_setup`, `iso_attach`, etc.). Actions have no sensitive or write-only arguments: wrap secrets in `sensitive()` to hide them from plan output, and note that saved plan files still contain them. Ephemeral values are not accepted; the `netcup_scp_server_action` resource and its `body_wo` keep secrets out of plan and state.",
			},
		},
	}
}

func (a *scpServerAction) Configure(_ context.Context, req action.ConfigureRequest, resp *action.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	pd, ok := req.ProviderData.(*providerdata.Data)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Action Configure Type", fmt.Sprintf("Expected *providerdata.Data, got %T", req.ProviderData))
		return
	}
	a.client = pd.SCP
}

func (a *scpServerAction) Invoke(ctx context.Context, req action.InvokeRequest, resp *action.InvokeResponse) {
	var data scpServerActionModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	in := serverActionRequest{
		serverID: data.ServerID.ValueInt64(),
		action:   data.Action.ValueString(),
		args:     mapStringMap(data.Arguments),
		body:     data.Body.ValueString(),
	}
	progress := func(format string) {
		resp.SendProgress(action.InvokeProgressEvent{Message: fmt.Sprintf(format, in.action, in.serverID)})
	}

	progress("Running %s on server %d")
	if err := runServerAction(ctx, a.client, in); err != nil {
		resp.Diagnostics.AddError("SCP Action Failed", err.Error())
		return
	}
	progress("Finished %s on server %d")
}
