---
page_title: "API Coverage - Terraform Provider for Netcup"
subcategory: ""
description: |-
  Complete mapping of netcup CloudDNS REST API, SCP REST API, and SCP OAuth 2.0 / OIDC endpoints to Terraform Provider for Netcup resources, data sources, ephemeral resources, actions, and list resources.
---

# API Coverage

This guide maps every REST and OAuth 2.0 / OIDC endpoint used by the Terraform Provider for Netcup to its corresponding resource, data source, ephemeral resource, action, or list resource.

---

## Summary

| API | Base URL (Default) | Resources | Data Sources | Ephemeral Resources | Functions | Actions | List Resources |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| **CloudDNS REST API** | `https://api.netcup.com` | 2 | 4 | — | — | — | 1 |
| **SCP REST API** | `https://www.servercontrolpanel.de/scp-core` | 15 | 38 | — | — | 1 | 8 |
| **SCP OAuth 2.0 / OIDC** | `https://www.servercontrolpanel.de/realms/scp` | — | — | 1 | — | — | — |
| **Local Helper** | — | — | — | — | 1 (`provider::netcup::ip_version`) | — | — |

---

## List Resources

`terraform query` uses these endpoints to find existing objects for [bulk import](bulk-import.md).

| Endpoint | Method | Provider Object | Type | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `/v1/domain/{domainId}/dns/revision/{revisionId}/record` | `GET` | [`netcup_clouddns_record`](../list-resources/clouddns_record.md) | List resource | Records in the active revision. |
| `/api/v1/servers` | `GET` | [`netcup_scp_server`](../list-resources/scp_server.md) | List resource | Filters `name` and `q`. |
| `/api/v1/servers/{serverId}/snapshots` | `GET` | [`netcup_scp_server_snapshot`](../list-resources/scp_server_snapshot.md) | List resource | Snapshots of one server. |
| `/api/v1/servers/{serverId}/interfaces` | `GET` | [`netcup_scp_server_interface_firewall`](../list-resources/scp_server_interface_firewall.md) | List resource | One firewall configuration per interface. |
| `/api/v1/users/{userId}/firewall-policies` | `GET` | [`netcup_scp_user_firewall_policy`](../list-resources/scp_user_firewall_policy.md) | List resource | Filter `q`. |
| `/api/v1/users/{userId}/ssh-keys` | `GET` | [`netcup_scp_user_ssh_key`](../list-resources/scp_user_ssh_key.md) | List resource | SSH keys of one user. |
| `/api/v1/users/{userId}/vlans` | `GET` | [`netcup_scp_user_vlan`](../list-resources/scp_user_vlan.md) | List resource | VLANs of one user. |
| `/api/v1/users/{userId}/failoverips/v4` | `GET` | [`netcup_scp_failover_ip_v4`](../list-resources/scp_failover_ip_v4.md) | List resource | IPv4 failover IPs of one user. |
| `/api/v1/users/{userId}/failoverips/v6` | `GET` | [`netcup_scp_failover_ip_v6`](../list-resources/scp_failover_ip_v6.md) | List resource | IPv6 failover IPs of one user. |

---

## CloudDNS REST API

Base URL: `https://api.netcup.com` (override with `clouddns_base_url` / `NETCUP_CLOUDDNS_BASE_URL`).

