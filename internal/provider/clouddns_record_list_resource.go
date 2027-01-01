package provider

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ list.ListResourceWithConfigure = &cloudDNSRecordListResource{}

// cloudDNSRecordListResource lists the records that netcup_clouddns_record can
// manage. Metadata and Configure are those of the managed resource.
type cloudDNSRecordListResource struct{ cloudDNSRecordResource }

// NewCloudDNSRecordListResource discovers the records of a domain.
func NewCloudDNSRecordListResource() list.ListResource { return &cloudDNSRecordListResource{} }

func (l *cloudDNSRecordListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists the records in the active DNS revision of a domain, to import them in bulk. Leaves out records that cannot be managed: system-managed (immutable) ones, those without an explicit TTL, and types that netcup_clouddns_record does not support. Requires clouddns_api_key.",
		Attributes: map[string]schema.Attribute{
			attrDomainID: schema.Int64Attribute{Required: true, Description: "Domain ID from netcup_clouddns_domain.", Validators: []validator.Int64{int64validator.AtLeast(1)}},
		},
	}
}

func (l *cloudDNSRecordListResource) List(ctx context.Context, req list.ListRequest, stream *list.ListResultsStream) {
	var domainID types.Int64
	if diags := req.Config.GetAttribute(ctx, path.Root(attrDomainID), &domainID); diags.HasError() {
		stream.Results = list.ListResultsStreamDiagnostics(diags)
		return
	}
	stream.Results = func(push func(list.ListResult) bool) {
		records, err := activeCloudDNSRecords(ctx, l.client, domainID.ValueInt64())
		if err != nil {
			listError(push, "CloudDNS Read Error", err)
			return
		}
		var count int64
		for _, record := range records {
			if record.Immutable || record.TTL == nil || !slices.Contains(cloudDNSRecordTypes, record.Type) {
				continue
			}
			result, _ := listResult(ctx, withoutResource(req), &l.cloudDNSRecordResource, fmt.Sprintf("%s %s %s", record.Name, record.Type, record.RData), map[string]string{
				attrDomainID: strconv.FormatInt(domainID.ValueInt64(), 10), "name": record.Name, "type": record.Type, "rdata": record.RData,
			})
			if req.IncludeResource {
				// The list already holds everything, so do not read the zone again per record.
				data := cloudDNSRecordModel{DomainID: domainID}
				if err := updateCloudDNSModel(&data, record); err != nil {
					result.Diagnostics.AddError("CloudDNS Read Error", err.Error())
				}
				result.Diagnostics.Append(result.Resource.Set(ctx, &data)...)
			}
			if count++; !push(result) || count == req.Limit {
				return
			}
		}
	}
}

func withoutResource(req list.ListRequest) list.ListRequest {
	req.IncludeResource = false
	return req
}
