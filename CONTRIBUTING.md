# Contributing to the DBackup provider

## Before opening an issue

Search existing issues for the resource or data source. For a bug, include the CLI, provider and DBackup versions, a minimal configuration with fictional values, and the difference between expected and actual behavior. For a feature, describe the backup workflow and link the public API operation if you know it.

Use the [security policy](SECURITY.md) for suspected vulnerabilities. Never post credentials, webhook URLs, raw logs, state files, plans or real backup data.

## Start locally

Use Go 1.27.5, Make and a C compiler for race testing. The preferred Go toolchain is recorded in [go.mod](go.mod). Run these commands from the repository root.

```sh
make test
make build
```

For a quick CLI check, install Python 3.9+ and a [tested CLI](docs/compatibility.md), then run `python3 test/acceptance.py tofu --schema` or substitute `terraform`. This builds a temporary mirror and exercises provider validation without Docker or an API key.

## Choose checks for your change

| Change | What to run |
| --- | --- |
| Go code | Format edited files with `gofmt`, then run `make test` and `make lint`. CI uses golangci-lint v2.16.0. |
| Resource behavior or API requests | Add a regression test and run `make acceptance` with Docker and both CLIs. |
| State or identity | Run `make test-upgrade` from a checkout with the [baseline commit](docs/compatibility.md#provider-upgrades). For a schema change, test the migration from prior state. |
| Go dependencies | Run `go mod tidy`, `go mod verify` and `make vulncheck`. Review the changes to both module files. |
| Schema, examples or documentation | Run `make docs` with Terraform and Python 3.9+. Check the generated diff and include it in the PR. |
| Discovery fixtures | Run `node --test discovery/probe.test.cjs` with Node.js 24. |

Acceptance tests create isolated DBackup containers with synthetic accounts. The fixture operator runs one encrypted backup in the container and verifies its contents after job deletion. They need no production credentials. The [manual example](README.md#try-a-paused-job) uses the instance you configure and can change it.

GitHub runs [CodeQL](.github/workflows/codeql.yml) and [dependency review](.github/workflows/dependency-review.yml) on pull requests. Check the workflow results for new alerts. Dependency review fails when a change introduces a known vulnerability of moderate or higher severity, including in development dependencies.

## Make a focused change

- Keep provider behavior in `internal/provider` and shared HTTP handling in `internal/client`. Review the [API mapping](docs/api-contract.md) when changing reads or writes. Test how refresh handles lost access and missing objects.
- Update the [pinned API definition and provenance](internal/client/api/README.md) together. Run `make generate` and commit the regenerated client. Keep manual edits out of `client.gen.go`.
- Edit schema descriptions, [usage notes](scripts/catalog.py), [examples](examples/resources) or the [generator](scripts/reference.py) for generated pages. Keep secrets in ephemeral inputs and write-only arguments.
- For a user-visible change, add a short entry under [Unreleased](CHANGELOG.md). Explain any impact on existing configurations, state or backups.

In the pull request, describe the user impact, link related issues and list the checks you ran. Identify any checks you skipped and explain why. Include a recovery path for changes that replace resources, alter sharing or migrate state.

## Go coverage

Run `make coverage` to measure statement coverage of the handwritten client and provider unit tests. Open `coverage.html` for line highlights or inspect `coverage.txt` for function totals. The Linux AMD64 CI job reports the total and uploads both reports and the Go profile for seven days. Generated transport code, CLI acceptance tests and package smoke tests are excluded.
