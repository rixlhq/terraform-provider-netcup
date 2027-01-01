# Requires Terraform >= 1.14.
# Run on demand without changing any resource:
#   terraform apply -invoke=action.netcup_scp_server_action.restart
action "netcup_scp_server_action" "restart" {
  config {
    server_id = 12345
    action    = "reset"
  }
}

action "netcup_scp_server_action" "snapshot" {
  config {
    server_id = 12345
    action    = "snapshot_create"
    body = jsonencode({
      name   = "before-config-change"
      online = true
    })
  }
}

# Or run it automatically around changes to another object.
resource "terraform_data" "config_version" {
  input = "2"

  lifecycle {
    action_trigger {
      events  = [before_update]
      actions = [action.netcup_scp_server_action.snapshot]
    }
  }
}