| Endpoint | Method | Provider Object | Type | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `/v1/domain` | `GET` | [`netcup_clouddns_domains`](../data-sources/clouddns_domains.md) | Data source | Paginated list of domains visible to the API key. |
| `/v1/domain` | `GET` | [`netcup_clouddns_domain`](../data-sources/clouddns_domain.md) | Data source | Looks up one domain with the `fqdn` query parameter; also confirms by `domainId` that a domain is gone. |
| `/v1/dns/recordType` | `GET` | [`netcup_clouddns_record_types`](../data-sources/clouddns_record_types.md) | Data source | DNS record types reported by CloudDNS. |
| `/v1/domain/{domainId}/dns/revision` | `GET` | [`netcup_clouddns_records`](../data-sources/clouddns_records.md), [`netcup_clouddns_record`](../resources/clouddns_record.md) | Data source / internal | Lists zone revisions to locate the active/latest revision. |
| `/v1/domain/{domainId}/dns/revision/{revisionId}/record` | `GET` | [`netcup_clouddns_records`](../data-sources/clouddns_records.md), [`netcup_clouddns_record`](../resources/clouddns_record.md) | Data source / resource read | Lists records in a specific revision. |
| `/v1/domain/{domainId}/changeset` | `POST` | [`netcup_clouddns_record`](../resources/clouddns_record.md) | Resource create / update / delete | Atomic changeset with `autoCommit: true` and `strict: true`. |
| `/v1/domain/{domainId}/acme/challenge` | `POST` | [`netcup_clouddns_acme_challenge`](../resources/clouddns_acme_challenge.md) | Resource create | Publishes one DNS-01 challenge. |
| `/v1/domain/{domainId}/acme/challenge/{scope}/{value}` | `GET`, `DELETE` | [`netcup_clouddns_acme_challenge`](../resources/clouddns_acme_challenge.md) | Resource read / delete | Challenges are immutable; changes force replacement. |

Reads are retried on transport errors, HTTP `429` and `5xx` (honouring `Retry-After`); writes are never retried. Record changes are serialized per domain within one Terraform run.

### Deliberately Uncovered CloudDNS Endpoints

The provider commits atomic changesets to the active revision, so it does not manage draft revisions.

| Endpoint | Method | Notes |
| :--- | :--- | :--- |
| `/v1/domain/{domainId}/dns/revision` | `POST` | Draft revision create. |
| `/v1/domain/{domainId}/dns/revision/{revisionId}` | `GET`, `DELETE` | Single revision read and draft revision delete. |
| `/v1/domain/{domainId}/dns/revision/{revisionId}/changeset` | `POST` | Draft revision changeset. |
| `/v1/domain/{domainId}/dns/revision/{revisionId}/commit` | `POST` | Draft revision commit. |
| `/v1/domain/{domainId}/dns/revision/{revisionId}/record` | `POST` | Draft record create. |
| `/v1/domain/{domainId}/dns/revision/{revisionId}/record/{recordId}` | `GET`, `DELETE` | Single record read and draft record delete. |
| `/v1/domain/{domainId}/acme/challenge` | `GET` | Challenge list; the resource reads its own challenge directly. |
| `/v1/openapi.json` | `GET` | API specification. |

---

## SCP OAuth 2.0 / OIDC

Realm base URL: `https://www.servercontrolpanel.de/realms/scp/protocol/openid-connect/`.

| Endpoint | Method | Provider Object / Flow | Notes |
| :--- | :--- | :--- | :--- |
| `/protocol/openid-connect/token` | `POST` | [`netcup_scp_access_token`](../ephemeral-resources/scp_access_token.md) | Exchanges `refresh_token` (`client_id=scp`, `grant_type=refresh_token`) for a short-lived access token without storing it in state. |
| `/protocol/openid-connect/token` | `POST` | Provider automatic refresh (`scp_refresh_token`) | Automatically refreshes the access token on HTTP `401 Unauthorized` responses. |

See the [SCP Authentication Guide](scp-authentication.md) for the full device-code login flow, token lifetime, and revocation endpoints.

---

## SCP REST API

Base URL: `https://www.servercontrolpanel.de/scp-core` (override with `scp_base_url` / `NETCUP_SCP_BASE_URL`).

Asynchronous operations returning HTTP `202 Accepted` with a task payload are automatically polled via `GET /api/v1/tasks/{uuid}` until completion.

### Servers

