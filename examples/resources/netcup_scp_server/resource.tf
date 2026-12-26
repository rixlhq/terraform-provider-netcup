resource "netcup_scp_server" "example" {
  server_id = 12345

  hostname = "srv.example.com"
  nickname = "My Server"

  autostart = true
  uefi      = false

  bootorder = ["HDD", "CDROM", "NETWORK"]

  os_optimization = "LINUX"
  keyboard_layout = "de"

  cpu_topology = {
    socket_count           = 1
    cores_per_socket_count = 2
  }

  # Optional: write-only root password (requires Terraform / OpenTofu >= 1.11).
  # Never stored in Terraform state; increment root_password_wo_version to rotate.
  # root_password_wo         = var.root_password
  # root_password_wo_version = 1
}
