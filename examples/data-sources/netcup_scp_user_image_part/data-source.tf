# Get a presigned upload URL for a single part of a multipart user image upload.
data "netcup_scp_user_image_part" "example" {
  user_id     = 12345
  key         = "custom-ubuntu-24.04.qcow2"
  upload_id   = "upload-1234567890"
  part_number = 1
}

output "image_part_upload_url" {
  value     = data.netcup_scp_user_image_part.example.url
  sensitive = true
}
