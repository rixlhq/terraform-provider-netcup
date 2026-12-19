# Read scheduled system maintenance information.
# Note: netcup has deprecated the underlying endpoint and plans to remove it by 31.12.2026.
data "netcup_scp_maintenance" "example" {}

output "maintenance_window" {
  value = {
    start_at  = data.netcup_scp_maintenance.example.start_at
    finish_at = data.netcup_scp_maintenance.example.finish_at
  }
}
