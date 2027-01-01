package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/terraform-provider-netcup/internal/clouddnsclient"
)

type cloudDNSRecordTypesDataSource struct{ client *clouddnsclient.Client }

// NewCloudDNSRecordTypesDataSource lists the record types CloudDNS reports.
func NewCloudDNSRecordTypesDataSource() datasource.DataSource {
	return &cloudDNSRecordTypesDataSource{}
}

func (d *cloudDNSRecordTypesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_clouddns_record_types"
}

func (d *cloudDNSRecordTypesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredCloudDNSClient(req.ProviderData, &resp.Diagnostics)
}

func (d *cloudDNSRecordTypesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists the DNS record types reported by netcup CloudDNS. Requires clouddns_api_key.",
		Attributes: map[string]schema.Attribute{
			"record_types": schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "DNS record types, in the order the API returns them."},
		},
	}
}

func (d *cloudDNSRecordTypesDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	names, err := d.client.RecordTypes(ctx)
	if err != nil {
		resp.Diagnostics.AddError("CloudDNS Read Error", err.Error())
		return
	}
	data := struct {
		RecordTypes []string `tfsdk:"record_types"`
	}{RecordTypes: names}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
