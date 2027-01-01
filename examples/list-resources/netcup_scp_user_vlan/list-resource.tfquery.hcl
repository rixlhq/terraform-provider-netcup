# Find all VLANs of a user.
list "netcup_scp_user_vlan" "all" {
  provider = netcup

  config {
    user_id = 12345
  }
}
