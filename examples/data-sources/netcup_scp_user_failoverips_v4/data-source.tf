# List failover IPv4 addresses belonging to a user.
# Optionally filter by server_id or ip.
data "netcup_scp_user_failoverips_v4" "example" {
  user_id = 12345
  # server_id = 67890
  # ip        = "192.0.2.10"
}

output "failover_ipv4_addresses" {
  value = [for ip in data.netcup_scp_user_failoverips_v4.example.scp_user_failoverips_v4 : "${ip.ip}/${ip.cidr_suffix}"]
}
