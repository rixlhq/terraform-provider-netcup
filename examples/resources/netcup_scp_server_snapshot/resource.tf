# Online snapshot captures the running server without a disk selector.
resource "netcup_scp_server_snapshot" "online" {
  server_id       = 12345
  name            = "terraform-online-snapshot"
  description     = "Managed by Terraform"
  online_snapshot = true
}

# Offline snapshot requires disk_name and restarts the server during creation.
resource "netcup_scp_server_snapshot" "offline" {
  server_id       = 12345
  name            = "terraform-offline-snapshot"
  description     = "Managed by Terraform"
  disk_name       = "vda"
  online_snapshot = false
}