| Endpoint | Method | Provider Object | Type | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `/api/v1/servers` | `GET` | [`netcup_scp_servers`](../data-sources/scp_servers.md) | Data source | Supports `firewall_policy_id`, `ip`, `limit`, `name`, `offset`, `q`, `sort` query parameters. |
| `/api/v1/servers/{serverId}` | `GET` | [`netcup_scp_server`](../data-sources/scp_server.md) | Data source | Supports `load_server_live_info`. Exposes `export_count`, `server_live_info.backup_time`, and `server_live_info.vsock`. |
| `/api/v1/servers/{serverId}` | `GET`, `PATCH` | [`netcup_scp_server`](../resources/scp_server.md) | Resource | Read and in-place patch updates for server configuration (including `vsock` while powered off and write-only `root_password_wo` / `root_password_wo_version` via `ServerSetRootPasswordPatch`). |
| `/api/v1/servers/{serverId}/logs` | `GET` | [`netcup_scp_server_logs`](../data-sources/scp_server_logs.md) | Data source | Server event logs. |
| `/api/v1/servers/{serverId}/metrics/cpu` | `GET` | [`netcup_scp_server_metrics`](../data-sources/scp_server_metrics.md) | Data source | Set `metric = "cpu"`. |
| `/api/v1/servers/{serverId}/metrics/disk` | `GET` | [`netcup_scp_server_metrics`](../data-sources/scp_server_metrics.md) | Data source | Set `metric = "disk"`. |
| `/api/v1/servers/{serverId}/metrics/network` | `GET` | [`netcup_scp_server_metrics`](../data-sources/scp_server_metrics.md) | Data source | Set `metric = "network"`. |
| `/api/v1/servers/{serverId}/metrics/network/packet` | `GET` | [`netcup_scp_server_metrics`](../data-sources/scp_server_metrics.md) | Data source | Set `metric = "network_packet"`. |
| `/api/v1/servers/{serverId}/disks` | `GET` | [`netcup_scp_server_disks`](../data-sources/scp_server_disks.md) | Data source | List server disks. |
| `/api/v1/servers/{serverId}/disks/{diskName}` | `GET` | [`netcup_scp_server_disk`](../data-sources/scp_server_disk.md) | Data source | Inspect a single disk. |
| `/api/v1/servers/{serverId}/disks/supported-drivers` | `GET` | [`netcup_scp_server_disk_supported_drivers`](../data-sources/scp_server_disk_supported_drivers.md) | Data source | Supported disk drivers for a server. |
| `/api/v1/servers/{serverId}/gpu-driver` | `GET` | [`netcup_scp_server_gpu_driver`](../data-sources/scp_server_gpu_driver.md) | Data source | GPU driver info for a server. |
| `/api/v1/servers/{serverId}/guest-agent` | `GET` | [`netcup_scp_server_guest_agent`](../data-sources/scp_server_guest_agent.md) | Data source | Guest agent configuration. |
| `/api/v1/servers/{serverId}/guest-agent/status` | `GET` | [`netcup_scp_server_guest_agent_status`](../data-sources/scp_server_guest_agent_status.md) | Data source | Guest agent runtime status. |
| `/api/v1/servers/{serverId}/imageflavours` | `GET` | [`netcup_scp_server_imageflavours`](../data-sources/scp_server_imageflavours.md) | Data source | Available OS image flavours. |
| `/api/v1/servers/{serverId}/iso` | `GET` | [`netcup_scp_server_iso`](../data-sources/scp_server_iso.md) | Data source | Currently mounted ISO. |
| `/api/v1/servers/{serverId}/isoimages` | `GET` | [`netcup_scp_server_isoimages`](../data-sources/scp_server_isoimages.md) | Data source | Available ISO images. |
| `/api/v1/servers/{serverId}/rescuesystem` | `GET` | [`netcup_scp_server_rescuesystem`](../data-sources/scp_server_rescuesystem.md) | Data source | Rescue system status. |

### Snapshots

