# List recent SCP tasks filtered by server and state.
data "netcup_scp_tasks" "example" {
  server_id = 12345
  state     = "FINISHED"
  limit     = 10
}

output "task_summaries" {
  value = [
    for task in data.netcup_scp_tasks.example.scp_tasks :
    "${task.uuid}: ${task.name} (${task.state})"
  ]
}
