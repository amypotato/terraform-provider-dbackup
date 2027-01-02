# DBackup 5.1.0 and 5.2.0 API mapping

The provider builds on the [generated client](../internal/client/api/README.md). The [HTTP wrapper](../internal/client/client.go) owns authentication, timeouts, retries and response checks. Resource-specific mappings live in [internal/provider](../internal/provider). Paths below are relative to the configured endpoint, including its `/api` suffix.

## DBackup 5.2.0

The generated client uses the [5.2.0 schema](../internal/client/api/README.md). The new restore-target operation stays outside the provider lifecycle. Existing single-file SQLite sources keep their `config.path` in state. The [SQLite adapter](https://github.com/Skyfay/DBackup/blob/v5.2.0/src/lib/adapters/database/sqlite/databases.ts) also accepts `config.databases` as an array of name and path pairs. The provider maps those pairs to `database_files`, as it does for Firebird. Jobs and assignments refer to the names.

Connection data sources read the saved `metadata.healthCheckIntervalMinutes` override for healthy connections. A null result can mean inheritance, an older server or unavailable metadata. The provider leaves metadata untouched on edits because replacing it could discard unrelated settings.

## Ownership and refresh

| Object | Read | Write behavior |
|---|---|---|
| Job | Filter `GET /jobs` by ID locally | POST the collection, PUT changed fields or DELETE the individual job |
| Source, directory, destination or channel | Filter `GET /adapters` by type, storage role and ID | POST the collection. Edits send changed public settings as a complete map. Only a version change resubmits secrets. Adapter changes replace the connection |
| Saved credential | `GET /credentials/{id}` | Create or rotate with write-only data. Refresh metadata only |
| Customer tenant | `GET /tenants/{id}` | POST, PATCH and ordinary DELETE. A 404 can mean lost access |
| Membership | `GET /tenants/{tenant}/members` | Check before POST because it can change an existing user. Update the group in place |
| Manual assignment | `GET /adapters/{source}/database-assignments` | PUT one database and its tenant. A null tenant takes it back. Check current ownership before writes. The API has no atomic compare-and-set |
| Assignment rule | `GET /adapters/{source}/database-assignments/rules` | Ignore ended rules. Replace a rule on edit |
| Sharing policy | `GET /adapters/{id}/share` | PUT the recipient set. Removal is an explicitly confirmed PUT with no recipients |

Each managed object has a stable string `id` and an equivalent Terraform identity field. Creates save the returned or composite ID alongside the plan. Updates preserve the ID. The next refresh reads server values. Authorization and transport errors stop refresh. An absent item in a valid collection drops out of state. Never reuse state across tenants.

The provider uses fixed additional reads for `/templates`, `/vault/keys`, `/api-keys` and `/system/timezone`. No provider operation calls a UI server action. The [live method matrix](../discovery/COVERAGE.md) records which calls the release specification omits.

## Operational data sources

`scheduler` reads `schedulerTimezone` directly from `GET /system/timezone` with an authenticated API key. Job lookups use the preset schedule when linked. The server supplies `overview.nextRunAt` on `GET /jobs`. Paused jobs and schedules with no known next occurrence return null.

`health` reads `GET /health`. `connection_health` reads `GET /adapters/{id}/health-history?limit=1` and omits error messages. `job_status` verifies visibility with `GET /jobs` before reading `GET /jobs/{id}/runs`, since an inaccessible ID can otherwise look like a job with no runs. The newest run comes last in v5.1.0. No data source executes jobs or initiates health probes.

## Notification and credential inventories

Each inventory uses one list request, including when names repeat. An empty list produces a known empty set and map. A denied read or duplicate ID fails the lookup.

| Data source | Request | Grant | Scope |
|---|---|---|---|
| `dbackup_notification_channels` | `GET /adapters?type=notification` | `notifications:read` | Visible channels and saved health. Shared channels omit credential references. |
| `dbackup_credentials` and `dbackup_credential` | `GET /credentials` | `credentials:read` | Profile metadata, descriptions and known presence flags. Descriptions are plain text in state. |
| `dbackup_notification_template` | `GET /templates` | `templates:read` | The template’s flags, channel filters and explicit job links. No job list request is needed. |

A non-admin tenant key with only `templates:read` returned a linked paused job’s ID on both 5.1.0 and 5.2.0. The same key received HTTP 403 for `GET /jobs`.

## Global settings and notification routing

`dbackup_settings` reads [GET /settings/system-tasks](https://github.com/Skyfay/DBackup/blob/v5.1.0/src/app/api/settings/system-tasks/route.ts) with `settings:read`. Each row includes the scheduler timezone. The read exposes task configuration only. It never runs a task or downloads the configuration database. Use `dbackup_scheduler` for the timezone alone without the settings grant.

On a disposable 5.1.0 instance the settings key could read 11 tasks. The configuration backup task is visible even though changing or starting it requires a platform-admin session.

DBackup renders global default channels and event overrides from its [dashboard settings model](https://github.com/Skyfay/DBackup/blob/v5.2.0/src/services/system/settings-model.ts) and saves them through [UI server actions](https://github.com/Skyfay/DBackup/blob/v5.2.0/src/app/actions/settings/notification-settings.ts). Neither 5.1.0 nor 5.2.0 exposes these settings through an API-key route. Manage system event routing in the DBackup UI. Notification logs show past activity and cannot establish current routing. Job templates and channel configuration remain independent of these settings.

## Job fields

[Example response fixture](../internal/provider/testdata/job.json) · [Request and response mapping](../internal/provider/job.go)

| Provider field | DBackup field | Handling |
|---|---|---|
| `name`, `enabled`, `schedule` | Same names | Preserve omitted fields on PUT |
| `source_id`, `databases`, `all_databases` | `sourceId`, `databases` | Send a list and parse a JSON string on read. An empty list means all databases when a source exists |
| `destinations` | `destinations` | Convert ordered entries to `configId`, zero-based `priority` and nullable `retentionPolicyId`. The latter is missing from the generated input schema |
| `folders` | `sources` | Ordered directories with `configId`, `priority`, `path`, `excludePatterns`, `excludePatternPresetIds` and `stopContainers` |
| `schedule_preset_id`, `naming_template_id`, `encryption_profile_id` | `schedulePresetId`, `namingTemplateId`, `encryptionProfileId` | Clear links explicitly with null |
| `notification_ids`, `notification_template_ids` | `notificationIds`, `notificationTemplateIds` | Read `notifications[].id` and `notificationTemplates[].templateId`. Clear using empty arrays |
| `notification_events` | `notificationEvents` | Direct channel event filter |
| `compression`, `pg_compression` | `compression`, `pgCompression` | Empty PostgreSQL value restores the legacy setting |
| `backup_mode`, `full_every_days`, `verify_by_hash`, `skip_verification` | `backupMode`, `fullEveryDays`, `verifyByHash`, `skipVerification` | File chain and verification settings |

Partial writes use generated methods that accept a request body. This preserves the distinction between an omitted field, an explicit null and an empty collection. A schedule-only change sends just the schedule. An edit within an ordered list sends the complete list.

## Provider design and review

[OpenTofu’s provider guide](https://opentofu.org/docs/language/providers/) points developers to the Terraform plugin documentation. The POC uses the same protocol 6 implementation with both CLIs. These checks cover the places where the DBackup API affects provider behavior.

| Review area | Decision and verification |
|---|---|
| [Go interfaces](https://go.dev/wiki/CodeReviewComments#interfaces) | Keep a concrete client and use the generated HTTP interface. Compile-time checks verify framework capabilities. [HTTP fixtures](../internal/provider/lifecycle_test.go) exercise real request encoding and filtering. |
| [Create and plan consistency](https://developer.hashicorp.com/terraform/plugin/framework/resources/create) | Keep known planned attributes and set the computed ID. A missing credential payload fails before creation. The [CLI tests](../test/acceptance.py) require a clean plan after apply and import. |
| [Write-only arguments](https://developer.hashicorp.com/terraform/plugin/framework/resources/write-only-arguments) | Read sensitive inputs only from configuration. Confirm that a public edit omits secrets, rotation sends them and the CLI leaves them out of saved plans and state. |
| [Refresh](https://developer.hashicorp.com/terraform/plugin/framework/resources/read) and [delete](https://developer.hashicorp.com/terraform/plugin/framework/resources/delete) | Treat confirmed absence as success on delete. Check a 404 with the resource read because scope changes can hide objects. Tests cover missing, visible, forbidden and malformed responses. |
| Shared destinations | Compare the explicit recipient set and all-tenants flag with prior state immediately before writing. A change to either invalidates the plan. The API does not expose a recipient snapshot for all-tenants policies, so the check cannot detect changes to the population of that group. |

## Adapter validation

The provider validates known public settings during configuration and again before writing. Unknown expressions are deferred. Ports must be in 1–65535 and HTTP endpoints must have a host and no embedded credentials. Redis and Valkey use numeric database indexes from 0 to 15. S3 settings depend on the adapter. AWS needs a bucket and region, generic S3 a bucket and endpoint, R2 a bucket and account ID, and Hetzner a bucket and path prefix.

The [validation rules](../internal/provider/settings.go) also cover SSH authentication modes, storage options, notification priorities, webhook methods and delivery settings. This is a subset of DBackup validation. The server still checks credentials and connectivity. Existing saved secrets need not be supplied during import.

## Database inventory

`dbackup_database_catalog` follows every page of `GET /databases/list?server=ID` and checks source visibility even on empty pages. The cache can be stale. Use `last_read_at` to enforce your freshness policy. Job IDs and uncovered names are null without `jobs:read`. Last backup timestamps describe retained history, independently of current coverage.

`dbackup_live_databases` calls the audited `GET /adapters/{id}/databases` and can connect to the saved source during planning. It does not refresh the catalog. Both reads require `sources:view`. Avoid using an empty list to configure job selection, since DBackup treats that as all databases.
