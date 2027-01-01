package provider

import (
	"context"
	"fmt"
	"net/netip"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const (
	rdnsMaxHostLen  = 253
	rdnsMaxLabelLen = 63
	rdnsMinTLDLen   = 2
)

// NewScpRdnsResource returns a resource that manages reverse DNS entries for
// IPv4 and IPv6 addresses through the netcup SCP REST API.
func NewScpRdnsResource() resource.Resource {
	return &scpCrudResource{
		schema: scpRdnsSchema(),
		spec: scpCrudResourceSpec{
			typeName:      "scp_rdns",
			createPath:    "/api/v1/rdns/{ip_version}",
			readPath:      "/api/v1/rdns/{ip_version}/{ip}",
			updatePath:    "/api/v1/rdns/{ip_version}",
			deletePath:    "/api/v1/rdns/{ip_version}/{ip}",
			createMethod:  "POST",
			readMethod:    "GET",
			updateMethod:  "POST",
			deleteMethod:  methodDelete,
			pathParams:    []string{"ip_version", "ip"},
			bodyExclude:   []string{"ip_version", "id"},
			idFromAttr:    "ip",
			importIDAttrs: []string{"ip_version", "ip"},
			// An address without an entry answers 200 with a null rdns.
			absentWhenNull: "rdns",
			validate:       validateScpRdnsConfig,
		},
	}
}

func scpRdnsSchema() schema.Schema {
	return schema.Schema{
		Description: "Manages reverse DNS entries for an IPv4 or IPv6 address.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Terraform identifier, set to the IP address.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ip_version": schema.StringAttribute{
				Required:    true,
				Description: "IP version. Must be ipv4 or ipv6.",
				Validators: []validator.String{
					stringvalidator.OneOf("ipv4", "ipv6"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"ip": schema.StringAttribute{
				Required:    true,
				Description: "The IPv4 or IPv6 address whose rDNS entry is managed. Changing it replaces the entry.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"rdns": schema.StringAttribute{
				Required:    true,
				Description: "Reverse DNS hostname.",
				Validators: []validator.String{
					scpMaxLenValidator(),
				},
			},
		},
	}
}

func validateScpRdnsConfig(_ context.Context, v tftypes.Value) error {
	var obj map[string]tftypes.Value
	if err := v.As(&obj); err != nil {
		return nil
	}

	if ipVer, ok1 := knownStringAttr(obj, "ip_version"); ok1 {
		if ip, ok2 := knownStringAttr(obj, "ip"); ok2 {
			if err := validateRdnsIP(ipVer, ip); err != nil {
				return err
			}
		}
	}
	if rdns, ok := knownStringAttr(obj, "rdns"); ok {
		if err := validateRdnsHostname(rdns); err != nil {
			return err
		}
	}
	return nil
}

func knownStringAttr(obj map[string]tftypes.Value, name string) (string, bool) {
	val, exists := obj[name]
	if !exists || !val.IsKnown() || val.IsNull() {
		return "", false
	}
	var s string
	if err := val.As(&s); err != nil {
		return "", false
	}
	return s, true
}

func validateRdnsIP(ipVersion, ip string) error {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return fmt.Errorf("ip %q is not a valid IP address: %w", ip, err)
	}
	switch ipVersion {
	case "ipv4":
		if !addr.Is4() {
			return fmt.Errorf("ip %q must be a valid IPv4 address when ip_version is \"ipv4\"", ip)
		}
	case "ipv6":
		if !addr.Is6() {
			return fmt.Errorf("ip %q must be a valid IPv6 address when ip_version is \"ipv6\"", ip)
		}
	}
	return nil
}

func validateRdnsHostname(rdns string) error {
	if len(rdns) == 0 || len(rdns) > rdnsMaxHostLen {
		return fmt.Errorf("rdns %q must be between 1 and %d characters", rdns, rdnsMaxHostLen)
	}
	labels := strings.Split(rdns, ".")
	if len(labels) < 2 {
		return fmt.Errorf("rdns %q must be a fully qualified hostname with at least two labels (e.g. host.example.com)", rdns)
	}
	for _, label := range labels[:len(labels)-1] {
		if err := validateRdnsLabel(rdns, label); err != nil {
			return err
		}
	}
	return validateRdnsTLD(rdns, labels[len(labels)-1])
}

func validateRdnsLabel(rdns, label string) error {
	if len(label) == 0 || len(label) > rdnsMaxLabelLen {
		return fmt.Errorf("rdns %q has label %q with invalid length (must be 1-%d characters)", rdns, label, rdnsMaxLabelLen)
	}
	if label[0] == '-' || label[len(label)-1] == '-' {
		return fmt.Errorf("rdns %q label %q must not start or end with a hyphen", rdns, label)
	}
	for i := range len(label) {
		c := label[i]
		if !isASCIIAlphaNum(c) && c != '-' {
			return fmt.Errorf("rdns %q label %q contains invalid character %q", rdns, label, c)
		}
	}
	return nil
}

func validateRdnsTLD(rdns, tld string) error {
	if len(tld) < rdnsMinTLDLen || len(tld) > rdnsMaxLabelLen {
		return fmt.Errorf("rdns %q top-level label %q must be between %d and %d letters", rdns, tld, rdnsMinTLDLen, rdnsMaxLabelLen)
	}
	for i := range len(tld) {
		if !isASCIIAlpha(tld[i]) {
			return fmt.Errorf("rdns %q top-level label %q must contain only ASCII letters", rdns, tld)
		}
	}
	return nil
}

func isASCIIAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isASCIIAlphaNum(c byte) bool {
	return isASCIIAlpha(c) || (c >= '0' && c <= '9')
}
