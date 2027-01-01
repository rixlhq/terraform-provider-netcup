# Changelog

## [3.1.0](https://github.com/rixlhq/terraform-provider-netcup/compare/v3.0.0...v3.1.0) (2027-01-01)


### Features

* **clouddns:** add domain and record type data sources ([ff92771](https://github.com/rixlhq/terraform-provider-netcup/commit/ff92771104432e7d7f88c0924c39aa89ad294f54))
* **clouddns:** add netcup_clouddns_acme_challenge resource ([173312b](https://github.com/rixlhq/terraform-provider-netcup/commit/173312bebdff3c69d9691aeab11f46876a993a1c))
* **provider:** add list resources for bulk import ([6aa075c](https://github.com/rixlhq/terraform-provider-netcup/commit/6aa075c8d1223d054eee6f2eb17e9a313dd0028f))
* **provider:** support importing by resource identity ([2b0074c](https://github.com/rixlhq/terraform-provider-netcup/commit/2b0074ce958fcc0806088490f327771209887e4d))
* **scp:** add a native Terraform action for server actions ([985f89d](https://github.com/rixlhq/terraform-provider-netcup/commit/985f89d022c08dc3090c9349ec634146f45cc0b1))
* **scp:** add write-only body to netcup_scp_server_action ([6168f9f](https://github.com/rixlhq/terraform-provider-netcup/commit/6168f9f58fb4e778846e23fd28a6ea94755bf33b))
* **scp:** add write-only passwords to netcup_scp_user ([5e9c116](https://github.com/rixlhq/terraform-provider-netcup/commit/5e9c116ab0a78e08f81fc4c3445b021b1cdcfd63))
* **scp:** make the task timeout configurable and report failure reasons ([8bffdab](https://github.com/rixlhq/terraform-provider-netcup/commit/8bffdab9ad5a3a1c63030527a9d045724af1231b))
* **scp:** reject unknown server actions while planning ([0cc1c63](https://github.com/rixlhq/terraform-provider-netcup/commit/0cc1c638ac7571baf604f6f57b33626851189a1f))
* **tools:** detect CloudDNS OpenAPI drift ([f98f779](https://github.com/rixlhq/terraform-provider-netcup/commit/f98f7795df5acf2aabcb53930b5e4b281e45a3e3))


### Bug Fixes

* **clouddns:** allow ACME challenge scopes with several labels ([53ca527](https://github.com/rixlhq/terraform-provider-netcup/commit/53ca5279ee1066c82feaf777b7c0251bd5eafa1e))
* **clouddns:** handle records of a domain that no longer exists ([499851d](https://github.com/rixlhq/terraform-provider-netcup/commit/499851d27a3860404ab871fa5533f3aa890bd497))
* **clouddns:** retry reads and serialize record changes per domain ([1969743](https://github.com/rixlhq/terraform-provider-netcup/commit/1969743d0101c05ec3ff9814f58cedd1fafaac5b))
* **provider:** explain provider settings that are unknown during planning ([333d052](https://github.com/rixlhq/terraform-provider-netcup/commit/333d052d357730a71904a86bc8f1a6a23697c899))
* **scp:** detect changes made outside Terraform ([d5a811d](https://github.com/rixlhq/terraform-provider-netcup/commit/d5a811d0c63b3b429b7f8f8c255739cfb5e6b837))
* **scp:** do not mark public SSH keys as sensitive ([9fd6afa](https://github.com/rixlhq/terraform-provider-netcup/commit/9fd6afa6d7d77e18ef59c3d7a4a412bd2e1f8889))
* **scp:** do not plan to replace an imported snapshot ([eac611f](https://github.com/rixlhq/terraform-provider-netcup/commit/eac611fe54846afa21655b5508f15e4a7a62d77f))
* **scp:** keep attached firewall policies when they are not configured ([3096459](https://github.com/rixlhq/terraform-provider-netcup/commit/3096459607193cd38d39a796f8516f786e597440))
* **scp:** read the server power state as ON, OFF, or SUSPENDED ([2beeb4e](https://github.com/rixlhq/terraform-provider-netcup/commit/2beeb4e067d06404bff2468fd4e969f2b3dd9e22))
* **scp:** return an error instead of panicking without SCP credentials ([8b7178b](https://github.com/rixlhq/terraform-provider-netcup/commit/8b7178b9d49fac471320192bb278166f25b25c3c))
* **scp:** tolerate sparse server interface responses ([37081fb](https://github.com/rixlhq/terraform-provider-netcup/commit/37081fb2ddd24d5246b108b9cb79433fef62670d))

## [3.0.0](https://github.com/rixlhq/terraform-provider-netcup/compare/v2.4.0...v3.0.0) (2026-12-26)


### ⚠ BREAKING CHANGES

* **scp:** Remove deprecated SCP endpoints and attributes ahead of Netcup's 31.12.2026 removals and live OpenAPI schema updates:

### Features

* **scp:** remove deprecated maintenance, snapshot_count, on_rollback, and secure_mode ([8e8e16a](https://github.com/rixlhq/terraform-provider-netcup/commit/8e8e16a4e33264174498330694a4d4cda3ac4681))


### Bug Fixes

* **ephemeral:** harden token exchange HTTP client and URL validation ([8a1104a](https://github.com/rixlhq/terraform-provider-netcup/commit/8a1104a3f8a6f2416073592e2930aa8d17f16177))
* **scpclient:** harden HTTP client, redirects, response caps, and 429 retries ([9b2a8d7](https://github.com/rixlhq/terraform-provider-netcup/commit/9b2a8d712e3ce72f94f969adcd0ff712a343ce0f))
* **scp:** mark rescue password and multipart upload URLs sensitive ([06ea019](https://github.com/rixlhq/terraform-provider-netcup/commit/06ea0191254eaf9b381860e0f7bb9b344027c497))
* **scp:** mark rescue password and multipart upload URLs sensitive ([ada03b4](https://github.com/rixlhq/terraform-provider-netcup/commit/ada03b4774153563dba392778139019526a6e89a))
* **scp:** validate task action, update errors, and handle server 404 ([e29beab](https://github.com/rixlhq/terraform-provider-netcup/commit/e29beab501458d07da0d9d1a8297b507e4271558))

## [2.4.0](https://github.com/rixlhq/terraform-provider-netcup/compare/v2.3.0...v2.4.0) (2026-12-26)


### Features

* **scp:** add limit and offset pagination to failoverips data sources ([0597401](https://github.com/rixlhq/terraform-provider-netcup/commit/0597401284ccf00c06ed214939f885750467a981))
* **scp:** add type attribute to user images and isos data sources ([3c513ea](https://github.com/rixlhq/terraform-provider-netcup/commit/3c513ea6afe15456df4fa17542abb3aa5b794f5a))
* **scp:** add user image and ISO upload/delete resources ([1160af6](https://github.com/rixlhq/terraform-provider-netcup/commit/1160af68018d5c7c0efa6922940dd841bf7c8503))
* **scp:** complete v2.x SCP features, sensitive URLs, and rDNS validation ([25f97c9](https://github.com/rixlhq/terraform-provider-netcup/commit/25f97c9053f2b966113091f9273f2f80b2459783))
* **server:** add write-only root_password_wo and version trigger ([3ee8196](https://github.com/rixlhq/terraform-provider-netcup/commit/3ee8196b197f644a24f16a60dab0b5692a829191))
* **user:** deprecate secure_mode on user resource and data source ([659a60a](https://github.com/rixlhq/terraform-provider-netcup/commit/659a60acdd774a016a48485c5dff8b322e0d22cd))


### Bug Fixes

* **scp:** add missing enum, range, and port validators ([be5e5c2](https://github.com/rixlhq/terraform-provider-netcup/commit/be5e5c263ac9eb0cb38335cf8891f0d2952b2f01))
* **scp:** mark S3DownloadInfos credentials sensitive ([a0e8e3b](https://github.com/rixlhq/terraform-provider-netcup/commit/a0e8e3bdd99d17bd525a741ca4c0807fcd90244b))
* **scp:** validate IPv4/IPv6 addresses and rDNS hostnames ([7386377](https://github.com/rixlhq/terraform-provider-netcup/commit/738637766c1b63fe7568c297f2ecde36dd20ada2))

## [2.3.0](https://github.com/rixlhq/terraform-provider-netcup/compare/v2.2.0...v2.3.0) (2026-12-26)


### Features

* **server:** add export_count, backup_time, and deprecate snapshot_count ([71cdfb9](https://github.com/rixlhq/terraform-provider-netcup/commit/71cdfb9ede899897377326fb873dc8c5c45d747c))
* **server:** add vsock support to server resource and data source ([cabf692](https://github.com/rixlhq/terraform-provider-netcup/commit/cabf69207294d29092d9f43a6f728aedaae8e5e4))
* **tasks:** deprecate on_rollback on task data sources ([ce2ac4b](https://github.com/rixlhq/terraform-provider-netcup/commit/ce2ac4beb9c99ec7b59f23a98da07414287ab514))
* **tools:** add OpenAPI drift checker CLI and SCP baseline ([17abe78](https://github.com/rixlhq/terraform-provider-netcup/commit/17abe7898b79c2819e82646f7427fb4259ea885f))
* **tools:** include cumulative drift fingerprint in reports ([b54ceda](https://github.com/rixlhq/terraform-provider-netcup/commit/b54cedaff6466047676da7ce56ea06c66ea0f22c))


### Bug Fixes

* **scp:** add plan-time schema validators to SCP resources ([2ebfcbe](https://github.com/rixlhq/terraform-provider-netcup/commit/2ebfcbe8dee959b7525281fa407a959ae5ef74ef))
* **scp:** resolve unparam and tparallel lint issues in validators ([5c841c5](https://github.com/rixlhq/terraform-provider-netcup/commit/5c841c527f7467796be6d3cf1f214f2da10e76c0))
* **scp:** tighten pagination limit validator to 1..200 ([c20718e](https://github.com/rixlhq/terraform-provider-netcup/commit/c20718eaa95931f0fdd1183d732537ab642d31b8))
* **server:** read existing server before patching on create ([4e879a4](https://github.com/rixlhq/terraform-provider-netcup/commit/4e879a4b6bf68e417c947596949cf4a087097374))

## [2.2.0](https://github.com/rixlhq/terraform-provider-netcup/compare/v2.1.3...v2.2.0) (2026-12-19)


### Features

* **docs:** add action resource templates documenting no-import behavior ([f5eb670](https://github.com/rixlhq/terraform-provider-netcup/commit/f5eb670cc4f0ae9f23b34474527e8178ad442a7d))
* **docs:** add AGENTS.md and automated docs checks in CI and lefthook ([4eb22b8](https://github.com/rixlhq/terraform-provider-netcup/commit/4eb22b8702d259cc53089de287ec3b08e4fe7572))
* **docs:** add API coverage guide ([35c90da](https://github.com/rixlhq/terraform-provider-netcup/commit/35c90da78ffe6c6209084a1536cefeeb5d428dc7))
* **docs:** add failover IP and firewall policy data source examples ([5d75bfa](https://github.com/rixlhq/terraform-provider-netcup/commit/5d75bfa84f12e2560908195b518973d5706fed4d))
* **docs:** add getting started guide ([5beac18](https://github.com/rixlhq/terraform-provider-netcup/commit/5beac18715229d48d65a7a4bc821c1a474e7a8a4))
* **docs:** add provider overview index template ([9c7fa2e](https://github.com/rixlhq/terraform-provider-netcup/commit/9c7fa2e70e36ed566f1316a6fcb71d94a2cc7563))
* **docs:** add rDNS and VLAN data source examples ([68139fc](https://github.com/rixlhq/terraform-provider-netcup/commit/68139fce90d057dbca655ed1938d614d9732bdf0))
* **docs:** add Registry subcategory generator for generated docs ([d067fac](https://github.com/rixlhq/terraform-provider-netcup/commit/d067facec125b716517bc65904afba3f34b59528))
* **docs:** add SCP authentication guide ([b4f2636](https://github.com/rixlhq/terraform-provider-netcup/commit/b4f2636ffb7779f8e34e5ab5f243d038839a97df))
* **docs:** add server disk data source examples ([e528166](https://github.com/rixlhq/terraform-provider-netcup/commit/e528166049b4970e43976aaf970736c9f4ef2c8d))
* **docs:** add server interface and snapshot data source examples ([36fca58](https://github.com/rixlhq/terraform-provider-netcup/commit/36fca58472bd79371e8084984d4df0b3286c894b))
* **docs:** add server runtime and inspection data source examples ([9825f54](https://github.com/rixlhq/terraform-provider-netcup/commit/9825f5408af9e3f30fa4295016d3be820e325156))
* **docs:** add task and maintenance data source examples ([2dfb249](https://github.com/rixlhq/terraform-provider-netcup/commit/2dfb2490b3f15547a88e49ca4479f271dfc54ff7))
* **docs:** add user image and ISO data source examples ([173f086](https://github.com/rixlhq/terraform-provider-netcup/commit/173f086e3bd55012b50c56add49c1f9afd6cd0e0))
* **docs:** add user logs and SSH keys data source examples ([c4b12f4](https://github.com/rixlhq/terraform-provider-netcup/commit/c4b12f4042dccfc530aff5361db09a34dc8c6ef8))
* **docs:** enhance scp_access_token ephemeral resource template ([ad50906](https://github.com/rixlhq/terraform-provider-netcup/commit/ad5090669f7c8327146b2bffca414974446b1228))
* **docs:** polish README with OpenTofu note and guide links ([43cd7c7](https://github.com/rixlhq/terraform-provider-netcup/commit/43cd7c7b8007ffa2bf8ca958666d9a7c77998465))
* **docs:** regenerate Registry documentation with guides, examples, and subcategories ([2e46127](https://github.com/rixlhq/terraform-provider-netcup/commit/2e461274fc73161970b1706f019da73b84d13a85))
* **docs:** replace Python doc tooling scripts with Go ([3ae4ea7](https://github.com/rixlhq/terraform-provider-netcup/commit/3ae4ea7f1edc1a1c06c860fb674c540e31877bc3))
* **docs:** standardize and polish existing provider and resource examples ([bdb69da](https://github.com/rixlhq/terraform-provider-netcup/commit/bdb69da4be9efd1419aa793c0c028d847a596cbb))


### Bug Fixes

* **docs:** improve CloudDNS migration guide with removed block ([1848a00](https://github.com/rixlhq/terraform-provider-netcup/commit/1848a00e20415c66d233d04cd56ac92037df8c70))
* **docs:** update stale version constraint and fix example bugs ([cf5d3a2](https://github.com/rixlhq/terraform-provider-netcup/commit/cf5d3a2103c150d6675c0383a2d6158e932f4eed))

## [2.1.3](https://github.com/rixlhq/terraform-provider-netcup/compare/v2.1.2...v2.1.3) (2026-12-19)


### Bug Fixes

* **scp:** read back firewall policy after update ([36957d6](https://github.com/rixlhq/terraform-provider-netcup/commit/36957d6e15edb68dd77de72e2a2d981dcc5aa561)), refs [#52](https://github.com/rixlhq/terraform-provider-netcup/issues/52)

## [2.1.2](https://github.com/rixlhq/terraform-provider-netcup/compare/v2.1.1...v2.1.2) (2026-12-19)


### Bug Fixes

* **clouddns:** stop paginating when nextPage does not advance ([97c8c52](https://github.com/rixlhq/terraform-provider-netcup/commit/97c8c52c115ecebf525263f42dae61c1660bfc74)), refs [#50](https://github.com/rixlhq/terraform-provider-netcup/issues/50)

## [2.1.1](https://github.com/rixlhq/terraform-provider-netcup/compare/v2.1.0...v2.1.1) (2026-10-24)


### Bug Fixes

* **scpcommon:** accept an empty array where a map is expected ([45faf03](https://github.com/rixlhq/terraform-provider-netcup/commit/45faf03adbd4c0fc872958310b9402cf6051fd26)), closes [#46](https://github.com/rixlhq/terraform-provider-netcup/issues/46)
* **scpcommon:** accept an empty array where a map is expected (closes [#46](https://github.com/rixlhq/terraform-provider-netcup/issues/46)) ([f208774](https://github.com/rixlhq/terraform-provider-netcup/commit/f208774433b7d8b1f203586149e5979ac06ec148))

## [2.1.0](https://github.com/rixlhq/terraform-provider-netcup/compare/v2.0.0...v2.1.0) (2026-10-18)


### Features

* enhance SCP error details, deprecate maintenance, validate snapshots, and add server backup time & state ([#43](https://github.com/rixlhq/terraform-provider-netcup/issues/43)) ([10802ad](https://github.com/rixlhq/terraform-provider-netcup/commit/10802ad98d9a006ef72aab08c00cdc0123b38b47))

## [2.0.0](https://github.com/rixlhq/terraform-provider-netcup/compare/v1.4.0...v2.0.0) (2026-10-18)


### ⚠ BREAKING CHANGES

* The deprecated legacy CCP DNS API (DomainWebservice JSON API) and its resources/data sources (`netcup_dns_record`, `netcup_dns_zone`, `netcup_dns_records`) have been completely removed. Provider configuration attributes `api_key`, `api_password`, `customer_number`, and `endpoint` are removed. DNS is now managed exclusively via the modern netcup CloudDNS REST API (`clouddns_api_key`). Added composite import support (`domain_id/name/type/rdata`) for `netcup_clouddns_record`.

#### How to Migrate from Legacy DNS to CloudDNS:
1. **Activate CloudDNS in CCP**: In the Netcup Customer Control Panel under Domains > DNS / CloudDNS, activate CloudDNS (existing records are preserved).
2. **Generate CloudDNS API Key**: Generate a 64-character bearer token under CCP > Master Data > API > API Keys, and configure `clouddns_api_key` (or set `NETCUP_CLOUDDNS_API_KEY`).
3. **Update Terraform Resources**: Replace `netcup_dns_record` with `netcup_clouddns_record`.
4. **Import Without Downtime**: Use composite syntax (`domain_id/name/type/rdata`):
   ```shell
   terraform state rm netcup_dns_record.example
   terraform import netcup_clouddns_record.example '12345/www/A/192.0.2.1'
   ```
   Or use declarative `import` blocks in Terraform >= 1.5. See the full [Migration Guide](docs/guides/migrating-to-clouddns.md) for details.

### Features

* remove legacy CCP DNS API and add CloudDNS migration support ([#39](https://github.com/rixlhq/terraform-provider-netcup/issues/39)) ([94fc0a1](https://github.com/rixlhq/terraform-provider-netcup/commit/94fc0a1ce6c1eff9c87b3d5b72c27f69ce3c7a3d))

## [1.4.0](https://github.com/rixlhq/terraform-provider-netcup/compare/v1.3.1...v1.4.0) (2026-10-18)


### Features

* **clouddns:** add dedicated DNS record support ([#34](https://github.com/rixlhq/terraform-provider-netcup/issues/34)) ([e0cc47d](https://github.com/rixlhq/terraform-provider-netcup/commit/e0cc47dfe9c13a6a5dde8371b1631c5f85b3fa7b))


### Bug Fixes

* **ci:** restore go-version-file in workflows and remove README note ([3b57544](https://github.com/rixlhq/terraform-provider-netcup/commit/3b5754409ad22d21214c5ac4adcf083e83f9ae3f))
* **dns:** report missing legacy CCP credentials ([#31](https://github.com/rixlhq/terraform-provider-netcup/issues/31)) ([2a60a8f](https://github.com/rixlhq/terraform-provider-netcup/commit/2a60a8f438d4416b9c69b7e18aa8a4b01628b32e))
* **scp:** align action paths and server state with the API ([cff5796](https://github.com/rixlhq/terraform-provider-netcup/commit/cff57962218fc6b9617140b3feb71d3e1c7a57f0))
* **scp:** align implementation with the API contract ([#32](https://github.com/rixlhq/terraform-provider-netcup/issues/32)) ([e432556](https://github.com/rixlhq/terraform-provider-netcup/commit/e4325567a3ace9ede394370b95f838d644552106))
* **scp:** await nested firewall update tasks ([e478a2a](https://github.com/rixlhq/terraform-provider-netcup/commit/e478a2a601b4a5977cbdb8c5a72970de86d79c2a))
* **scp:** escape path parameters and preserve snapshot import names ([de6a355](https://github.com/rixlhq/terraform-provider-netcup/commit/de6a35558e6592e3675aebefb795f371eeadbc55))
* **scp:** prevent duplicate actions, coordinate token refresh, and validate accepted tasks ([9edf332](https://github.com/rixlhq/terraform-provider-netcup/commit/9edf332fd57680738fec9ae1b013d9c0113cd1bf))
* **scp:** retain data source inputs and forward server sorting ([e9ca010](https://github.com/rixlhq/terraform-provider-netcup/commit/e9ca01096dad865bfd7e8c1d10a1cf52b0b70057))

## [1.3.1](https://github.com/rixlhq/terraform-provider-netcup/compare/v1.3.0...v1.3.1) (2026-10-18)


### Bug Fixes

* **firewall:** model rule addresses as sets ([#27](https://github.com/rixlhq/terraform-provider-netcup/issues/27)) ([0e89ffc](https://github.com/rixlhq/terraform-provider-netcup/commit/0e89ffcf8298cfb3815843b69bc19d18168c9174))
* **scp:** set Content-Type on bodyless requests ([#26](https://github.com/rixlhq/terraform-provider-netcup/issues/26)) ([def4788](https://github.com/rixlhq/terraform-provider-netcup/commit/def47885555b375f50228c3f1c2c1996d4aed21c))

## [1.3.0](https://github.com/rixlhq/terraform-provider-netcup/compare/v1.2.1...v1.3.0) (2026-10-10)


### Features

* **interface:** support import for scp_server_interface ([ca78a24](https://github.com/rixlhq/terraform-provider-netcup/commit/ca78a2457b8df595a44f3f48334c503df6aa0701))


### Bug Fixes

* **import:** reject empty MAC in server interface import IDs ([95bdb4b](https://github.com/rixlhq/terraform-provider-netcup/commit/95bdb4bb5b91fc433ad35eb604198cf21908ade2))
* **interface:** populate full state on refresh for import ([f6f3b8a](https://github.com/rixlhq/terraform-provider-netcup/commit/f6f3b8a4ff62d85d5b4cacc0b369f0aaa7bde6e6))
* **provider:** treat empty-string credentials as unconfigured ([06da876](https://github.com/rixlhq/terraform-provider-netcup/commit/06da87691cbe2f37f939b1d1e45a9a77f308a4d4))
* **review:** harden CI permissions and align example versions ([35a3bbf](https://github.com/rixlhq/terraform-provider-netcup/commit/35a3bbf4bd373b41c70227289ceb2d4c5d835e8c))

## [1.2.1](https://github.com/rixlhq/terraform-provider-netcup/compare/v1.2.0...v1.2.1) (2026-08-14)


### Bug Fixes

* **release:** run release only after CI succeeds, force tag creation, fix version.go annotation ([7f30c83](https://github.com/rixlhq/terraform-provider-netcup/commit/7f30c83846378679a5b75fd49314c6927e3e7181))

## [1.2.0](https://github.com/rixlhq/terraform-provider-netcup/compare/v1.1.1...v1.2.0) (2026-08-14)


### Features

* **client:** implement netcup DNS API JSON client ([429c84f](https://github.com/rixlhq/terraform-provider-netcup/commit/429c84fe8fde7fdc9a5c2f8f12caf7556ec9e50a))
* **provider:** add ip_version function and scp_access_token ephemeral resource ([b8dd555](https://github.com/rixlhq/terraform-provider-netcup/commit/b8dd555e63bc62b5ac63e02abc3884280e573b9e))
* **provider:** add netcup provider, dns record and zone resources ([22b9bd2](https://github.com/rixlhq/terraform-provider-netcup/commit/22b9bd2fecad454bd28ee622060a7a320b04a427))
* **provider:** add netcup_scp_server_interface resource and task result handling ([8e500bf](https://github.com/rixlhq/terraform-provider-netcup/commit/8e500bf728b2548e3ab740f811d5c45c4a7718d7))
* **provider:** support environment variables for provider credentials and URLs ([93f78c2](https://github.com/rixlhq/terraform-provider-netcup/commit/93f78c2fada58280cb1231b5e88e23848c8fc37f))
* **scp:** add IPv4/IPv6 failover IP and user VLAN resources, extend generic CRUD for list reads and no-delete ([bbd696f](https://github.com/rixlhq/terraform-provider-netcup/commit/bbd696fbc36e6f24aca2ee6c59f623ec6c3f260d))
* **scp:** add netcup_scp_rdns resource and make generic CRUD base more flexible ([9cfbef6](https://github.com/rixlhq/terraform-provider-netcup/commit/9cfbef68d2cbb122b9d9cc51f7a1db13f45cdc3e))
* **scp:** add netcup_scp_server resource for managing server attributes ([806ae96](https://github.com/rixlhq/terraform-provider-netcup/commit/806ae966216ee329249b48ffa088bc14d47c91a4))
* **scp:** add netcup_scp_server_action resource for one-off server actions ([90f8f83](https://github.com/rixlhq/terraform-provider-netcup/commit/90f8f83e52afe9aaa6de33ad470fc792f4b44f75))
* **scp:** add netcup_scp_server_interface_firewall resource ([24d56e4](https://github.com/rixlhq/terraform-provider-netcup/commit/24d56e481d2fb928cce733a79de29f0cf47accd0))
* **scp:** add netcup_scp_server_snapshot resource ([aac511a](https://github.com/rixlhq/terraform-provider-netcup/commit/aac511af610916f1f1e58a3379a2a448fdb0a7d5))
* **scp:** add SCP REST API client and shared provider data ([b6f106f](https://github.com/rixlhq/terraform-provider-netcup/commit/b6f106f4ddfd76d445470c381372a136fa9a0c1b))
* **scp:** add server metrics data source, disk driver update action, and task cancel action ([0035ca7](https://github.com/rixlhq/terraform-provider-netcup/commit/0035ca7c2f270c8b9103655d3292ea56dfd24883))
* **scp:** add terraform import support to crud resources ([6cdfb82](https://github.com/rixlhq/terraform-provider-netcup/commit/6cdfb82b5302c2a2b1070e5f0a56be30958f3eba))
* **scp:** add user and user SSH key resources; update README and examples ([0b831a7](https://github.com/rixlhq/terraform-provider-netcup/commit/0b831a7b1e948d41dcd8a8eabf049531d25b2a25))
* **scpclient:** add retries, task polling and structured logging ([2267de9](https://github.com/rixlhq/terraform-provider-netcup/commit/2267de9c40daca4d269e9c2626a1caaab80a313e))
* **scp:** generate data sources from SCP OpenAPI specification ([a5b6544](https://github.com/rixlhq/terraform-provider-netcup/commit/a5b6544a661af579d9f668e85e42dfd7b5bd5d62))
* **scp:** generic CRUD resource and netcup_scp_user_firewall_policy ([5457902](https://github.com/rixlhq/terraform-provider-netcup/commit/545790287d972fdc1e65a9392b3366c3e7fc3002))
* Terraform provider for Netcup CCP DNS and SCP REST API ([8539a46](https://github.com/rixlhq/terraform-provider-netcup/commit/8539a463798e555a3c6a8cf203176beb666e0212))


### Bug Fixes

* **client:** align test request field with apipassword json tag and prefer errors.New ([99be9eb](https://github.com/rixlhq/terraform-provider-netcup/commit/99be9eb1861aa5bf3f196092bf69250f2ca46b16))
* **provider:** accept SCP refresh-token-only configuration ([13ef601](https://github.com/rixlhq/terraform-provider-netcup/commit/13ef6016e21d0c86c7de113ac620eca779dc0617))
* **provider:** add schema descriptions and set goreleaser project_name ([b5fc5d6](https://github.com/rixlhq/terraform-provider-netcup/commit/b5fc5d6cfda99f76051569a83646cd91855e3499))
* **release:** consolidate goreleaser into release-please.yml and remove duplicate release.yml ([127bc8d](https://github.com/rixlhq/terraform-provider-netcup/commit/127bc8de7a034acbe78525305ba27ae0dc6c6234))
* **release:** remove goreleaser-action default distribution and version ([4ddc9fd](https://github.com/rixlhq/terraform-provider-netcup/commit/4ddc9fde93b70cf4dd09380307e07eecf607bf5d))
* **release:** rename workflow file to release.yml ([085f472](https://github.com/rixlhq/terraform-provider-netcup/commit/085f4724500a97b6f281b58f3cf6e51e8468b6f2))
* **release:** run goreleaser as a downstream job in release-please workflow ([2216b4b](https://github.com/rixlhq/terraform-provider-netcup/commit/2216b4b467daaccbeb48ef2aa12a9447b8620bb3))
* **release:** trigger goreleaser on release:published and workflow_dispatch ([42a48ad](https://github.com/rixlhq/terraform-provider-netcup/commit/42a48ad47a27aebbf33e04cd7a81c58284efadaa))
* **release:** use goreleaser-action default version ([5cbe3de](https://github.com/rixlhq/terraform-provider-netcup/commit/5cbe3de310e7c339c21cc18e7f8ed9d484717dcc))
* **scp:** add createReadsBack for task-style create responses and clean up readState helper ([d20faac](https://github.com/rixlhq/terraform-provider-netcup/commit/d20faacf056a90f4cc1d870ebaf44210577ca6b4))
* **scp:** correct path parameter order and user_id substitution in generated data sources ([0e57f3c](https://github.com/rixlhq/terraform-provider-netcup/commit/0e57f3c5788df16eea1a5a3b119c674104440eaf))
* **scp:** generic CRUD path, body key mapping, and response root fallback ([ac9b1c4](https://github.com/rixlhq/terraform-provider-netcup/commit/ac9b1c438514781e0327efe5087b2d0a1b19867c))
* **scp:** guard nil queryBuilder in scp_server_action resource ([66cb843](https://github.com/rixlhq/terraform-provider-netcup/commit/66cb8436bff6b7d0fa1ff99ffd203d122eb8b983))
* **scp:** normalize camelCase JSON keys to snake_case and set correct POST content-type ([bc07f89](https://github.com/rixlhq/terraform-provider-netcup/commit/bc07f89c46f27dc72c54e38ebf27e5f5ce20bff2))
* **scp:** preserve known path parameters and config values in generic CRUD state ([8dd5a2e](https://github.com/rixlhq/terraform-provider-netcup/commit/8dd5a2e618c5afb24a833d2d689a97eb2e78682f))
* **scp:** route generic CRUD Read through readState to honor readFromList ([9b2c3d2](https://github.com/rixlhq/terraform-provider-netcup/commit/9b2c3d29a94b3a92ee61c87f3b2f105c1ee27eaa))

## [1.1.1](https://github.com/rixlhq/terraform-provider-netcup/compare/v1.1.0...v1.1.1) (2026-08-14)


### Bug Fixes

* **release:** trigger goreleaser on release:published and workflow_dispatch ([42a48ad](https://github.com/rixlhq/terraform-provider-netcup/commit/42a48ad47a27aebbf33e04cd7a81c58284efadaa))

## [1.1.0](https://github.com/rixlhq/terraform-provider-netcup/compare/v1.0.0...v1.1.0) (2026-08-14)


### Features

* **client:** implement netcup DNS API JSON client ([429c84f](https://github.com/rixlhq/terraform-provider-netcup/commit/429c84fe8fde7fdc9a5c2f8f12caf7556ec9e50a))
* **provider:** add ip_version function and scp_access_token ephemeral resource ([b8dd555](https://github.com/rixlhq/terraform-provider-netcup/commit/b8dd555e63bc62b5ac63e02abc3884280e573b9e))
* **provider:** add netcup provider, dns record and zone resources ([22b9bd2](https://github.com/rixlhq/terraform-provider-netcup/commit/22b9bd2fecad454bd28ee622060a7a320b04a427))
* **provider:** add netcup_scp_server_interface resource and task result handling ([8e500bf](https://github.com/rixlhq/terraform-provider-netcup/commit/8e500bf728b2548e3ab740f811d5c45c4a7718d7))
* **provider:** support environment variables for provider credentials and URLs ([93f78c2](https://github.com/rixlhq/terraform-provider-netcup/commit/93f78c2fada58280cb1231b5e88e23848c8fc37f))
* **scp:** add IPv4/IPv6 failover IP and user VLAN resources, extend generic CRUD for list reads and no-delete ([bbd696f](https://github.com/rixlhq/terraform-provider-netcup/commit/bbd696fbc36e6f24aca2ee6c59f623ec6c3f260d))
* **scp:** add netcup_scp_rdns resource and make generic CRUD base more flexible ([9cfbef6](https://github.com/rixlhq/terraform-provider-netcup/commit/9cfbef68d2cbb122b9d9cc51f7a1db13f45cdc3e))
* **scp:** add netcup_scp_server resource for managing server attributes ([806ae96](https://github.com/rixlhq/terraform-provider-netcup/commit/806ae966216ee329249b48ffa088bc14d47c91a4))
* **scp:** add netcup_scp_server_action resource for one-off server actions ([90f8f83](https://github.com/rixlhq/terraform-provider-netcup/commit/90f8f83e52afe9aaa6de33ad470fc792f4b44f75))
* **scp:** add netcup_scp_server_interface_firewall resource ([24d56e4](https://github.com/rixlhq/terraform-provider-netcup/commit/24d56e481d2fb928cce733a79de29f0cf47accd0))
* **scp:** add netcup_scp_server_snapshot resource ([aac511a](https://github.com/rixlhq/terraform-provider-netcup/commit/aac511af610916f1f1e58a3379a2a448fdb0a7d5))
* **scp:** add SCP REST API client and shared provider data ([b6f106f](https://github.com/rixlhq/terraform-provider-netcup/commit/b6f106f4ddfd76d445470c381372a136fa9a0c1b))
* **scp:** add server metrics data source, disk driver update action, and task cancel action ([0035ca7](https://github.com/rixlhq/terraform-provider-netcup/commit/0035ca7c2f270c8b9103655d3292ea56dfd24883))
* **scp:** add terraform import support to crud resources ([6cdfb82](https://github.com/rixlhq/terraform-provider-netcup/commit/6cdfb82b5302c2a2b1070e5f0a56be30958f3eba))
* **scp:** add user and user SSH key resources; update README and examples ([0b831a7](https://github.com/rixlhq/terraform-provider-netcup/commit/0b831a7b1e948d41dcd8a8eabf049531d25b2a25))
* **scpclient:** add retries, task polling and structured logging ([2267de9](https://github.com/rixlhq/terraform-provider-netcup/commit/2267de9c40daca4d269e9c2626a1caaab80a313e))
* **scp:** generate data sources from SCP OpenAPI specification ([a5b6544](https://github.com/rixlhq/terraform-provider-netcup/commit/a5b6544a661af579d9f668e85e42dfd7b5bd5d62))
* **scp:** generic CRUD resource and netcup_scp_user_firewall_policy ([5457902](https://github.com/rixlhq/terraform-provider-netcup/commit/545790287d972fdc1e65a9392b3366c3e7fc3002))
* Terraform provider for Netcup CCP DNS and SCP REST API ([8539a46](https://github.com/rixlhq/terraform-provider-netcup/commit/8539a463798e555a3c6a8cf203176beb666e0212))


### Bug Fixes

* **client:** align test request field with apipassword json tag and prefer errors.New ([99be9eb](https://github.com/rixlhq/terraform-provider-netcup/commit/99be9eb1861aa5bf3f196092bf69250f2ca46b16))
* **provider:** accept SCP refresh-token-only configuration ([13ef601](https://github.com/rixlhq/terraform-provider-netcup/commit/13ef6016e21d0c86c7de113ac620eca779dc0617))
* **provider:** add schema descriptions and set goreleaser project_name ([b5fc5d6](https://github.com/rixlhq/terraform-provider-netcup/commit/b5fc5d6cfda99f76051569a83646cd91855e3499))
* **scp:** add createReadsBack for task-style create responses and clean up readState helper ([d20faac](https://github.com/rixlhq/terraform-provider-netcup/commit/d20faacf056a90f4cc1d870ebaf44210577ca6b4))
* **scp:** correct path parameter order and user_id substitution in generated data sources ([0e57f3c](https://github.com/rixlhq/terraform-provider-netcup/commit/0e57f3c5788df16eea1a5a3b119c674104440eaf))
* **scp:** generic CRUD path, body key mapping, and response root fallback ([ac9b1c4](https://github.com/rixlhq/terraform-provider-netcup/commit/ac9b1c438514781e0327efe5087b2d0a1b19867c))
* **scp:** guard nil queryBuilder in scp_server_action resource ([66cb843](https://github.com/rixlhq/terraform-provider-netcup/commit/66cb8436bff6b7d0fa1ff99ffd203d122eb8b983))
* **scp:** normalize camelCase JSON keys to snake_case and set correct POST content-type ([bc07f89](https://github.com/rixlhq/terraform-provider-netcup/commit/bc07f89c46f27dc72c54e38ebf27e5f5ce20bff2))
* **scp:** preserve known path parameters and config values in generic CRUD state ([8dd5a2e](https://github.com/rixlhq/terraform-provider-netcup/commit/8dd5a2e618c5afb24a833d2d689a97eb2e78682f))
* **scp:** route generic CRUD Read through readState to honor readFromList ([9b2c3d2](https://github.com/rixlhq/terraform-provider-netcup/commit/9b2c3d29a94b3a92ee61c87f3b2f105c1ee27eaa))

## 1.0.0 (2026-08-08)


### Features

* **client:** implement netcup DNS API JSON client ([429c84f](https://github.com/rixlhq/terraform-provider-netcup/commit/429c84fe8fde7fdc9a5c2f8f12caf7556ec9e50a))
* **provider:** add ip_version function and scp_access_token ephemeral resource ([b8dd555](https://github.com/rixlhq/terraform-provider-netcup/commit/b8dd555e63bc62b5ac63e02abc3884280e573b9e))
* **provider:** add netcup provider, dns record and zone resources ([22b9bd2](https://github.com/rixlhq/terraform-provider-netcup/commit/22b9bd2fecad454bd28ee622060a7a320b04a427))
* **provider:** add netcup_scp_server_interface resource and task result handling ([8e500bf](https://github.com/rixlhq/terraform-provider-netcup/commit/8e500bf728b2548e3ab740f811d5c45c4a7718d7))
* **provider:** support environment variables for provider credentials and URLs ([93f78c2](https://github.com/rixlhq/terraform-provider-netcup/commit/93f78c2fada58280cb1231b5e88e23848c8fc37f))
* **scp:** add IPv4/IPv6 failover IP and user VLAN resources, extend generic CRUD for list reads and no-delete ([bbd696f](https://github.com/rixlhq/terraform-provider-netcup/commit/bbd696fbc36e6f24aca2ee6c59f623ec6c3f260d))
* **scp:** add netcup_scp_rdns resource and make generic CRUD base more flexible ([9cfbef6](https://github.com/rixlhq/terraform-provider-netcup/commit/9cfbef68d2cbb122b9d9cc51f7a1db13f45cdc3e))
* **scp:** add netcup_scp_server resource for managing server attributes ([806ae96](https://github.com/rixlhq/terraform-provider-netcup/commit/806ae966216ee329249b48ffa088bc14d47c91a4))
* **scp:** add netcup_scp_server_action resource for one-off server actions ([90f8f83](https://github.com/rixlhq/terraform-provider-netcup/commit/90f8f83e52afe9aaa6de33ad470fc792f4b44f75))
* **scp:** add netcup_scp_server_interface_firewall resource ([24d56e4](https://github.com/rixlhq/terraform-provider-netcup/commit/24d56e481d2fb928cce733a79de29f0cf47accd0))
* **scp:** add netcup_scp_server_snapshot resource ([aac511a](https://github.com/rixlhq/terraform-provider-netcup/commit/aac511af610916f1f1e58a3379a2a448fdb0a7d5))
* **scp:** add SCP REST API client and shared provider data ([b6f106f](https://github.com/rixlhq/terraform-provider-netcup/commit/b6f106f4ddfd76d445470c381372a136fa9a0c1b))
* **scp:** add server metrics data source, disk driver update action, and task cancel action ([0035ca7](https://github.com/rixlhq/terraform-provider-netcup/commit/0035ca7c2f270c8b9103655d3292ea56dfd24883))
* **scp:** add terraform import support to crud resources ([6cdfb82](https://github.com/rixlhq/terraform-provider-netcup/commit/6cdfb82b5302c2a2b1070e5f0a56be30958f3eba))
* **scp:** add user and user SSH key resources; update README and examples ([0b831a7](https://github.com/rixlhq/terraform-provider-netcup/commit/0b831a7b1e948d41dcd8a8eabf049531d25b2a25))
* **scpclient:** add retries, task polling and structured logging ([2267de9](https://github.com/rixlhq/terraform-provider-netcup/commit/2267de9c40daca4d269e9c2626a1caaab80a313e))
* **scp:** generate data sources from SCP OpenAPI specification ([a5b6544](https://github.com/rixlhq/terraform-provider-netcup/commit/a5b6544a661af579d9f668e85e42dfd7b5bd5d62))
* **scp:** generic CRUD resource and netcup_scp_user_firewall_policy ([5457902](https://github.com/rixlhq/terraform-provider-netcup/commit/545790287d972fdc1e65a9392b3366c3e7fc3002))
* Terraform provider for Netcup CCP DNS and SCP REST API ([8539a46](https://github.com/rixlhq/terraform-provider-netcup/commit/8539a463798e555a3c6a8cf203176beb666e0212))


### Bug Fixes

* **client:** align test request field with apipassword json tag and prefer errors.New ([99be9eb](https://github.com/rixlhq/terraform-provider-netcup/commit/99be9eb1861aa5bf3f196092bf69250f2ca46b16))
* **provider:** accept SCP refresh-token-only configuration ([13ef601](https://github.com/rixlhq/terraform-provider-netcup/commit/13ef6016e21d0c86c7de113ac620eca779dc0617))
* **provider:** add schema descriptions and set goreleaser project_name ([b5fc5d6](https://github.com/rixlhq/terraform-provider-netcup/commit/b5fc5d6cfda99f76051569a83646cd91855e3499))
* **scp:** add createReadsBack for task-style create responses and clean up readState helper ([d20faac](https://github.com/rixlhq/terraform-provider-netcup/commit/d20faacf056a90f4cc1d870ebaf44210577ca6b4))
* **scp:** correct path parameter order and user_id substitution in generated data sources ([0e57f3c](https://github.com/rixlhq/terraform-provider-netcup/commit/0e57f3c5788df16eea1a5a3b119c674104440eaf))
* **scp:** generic CRUD path, body key mapping, and response root fallback ([ac9b1c4](https://github.com/rixlhq/terraform-provider-netcup/commit/ac9b1c438514781e0327efe5087b2d0a1b19867c))
* **scp:** guard nil queryBuilder in scp_server_action resource ([66cb843](https://github.com/rixlhq/terraform-provider-netcup/commit/66cb8436bff6b7d0fa1ff99ffd203d122eb8b983))
* **scp:** normalize camelCase JSON keys to snake_case and set correct POST content-type ([bc07f89](https://github.com/rixlhq/terraform-provider-netcup/commit/bc07f89c46f27dc72c54e38ebf27e5f5ce20bff2))
* **scp:** preserve known path parameters and config values in generic CRUD state ([8dd5a2e](https://github.com/rixlhq/terraform-provider-netcup/commit/8dd5a2e618c5afb24a833d2d689a97eb2e78682f))
* **scp:** route generic CRUD Read through readState to honor readFromList ([9b2c3d2](https://github.com/rixlhq/terraform-provider-netcup/commit/9b2c3d29a94b3a92ee61c87f3b2f105c1ee27eaa))
