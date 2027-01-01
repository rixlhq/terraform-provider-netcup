# Find the records of a domain. Terraform returns 100 results unless limit is set.
list "netcup_clouddns_record" "all" {
  provider = netcup
  limit    = 1000

  config {
    domain_id = 12345
  }
}
