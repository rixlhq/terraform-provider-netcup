# openapidrift

Pure-Go standard library CLI that compares the live Netcup SCP OpenAPI specification against a committed normalized baseline snapshot.

- **Default live spec URL:** `https://www.servercontrolpanel.de/scp-core/api/v1/openapi` (override via `--spec-url` or `OPENAPI_SPEC_URL`)
- **Default baseline path:** `tools/openapidrift/baseline/scp.json`
- **Normalization:** strips `info.version` (Netcup bumps it on every SCP release even when the API is unchanged), preserves exact JSON numbers, and sorts object keys canonically.

## Usage

Check for drift against the committed baseline:

```shell
go run ./tools/openapidrift --report /tmp/drift-report.md
```

Refresh the committed baseline after reviewing and implementing API changes:

```shell
go run ./tools/openapidrift --update-baseline
```

Use `--write-outputs` in GitHub Actions to append `drift`, `live_version`, `baseline_version`, `summary`, and `fingerprint` to `$GITHUB_OUTPUT`, and `--fail-on-drift` to exit non-zero when drift is detected.
