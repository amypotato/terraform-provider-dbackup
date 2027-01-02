# DBackup provider for OpenTofu and Terraform

This provider manages DBackup 5.1.0 and 5.2.0 through tenant-scoped bearer keys. It uses the Terraform Plugin Framework, protocol 6, and a Go client generated from the [release OpenAPI document](internal/client/api/README.md).

[Provider guide](docs/index.md) · [Resources and data sources](docs/reference.md) · [Releases and registry setup](docs/releasing.md) · [API mapping](docs/api-contract.md) · [Minimal job](examples/main.tf) · [Full acceptance configuration](test/main.tf) · [API discovery and permissions](discovery/README.md)

See the [changelog](CHANGELOG.md) for user-facing changes and upgrade notes. The [contributing guide](CONTRIBUTING.md) covers local setup, tests and pull requests.

## Try a paused job

Use Go 1.27.5 and Make for local builds. OpenTofu or Terraform 1.11 or newer is required for write-only arguments. See the [compatibility matrix](docs/compatibility.md) for tested versions and import support.

1. Run these commands from the project root. `make install` builds an unsigned provider for this machine under `.local-mirror`. The name `local/dbackup` and version `0.3.0` are local development coordinates. Nothing needs to be published.

   ```sh
   make install
   tofu -chdir=examples init -plugin-dir="$PWD/.local-mirror"
   tofu -chdir=examples validate
   ```

2. Supply `DBACKUP_API_KEY` through your shell or secret manager. Use the raw key from DBackup's Access Management → API Keys. Give it `jobs:read` and `jobs:write` for this example. Set the endpoint to **your instance** and substitute existing connection IDs.

   ```sh
   export DBACKUP_ENDPOINT=https://backup.example.org/api
   export TF_VAR_source_id=your-source-id
   export TF_VAR_destination_id=your-destination-id
   tofu -chdir=examples plan
   ```

3. Review the database name and schedule in [examples/main.tf](examples/main.tf). Run `tofu -chdir=examples apply` to create the paused job. Run another plan to check convergence. Set `enabled = true` only when the job is ready to run.

For Terraform use `terraform` in place of `tofu`. Use a separate working directory and state for each CLI. The example uses only the local mirror. The locally computed checksum covers the current platform only. Rebuilding the same development version changes the checksum, so use a fresh example directory when switching builds.

## Access and coverage

The provider accepts `endpoint` and sensitive `api_key` arguments, falling back to `DBACKUP_ENDPOINT` and `DBACKUP_API_KEY`. HTTPS is required except on loopback. Paths such as `https://host/backup/api` work. The client refuses redirects. Use separate provider aliases with separately issued keys for different tenants. A key retains its issuing tenant and is limited by the owner's current permissions.

The resource prefix is `dbackup_`. The table lists grants observed on DBackup 5.1.0. Only the job-by-ID flow was independently exercised with a non-admin owner and minimal grants.

| Managed resource | Grants and scope | Import ID |
|---|---|---|
| `job` | `jobs:read`, `jobs:write` | Job ID |
| `source` | `sources:view`, `sources:read`, `sources:write` | Connection ID |
| `destination`, `directory_source` | `destinations:read`, `destinations:write` | Connection ID |
| `notification_channel` | `notifications:read`, `notifications:write` | Connection ID |
| `credential` | `credentials:read`, `credentials:write`, `credentials:delete` | Profile ID |
| `tenant` | Home tenant with delegated `platform-tenants:read` and `platform-tenants:write` | Customer tenant ID |
| `tenant_member` | Delegated platform tenant access or `users:read` and `users:write` where DBackup permits self-management | `tenant_id/user_id` |
| `database_assignment` | Sharing-enabled tenant with `platform-sharing:read` and `platform-sharing:write` | `source_id/database` |
| `database_assignment_rule` | Sharing-enabled tenant with `platform-sharing:read` and `platform-sharing:write` | `source_id/rule_id` |
| `connection_share` | Same sharing grants and visibility of all recipients | Connection ID |

