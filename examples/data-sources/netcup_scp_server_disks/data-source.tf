# List all disks attached to a server.
data "netcup_scp_server_disks" "example" {
  server_id = 12345
}

output "server_disks" {
  value = {
    for disk in data.netcup_scp_server_disks.example.scp_server_disks :
    disk.name => {
      capacity_mib   = disk.capacity_in_mi_b
      storage_driver = disk.storage_driver
    }
  }
}
