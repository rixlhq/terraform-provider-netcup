# Step 1: Initiate a multipart upload for a custom user ISO.
# Upload parts out-of-band using data.netcup_scp_user_iso_part.
resource "netcup_scp_user_iso_upload" "example" {
  user_id   = 12345
  key       = "custom-installer.iso"
  multipart = true

  # Step 2: Uncomment after uploading all parts to finalize the ISO.
  # completed_parts = [
  #   {
  #     part_number = 1
  #     etag        = "\"0123456789abcdef\""
  #   },
  # ]
}
