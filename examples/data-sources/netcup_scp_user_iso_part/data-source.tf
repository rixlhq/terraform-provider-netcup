# Get a presigned upload URL for a single part of a multipart user ISO upload.
data "netcup_scp_user_iso_part" "example" {
  user_id     = 12345
  key         = "custom-installer.iso"
  upload_id   = "upload-1234567890"
  part_number = 1
}

output "iso_part_upload_url" {
  value     = data.netcup_scp_user_iso_part.example.url
  sensitive = true
}
