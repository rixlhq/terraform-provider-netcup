# List all VLANs belonging to a user.
# Optionally set server_id to filter by an attached server.
data "netcup_scp_user_vlans" "example" {
  user_id = 12345
  # server_id = 67890
}

output "user_vlan_ids" {
  value = [for vlan in data.netcup_scp_user_vlans.example.scp_user_vlans : vlan.vlan_id]
}

output "user_vlan_names" {
  value = [for vlan in data.netcup_scp_user_vlans.example.scp_user_vlans : vlan.name]
}
