# Read metadata for a named server snapshot.
data "netcup_scp_server_snapshot" "example" {
  server_id = 12345
  name      = "before-upgrade"
}

output "snapshot_uuid" {
  value = data.netcup_scp_server_snapshot.example.uuid
}

output "snapshot_state" {
  value = data.netcup_scp_server_snapshot.example.state
}
