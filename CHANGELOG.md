# Changelog

## Unreleased

### Added

- Read service health, latest connection checks and job run status without triggering an operation.
- CI installs and exercises the packaged provider on Linux, macOS and Windows for AMD64 and ARM64. Tagged releases publish the tested archives.
- Tagged releases include per-platform SPDX dependency inventories, GPG-signed checksums and [verifiable build provenance](docs/releasing.md#build-provenance) for packages and binaries.
- Manage paused or scheduled database, directory and combined backup jobs. Configure destinations in upload order, retention policies, encryption profile references and notifications.
- Manage database sources, directory sources, storage destinations, notification channels and saved credentials. Rotate secrets using write-only arguments and version counters.
- Manage individual database assignments. Ending an assignment returns future backups to the source tenant and preserves assignment history.
- Manage customer tenants, tenant memberships, database assignment rules and connection sharing policies. Withdrawing a shared destination can delete customer backups. Review the impact in DBackup before enabling `allow_unshare`.
- Look up existing objects by exact name or ID with [16 data sources](docs/reference.md#data-sources), including read-only templates and encryption profiles.
- Import managed resources by ID. Terraform 1.12 and newer also support identity-based import. Review the first plan for local rotation counters and sharing consent.

### Changed

- Connections now validate public adapter settings before writes. Check required storage fields, HTTP endpoints, ports and channel options if a previously accepted configuration fails validation. Redis and Valkey database indexes are sent as numbers.

### Fixed

- Refresh now preserves the resource identity required by the provider framework when an object disappears outside the provider. This allows OpenTofu and Terraform 1.11 to plan its recreation.

### Preview compatibility

Use OpenTofu or Terraform 1.11 or newer. The [compatibility matrix](docs/compatibility.md) lists the versions tested against DBackup 5.1.0. The `local/dbackup` mirror version `0.1.0` is a development label.
