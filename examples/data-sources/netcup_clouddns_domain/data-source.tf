data "netcup_clouddns_domain" "example" {
  fqdn = "example.com"
}

output "clouddns_domain_id" {
  value = data.netcup_clouddns_domain.example.id
}
