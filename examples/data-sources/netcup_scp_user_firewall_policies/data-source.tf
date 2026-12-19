# List firewall policies belonging to a user.
# Optionally paginate with limit/offset or search by name/description with q.
data "netcup_scp_user_firewall_policies" "example" {
  user_id = 12345
  limit   = 25
  offset  = 0
  # q       = "web"
}

output "firewall_policy_names" {
  value = [for policy in data.netcup_scp_user_firewall_policies.example.scp_user_firewall_policies : policy.name]
}