| Endpoint | Method | Provider Object | Type | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `/api/v1/servers/{serverId}/snapshots` | `GET` | [`netcup_scp_server_snapshots`](../data-sources/scp_server_snapshots.md) | Data source | List snapshots for a server. |
| `/api/v1/servers/{serverId}/snapshots/{name}` | `GET` | [`netcup_scp_server_snapshot`](../data-sources/scp_server_snapshot.md) | Data source | Inspect a single snapshot. |
| `/api/v1/servers/{serverId}/snapshots` | `POST` | [`netcup_scp_server_snapshot`](../resources/scp_server_snapshot.md) | Resource create | Reads back snapshot state after creation. |
| `/api/v1/servers/{serverId}/snapshots/{name}` | `GET`, `DELETE` | [`netcup_scp_server_snapshot`](../resources/scp_server_snapshot.md) | Resource read / delete | Snapshots are immutable; changes force replacement. |

### Networking, Interfaces, Firewalls, rDNS, VLANs & Failover IPs

| Endpoint | Method | Provider Object | Type | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `/api/v1/servers/{serverId}/interfaces` | `GET` | [`netcup_scp_server_interfaces`](../data-sources/scp_server_interfaces.md) | Data source | Supports `load_rdns`. |
| `/api/v1/servers/{serverId}/interfaces/{mac}` | `GET` | [`netcup_scp_server_interface`](../data-sources/scp_server_interface.md) | Data source | Inspect one network interface. |
| `/api/v1/servers/{serverId}/interfaces` | `POST` | [`netcup_scp_server_interface`](../resources/scp_server_interface.md) | Resource create | Creates a VLAN network interface and returns its MAC address. |
| `/api/v1/servers/{serverId}/interfaces/{mac}` | `GET`, `PUT`, `DELETE` | [`netcup_scp_server_interface`](../resources/scp_server_interface.md) | Resource read / update / delete | Updates network driver in place. |
| `/api/v1/servers/{serverId}/interfaces/{mac}/firewall` | `GET`, `PUT` | [`netcup_scp_server_interface_firewall`](../resources/scp_server_interface_firewall.md) | Resource | Delete disables the firewall (`active = false`) and clears attached policies. |
| `/api/v1/rdns/ipv4/{ip}` | `GET` | [`netcup_scp_rdns_ipv4`](../data-sources/scp_rdns_ipv4.md) | Data source | Read IPv4 rDNS entry. |
| `/api/v1/rdns/ipv6/{ip}` | `GET` | [`netcup_scp_rdns_ipv6`](../data-sources/scp_rdns_ipv6.md) | Data source | Read IPv6 rDNS entry. |
| `/api/v1/rdns/{ip_version}` | `POST` | [`netcup_scp_rdns`](../resources/scp_rdns.md) | Resource create / update | `ip_version` is `ipv4` or `ipv6` (use `provider::netcup::ip_version`). |
| `/api/v1/rdns/{ip_version}/{ip}` | `GET`, `DELETE` | [`netcup_scp_rdns`](../resources/scp_rdns.md) | Resource read / delete | Manage reverse DNS entry lifecycle. |
| `/api/v1/vlans/{vlanId}` | `GET` | [`netcup_scp_vlan`](../data-sources/scp_vlan.md) | Data source | Inspect a VLAN by ID. |
| `/api/v1/users/{userId}/vlans` | `GET` | [`netcup_scp_user_vlans`](../data-sources/scp_user_vlans.md) | Data source | List user VLANs. |
| `/api/v1/users/{userId}/vlans/{vlanId}` | `GET` | [`netcup_scp_user_vlan`](../data-sources/scp_user_vlan.md) | Data source | Inspect a single user VLAN. |
| `/api/v1/users/{userId}/vlans/{vlanId}` | `GET`, `PUT` | [`netcup_scp_user_vlan`](../resources/scp_user_vlan.md) | Resource | Update-only (renames an existing VLAN; cannot create or delete). |
| `/api/v1/users/{userId}/failoverips/v4` | `GET` | [`netcup_scp_user_failoverips_v4`](../data-sources/scp_user_failoverips_v4.md) | Data source | List IPv4 failover IPs (supports `ip`, `limit`, `offset`, and `server_id`). |
| `/api/v1/users/{userId}/failoverips/v4/{failoverIpId}` | `PATCH` | [`netcup_scp_failover_ip_v4`](../resources/scp_failover_ip_v4.md) | Resource | Routes an existing IPv4 failover IP to `server_id` (update-only). Reads from list endpoint. |
| `/api/v1/users/{userId}/failoverips/v6` | `GET` | [`netcup_scp_user_failoverips_v6`](../data-sources/scp_user_failoverips_v6.md) | Data source | List IPv6 failover IPs (supports `ip`, `limit`, `offset`, and `server_id`). |
| `/api/v1/users/{userId}/failoverips/v6/{failoverIpId}` | `PATCH` | [`netcup_scp_failover_ip_v6`](../resources/scp_failover_ip_v6.md) | Resource | Routes an existing IPv6 failover IP to `server_id` (update-only). Reads from list endpoint. |

