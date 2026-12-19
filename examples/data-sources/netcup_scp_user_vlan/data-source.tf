# Look up a specific VLAN belonging to a user.
data "netcup_scp_user_vlan" "example" {
  user_id = 12345
  vlan_id = 67890
}

output "user_vlan_name" {
  value = data.netcup_scp_user_vlan.example.name
}

output "user_vlan_bandwidth" {
  value = data.netcup_scp_user_vlan.example.bandwidth_class.name
}
