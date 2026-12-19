# List SSH keys configured for a user.
data "netcup_scp_user_ssh_keys" "example" {
  user_id = 12345
}

output "ssh_key_names" {
  value = [for key in data.netcup_scp_user_ssh_keys.example.scp_user_ssh_keys : key.name]
}
