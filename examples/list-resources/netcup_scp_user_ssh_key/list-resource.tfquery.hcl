# Find all SSH keys of a user.
list "netcup_scp_user_ssh_key" "all" {
  provider = netcup

  config {
    user_id = 12345
  }
}
