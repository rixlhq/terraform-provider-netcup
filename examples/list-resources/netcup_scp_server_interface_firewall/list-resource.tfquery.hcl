# Find the firewall configuration of every interface of a server.
list "netcup_scp_server_interface_firewall" "all" {
  provider = netcup

  config {
    server_id = 12345
  }
}
