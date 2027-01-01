# Find all servers of the account.
list "netcup_scp_server" "all" {
  provider = netcup
}

# Find servers by name, nickname, or IPv4 address, including their settings.
list "netcup_scp_server" "web" {
  provider         = netcup
  include_resource = true

  config {
    q = "web"
  }
}
