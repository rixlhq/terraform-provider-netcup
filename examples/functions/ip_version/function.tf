# Provider-defined functions require Terraform 1.8 or newer.
terraform {
  required_version = ">= 1.8"

  required_providers {
    netcup = {
      source  = "rixlhq/netcup"
      version = "~> 2.0"
    }
  }
}

resource "netcup_scp_rdns" "example_v4" {
  ip_version = provider::netcup::ip_version("192.0.2.10")
  ip         = "192.0.2.10"
  rdns       = "host.example.com"
}

resource "netcup_scp_rdns" "example_v6" {
  ip_version = provider::netcup::ip_version("2001:db8::10")
  ip         = "2001:db8::10"
  rdns       = "host.example.com"
}
