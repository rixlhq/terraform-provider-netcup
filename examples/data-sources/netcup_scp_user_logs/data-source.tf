# List recent audit log entries for a user.
# Optionally paginate results with limit and offset.
data "netcup_scp_user_logs" "example" {
  user_id = 12345
  limit   = 25
  offset  = 0
}

output "user_log_messages" {
  value = [for log in data.netcup_scp_user_logs.example.scp_user_logs : "${log.date} [${log.type}] ${log.message}"]
}
