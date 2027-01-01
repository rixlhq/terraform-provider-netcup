package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/rixlhq/terraform-provider-netcup/internal/clouddnsclient"
)

type cloudDNSDomainDataSource struct{ client *clouddnsclient.Client }

// NewCloudDNSDomainDataSource looks up one CloudDNS domain by name.
func NewCloudDNSDomainDataSource() datasource.DataSource { return &cloudDNSDomainDataSource{} }

func (d *cloudDNSDomainDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_clouddns_domain"
}

func (d *cloudDNSDomainDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredCloudDNSClient(req.ProviderData, &resp.Diagnostics)
}

func (d *cloudDNSDomainDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Looks up one domain visible to the netcup CloudDNS API key by its exact name, ignoring case and a trailing dot. Requires clouddns_api_key.",
		Attributes: map[string]schema.Attribute{
			"fqdn":           schema.StringAttribute{Required: true, Description: "Fully qualified domain name.", Validators: []validator.String{stringvalidator.LengthBetween(1, 255)}},
			"id":             schema.Int64Attribute{Computed: true, Description: "Domain ID used by the CloudDNS API."},
			"is_dns_managed": schema.BoolAttribute{Computed: true, Description: "Whether netcup manages DNS for this domain."},
		},
	}
}

func (d *cloudDNSDomainDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data cloudDNSDomainModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	domain, err := d.client.DomainByFQDN(ctx, data.FQDN.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("CloudDNS Read Error", err.Error())
		return
	}
	// fqdn keeps the configured spelling, as Terraform requires for inputs.
	data.ID = types.Int64Value(domain.ID)
	data.IsDNSManaged = types.BoolValue(domain.IsDNSManaged)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
