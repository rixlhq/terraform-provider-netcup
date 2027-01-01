package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/rixlhq/terraform-provider-netcup/internal/scpclient"
)

func (r *scpCrudResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	if r.spec.validate != nil {
		if err := r.spec.validate(ctx, req.Config.Raw); err != nil {
			resp.Diagnostics.AddError("Validation Error", err.Error())
		}
	}
}

func (r *scpCrudResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	defer saveIdentity(ctx, resp.Identity, &resp.State, &resp.Diagnostics)
	if r.client == nil {
		resp.Diagnostics.AddError("Missing SCP Client", "Configure the provider with scp_access_token or scp_refresh_token to use this resource.")
		return
	}

	plan := req.Plan.Raw
	if r.spec.validate != nil {
		if err := r.spec.validate(ctx, plan); err != nil {
			resp.Diagnostics.AddError("Validation Error", err.Error())
			return
		}
	}

	tfType := r.schema.Type().TerraformType(ctx)
	path, err := r.buildPath(plan, r.spec.createPath)
	if err != nil {
		resp.Diagnostics.AddError("Path Error", err.Error())
		return
	}

	noState := tftypes.NewValue(tfType, nil)
	body, err := r.buildBody(ctx, resourceChange{config: req.Config.Raw, plan: plan, state: noState})
	if err != nil {
		resp.Diagnostics.AddError("Body Error", err.Error())
		return
	}

	method := r.spec.createMethod
	if method == "" {
		method = "POST"
	}
	respBody, err := r.doRequest(ctx, method, path, body)
	if err != nil {
		resp.Diagnostics.AddError("SCP API Error", err.Error())
		return
	}

	apiStateVal, err := r.resolveCreatedState(ctx, plan, tfType, respBody)
	if err != nil {
		resp.Diagnostics.AddError("SCP API Read Error", err.Error())
		return
	}
	stateVal := overlayKnown(plan, apiStateVal)
	resp.State.Raw = r.applyIdFromAttr(plan, stateVal)
}

func (r *scpCrudResource) resolveCreatedState(ctx context.Context, plan tftypes.Value, tfType tftypes.Type, respBody []byte) (tftypes.Value, error) {
	if len(respBody) > 0 && !r.spec.createReadsBack {
		if val, err := r.responseToState(ctx, tfType, respBody); err == nil {
			return val, nil
		}
	}
	return r.readState(ctx, plan, tfType)
}

func (r *scpCrudResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	defer saveIdentity(ctx, resp.Identity, &resp.State, &resp.Diagnostics)
	if r.client == nil {
		resp.Diagnostics.AddError("Missing SCP Client", "Configure the provider with scp_access_token or scp_refresh_token to use this resource.")
		return
	}

	state := req.State.Raw
	tfType := r.schema.Type().TerraformType(ctx)

	refreshed, err := r.refreshState(ctx, state, tfType)
	if err != nil {
		if scpclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("SCP API Read Error", err.Error())
		return
	}
	resp.State.Raw = refreshed
}

func (r *scpCrudResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	defer saveIdentity(ctx, resp.Identity, &resp.State, &resp.Diagnostics)
	if r.client == nil {
		resp.Diagnostics.AddError("Missing SCP Client", "Configure the provider with scp_access_token or scp_refresh_token to use this resource.")
		return
	}

	plan := req.Plan.Raw
	state := req.State.Raw
	tfType := r.schema.Type().TerraformType(ctx)

	// Computed attributes without a configured value are unknown in the plan.
	// Take them from state so path parameters (e.g. id) remain available, and
	// for PATCH endpoints that do not echo every attribute.
	combined := resolveUnknowns(plan, state)

	// Path parameters are known from the combined state/plan, while the
	// request body is built from the planned configuration.
	path, err := r.buildPath(combined, r.spec.updatePath)
	if err != nil {
		resp.Diagnostics.AddError("Path Error", err.Error())
		return
	}

	tbody, err := r.buildBody(ctx, resourceChange{config: req.Config.Raw, plan: plan, state: state})
	if err != nil {
		resp.Diagnostics.AddError("Body Error", err.Error())
		return
	}

	method := r.spec.updateMethod
	if method == "" {
		method = "PUT"
	}
	respBody, err := r.doRequest(ctx, method, path, tbody)
	if err != nil {
		resp.Diagnostics.AddError("SCP API Error", err.Error())
		return
	}

	var apiStateVal tftypes.Value
	if len(respBody) > 0 && !r.spec.updateReadsBack {
		apiStateVal, err = r.responseToState(ctx, tfType, respBody)
		if err == nil {
			resp.State.Raw = overlayKnown(combined, apiStateVal)
			return
		}
	}

	apiStateVal, err = r.readState(ctx, combined, tfType)
	if err != nil {
		resp.Diagnostics.AddError("SCP API Read Error", err.Error())
		return
	}
	resp.State.Raw = overlayKnown(combined, apiStateVal)
}

func (r *scpCrudResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if r.spec.noDelete {
		resp.State.RemoveResource(ctx)
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError("Missing SCP Client", "Configure the provider with scp_access_token or scp_refresh_token to use this resource.")
		return
	}

	path, err := r.buildPath(req.State.Raw, r.spec.deletePath)
	if err != nil {
		resp.Diagnostics.AddError("Path Error", err.Error())
		return
	}

	method := r.spec.deleteMethod
	if method == "" {
		method = methodDelete
	}
	if _, err := r.doRequest(ctx, method, path, nil); err != nil {
		if !scpclient.IsNotFound(err) {
			resp.Diagnostics.AddError("SCP API Error", err.Error())
			return
		}
	}

	resp.State.RemoveResource(ctx)
}

func (r *scpCrudResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	defer saveIdentity(ctx, resp.Identity, &resp.State, &resp.Diagnostics)
	id, err := importID(req, r.spec.importIDAttrs)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Import Identity", err.Error())
		return
	}
	if len(r.spec.importIDAttrs) == 0 {
		resp.Diagnostics.AddError("Import Not Supported", fmt.Sprintf("Resource %q does not support import.", r.spec.typeName))
		return
	}

	parts := strings.SplitN(id, "/", len(r.spec.importIDAttrs))
	if len(parts) != len(r.spec.importIDAttrs) {
		resp.Diagnostics.AddError(
			"Invalid Import ID",
			fmt.Sprintf("Expected %d slash-separated part(s) (%s), got %q.", len(r.spec.importIDAttrs), strings.Join(r.spec.importIDAttrs, "/"), id),
		)
		return
	}

	tfType := r.schema.Type().TerraformType(ctx)
	importVal, err := r.buildImportState(ctx, tfType, parts)
	if err != nil {
		resp.Diagnostics.AddError("Import Error", err.Error())
		return
	}

	imported, err := r.refreshState(ctx, importVal, tfType)
	if err != nil {
		if scpclient.IsNotFound(err) {
			resp.Diagnostics.AddError("Import Not Found", err.Error())
			return
		}
		resp.Diagnostics.AddError("SCP API Error", err.Error())
		return
	}

	resp.State.Raw = imported
}
