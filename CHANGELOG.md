# Changelog

## Unreleased

## v0.3.0 — 2027-01-02

This release adds two inventories and extends notification template and credential lookups. The provider now supports [11 managed resources and 26 data sources](docs/reference.md) on DBackup 5.1.0 and 5.2.0.

### Added

- Check `is_default`, `is_system` and linked `job_ids` on [notification templates](docs/data-sources/notification_template.md) using only `templates:read`.
- Inventory visible credential profiles with [`dbackup_credentials`](docs/data-sources/credentials.md) and read descriptions through both the inventory and the [single-profile lookup](docs/data-sources/credential.md). Descriptions are stored in state.
- List visible notification channels with [`dbackup_notification_channels`](docs/data-sources/notification_channels.md). Compare IDs across owned and shared channels and inspect saved health status without triggering a check.

### Upgrading from v0.2.1

No manual state migration is required. If you pinned `0.2.1`, update the constraint to `0.3.0`, run `tofu init -upgrade` or `terraform init -upgrade`, then review the plan.

Existing credential lookups will store descriptions in state on refresh. Remove secrets from descriptions before upgrading. The new inventories are opt-in. Template associations describe job notifications. [Global event routing](docs/api-contract.md#global-settings-and-notification-routing) remains a dashboard setting.

## v0.2.1 — 2027-01-02

This release supports [DBackup 5.2.0](https://github.com/Skyfay/DBackup/releases/tag/v5.2.0) and retains compatibility with DBackup 5.1.0.

### Added

- Map database names to paths with `database_files` on [sources](docs/resources/source.md) and [source lookups](docs/data-sources/source.md). Use the names in job selections. SQLite supports multiple files over SSH on DBackup 5.2.0. Firebird uses the same map for aliases.
- Read a connection’s saved `health_check_interval_minutes` override on DBackup 5.2.0. The value is null when inherited or unavailable.

### Upgrading from v0.2.0

No manual state migration is required. Existing single-file SQLite configurations can keep `config.path`. Source lookups now include database names and file paths in state. Protect state and saved plans accordingly.

If you pinned `0.2.0`, update the version constraint to `0.2.1`, run `tofu init -upgrade` or `terraform init -upgrade`, then review the plan.

## v0.2.0 — 2027-01-02

This release adds five data sources for checking backup coverage, finding unmanaged jobs and inspecting scheduler settings. The provider now supports [11 managed resources and 24 data sources](docs/reference.md) on DBackup 5.1.0 with OpenTofu or Terraform 1.11 and newer.

### Added

- Compare the IDs in [`dbackup_jobs`](docs/data-sources/jobs.md) with the jobs you manage. The inventory includes paused jobs and their effective schedules.
- Check cached database names, enabled job coverage and backup history with [`dbackup_database_catalog`](docs/data-sources/database_catalog.md). Check cache freshness and `coverage_available` before relying on an empty result. [`dbackup_live_databases`](docs/data-sources/live_databases.md) explicitly requests live discovery and can contact the source during refresh.
- Read the scheduler time zone with [`dbackup_scheduler`](docs/data-sources/scheduler.md) and system task settings with [`dbackup_settings`](docs/data-sources/settings.md). Job lookups and job status now report the next execution time calculated by DBackup.
- Manage ordered email recipients and supported database selections with the optional `config_lists` argument. For example, set `config_lists = { to = ["ops@example.org", "alerts@example.org"] }` on an [email channel](docs/resources/notification_channel.md).
- Inspect public connection settings, credential references and saved SSH host key metadata. The provider compares the saved pin with the configured endpoint without contacting the SSH server.
- Check retention counts, default and system flags, naming patterns, schedules, exclusions and notification events by channel through the existing template lookups.
- Check recovery kit download records on encryption profiles and inspect credential types, timestamps and reported secret presence. The provider never retrieves recovery kits or credential values.

### Upgrading from v0.1.0

No manual state migration is required. If you pinned `0.1.0`, update the version constraint to `0.2.0`, run `tofu init -upgrade` or `terraform init -upgrade`, then review the plan. Existing scalar `config` settings remain valid. Supply each setting in only one of `config` and `config_lists`.

Refresh stores additional lookup metadata in state, including public connection paths and hostnames. Protect state and saved plans accordingly. The new data sources are opt-in. The [API mapping](docs/api-contract.md) explains availability and permissions, including the limits on global notification routing.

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
