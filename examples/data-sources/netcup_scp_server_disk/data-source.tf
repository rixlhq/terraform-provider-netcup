# Read details for a specific disk attached to a server.
data "netcup_scp_server_disk" "example" {
  server_id = 12345
  disk_name = "vda"
}

output "disk_capacity_mib" {
  value = data.netcup_scp_server_disk.example.capacity_in_mi_b
}

output "disk_storage_driver" {
  value = data.netcup_scp_server_disk.example.storage_driver
}
