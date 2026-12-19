# Look up a VLAN by its ID.
data "netcup_scp_vlan" "example" {
  vlan_id = 12345
}

output "vlan_name" {
  value = data.netcup_scp_vlan.example.name
}

output "vlan_site" {
  value = data.netcup_scp_vlan.example.site.city
}

output "vlan_speed_mbit" {
  value = data.netcup_scp_vlan.example.bandwidth_class.speed_in_mbit
}
