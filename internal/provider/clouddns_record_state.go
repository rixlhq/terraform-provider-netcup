package provider

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/terraform-provider-netcup/internal/clouddnsclient"
)

func (r *cloudDNSRecordResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	defer saveIdentity(ctx, resp.Identity, &resp.State, &resp.Diagnostics)
	var data cloudDNSRecordModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	records, err := activeCloudDNSRecords(ctx, r.client, data.DomainID.ValueInt64())
	if errors.Is(err, clouddnsclient.ErrDomainNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("CloudDNS Read Error", err.Error())
		return
	}
	record := findCloudDNSRecord(data, records)
	if record == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	if err = updateCloudDNSModel(&data, *record); err != nil {
		resp.Diagnostics.AddError("CloudDNS Read Error", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *cloudDNSRecordResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	defer saveIdentity(ctx, resp.Identity, &resp.State, &resp.Diagnostics)
	var data cloudDNSRecordModel
	if req.ID == "" && req.Identity != nil {
		// Names may contain slashes, so the identity is not turned into an import ID.
		resp.Diagnostics.Append(req.Identity.GetAttribute(ctx, path.Root(attrDomainID), &data.DomainID)...)
		resp.Diagnostics.Append(req.Identity.GetAttribute(ctx, path.Root("name"), &data.Name)...)
		resp.Diagnostics.Append(req.Identity.GetAttribute(ctx, path.Root("type"), &data.Type)...)
		resp.Diagnostics.Append(req.Identity.GetAttribute(ctx, path.Root("rdata"), &data.RData)...)
	} else if err := parseCloudDNSImportID(req.ID, &data); err != nil {
		resp.Diagnostics.AddError("Invalid Import ID", err.Error())
	}
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func parseCloudDNSImportID(id string, data *cloudDNSRecordModel) error {
	parts := strings.SplitN(id, "/", 4)
	if (len(parts) != 2 || parts[1] == "") && len(parts) != 4 {
		return errors.New("expected either domain_id/record_identifier (e.g. '12345/rec-uuid') or domain_id/name/type/rdata (e.g. '12345/www/A/192.0.2.1')")
	}
	domainID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || domainID < 1 {
		return errors.New("domain_id must be a positive integer")
	}
	data.ID = types.StringValue(id)
	data.DomainID = types.Int64Value(domainID)
	if len(parts) == 4 {
		data.Name = types.StringValue(parts[1])
		data.Type = types.StringValue(strings.ToUpper(parts[2]))
		data.RData = types.StringValue(parts[3])
	}
	return nil
}

func findCloudDNSRecord(data cloudDNSRecordModel, records []clouddnsclient.Record) *clouddnsclient.Record {
	id := strings.TrimPrefix(data.ID.ValueString(), strconv.FormatInt(data.DomainID.ValueInt64(), 10)+"/")
	for _, record := range records {
		if record.Identifier == id {
			return &record
		}
	}
	// Record identifiers may change across revisions; the record's DNS identity survives.
	for _, record := range records {
		if record.Name == data.Name.ValueString() && record.Type == data.Type.ValueString() && record.RData == data.RData.ValueString() {
			return &record
		}
	}
	return nil
}

func updateCloudDNSModel(data *cloudDNSRecordModel, record clouddnsclient.Record) error {
	if record.Identifier == "" || record.TTL == nil {
		return errors.New("CloudDNS record has no identifier or explicit TTL")
	}
	data.ID = types.StringValue(fmt.Sprintf("%d/%s", data.DomainID.ValueInt64(), record.Identifier))
	data.Name = types.StringValue(record.Name)
	data.Type = types.StringValue(record.Type)
	data.RData = types.StringValue(record.RData)
	data.TTL = types.Int64Value(*record.TTL)
	return nil
}

func cloudDNSInput(data cloudDNSRecordModel) clouddnsclient.RecordInput {
	return clouddnsclient.RecordInput{Name: data.Name.ValueString(), Type: data.Type.ValueString(), RData: data.RData.ValueString(), TTL: data.TTL.ValueInt64()}
}
