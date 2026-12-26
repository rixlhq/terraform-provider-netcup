# Step 1: Initiate a multipart upload for a custom user disk image.
# Upload parts out-of-band using data.netcup_scp_user_image_part.
resource "netcup_scp_user_image_upload" "example" {
  user_id   = 12345
  key       = "custom-ubuntu-24.04.qcow2"
  multipart = true

  # Step 2: Uncomment after uploading all parts to finalize the image.
  # completed_parts = [
  #   {
  #     part_number = 1
  #     etag        = "\"0123456789abcdef\""
  #   },
  # ]
}
