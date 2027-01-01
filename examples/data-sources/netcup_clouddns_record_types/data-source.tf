data "netcup_clouddns_record_types" "all" {}

output "clouddns_record_types" {
  value = data.netcup_clouddns_record_types.all.record_types
}
