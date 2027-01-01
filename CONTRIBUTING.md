# Contributing

Thanks for helping to improve the netcup provider.

## Getting started

Install [mise](https://mise.jdx.dev/), then run this from the repository root. It installs the pinned tools and the Git hooks:

```shell
mise install
```

Common tasks:

```shell
mise run build       # build the provider
mise run test        # unit tests
mise run testacc     # acceptance tests against local mock servers
mise run lint        # golangci-lint
mise run docs        # regenerate docs/
mise run docs-check  # check docs, examples, and links
```

The acceptance tests do not need netcup credentials and never touch real servers.

## Making a change

- Open an issue first for larger changes, so that we can agree on the approach.
- Add a test that fails without your change. For a bug, that is the situation that triggered it.
- When adding or changing a resource, data source, or function, follow the checklist in [AGENTS.md](AGENTS.md). It covers examples, documentation, and the API coverage guide.
- Do not edit `docs/` by hand. Change `templates/`, `examples/`, or the schema descriptions, and run `mise run docs`.

## Commit messages

Releases and the changelog are generated from [Conventional Commits](https://www.conventionalcommits.org/), so the type and scope matter:

```text
fix(scp): detect changes made outside Terraform
feat(clouddns): add a domain data source
```

Use `fix` and `feat` only for changes that users of the provider notice. Use `ci`, `docs`, `test`, `refactor`, or `chore` for everything else.

## Security

Please report vulnerabilities privately, as described in [SECURITY.md](SECURITY.md).
