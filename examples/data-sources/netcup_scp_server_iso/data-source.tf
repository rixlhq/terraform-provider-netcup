# Read the ISO currently attached to a server.
data "netcup_scp_server_iso" "example" {
  server_id = 12345
}

output "iso_attached" {
  value = data.netcup_scp_server_iso.example.iso_attached
}

output "attached_iso" {
  value = data.netcup_scp_server_iso.example.iso
}
