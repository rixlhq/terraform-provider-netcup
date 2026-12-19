# Look up a firewall policy for a user.
data "netcup_scp_user_firewall_policy" "example" {
  user_id = 12345
}

output "firewall_policy_id" {
  value = data.netcup_scp_user_firewall_policy.example.id
}

output "firewall_policy_name" {
  value = data.netcup_scp_user_firewall_policy.example.name
}