The [data sources](docs/reference.md#data-sources) include `dbackup_health`, `dbackup_connection_health` and `dbackup_job_status` for operational snapshots. Object lookups accept an exact name or ID. Connection lookups include the adapter, ownership flags, credential references and allowlisted scalar `config` settings such as SQLite `path`, local `basePath` and SFTP `pathPrefix`. Provided connections omit settings and credential references. An ambiguous name fails. Supply known IDs directly to avoid extra read permissions.

- Read cached inventory with `dbackup_database_catalog`. For coverage checks require `coverage_available`, a recent `last_read_at`, no `last_read_failed` and an empty `uncovered_database_names`. Use `dbackup_live_databases` separately to compare against live names during refresh.
- SSH connections expose saved `ssh_host_key` metadata. Check `applies_to_endpoint` and compare `fingerprint` with an independently verified value. A saved pin cannot confirm what the server presents now. The lookup never connects or accepts a key.
- Compare the IDs in `data.dbackup_jobs.inventory.job_ids` with the jobs managed by your configuration using `setsubtract(data.dbackup_jobs.inventory.job_ids, local.managed_job_ids)`. Inspect the remaining IDs in `data.dbackup_jobs.inventory.jobs`. Include other workspaces when defining which jobs you expect.
- Use [`dbackup_notification_channels`](docs/data-sources/notification_channels.md) with `notifications:read` and [`dbackup_credentials`](docs/data-sources/credentials.md) with `credentials:read`. Each inventory has an ID set and a map keyed by ID. Shared channels omit credential references. Both credential lookups store descriptions in state, so keep secrets out of descriptions.
- Use `dbackup_scheduler.timezone` with the effective cron expression from a job lookup. Both the job lookup and `dbackup_job_status` expose DBackup’s next execution as `next_run_at`. A paused job has no next execution.
- Existing connections, credentials, jobs and tenants have corresponding lookups. A provided connection can be referenced by a recipient.
- The five template types require `templates:read`. Lookups return retention counts, naming patterns, cron schedules, exclusion settings and notification bindings. For example, check `contains(data.dbackup_notification_template.alerts.events_by_channel[channel_id], "FAILED")`. The `job_ids` set includes explicit links to paused jobs. The template’s `is_default` flag is separate from [global event routing](docs/api-contract.md#global-settings-and-notification-routing). You can attach templates to a job. Template definition changes are available through UI server actions only in the tested release.
- Encryption profiles, API key metadata, users and groups use `vault:read`, `api-keys:read`, `users:read` and `groups:read` respectively.

A bearer key cannot act as a platform-admin session. Configure host-local connections in the UI and reference their IDs where allowed. This provider never signs in with a browser session, issues API keys or retrieves decrypted credentials.

## Jobs, connections and secrets

- Choose a database source, folders, or both. A database source requires a nonempty `databases` set or explicit `all_databases = true`, which also covers future databases. Use a five-field cron expression in the scheduler's time zone. If linking a schedule preset, provide its cron expression as well.
- Destinations and folders are ordered. Link named retention policies. The provider refuses to edit jobs with unsupported inline retention or a mix of direct channels and notification templates. Choose one delivery method first. Channels are managed connections. Templates are lookups.
- The defaults are paused, full backups, a seven-day interval for incremental chains, no archive compression and no container stops. Review these settings when importing. See [job fields](docs/reference.md#dbackup_job) for PostgreSQL, incremental, encryption, notification and verification settings.
- Connection `config` uses DBackup's field names with scalar values. Known boolean and integer options are converted for the API. Use `config_lists = { to = ["alerts@example.org", "ops@example.org"] }` for email or `config_lists = { database = ["app", "logs"] }` for supported databases. List order is preserved in state. Supply each key once. Nested objects are unsupported. Everything in `config` is public in state. Keep secrets including credentials embedded in URLs out of this map.
- For [multiple SQLite files over SSH](test/fixtures/sqlite.tf) on DBackup 5.2.0, set `database_files = { orders = "/srv/orders.db", audit = "/srv/audit.db" }` on the source. Select names such as `databases = ["orders"]` on the job. Keep `config.path` for existing single-file sources. File names and paths are public in state.
- Prefer an existing `credential_id`. For inline secrets supply `secrets_wo` and `secrets_wo_version`. Credential profiles use `data_wo` and `data_wo_version`. The provider submits secrets on creation and when the version changes. Editing public fields alone keeps the saved secret. When changing a connection address, DBackup may require fresh credentials. Increment the version and provide the complete secret map for the new address. Write-only values cannot be read back or compared for drift. Omitting a previously supplied secret does not reliably revoke it. Revoke at the service if needed.

```hcl
variable "webhook_url" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "dbackup_notification_channel" "alerts" {
  name               = "Backup alerts"
  adapter            = "generic-webhook"
  secrets_wo         = { webhookUrl = var.webhook_url }
  secrets_wo_version = 1
}

data "dbackup_retention_policy" "keep" {
  name = "Keep All"
}
```

Use [ephemeral inputs with write-only arguments](https://opentofu.org/docs/language/ephemerality/write-only-attributes/) so the input variable stays out of saved plans too. Supply the value again when applying a saved plan.

## Import and recovery

Write matching configuration before import. Run `tofu -chdir=examples import dbackup_job.nightly JOB_ID` and inspect the next plan. Terraform 1.12 and newer also support [resource identity](https://developer.hashicorp.com/terraform/plugin/framework/resources/identity) with the same import string.

```hcl
import {
  to       = dbackup_job.nightly
  identity = { id = "JOB_ID" }
}
```

Import restores remote attributes. Rotation counters and unshare consent exist only in local state. Expect an update if you configure a write-only version after import. Supply the complete secret again and review any unshare consent before applying.

After an interrupted create, check DBackup for the object and import it if present before retrying. Reads retry short transient failures. The provider does not replay failed writes. For HTTP 429 wait for the quota to reset and reduce CLI parallelism. Check the issuing tenant, key permissions and owner before acting on missing objects. A tenant outside the owner's reach may return 404. If a delete returns 404, the provider checks for absence using the resource’s normal read. It retains state on ambiguous tenant reads and authorization errors.

**Review destructive changes carefully.** Assignment rule changes replace the rule. The provider refuses to adopt existing memberships and shares on create. It never force-deletes a populated tenant. Withdrawing a shared destination can delete customer backups. Inspect DBackup's impact assessment and apply `allow_unshare = true` separately before destroying a share. A true value also confirms changes to recipients. The provider rechecks the list of explicit recipients before applying a saved change. If it has changed, review a fresh plan. Avoid concurrent edits because DBackup reads and updates the policy in separate requests. Normal job deletes use DBackup's default deletion path. Reimport a restored job if it is absent from state.

## Development and verification

[Provider design and review notes](docs/api-contract.md#provider-design-and-review) explain the framework interfaces, state handling and tests.

| Command | What it checks |
|---|---|
| `make lint` | Run golangci-lint v2 and the pinned actionlint workflow checker |
| `make vulncheck` | Check provider and test code against the Go vulnerability database |
| `make snapshot` | Build and check unsigned GoReleaser archives and per-platform SPDX inventories in `dist/` using Syft |
| `make smoke` | Install the native snapshot ZIP with both CLIs and test a paused job against a loopback API |
| `make generate` | Regenerate the full REST client using pinned oapi-codegen and the vendored YAML |
| `make test` | Go vet and race-enabled tests for protocol schema, HTTP behavior, validation, state mapping and safeguards |
| `make docs` | Validate HCL examples and generate [provider documentation](docs/index.md) from the schema using Terraform and Python 3.9+ |
| `python3 test/acceptance.py tofu --schema` | Build in a temporary mirror and test the schema, ID validation and credential planning without Docker. Also accepts `terraform` |
| `make acceptance` | Run both CLI suites with Python 3, Docker and `skyfay/dbackup:v5.2.0` |
| `python3 test/acceptance.py tofu --dbackup 5.1.0` | Check compatibility with DBackup 5.1.0. Also accepts `terraform` |
| `make test-upgrade` | Read [state written by the previous provider](docs/compatibility.md#provider-upgrades) with both CLIs |
| `node --test discovery/probe.test.cjs` | Test the discovery harness |

To change the generated documentation, edit the provider schema, [usage notes](scripts/catalog.py), [resource examples](examples/resources) or [page generator](scripts/reference.py), then run `make docs`. Commit the generated pages with the source changes.

[GitHub Actions](.github/workflows/ci.yml) runs checks on pull requests, pushes to main, a weekly schedule, manual runs and release tags. [Dependabot](.github/dependabot.yml) checks Go modules and GitHub Actions weekly and groups minor and patch releases that are at least seven days old. Security updates are exempt from the cooldown. See [the release guide](docs/releasing.md) for GPG signatures, dependency inventories, GitHub build provenance and OpenTofu registration.

The acceptance suite creates a network-isolated instance for each CLI, seeds synthetic accounts and uses a loopback relay over Docker exec. It exercises imports, updates, secret rotation, drift correction, clean plans and destroy. It scans CLI output, saved plan entries and state for fixture secrets. Only the disposable database has higher API quotas. See [test coverage](docs/compatibility.md) for what each fixture verifies.

**POC limits.** Full restore, notification delivery and remote login after rotation remain untested. The [discovery suite](discovery/README.md) separately exercised all ten notification adapter types over HTTP. Some reads filter complete collections, so large fleets can hit rate limits. Invitations, scheduled system tasks, one-off runs, restore and purge are outside this build. Review the [upstream specification license](internal/client/api/LICENSE) before distribution.

## Security

Follow the [private reporting instructions](SECURITY.md) for suspected vulnerabilities or unexpected exposure of backup data.

## License

Original project code is provided under the [MIT License](LICENSE), using the [GitHub MIT template](https://api.github.com/licenses/mit). The [DBackup API definition](internal/client/api/README.md) retains its upstream [GPL-3.0 license](internal/client/api/LICENSE). Third-party materials retain their own licenses.
