---
page_title: "Bulk Import - Terraform Provider for Netcup"
subcategory: ""
description: |-
  Find existing netcup servers, firewall policies, SSH keys, DNS records, and more with terraform query, and generate their import blocks and configuration.
---

# Bulk Import

With **Terraform >= 1.14**, `terraform query` finds the objects that already exist in your netcup account and writes the `import` and `resource` blocks for them. OpenTofu does not support this; write [`import` blocks](#import-by-identity) by hand there.

## 1. Describe What to Find

Put `list` blocks in a file that ends in `.tfquery.hcl`, next to your provider configuration:

```hcl
# import.tfquery.hcl
list "netcup_scp_server" "all" {
  provider = netcup
}

list "netcup_scp_user_firewall_policy" "all" {
  provider = netcup

  config {
    user_id = 12345
  }
}

list "netcup_clouddns_record" "example_com" {
  provider = netcup
  limit    = 1000

  config {
    domain_id = 67890
  }
}
```

Terraform returns at most 100 results per `list` block unless you set `limit`.

| List resource | `config` arguments |
| :--- | :--- |
| [`netcup_clouddns_record`](../list-resources/clouddns_record.md) | `domain_id` |
| [`netcup_scp_server`](../list-resources/scp_server.md) | optional filters `name` and `q` |
| [`netcup_scp_server_snapshot`](../list-resources/scp_server_snapshot.md) | `server_id` |
| [`netcup_scp_server_interface_firewall`](../list-resources/scp_server_interface_firewall.md) | `server_id` |
| [`netcup_scp_user_firewall_policy`](../list-resources/scp_user_firewall_policy.md) | `user_id`, optional filter `q` |
| [`netcup_scp_user_ssh_key`](../list-resources/scp_user_ssh_key.md) | `user_id` |
| [`netcup_scp_user_vlan`](../list-resources/scp_user_vlan.md) | `user_id` |
| [`netcup_scp_failover_ip_v4`](../list-resources/scp_failover_ip_v4.md) | `user_id` |
| [`netcup_scp_failover_ip_v6`](../list-resources/scp_failover_ip_v6.md) | `user_id` |

## 2. Generate the Configuration

```shell
terraform query                                      # only show what is found
terraform query -generate-config-out=imported.tf     # also write import and resource blocks
```

Review `imported.tf` before you continue:

- Delete the blocks of objects that you do not want to manage with Terraform.
- Remove arguments that you do not want to control. For `netcup_scp_server`, for example, keeping `state` means that Terraform turns the server back on after someone shuts it down.

## 3. Import

```shell
terraform plan     # expect only imports, no changes
terraform apply
```

Afterwards you can delete the `import` blocks and the `.tfquery.hcl` file.

## What Cannot Be Listed

- **Some DNS records:** records that netcup manages itself, records without an explicit TTL, and types that `netcup_clouddns_record` does not support, such as `SOA`.
- **`netcup_scp_server_interface`:** the API does not tell VLAN interfaces, which this resource manages, from public ones.
- **`netcup_scp_rdns`:** the API has no endpoint that lists reverse DNS entries.

## Import by Identity

Every resource that supports import can also be imported one at a time by its identity instead of an import ID (**Terraform >= 1.12**). The resource pages list the identity attributes.

```hcl
import {
  to = netcup_clouddns_record.www
  identity = {
    domain_id = 12345
    name      = "www"
    type      = "A"
    rdata     = "192.0.2.10"
  }
}
```

DNS records whose name contains a slash, such as `0/25` in an RFC 2317 delegation, need this form or `domain_id/record_identifier`, because the slash also separates the parts of an import ID.
