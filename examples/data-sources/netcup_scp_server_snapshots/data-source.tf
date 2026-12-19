# List all snapshots for a server.
data "netcup_scp_server_snapshots" "example" {
  server_id = 12345
}

output "snapshot_names" {
  value = [for snap in data.netcup_scp_server_snapshots.example.scp_server_snapshots : snap.name]
}
