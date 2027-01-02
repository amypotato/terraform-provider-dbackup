# DBackup provider roadmap

## v0.1 goal

Manage a scheduled backup on an existing DBackup instance. Operators should be able to import a job, change its schedule, repair drift and remove the job while keeping existing backups accessible.

The provider supports DBackup 5.1.0 and 5.2.0. See the [quick start](README.md), [generated reference](docs/reference.md), [tested versions](docs/compatibility.md) and [API discovery results](discovery/README.md). Check off work here when it lands on main.

## Implemented features

- [x] Generate a Go client from the pinned OpenAPI document. Authenticate with tenant-scoped bearer keys and support provider aliases.
- [x] Manage database, directory and combined jobs, ordered destinations, retention, schedules, notifications and encryption profile references.
- [x] Manage connections, credentials, tenant membership, tenants, sharing and database assignment rules. Use write-only inputs and version counters for secret rotation.
- [x] Look up existing objects, including templates, vault profiles and API key metadata.
- [x] Test create, import, drift repair, refresh, destroy and upgrades from a pinned release with both CLIs.
- [x] Build and smoke-test packages on Linux, macOS and Windows for AMD64 and ARM64. Prepare signed checksums, attestations and SBOMs in the release workflow.

## Feature work and verification

| Work | Acceptance criterion |
| --- | --- |
| Manual database assignments | Import and manage one database on a shared source without changing other assignments or rules. |
| Adapter validation | Catch invalid known adapter settings before writes. Keep secrets out of diagnostics and defer unknown values. |
| Health and status | Expose read-only operational data separately from managed configuration. |
| Backup retention | Create a real backup in a disposable instance and verify the contents remain accessible after job destruction. |
| Lost access | Revoke permissions during refresh, check state and remote objects survive and confirm convergence after restoring access. |
| Job lifecycle | Pause and resume, reorder destinations, change retention and recover from external deletion. Verify identities and clean plans. |
| CI | Report Go coverage and provide a repeatable API regeneration job with reviewable output. |

## Publication

Follow the [release guide](docs/releasing.md).

- [ ] Review redistribution of the upstream GPL-3.0 specification and generated code alongside the project's MIT license.
- [ ] Configure the release signing subkey and verify the environment and tag restrictions.
- [ ] Publish a release candidate and verify signatures, attestations, inventories and installation from the actual archives.
- [ ] Publish a stable release, register the public key and provider in the OpenTofu Registry and exercise a clean install without a mirror.
- [ ] Move the state upgrade baseline to a published release.

## Upstream dependency

Global notification routing requires an authenticated DBackup API for default channel IDs, event overrides, enabled flags, user notification modes and reminder intervals. Track this separately from job templates. Verify platform access and inheritance before adding a provider data source. See [API observations](docs/api-contract.md#global-settings-and-notification-routing).

## Further checks

Exercise minimum permissions and tenant boundaries, credential rotation against a real service, notification delivery to a local fixture and collection reads at normal quotas. Recheck API behavior and the compatibility matrix before supporting other DBackup versions.

Keep run, restore and purge operations outside provider resource lifecycles. Use references for objects only manageable in the UI or with platform administrator access. Revisit these limits when the bearer API changes.
