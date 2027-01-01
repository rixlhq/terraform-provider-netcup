---
page_title: "SCP Authentication Guide - Terraform Provider for Netcup"
subcategory: ""
description: |-
  How to authenticate against the netcup Server Control Panel (SCP) REST API using the OAuth 2.0 / OIDC device-code flow, refresh tokens, environment variables, and ephemeral resources.
---

# SCP Authentication Guide

The [netcup Server Control Panel (SCP) REST API](https://www.netcup.com/en/helpcenter/documentation/server/rest-api) uses **OAuth 2.0 / OpenID Connect (OIDC)** hosted by Keycloak at:

```text
https://www.servercontrolpanel.de/realms/scp/protocol/openid-connect/
```

Because SCP accounts may require multi-factor authentication (2FA), tokens are obtained using the **OAuth 2.0 Device Authorization Grant** (device-code flow) with the public client ID `scp`.

> [!NOTE]
> CloudDNS uses a separate bearer API key (`clouddns_api_key` / `NETCUP_CLOUDDNS_API_KEY`) generated in the Customer Control Panel under **Master Data > API > API Keys**. See the [CloudDNS Migration Guide](migrating-to-clouddns.md) for details.

---

## Access Tokens vs. Offline Refresh Tokens

| Token Type | Scope Required | Lifetime | Purpose |
| :--- | :--- | :--- | :--- |
| **Access token** (`access_token`) | `openid` | Short-lived (minutes) | Sent as `Authorization: Bearer <token>` on each SCP REST API request. |
| **Offline refresh token** (`refresh_token`) | `offline_access openid` | Valid while used at least once every **30 days** | Exchanged for new short-lived access tokens without re-running the browser login. |

> [!IMPORTANT]
> **30-day inactivity expiration:** An offline refresh token remains valid indefinitely as long as it is used at least once every 30 days. If it goes unused for 30 consecutive days, it expires and you must repeat the device-code flow.

Treat both tokens as secrets. Never commit them to version control.

---

## Step-by-Step OAuth 2.0 Device-Code Flow

### 1. Request a device code

Send a `POST` request to the device authorization endpoint with `client_id=scp` and `scope=offline_access openid`:

```shell
curl -sS -X POST 'https://www.servercontrolpanel.de/realms/scp/protocol/openid-connect/auth/device' \
  -d 'client_id=scp' \
  -d 'scope=offline_access openid' | jq .
```

Example response:

```json
{
  "device_code": "gmRhmhcxhwAzkoEqiMEg_...",
  "user_code": "WDJB-MJHT",
  "verification_uri": "https://www.servercontrolpanel.de/realms/scp/protocol/openid-connect/auth",
  "verification_uri_complete": "https://www.servercontrolpanel.de/realms/scp/protocol/openid-connect/auth?user_code=WDJB-MJHT",
  "expires_in": 600,
  "interval": 5
}
```

### 2. Approve the login in your browser

1. Open `verification_uri_complete` in a web browser (or visit `verification_uri` and enter `user_code`).
2. Sign in to your netcup SCP account (including 2FA, if enabled).
3. Approve the device access request before `expires_in` seconds elapse.

### 3. Exchange the device code for tokens

After approving in the browser, exchange `device_code` at the token endpoint:

```shell
curl -sS -X POST 'https://www.servercontrolpanel.de/realms/scp/protocol/openid-connect/token' \
  -d 'grant_type=urn:ietf:params:oauth:grant-type:device_code' \
  -d 'client_id=scp' \
  -d 'device_code=<your-device-code>' | jq .
```

Save the returned `refresh_token` securely in your secret manager or CI/CD secrets store. You can also use the returned `access_token` for immediate one-off runs.

---

## Configuring the Provider

### Option A: Environment variables (recommended)

The provider reads SCP configuration from these environment variables when the corresponding provider attributes are unset or empty:

| Environment Variable | Provider Attribute | Description |
| :--- | :--- | :--- |
| `NETCUP_SCP_ACCESS_TOKEN` | `scp_access_token` | Short-lived Bearer access token for the SCP REST API. |
| `NETCUP_SCP_REFRESH_TOKEN` | `scp_refresh_token` | Offline refresh token used to obtain or refresh access tokens automatically. |
| `NETCUP_SCP_BASE_URL` | `scp_base_url` | Optional override for the SCP REST API base URL (default: `https://www.servercontrolpanel.de/scp-core`). |
| `NETCUP_SCP_TASK_TIMEOUT` | `scp_task_timeout` | How long to wait for an asynchronous SCP task, such as `45m` (default: `30m`). |

Export your offline refresh token (and optionally an initial access token):

```shell
export NETCUP_SCP_REFRESH_TOKEN="your-offline-refresh-token"
# Optional: supply an initial access token to avoid a refresh on the first API call
export NETCUP_SCP_ACCESS_TOKEN="your-short-lived-access-token"
```

With environment variables set, the `provider` block can stay empty:

```hcl
provider "netcup" {}
```

#### Automatic token refresh

Whenever `scp_refresh_token` (or `NETCUP_SCP_REFRESH_TOKEN`) is configured, the provider automatically handles expired or missing access tokens:

1. If an SCP REST API request returns HTTP `401 Unauthorized`, the provider exchanges the refresh token at `https://www.servercontrolpanel.de/realms/scp/protocol/openid-connect/token` using `client_id=scp` and `grant_type=refresh_token`.
2. Token rotation is serialized across concurrent requests so multiple resources share a single refresh.
3. If the token endpoint returns a new `refresh_token`, the provider updates it in memory for subsequent refreshes within the same run.
4. The original request is automatically retried with the new access token.

> [!TIP]
> If you only set `NETCUP_SCP_REFRESH_TOKEN` without `NETCUP_SCP_ACCESS_TOKEN`, the provider transparently refreshes on the first HTTP `401` response and proceeds with the fresh access token.

### Option B: Ephemeral `netcup_scp_access_token` resource (Terraform / OpenTofu >= 1.10)

For maximum security, use the [`netcup_scp_access_token`](../ephemeral-resources/scp_access_token.md) ephemeral resource. Ephemeral values are never persisted to Terraform state or plan files:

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

The ephemeral resource accepts optional `client_id` (defaults to `scp`) and `token_url` (defaults to `https://www.servercontrolpanel.de/realms/scp/protocol/openid-connect/token`) attributes, and exposes `access_token`, `expires_in`, and `token_type`.

> [!NOTE]
> When using the ephemeral resource to pass only `scp_access_token` into the provider block, the provider does not hold the refresh token for mid-run rotation. For long-running applies that may outlive a single short-lived access token, also pass `scp_refresh_token` (or set `NETCUP_SCP_REFRESH_TOKEN`).

---

## Manually Refreshing a Token

To fetch a fresh access token from a shell script or CI job:

```shell
curl -sS -X POST 'https://www.servercontrolpanel.de/realms/scp/protocol/openid-connect/token' \
  -d 'client_id=scp' \
  -d 'grant_type=refresh_token' \
  -d "refresh_token=${NETCUP_SCP_REFRESH_TOKEN}" | jq -r '.access_token'
```

---

## Revoking a Refresh Token

If a token is compromised or no longer needed, revoke it immediately using either the revocation endpoint or the Keycloak Account Console.

### Using `curl`

```shell
curl -sS -X POST 'https://www.servercontrolpanel.de/realms/scp/protocol/openid-connect/revoke' \
  -d 'client_id=scp' \
  -d 'token_type_hint=refresh_token' \
  -d "token=${NETCUP_SCP_REFRESH_TOKEN}"
```

A successful revocation returns HTTP `200 OK` with an empty body.

### Using the SCP Account Console

Open the [netcup SCP Account Console](https://www.servercontrolpanel.de/realms/scp/account), sign in, and revoke any active offline sessions or device grants under your account's session management settings.

---

## Related Guides

- [Getting Started](getting-started.md) — end-to-end Terraform and OpenTofu examples.
- [API Coverage](api-coverage.md) — complete mapping of SCP, CloudDNS, and OAuth 2.0 endpoints to provider resources.
- [Migrating from Legacy DNS to CloudDNS](migrating-to-clouddns.md) — switching from legacy CCP DNS to CloudDNS REST API.
