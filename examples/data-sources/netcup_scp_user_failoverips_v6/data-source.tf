# List failover IPv6 prefixes belonging to a user.
# Optionally filter by server_id or ip.
data "netcup_scp_user_failoverips_v6" "example" {
  user_id = 12345
  # server_id = 67890
  # ip        = "2001:db8::"
}

output "failover_ipv6_prefixes" {
  value = [for ip in data.netcup_scp_user_failoverips_v6.example.scp_user_failoverips_v6 : "${ip.network_prefix}/${ip.network_prefix_length}"]
}
