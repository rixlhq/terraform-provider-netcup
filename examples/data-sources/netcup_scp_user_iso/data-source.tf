# Retrieve download information and a presigned URL for a user ISO.
data "netcup_scp_user_iso" "example" {
  user_id = 12345
  key     = "custom-installer.iso"
}

output "iso_filename" {
  value = data.netcup_scp_user_iso.example.filename
}

output "iso_presigned_url" {
  value     = data.netcup_scp_user_iso.example.presigned_url
  sensitive = true
}

output "iso_url_validity_hours" {
  value = data.netcup_scp_user_iso.example.presigned_url_validity_duration_in_hours
}
