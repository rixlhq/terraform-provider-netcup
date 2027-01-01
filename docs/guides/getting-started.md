---
page_title: "Getting Started - Terraform Provider for Netcup"
subcategory: ""
description: |-
  End-to-end getting started guide for managing netcup CloudDNS records, VPS / Root Servers, SSH keys, firewall policies, and reverse DNS with Terraform or OpenTofu.
---

# Getting Started

This guide walks through configuring the Terraform Provider for Netcup and managing a common set of resources across both the **CloudDNS REST API** and the **SCP REST API** using **Terraform** or **OpenTofu**.

---

## Prerequisites

- **Terraform** >= 1.0 (or **OpenTofu** >= 1.6)
  - >= 1.8 is required for provider-defined functions (`provider::netcup::ip_version`)
  - >= 1.10 is required for ephemeral resources (`ephemeral "netcup_scp_access_token"`)
  - Terraform >= 1.14 is required for actions and [bulk import](bulk-import.md)
- A **CloudDNS API key** from **CCP > Master Data > API > API Keys** (for DNS resources).
- An **SCP offline refresh token** (and/or short-lived access token) obtained via the [SCP Authentication Guide](scp-authentication.md) (for server, firewall, SSH key, and rDNS resources).
- Your numeric **SCP `user_id`** (visible in the SCP URL / account settings).

---

## 1. Configure the Provider

Create a `versions.tf` file:

```hcl
terraform {
  required_version = ">= 1.10"

  required_providers {
    netcup = {
      source  = "rixlhq/netcup"
      version = "~> 3.0"
    }
  }
}
```

Export your credentials via environment variables so secrets stay out of configuration files:

```shell
export NETCUP_CLOUDDNS_API_KEY="your-64-character-clouddns-key"
export NETCUP_SCP_REFRESH_TOKEN="your-offline-refresh-token"
```

With environment variables set, your `provider` block can stay minimal:

```hcl
provider "netcup" {}
```

### Alternative: Ephemeral SCP Access Token (Terraform / OpenTofu >= 1.10)

If you prefer exchanging your refresh token via an ephemeral resource so the resulting access token is never stored in state or plan files:

```hcl
variable "netcup_scp_refresh_token" {
  type      = string
  sensitive = true
}

ephemeral "netcup_scp_access_token" "scp" {
  refresh_token = var.netcup_scp_refresh_token
}

provider "netcup" {
  scp_access_token = ephemeral.netcup_scp_access_token.scp.access_token
}
```

> [!TIP]
> See the [SCP Authentication Guide](scp-authentication.md) for the complete OAuth 2.0 device-code flow, token expiration rules, and revocation instructions.

---

## 2. Look Up a Server

Use `data.netcup_scp_servers` to list servers (optionally filtering by `name`, `ip`, `q`, or `firewall_policy_id`), then inspect a specific server and its network interfaces with `data.netcup_scp_server` and `data.netcup_scp_server_interfaces`:

```hcl
variable "server_name" {
  type        = string
  description = "Exact SCP server name (e.g. v22024011234567890)."
}

data "netcup_scp_servers" "match" {
  name = var.server_name
}

locals {
  server_id = one(data.netcup_scp_servers.match.scp_servers).id
}

data "netcup_scp_server" "web" {
  server_id = local.server_id
}

data "netcup_scp_server_interfaces" "web" {
  server_id = local.server_id
}

locals {
  primary_ipv4 = data.netcup_scp_server.web.ipv4addresses[0].ip
  primary_mac  = tolist(data.netcup_scp_server_interfaces.web.scp_server_interfaces)[0].mac
}
```

---

## 3. Manage a CloudDNS Record

Look up the numeric `domain_id` from `data.netcup_clouddns_domains`, then create a `netcup_clouddns_record` pointing at your server's IPv4 address:

```hcl
variable "domain_name" {
  type    = string
  default = "example.com"
}

data "netcup_clouddns_domains" "all" {}

locals {
  domain_id = one([
    for d in data.netcup_clouddns_domains.all.domains : d.id
    if d.fqdn == var.domain_name && d.is_dns_managed
  ])
}

resource "netcup_clouddns_record" "web" {
  domain_id = local.domain_id
  name      = "web"
  type      = "A"
  rdata     = local.primary_ipv4
  ttl       = 300
}
```

`netcup_clouddns_record` uses atomic, strict changesets, so all other records in the zone are left untouched.

---

## 4. Upload an SSH Key and Attach a Firewall Policy

Create an SSH key in your SCP user account, define a firewall policy allowing SSH and HTTPS, and attach the policy to the server's primary network interface:

```hcl
variable "scp_user_id" {
  type        = number
  description = "Numeric SCP user ID."
}

resource "netcup_scp_user_ssh_key" "deploy" {
  user_id = var.scp_user_id
  name    = "deploy-key"
  key     = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIExamplePublicKeyReplaceMe deploy@example.com"
}

resource "netcup_scp_user_firewall_policy" "web" {
  user_id     = var.scp_user_id
  name        = "web-ingress"
  description = "Allow SSH and HTTPS ingress"

  rules = [
    {
      action            = "ACCEPT"
      direction         = "INGRESS"
      protocol          = "TCP"
      destination_ports = "22"
      sources           = ["0.0.0.0/0"]
      description       = "SSH"
    },
    {
      action            = "ACCEPT"
      direction         = "INGRESS"
      protocol          = "TCP"
      destination_ports = "443"
      sources           = ["0.0.0.0/0"]
      description       = "HTTPS"
    },
  ]
}

resource "netcup_scp_server_interface_firewall" "web" {
  server_id       = local.server_id
  mac             = local.primary_mac
  active          = true
  user_policy_ids = [netcup_scp_user_firewall_policy.web.id]
}
```

---

## 5. Configure Reverse DNS (rDNS)

Use the `provider::netcup::ip_version` provider function (Terraform / OpenTofu >= 1.8) to automatically derive `"ipv4"` or `"ipv6"` from an IP address:

```hcl
resource "netcup_scp_rdns" "web" {
  ip_version = provider::netcup::ip_version(local.primary_ipv4)
  ip         = local.primary_ipv4
  rdns       = "web.${var.domain_name}"
}
```

---

## 6. Initialize and Apply

Run the standard workflow with either Terraform or OpenTofu:

```shell
# Terraform
terraform init
terraform plan
terraform apply

# OpenTofu
tofu init
tofu plan
tofu apply
```

---

## Next Steps

- [SCP Authentication Guide](scp-authentication.md) — OAuth 2.0 device-code flow, automatic refresh, and revocation.
- [Bulk Import](bulk-import.md) — bring existing netcup objects under Terraform management.
- [API Coverage](api-coverage.md) — full endpoint-to-resource mapping for CloudDNS and SCP.
- [Migrating from Legacy DNS to CloudDNS](migrating-to-clouddns.md) — zero-downtime migration from the deprecated CCP DNS API.