### User Account, Firewall Policies, SSH Keys, Custom Images & ISOs

| Endpoint | Method | Provider Object | Type | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `/api/v1/users/{userId}` | `GET` | [`netcup_scp_user`](../data-sources/scp_user.md) | Data source | Inspect user account details (`passwordless_mode`). |
| `/api/v1/users/{userId}` | `GET`, `PUT` | [`netcup_scp_user`](../resources/scp_user.md) | Resource | Update-only (cannot create or delete user accounts). |
| `/api/v1/users/{userId}/logs` | `GET` | [`netcup_scp_user_logs`](../data-sources/scp_user_logs.md) | Data source | User audit logs. |
| `/api/v1/users/{userId}/firewall-policies` | `GET` | [`netcup_scp_user_firewall_policies`](../data-sources/scp_user_firewall_policies.md) | Data source | List user firewall policies. |
| `/api/v1/users/{userId}/firewall-policies/{id}` | `GET` | [`netcup_scp_user_firewall_policy`](../data-sources/scp_user_firewall_policy.md) | Data source | Inspect one firewall policy. |
| `/api/v1/users/{userId}/firewall-policies` | `POST` | [`netcup_scp_user_firewall_policy`](../resources/scp_user_firewall_policy.md) | Resource create | Create a firewall policy. |
| `/api/v1/users/{userId}/firewall-policies/{id}` | `GET`, `PUT`, `DELETE` | [`netcup_scp_user_firewall_policy`](../resources/scp_user_firewall_policy.md) | Resource read / update / delete | Reads back policy after update to populate computed rule fields. |
| `/api/v1/users/{userId}/ssh-keys` | `GET` | [`netcup_scp_user_ssh_keys`](../data-sources/scp_user_ssh_keys.md) | Data source | List user SSH keys. |
| `/api/v1/users/{userId}/ssh-keys` | `GET`, `POST` | [`netcup_scp_user_ssh_key`](../resources/scp_user_ssh_key.md) | Resource create / read | Reads back from list endpoint. |
| `/api/v1/users/{userId}/ssh-keys/{id}` | `DELETE` | [`netcup_scp_user_ssh_key`](../resources/scp_user_ssh_key.md) | Resource delete | SSH keys are immutable; changes force replacement. |
| `/api/v1/users/{userId}/images` | `GET` | [`netcup_scp_user_images`](../data-sources/scp_user_images.md) | Data source | List custom user disk images (includes object `type`). |
| `/api/v1/users/{userId}/images/{key}` | `GET` | [`netcup_scp_user_image`](../data-sources/scp_user_image.md) | Data source | Inspect a custom user disk image (`presigned_url` and `headers` are sensitive). |
| `/api/v1/users/{userId}/images/{key}` | `POST`, `DELETE` | [`netcup_scp_user_image_upload`](../resources/scp_user_image_upload.md) | Resource create / delete | Prepare multipart or single-part image upload (`presigned_url` is sensitive) and delete custom image. |
| `/api/v1/users/{userId}/images/{key}/{uploadId}` | `PUT` | [`netcup_scp_user_image_upload`](../resources/scp_user_image_upload.md) | Resource update / create | Complete multipart custom image upload with `completed_parts`. |
| `/api/v1/users/{userId}/images/{key}/{uploadId}/parts/{partNumber}` | `GET` | [`netcup_scp_user_image_part`](../data-sources/scp_user_image_part.md) | Data source | Get a presigned upload URL for a single multipart image upload part. |
| `/api/v1/users/{userId}/isos` | `GET` | [`netcup_scp_user_isos`](../data-sources/scp_user_isos.md) | Data source | List custom user ISO files (includes object `type`). |
| `/api/v1/users/{userId}/isos/{key}` | `GET` | [`netcup_scp_user_iso`](../data-sources/scp_user_iso.md) | Data source | Inspect a custom user ISO file (`presigned_url` and `headers` are sensitive). |
| `/api/v1/users/{userId}/isos/{key}` | `POST`, `DELETE` | [`netcup_scp_user_iso_upload`](../resources/scp_user_iso_upload.md) | Resource create / delete | Prepare multipart or single-part ISO upload (`presigned_url` is sensitive) and delete custom ISO. |
| `/api/v1/users/{userId}/isos/{key}/{uploadId}` | `PUT` | [`netcup_scp_user_iso_upload`](../resources/scp_user_iso_upload.md) | Resource update / create | Complete multipart custom ISO upload with `completed_parts`. |
| `/api/v1/users/{userId}/isos/{key}/{uploadId}/parts/{partNumber}` | `GET` | [`netcup_scp_user_iso_part`](../data-sources/scp_user_iso_part.md) | Data source | Get a presigned upload URL for a single multipart ISO upload part. |

