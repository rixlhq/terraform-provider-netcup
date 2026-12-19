# Check whether the QEMU guest agent is available on a server.
data "netcup_scp_server_guest_agent_status" "example" {
  server_id = 12345
}

output "guest_agent_available" {
  value = data.netcup_scp_server_guest_agent_status.example.available
}
