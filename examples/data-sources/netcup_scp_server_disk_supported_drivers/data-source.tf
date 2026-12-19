# List the storage drivers supported by a server.
data "netcup_scp_server_disk_supported_drivers" "example" {
  server_id = 12345
}

output "supported_storage_drivers" {
  value = data.netcup_scp_server_disk_supported_drivers.example.scp_server_disk_supported_drivers
}
