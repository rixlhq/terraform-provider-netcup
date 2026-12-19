# Look up the reverse DNS record for an IPv6 address.
data "netcup_scp_rdns_ipv6" "example" {
  ip = "2001:db8::10"
}

output "rdns_ipv6" {
  value = data.netcup_scp_rdns_ipv6.example.rdns
}
