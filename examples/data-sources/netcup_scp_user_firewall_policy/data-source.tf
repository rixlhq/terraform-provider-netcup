# Look up a single firewall policy of a user by its ID.
data "netcup_scp_user_firewall_policy" "example" {
  user_id = 12345
  id      = 67890
}

output "firewall_policy_id" {
  value = data.netcup_scp_user_firewall_policy.example.id
}

output "firewall_policy_name" {
  value = data.netcup_scp_user_firewall_policy.example.name
}
