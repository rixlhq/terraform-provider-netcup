# Check the rescue system status for a server.
data "netcup_scp_server_rescuesystem" "example" {
  server_id = 12345
}

output "rescue_system_active" {
  value = data.netcup_scp_server_rescuesystem.example.active
}

output "rescue_system_password" {
  value     = data.netcup_scp_server_rescuesystem.example.password
  sensitive = true
}
