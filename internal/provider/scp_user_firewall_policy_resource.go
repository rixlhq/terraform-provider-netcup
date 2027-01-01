package provider

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var scpUserFirewallPolicyRulesAttributes = map[string]schema.Attribute{
	"action": schema.StringAttribute{
		Required:    true,
		Description: "Firewall action. ACCEPT or DROP.",
		Validators: []validator.String{
			stringvalidator.OneOf("ACCEPT", "DROP"),
		},
	},
	"description": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Rule description.",
		Validators: []validator.String{
			scpMaxLenValidator(),
		},
	},
	"destination_ports": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Destination port, port range (e.g. 1024-65535), or comma-separated list thereof.",
		Validators: []validator.String{
			scpPortRangeValidator(),
		},
	},
	"destinations": schema.SetAttribute{
		ElementType: types.StringType,
		Optional:    true,
		Computed:    true,
		Description: "Destination CIDRs/addresses. Unordered, matching the SCP API.",
	},
	"direction": schema.StringAttribute{
		Required:    true,
		Description: "Rule direction. INGRESS or EGRESS.",
		Validators: []validator.String{
			stringvalidator.OneOf("INGRESS", "EGRESS"),
		},
	},
	"number_of_effective_rules": schema.Int64Attribute{
		Optional:    true,
		Computed:    true,
		Description: "Number of effective rules generated from this rule.",
	},
	"protocol": schema.StringAttribute{
		Required:    true,
		Description: "Protocol. TCP, UDP, ICMP or ICMPv6.",
		Validators: []validator.String{
			stringvalidator.OneOf("TCP", "UDP", "ICMP", "ICMPv6"),
		},
	},
	"source_ports": schema.StringAttribute{
		Optional:    true,
		Computed:    true,
		Description: "Source port, port range (e.g. 1024-65535), or comma-separated list thereof.",
		Validators: []validator.String{
			scpPortRangeValidator(),
		},
	},
	"sources": schema.SetAttribute{
		ElementType: types.StringType,
		Optional:    true,
		Computed:    true,
		Description: "Source CIDRs/addresses. Unordered, matching the SCP API.",
	},
}

var scpUserFirewallPolicySchema = schema.Schema{
	Description: "Manages a firewall policy in the netcup SCP account. Rules are evaluated in list order; sources and destinations within each rule are unordered sets.",
	Attributes: map[string]schema.Attribute{
		"description": schema.StringAttribute{
			Optional:    true,
			Computed:    true,
			Description: "Policy description.",
			Validators: []validator.String{
				scpMaxLenValidator(),
			},
		},
		"id": schema.Int64Attribute{
			Computed:    true,
			Description: "SCP firewall policy id.",
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.UseStateForUnknown(),
			},
		},
		"name": schema.StringAttribute{
			Required:    true,
			Description: "Policy name.",
			Validators:  scpNonBlankValidators(scpMaxStringLen),
		},
		"rules": schema.ListNestedAttribute{
			Optional: true,
			Computed: true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: scpUserFirewallPolicyRulesAttributes,
			},
			Description: "Firewall rules, evaluated in order.",
		},
		attrUserID: schema.Int64Attribute{
			Required:    true,
			Description: "Id of the SCP user account that owns the policy.",
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.RequiresReplace(),
			},
		},
	},
}

var scpUserFirewallPolicySpec = scpCrudResourceSpec{
	typeName:      "scp_user_firewall_policy",
	createPath:    "/api/v1/users/{user_id}/firewall-policies",
	readPath:      "/api/v1/users/{user_id}/firewall-policies/{id}",
	updatePath:    "/api/v1/users/{user_id}/firewall-policies/{id}",
	deletePath:    "/api/v1/users/{user_id}/firewall-policies/{id}",
	createMethod:  "POST",
	readMethod:    "GET",
	updateMethod:  "PUT",
	deleteMethod:  methodDelete,
	responseRoot:  "firewallPolicy",
	pathParams:    []string{attrUserID, "id"},
	bodyExclude:   []string{attrUserID, "id"},
	importIDAttrs: []string{attrUserID, "id"},
	// The update endpoint returns a 202 task whose result only carries the id,
	// not the full resource, so a read-back is required to populate the rule
	// fields (e.g. number_of_effective_rules) that are Optional+Computed and
	// therefore plan as unknown. Without it the state is returned with unknown
	// values and Terraform rejects it after apply.
	updateReadsBack: true,
}

// NewScpUserFirewallPolicyResource returns a resource that manages netcup SCP
// firewall policies for a user account.
func NewScpUserFirewallPolicyResource() resource.Resource {
	return &scpCrudResource{
		schema: scpUserFirewallPolicySchema,
		spec:   scpUserFirewallPolicySpec,
	}
}
