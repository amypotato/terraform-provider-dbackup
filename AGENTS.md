# Working on the DBackup provider

Read [CONTRIBUTING.md](CONTRIBUTING.md) for the change-specific checks and [PLAN.md](PLAN.md) for scope. Keep changes focused and document user-visible behavior under Unreleased.

- Implement protocol 6 schemas and lifecycle logic in `internal/provider`. Keep HTTP, authentication, retries and error handling in `internal/client`.
- Check [API observations](docs/api-contract.md) alongside the pinned schema. Regenerate the client with `make generate`. Change examples, schema descriptions and `scripts/catalog.py` before running `make docs`.
- Run `gofmt`, `make test` and `make lint` for Go changes. Use `make acceptance` for API changes and `make test-upgrade` for state changes. Use disposable fixtures with synthetic data. Report checks you could not run.
- Keep generated changes reproducible. Do not commit credentials, private keys, state, plans, raw responses or backup contents.

## Code Review Rules

- Flag writes during refresh or planning, unintended replacements and automatic retries of ambiguous writes. Check import and convergence after apply.
- Check that authorization failures and transient errors preserve state. Look for cross-tenant access, unescaped path components and collections misinterpreted as proof of deletion.
- Check for sensitive values in state, logs and diagnostics. Verify that write-only inputs remain usable after import and that unknown values defer validation.
- Treat backup loss as critical. Check ownership before changing assignments or sharing. Job destruction must preserve backups. Keep execution, restore and purge out of ordinary provider operations.
- For schema changes, check compatibility with existing state and both supported CLIs. Include the failing scenario and affected file in review findings.
