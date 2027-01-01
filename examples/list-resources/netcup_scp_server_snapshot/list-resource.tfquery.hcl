# Find all snapshots of a server.
list "netcup_scp_server_snapshot" "all" {
  provider = netcup

  config {
    server_id = 12345
  }
}
