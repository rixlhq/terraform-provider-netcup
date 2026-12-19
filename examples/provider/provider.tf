terraform {
  required_providers {
    netcup = {
      source  = "rixlhq/netcup"
      version = "~> 2.0"
    }
  }
}

provider "netcup" {
  # CloudDNS bearer API key (CCP Master Data > API > API Keys).
  # Can also be set via NETCUP_CLOUDDNS_API_KEY.
  clouddns_api_key = var.netcup_clouddns_api_key

  # SCP OAuth bearer access token and optional refresh token.
  # Can also be set via NETCUP_SCP_ACCESS_TOKEN and NETCUP_SCP_REFRESH_TOKEN.
  # On Terraform >= 1.10, consider using ephemeral "netcup_scp_access_token".
  scp_access_token  = var.netcup_scp_access_token
  scp_refresh_token = var.netcup_scp_refresh_token
}
