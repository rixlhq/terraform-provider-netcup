package provider

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var (
	acmeScopePattern = regexp.MustCompile(`^(@|` + acmeLabel + `(\.` + acmeLabel + `)*)$`)
	acmeValuePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
)

const (
	// acmeLabel is one hostname label. Underscores are not allowed, which also
	// rejects the _acme-challenge prefix that CloudDNS adds itself.
	acmeLabel        = `[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?`
	acmeScopeMessage = `scope must be "@" or a hostname relative to the zone, without _acme-challenge`
	acmeValueMessage = "value must be the 43-character base64url DNS-01 digest"
)

func (r *cloudDNSACMEChallengeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	stable := []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Publishes one ACME DNS-01 challenge through netcup CloudDNS. Every change replaces the challenge. Requires clouddns_api_key. Import with domain_id/scope/value.",
		Attributes: map[string]schema.Attribute{
			"id":         schema.StringAttribute{Computed: true, Description: "Composite domain_id/scope/value.", PlanModifiers: stable},
			attrDomainID: schema.Int64Attribute{Required: true, Description: "Domain ID from netcup_clouddns_domain.", Validators: []validator.Int64{int64validator.AtLeast(1)}, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"scope":      schema.StringAttribute{Required: true, Description: "Name that the certificate is for, relative to the zone and without _acme-challenge, such as www or a.b. Use @ for the zone apex.", Validators: []validator.String{stringvalidator.RegexMatches(acmeScopePattern, acmeScopeMessage)}, PlanModifiers: replace},
			"value":      schema.StringAttribute{Required: true, Description: "DNS-01 key authorization digest: 43 base64url characters.", Validators: []validator.String{stringvalidator.RegexMatches(acmeValuePattern, acmeValueMessage)}, PlanModifiers: replace},
			"fqdn":       schema.StringAttribute{Computed: true, Description: "Name at which the challenge is published.", PlanModifiers: stable},
			"status":     schema.StringAttribute{Computed: true, Description: "Challenge status reported by CloudDNS."},
		},
	}
}
