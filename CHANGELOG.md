# Changelog

## Unreleased

### Added

- Inventory visible jobs by ID with `dbackup_jobs` and compare them with managed IDs.
- Read the scheduler time zone, effective cron schedule and server-calculated next job run.
- Read `is_default` and `is_system` on retention policy lookups.
- Read retention counts, event filters by channel, naming patterns, schedules and exclusion settings from template lookups.
- Inspect SSH host key verification, saved fingerprints and endpoint matches without making a network probe.
- Check recovery kit download status and time with `dbackup_encryption_profile`.
- Manage ordered email recipient and database lists with `config_lists`.
- Inspect credential types, creation and modification times and reported secret presence without retrieving login data.
- Inspect public connection settings and credential references by name or ID.
- Inspect scheduler time zone and scheduled system tasks with `dbackup_settings`.
- Read cached inventory and job coverage with `dbackup_database_catalog`. Use `dbackup_live_databases` for explicit live discovery.

## v0.1.0 — 2027-01-01

The first stable release supports DBackup 5.1.0 with OpenTofu or Terraform 1.11 and newer. It includes [11 managed resources and 19 data sources](docs/reference.md) for backup jobs, connections, credentials, tenant access and monitoring.

Provider behavior and state schemas are unchanged from `v0.1.0-rc.1`. If you pinned the release candidate, update your version constraint to `0.1.0` and run `tofu init -upgrade` or `terraform init -upgrade`. No state migration is required.

## v0.1.0-rc.1 — 2027-01-01

This first release candidate supports DBackup 5.1.0 with OpenTofu or Terraform 1.11 and newer. It includes [11 managed resources and 19 data sources](docs/reference.md). Authenticate with a tenant-scoped API key and use a separate provider alias for each tenant.

### Added

- Manage paused or scheduled database, directory and combined backup jobs. Configure destinations in upload order, retention policies, encryption profile references and notifications.
- Manage database sources, directory sources, storage destinations, notification channels and saved credentials. Rotate secrets using write-only arguments and version counters.
- Manage individual database assignments. Ending an assignment returns future backups to the source tenant and preserves assignment history.
- Manage customer tenants, tenant memberships, database assignment rules and connection sharing policies. Withdrawing a shared destination can delete customer backups. Review the impact in DBackup before enabling `allow_unshare`.
- Look up existing objects by exact name or ID with 16 data sources, including read-only templates and encryption profiles.
- Read service health, the latest connection check and job run history through `dbackup_health`, `dbackup_connection_health` and `dbackup_job_status`. These reads never trigger probes or backup runs.
- Import managed resources by ID. Terraform 1.12 and newer also support identity-based import. Review the first plan for local rotation counters and sharing consent.

### Changed

- Connections now validate public adapter settings before writes. Check required storage fields, HTTP endpoints, ports and channel options if a previously accepted configuration fails validation. Redis and Valkey database indexes are sent as numbers.

### Fixed

- Refresh now preserves the resource identity required by the provider framework when an object disappears outside the provider. This allows OpenTofu and Terraform 1.11 to plan its recreation.

### Packages and compatibility

- Packages target Linux, macOS and Windows on AMD64 and ARM64. Each release includes per-platform SPDX dependency inventories, GPG-signed checksums and [verifiable build provenance](docs/releasing.md#build-provenance).
- See the [compatibility matrix](docs/compatibility.md) for tested CLI versions. The `local/dbackup` mirror version `0.1.0` is a development label.
- Acceptance tests confirm that removing a job preserves access to its encrypted backup and that failed refreshes after API key revocation preserve managed state.
