# Look up the reverse DNS record for an IPv4 address.
data "netcup_scp_rdns_ipv4" "example" {
  ip = "192.0.2.10"
}

output "rdns_ipv4" {
  value = data.netcup_scp_rdns_ipv4.example.rdns
}
