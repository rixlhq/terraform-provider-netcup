# Retrieve download information and a presigned URL for a user image.
data "netcup_scp_user_image" "example" {
  user_id = 12345
  key     = "custom-ubuntu-24.04.qcow2"
}

output "image_filename" {
  value = data.netcup_scp_user_image.example.filename
}

output "image_presigned_url" {
  value     = data.netcup_scp_user_image.example.presigned_url
  sensitive = true
}

output "image_url_validity_hours" {
  value = data.netcup_scp_user_image.example.presigned_url_validity_duration_in_hours
}
