# Read recent audit and action logs for a server.
data "netcup_scp_server_logs" "example" {
  server_id = 12345
  limit     = 20
  offset    = 0
}

output "server_logs" {
  value = [
    for entry in data.netcup_scp_server_logs.example.scp_server_logs :
    "${entry.date} [${entry.type}] ${entry.message}"
  ]
}
