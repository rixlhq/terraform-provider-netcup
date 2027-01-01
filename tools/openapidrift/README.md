# openapidrift

Pure-Go standard library CLI that compares a live Netcup OpenAPI specification against a committed normalized baseline snapshot.

`--api` selects which API is checked and supplies the defaults:

| `--api` | Default live spec URL | Default baseline path | Issue marker |
| --- | --- | --- | --- |
| `scp` (default) | `https://www.servercontrolpanel.de/scp-core/api/v1/openapi` | `tools/openapidrift/baseline/scp.json` | `<!-- openapi-drift-report -->` |
| `clouddns` | `https://api.netcup.com/v1/openapi.json` | `tools/openapidrift/baseline/clouddns.json` | `<!-- openapi-drift-report:clouddns -->` |

- **Overrides:** `--spec-url` (or `OPENAPI_SPEC_URL`) and `--baseline` replace the defaults of the selected API.
- **Normalization:** strips `info.version` (Netcup bumps it on releases even when the API is unchanged), preserves exact JSON numbers, and sorts object keys canonically.

## Usage

Check for drift against the committed baselines:

```shell
go run ./tools/openapidrift --report /tmp/drift-report.md
go run ./tools/openapidrift --api clouddns --report /tmp/clouddns-drift-report.md
```

Refresh a committed baseline after reviewing and implementing API changes:

```shell
go run ./tools/openapidrift --update-baseline
go run ./tools/openapidrift --api clouddns --update-baseline
```

Use `--write-outputs` in GitHub Actions to append `drift`, `live_version`, `baseline_version`, `summary`, and `fingerprint` to `$GITHUB_OUTPUT`, and `--fail-on-drift` to exit non-zero when drift is detected.
