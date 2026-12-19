# Fetch QEMU guest agent data for a server.
data "netcup_scp_server_guest_agent" "example" {
  server_id = 12345
}

output "guest_agent_available" {
  value = data.netcup_scp_server_guest_agent.example.guest_agent_available
}
