# Generate a presigned download URL for the server's GPU driver, if available.
data "netcup_scp_server_gpu_driver" "example" {
  server_id = 12345
}

output "gpu_driver_filename" {
  value = data.netcup_scp_server_gpu_driver.example.filename
}

output "gpu_driver_download_url" {
  value     = data.netcup_scp_server_gpu_driver.example.presigned_url
  sensitive = true
}
