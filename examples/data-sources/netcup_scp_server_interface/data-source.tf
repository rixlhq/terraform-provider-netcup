# Read a single network interface and its IP addresses, including rDNS entries.
data "netcup_scp_server_interface" "example" {
  server_id = 12345
  mac       = "00:50:56:00:00:01"
  load_rdns = true
}

output "interface_driver" {
  value = data.netcup_scp_server_interface.example.driver
}

output "interface_ipv4_addresses" {
  value = [for addr in data.netcup_scp_server_interface.example.ipv4addresses : addr.ip]
}
