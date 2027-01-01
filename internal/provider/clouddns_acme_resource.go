package provider

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/terraform-provider-netcup/internal/clouddnsclient"
)

var (
	_ resource.ResourceWithConfigure   = &cloudDNSACMEChallengeResource{}
	_ resource.ResourceWithImportState = &cloudDNSACMEChallengeResource{}
)

type cloudDNSACMEChallengeResource struct{ client *clouddnsclient.Client }

type cloudDNSACMEChallengeModel struct {
	ID       types.String `tfsdk:"id"`
	DomainID types.Int64  `tfsdk:"domain_id"`
	Scope    types.String `tfsdk:"scope"`
	Value    types.String `tfsdk:"value"`
	FQDN     types.String `tfsdk:"fqdn"`
	Status   types.String `tfsdk:"status"`
}

// NewCloudDNSACMEChallengeResource manages one ACME DNS-01 challenge.
func NewCloudDNSACMEChallengeResource() resource.Resource { return &cloudDNSACMEChallengeResource{} }

func (r *cloudDNSACMEChallengeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_clouddns_acme_challenge"
}

func (r *cloudDNSACMEChallengeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredCloudDNSClient(req.ProviderData, &resp.Diagnostics)
}

func (r *cloudDNSACMEChallengeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	defer saveIdentity(ctx, resp.Identity, &resp.State, &resp.Diagnostics)
	var data cloudDNSACMEChallengeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	domainID := data.DomainID.ValueInt64()
	unlock, err := r.client.LockDomain(ctx, domainID)
	if err != nil {
		resp.Diagnostics.AddError("CloudDNS Create Error", err.Error())
		return
	}
	defer unlock()
	challenge, err := r.client.CreateACMEChallenge(ctx, domainID, data.Scope.ValueString(), data.Value.ValueString())
	// The request succeeded, so keep the challenge in state to allow its removal.
	unreturned := errors.Is(err, clouddnsclient.ErrChallengeNotFound)
	if err != nil && !unreturned {
		resp.Diagnostics.AddError("CloudDNS Create Error", fmt.Sprintf("domain %d: %s", domainID, err))
		return
	}
	data.ID = types.StringValue(fmt.Sprintf("%d/%s/%s", domainID, data.Scope.ValueString(), data.Value.ValueString()))
	data.FQDN, data.Status = types.StringValue(challenge.FQDN), types.StringValue(challenge.Status)
	if unreturned {
		data.FQDN, data.Status = types.StringNull(), types.StringNull()
		resp.Diagnostics.AddError("CloudDNS Create Error", "CloudDNS accepted the ACME challenge but did not return it")
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *cloudDNSACMEChallengeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	defer saveIdentity(ctx, resp.Identity, &resp.State, &resp.Diagnostics)
	var data cloudDNSACMEChallengeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	challenge, err := r.client.ACMEChallenge(ctx, data.DomainID.ValueInt64(), data.Scope.ValueString(), data.Value.ValueString())
	if errors.Is(err, clouddnsclient.ErrChallengeNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("CloudDNS Read Error", err.Error())
		return
	}
	data.FQDN, data.Status = types.StringValue(challenge.FQDN), types.StringValue(challenge.Status)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update is never planned because every configurable attribute forces replacement.
func (r *cloudDNSACMEChallengeResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("CloudDNS Update Error", "ACME challenges cannot be updated in place")
}

func (r *cloudDNSACMEChallengeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data cloudDNSACMEChallengeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	unlock, err := r.client.LockDomain(ctx, data.DomainID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("CloudDNS Delete Error", err.Error())
		return
	}
	defer unlock()
	if err = r.client.DeleteACMEChallenge(ctx, data.DomainID.ValueInt64(), data.Scope.ValueString(), data.Value.ValueString()); err != nil {
		resp.Diagnostics.AddError("CloudDNS Delete Error", err.Error())
	}
}

func (r *cloudDNSACMEChallengeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	defer saveIdentity(ctx, resp.Identity, &resp.State, &resp.Diagnostics)
	id, err := importID(req, acmeChallengeIdentity)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Import Identity", err.Error())
		return
	}
	parts := strings.Split(id, "/")
	if len(parts) == 3 && acmeScopePattern.MatchString(parts[1]) && acmeValuePattern.MatchString(parts[2]) {
		if domainID, err := strconv.ParseInt(parts[0], 10, 64); err == nil && domainID > 0 {
			data := cloudDNSACMEChallengeModel{ID: types.StringValue(id), DomainID: types.Int64Value(domainID), Scope: types.StringValue(parts[1]), Value: types.StringValue(parts[2])}
			resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
			return
		}
	}
	resp.Diagnostics.AddError("Invalid Import ID", "Expected domain_id/scope/value with a positive domain_id, e.g. '12345/www/<43-character value>'.")
}
