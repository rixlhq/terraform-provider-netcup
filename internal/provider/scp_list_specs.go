package provider

import "github.com/hashicorp/terraform-plugin-framework/list"

var scpListParentDescriptions = map[string]string{
	attrServerID: "ID of the server whose objects to list.",
	attrUserID:   "ID of the SCP user whose objects to list.",
}

// scpListResources returns the SCP resources that can be discovered. rDNS
// entries have no list endpoint. Server interfaces are left out on purpose:
// the API does not say which of them are VLAN interfaces, and importing a
// public interface would plan to replace it.
func scpListResources() []func() list.ListResource {
	return append(scpServerListResources(), scpUserListResources()...)
}

func scpServerListResources() []func() list.ListResource {
	return []func() list.ListResource{
		newSCPListResource(scpListSpec{
			managed:     NewScpServerResource,
			description: "Lists the servers of the SCP account, to import them in bulk.",
			path:        "/api/v1/servers",
			itemAttr:    attrServerID, itemKey: "id", nameKeys: []string{"nickname", "hostname", "name"},
			paged: true,
			filters: map[string]string{
				"name": "Only list servers with this name.",
				"q":    "Only list servers whose name, nickname, or IPv4 address contains this text, ignoring case.",
			},
		}),
		newSCPListResource(scpListSpec{
			managed:     NewScpServerSnapshotResource,
			description: "Lists the snapshots of a server, to import them in bulk.",
			path:        "/api/v1/servers/{server_id}/snapshots",
			parent:      attrServerID, itemAttr: "name", itemKey: "name",
		}),
		newSCPListResource(scpListSpec{
			managed:     NewScpServerInterfaceFirewallResource,
			description: "Lists the firewall configuration of every network interface of a server, to import them in bulk.",
			path:        "/api/v1/servers/{server_id}/interfaces",
			parent:      attrServerID, itemAttr: "mac", itemKey: "mac",
		}),
	}
}

func scpUserListResources() []func() list.ListResource {
	return []func() list.ListResource{
		newSCPListResource(scpListSpec{
			managed:     NewScpUserFirewallPolicyResource,
			description: "Lists the firewall policies of a user, to import them in bulk.",
			path:        "/api/v1/users/{user_id}/firewall-policies",
			parent:      attrUserID, itemAttr: "id", itemKey: "id", nameKeys: []string{"name"},
			paged:   true,
			filters: map[string]string{"q": "Only list firewall policies whose name or description contains this text."},
		}),
		newSCPListResource(scpListSpec{
			managed:     NewScpUserSshKeyResource,
			description: "Lists the SSH keys of a user, to import them in bulk.",
			path:        "/api/v1/users/{user_id}/ssh-keys",
			parent:      attrUserID, itemAttr: "id", itemKey: "id", nameKeys: []string{"name"},
		}),
		newSCPListResource(scpListSpec{
			managed:     NewScpUserVlanResource,
			description: "Lists the VLANs of a user, to import them in bulk.",
			path:        "/api/v1/users/{user_id}/vlans",
			parent:      attrUserID, itemAttr: attrVlanID, itemKey: "vlanId", nameKeys: []string{"name"},
		}),
		newSCPListResource(scpListSpec{
			managed:     NewScpFailoverIpV4Resource,
			description: "Lists the IPv4 failover IPs of a user, to import them in bulk.",
			path:        "/api/v1/users/{user_id}/failoverips/v4",
			parent:      attrUserID, itemAttr: attrFailoverIPID, itemKey: "id", nameKeys: []string{"ip"},
			paged: true,
		}),
		newSCPListResource(scpListSpec{
			managed:     NewScpFailoverIpV6Resource,
			description: "Lists the IPv6 failover IPs of a user, to import them in bulk.",
			path:        "/api/v1/users/{user_id}/failoverips/v6",
			parent:      attrUserID, itemAttr: attrFailoverIPID, itemKey: "id", nameKeys: []string{"networkPrefix"},
			paged: true,
		}),
	}
}
