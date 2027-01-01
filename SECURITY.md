# Security Policy

## Supported versions

Security fixes are released for the latest major version. Please upgrade before reporting a problem in an older one.

## Reporting a vulnerability

Please do not open a public issue for a security problem. Use [private vulnerability reporting](https://github.com/rixlhq/terraform-provider-netcup/security/advisories/new) instead, and include:

- the provider version and the Terraform or OpenTofu version,
- a minimal configuration that shows the problem,
- what an attacker could do with it.

Remove API keys, tokens, and passwords from configurations and logs before sending them.

Vulnerabilities in the netcup APIs or panels themselves are best reported to [netcup](https://www.netcup.com/) directly.

## Handling credentials

- Prefer environment variables or the `netcup_scp_access_token` ephemeral resource over credentials in configuration files.
- Use the write-only attributes (`*_wo`) for passwords. Terraform never stores their values, while regular sensitive attributes are still readable in the state.
- Treat the Terraform state as a secret, and keep it in an encrypted backend with restricted access.