### Tasks

| Endpoint | Method | Provider Object | Type | Notes |
| :--- | :--- | :--- | :--- | :--- |
| `/api/v1/tasks` | `GET` | [`netcup_scp_tasks`](../data-sources/scp_tasks.md) | Data source | List background tasks (check `state` for `ROLLBACK`). |
| `/api/v1/tasks/{uuid}` | `GET` | [`netcup_scp_task`](../data-sources/scp_task.md) | Data source | Inspect a background task (also used internally to poll HTTP `202` operations). Check `state` for `ROLLBACK`. |
| `/api/v1/tasks/{uuid}:cancel` | `PUT` | [`netcup_scp_task_action`](../resources/scp_task_action.md) | Resource action | Action name: `cancel`. |

### Uncovered Utility Endpoints

| Endpoint | Method | Notes |
| :--- | :--- | :--- |
| `/api/v1/encryption-keys` | `GET` | Unused utility endpoint returning JWKS public keys for encrypting sensitive request fields as compact JWEs. |
| `/api/v1/openapi` | `GET` | OpenAPI document of the API itself; used only by the provider's own drift check. |
| `/api/v1/openapi/mcp` | `POST` | Unused MCP OpenAPI utility endpoint. |
| `/api/ping` | `GET` | Health check without any data to expose. |
| `/api/v1/maintenance` | `GET` | Deprecated by netcup; the data source was [removed in v3.0.0](#removed-in-v300). |

---

## One-Off Action Mappings

### `netcup_scp_server_action`

All actions supported by [`netcup_scp_server_action`](../resources/scp_server_action.md). The [`netcup_scp_server_action` action](../actions/scp_server_action.md) (Terraform >= 1.14) supports the same values. Wherever a `body` is listed, the resource also accepts the write-only `body_wo`:

| `action` Value | Method | Endpoint | Required `arguments` / `body` |
| :--- | :--- | :--- | :--- |
| `start` | `PATCH` | `/api/v1/servers/{serverId}` | Body `{"state":"ON"}`; optional `arguments.state_option` (`stateOption` query parameter). |
| `stop` | `PATCH` | `/api/v1/servers/{serverId}` | Body `{"state":"OFF"}`; default `stateOption=POWEROFF` (override via `arguments.state_option`). |
| `reset` | `PATCH` | `/api/v1/servers/{serverId}` | Body `{"state":"ON"}`; default `stateOption=RESET` (override via `arguments.state_option`). |
| `powercycle` | `PATCH` | `/api/v1/servers/{serverId}` | Body `{"state":"ON"}`; default `stateOption=POWERCYCLE` (override via `arguments.state_option`). |
| `suspend` | `PATCH` | `/api/v1/servers/{serverId}` | Body `{"state":"SUSPENDED"}`; optional `arguments.state_option`. |
| `rescue_activate` | `POST` | `/api/v1/servers/{serverId}/rescuesystem` | No body. |
| `rescue_deactivate` | `DELETE` | `/api/v1/servers/{serverId}/rescuesystem` | No body. |
| `iso_attach` | `POST` | `/api/v1/servers/{serverId}/iso` | JSON request `body` required. |
| `iso_detach` | `DELETE` | `/api/v1/servers/{serverId}/iso` | No body. |
| `snapshot_create` | `POST` | `/api/v1/servers/{serverId}/snapshots` | JSON request `body` required. |
| `snapshot_revert` | `POST` | `/api/v1/servers/{serverId}/snapshots/{snapshot_name}/revert` | `arguments.snapshot_name` required. |
| `snapshot_export` | `POST` | `/api/v1/servers/{serverId}/snapshots/{snapshot_name}/export` | `arguments.snapshot_name` required. |
| `snapshot_delete` | `DELETE` | `/api/v1/servers/{serverId}/snapshots/{snapshot_name}` | `arguments.snapshot_name` required. |
| `snapshot_dryrun` | `POST` | `/api/v1/servers/{serverId}/snapshots:dryrun` | JSON request `body` required. |
| `disk_format` | `POST` | `/api/v1/servers/{serverId}/disks/{disk_name}:format` | `arguments.disk_name` required. |
| `disk_driver_update` | `PATCH` | `/api/v1/servers/{serverId}/disks` | `arguments.driver` (or driver value in `body`) required. |
| `image_setup` | `POST` | `/api/v1/servers/{serverId}/image` | JSON request `body` required. |
| `user_image_setup` | `POST` | `/api/v1/servers/{serverId}/user-image` | JSON request `body` required. |
| `storage_optimize` | `POST` | `/api/v1/servers/{serverId}/storageoptimization` | Empty `{}` or JSON request `body`. |
| `firewall_reapply` | `POST` | `/api/v1/servers/{serverId}/interfaces/{mac}/firewall:reapply` | `arguments.mac` required. |
| `firewall_restore` | `POST` | `/api/v1/servers/{serverId}/interfaces/{mac}/firewall:restore-copied-policies` | `arguments.mac` required. |

### `netcup_scp_task_action`

All actions supported by [`netcup_scp_task_action`](../resources/scp_task_action.md):

| `action` Value | Method | Endpoint | Required Attributes |
| :--- | :--- | :--- | :--- |
| `cancel` | `PUT` | `/api/v1/tasks/{uuid}:cancel` | `task_uuid` |

---

## Removed in v3.0.0

The following deprecated SCP endpoints and attributes were removed in `v3.0.0`:

- **`netcup_scp_maintenance` data source** (`GET /api/v1/maintenance`) — Netcup is removing the underlying SCP endpoint by **31.12.2026** with no replacement.
- **`netcup_scp_server` data source `snapshot_count`** — replaced by `export_count` (scheduled for removal by Netcup by **31.12.2026**).
- **`netcup_scp_task` and `netcup_scp_tasks` data sources `on_rollback`** — removed from the SCP `TaskInfo` and `TaskInfoMinimal` schemas; check `state == "ROLLBACK"` instead.
- **`netcup_scp_user` resource and data source `secure_mode`** — removed from the SCP `User` and `UserSave` schemas; use `passwordless_mode` instead.

---

## Related Guides

- [Getting Started](getting-started.md) — end-to-end Terraform and OpenTofu examples.
- [SCP Authentication Guide](scp-authentication.md) — OAuth 2.0 / OIDC device-code flow and token management.
- [Migrating from Legacy DNS to CloudDNS](migrating-to-clouddns.md) — migrating from CCP DNS to the CloudDNS REST API.
