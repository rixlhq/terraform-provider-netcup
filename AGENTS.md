# AGENTS.md

Guidelines for contributors and coding agents working on `terraform-provider-netcup` (a Terraform and OpenTofu provider built on Terraform Plugin Framework protocol version 6).

## Architecture

- **CloudDNS REST API** (`https://api.netcup.com`) — client and resources/data sources in `internal/provider/clouddns_*`
- **SCP REST API** (`https://www.servercontrolpanel.de/scp-core`) — client in `internal/scpclient/`, generated read-only data sources in `internal/provider/scp/`, resources/actions/ephemeral tokens in `internal/provider/scp_*`
- **Docs & tooling** — `templates/` (templates and guides), `examples/` (Registry HCL & import examples), generated `docs/`, and Go doc utilities in `tools/` (`openapidescriptions` and `docsubcategories`)

## Common Commands

```shell
mise run build       # go build -v ./...
mise run test        # unit tests
mise run testacc     # acceptance tests (TF_ACC=1, uses mock SCP server by default)
mise run lint        # golangci-lint run ./...
mise run fmt         # gofmt -s -w -e .
mise run docs        # patch OpenAPI descriptions, run tfplugindocs, apply subcategories
mise run docs-check  # verify subcategories, examples, imports, links, and terraform fmt
mise run examples-check        # terraform validate every example against the local provider
mise run docs-generated-check  # fail if docs/ is stale (regenerates without the OpenAPI fetch)
mise run testacc-tofu          # acceptance tests with OpenTofu
```

For exercising SCP data sources and resources against a local mock SCP API, see `.agents/skills/testing-terraform-provider-netcup/SKILL.md`.

## Checklist: Adding or Changing Provider Objects

Whenever you add, rename, remove, or change a resource, data source, ephemeral resource, or provider function:

1. **Examples (`examples/`):**
   - Resource: `examples/resources/netcup_<name>/resource.tf` and `import.sh` (uncommented `terraform import` command), and `import-by-identity.tf` (the same import with an `identity` block). For one-off action resources that do not support import, add a custom template in `templates/resources/<name>.md.tmpl` with an `## Import` section stating import is not supported.
   - Data source: `examples/data-sources/netcup_<name>/data-source.tf` (use RFC 5737 / RFC 3849 placeholder IPs such as `192.0.2.10` / `2001:db8::10`, mark sensitive outputs with `sensitive = true`).
   - Ephemeral resource: `examples/ephemeral-resources/<name>/ephemeral-resource.tf`.
   - List resource: `examples/list-resources/netcup_<name>/list-resource.tfquery.hcl`. Add a list resource when the API can list the objects of an importable resource (`internal/provider/scp_list_specs.go`).
   - Function: `examples/functions/<name>/function.tf` (keep `required_providers` version constraints current, e.g. `~> 3.0`).
   - Run `terraform fmt -recursive examples/`.
2. **Documentation tooling (`tools/`):**
   - Add/update the entry in `tools/docsubcategories/main.go` so the Registry sidebar `subcategory` stays populated.
   - For generated SCP data sources, add/update the operation mapping in `tools/openapidescriptions/main.go`.
3. **Guides & overview:**
   - Update `templates/guides/api-coverage.md` with any added/changed/deprecated API endpoints or actions.
   - Update `templates/index.md.tmpl` and `README.md` if adding a new resource, data source, ephemeral resource, function, or guide.
4. **Regenerate & verify docs:**
   - Run `mise run docs` and commit the updated `docs/` files.
   - Run `mise run docs-check` (also enforced in `lefthook` and CI).

## Conformance tests

`internal/provider/*_conformance_test.go` lint every registered object, so new ones are covered automatically. They check that:

- an importable resource has an identity (see `internal/provider/resource_identity.go`);
- a computed `id` keeps its value during updates, and path parameters use `RequiresReplace`;
- configurable attributes reach the API, and passwords have a write-only alternative (`<name>_wo` with `<name>_wo_version`);
- a missing client gives an error instead of a panic, and an object deleted outside Terraform is removed from state and can be destroyed;
- `README.md` and `templates/guides/api-coverage.md` list every object and every SCP and CloudDNS operation.

Fix the object when one fails. Add an exemption only together with the reason the rule does not apply.

## Conventions

- Keep `tools/` pure Go standard library (no Python scripts or extra `go.mod` dependencies).
- Follow `.golangci.yml` (strict lint rules including `decorder`, `errcheck`, `forbidigo`, `funlen`, `goconst`, `noctx`, and `file-length-limit`).
- Use Conventional Commits (`feat(...)`, `fix(...)`, `chore(...)`, `test(...)`) because `release-please` drives versioning and releases from commit history.
- Keep `docs/` generated via `mise run docs` — edit `templates/`, `examples/`, or schema descriptions instead of hand-editing generated files.
