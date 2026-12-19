# Read status and details for a single SCP task by UUID.
data "netcup_scp_task" "example" {
  uuid = "00000000-0000-0000-0000-000000000000"
}

output "task_state" {
  value = data.netcup_scp_task.example.state
}

output "task_progress_percent" {
  value = try(data.netcup_scp_task.example.task_progress.progress_in_percent, null)
}
