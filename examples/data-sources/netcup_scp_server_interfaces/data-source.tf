# List all network interfaces and their IP addresses for a server.
data "netcup_scp_server_interfaces" "example" {
  server_id = 12345
  load_rdns = true
}

output "interface_macs" {
  value = [for iface in data.netcup_scp_server_interfaces.example.scp_server_interfaces : iface.mac]
}
