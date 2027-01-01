# Find all firewall policies of a user.
list "netcup_scp_user_firewall_policy" "all" {
  provider = netcup

  config {
    user_id = 12345
  }
}
