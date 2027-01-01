variable "acme_challenge_value" {
  type        = string
  description = "DNS-01 key authorization digest supplied by your ACME client."
}

data "netcup_clouddns_domain" "example" {
  fqdn = "example.com"
}

# Publishes the challenge for www.example.com.
resource "netcup_clouddns_acme_challenge" "www" {
  domain_id = data.netcup_clouddns_domain.example.id
  scope     = "www"
  value     = var.acme_challenge_value
}
