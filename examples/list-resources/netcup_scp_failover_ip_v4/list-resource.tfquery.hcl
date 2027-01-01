# Find all IPv4 failover IPs of a user.
list "netcup_scp_failover_ip_v4" "all" {
  provider = netcup

  config {
    user_id = 12345
  }
}
