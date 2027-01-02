# DBackup provider reference

Generated with `make docs`. See [provider setup](index.md) and [compatibility](compatibility.md).

## Provider

Manage a DBackup instance with a tenant-scoped API key.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `api_key` | `string` | optional, sensitive | Bearer credential. Defaults to DBACKUP_API_KEY. |
| `endpoint` | `string` | optional | HTTPS base URL ending in /api. Defaults to DBACKUP_ENDPOINT. |

## dbackup_connection_share

Exclusive sharing policy for one channel or destination. Removing a destination share can delete customer backups.

[Usage and import](resources/connection_share.md)

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `adapter_id` | `string` | required | Owned connection ID. |
| `all_tenants` | `bool` | optional, computed | Share with all current and future tenants. |
| `allow_unshare` | `bool` | optional, computed | Allow destructive withdrawal, including deletion of customer backups. Apply before destroying. |
| `encrypted_only` | `bool` | optional, computed | Require encryption on a shared destination. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `own_recipients` | `bool` | optional, computed | Allow recipients on shared email channels. |
| `tenant_ids` | `set(string)` | optional | Recipient tenant IDs. |

## dbackup_credential

A saved login. Creation requires data_wo and data_wo_version. Import never reveals credentials.

[Usage and import](resources/credential.md)

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `data_wo` | `map(string)` | optional, sensitive, write only | Complete profile payload, e.g. username and password. |
| `data_wo_version` | `number` | optional | Set alongside the write-only value. Change to rotate the secret. |
| `description` | `string` | optional | Optional profile description. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Profile name. |
| `type` | `string` | required | Credential profile type. |

## dbackup_database_assignment

Manually assign one database to a customer tenant. Destroy takes the database back for future backups.

[Usage and import](resources/database_assignment.md)

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `database` | `string` | required | Exact database name. Changes replace the assignment. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `source_id` | `string` | required | Shared database source. Changes replace the assignment. |
| `tenant_id` | `string` | required | Customer tenant receiving future backups. |

## dbackup_database_assignment_rule

Assign matching databases to a tenant. Rule edits replace the rule. Import with source_id/rule_id.

[Usage and import](resources/database_assignment_rule.md)

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `pattern` | `string` | required | Database name pattern, e.g. shop_*. |
| `priority` | `number` | optional, computed | Rule priority from -1000 to 1000. |
| `source_id` | `string` | required | Shared database source. |
| `tenant_id` | `string` | required | Receiving tenant. |

## dbackup_destination

A DBackup storage connection. Use a saved credential or write-only secrets.

[Usage and import](resources/destination.md)

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `adapter` | `string` | required | DBackup adapter identifier. Changes replace the connection. |
| `config` | `map(string)` | optional | Non-secret scalar settings using DBackup field names. Booleans and ports are converted on write. |
| `config_lists` | `map(list(string))` | optional | Public ordered lists of strings. Use to for email recipients or database for MySQL, MariaDB, Postgres, MongoDB, MSSQL, Azure SQL, D1 and Firebird. Each key belongs in only one settings map. |
| `credential_id` | `string` | optional | Existing primary credential. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Connection name. |
| `secrets_wo` | `map(string)` | optional, sensitive, write only | Inline secret fields such as password or webhookUrl. Never stored in state. |
| `secrets_wo_version` | `number` | optional | Set alongside the write-only value. Change to rotate the secret. |
| `ssh_credential_id` | `string` | optional | Existing SSH credential. |

## dbackup_directory_source

A DBackup storage connection. Use a saved credential or write-only secrets.

[Usage and import](resources/directory_source.md)

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `adapter` | `string` | required | DBackup adapter identifier. Changes replace the connection. |
| `config` | `map(string)` | optional | Non-secret scalar settings using DBackup field names. Booleans and ports are converted on write. |
| `config_lists` | `map(list(string))` | optional | Public ordered lists of strings. Use to for email recipients or database for MySQL, MariaDB, Postgres, MongoDB, MSSQL, Azure SQL, D1 and Firebird. Each key belongs in only one settings map. |
| `credential_id` | `string` | optional | Existing primary credential. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Connection name. |
| `secrets_wo` | `map(string)` | optional, sensitive, write only | Inline secret fields such as password or webhookUrl. Never stored in state. |
| `secrets_wo_version` | `number` | optional | Set alongside the write-only value. Change to rotate the secret. |
| `ssh_credential_id` | `string` | optional | Existing SSH credential. |

## dbackup_job

A database, file or combined backup job. Starts paused by default.

[Usage and import](resources/job.md)

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `all_databases` | `bool` | optional, computed | Include every database, including future databases. |
| `backup_mode` | `string` | optional, computed | FULL (default) or INCREMENTAL for jobs with folders. |
| `compression` | `string` | optional, computed | Archive compression. |
| `databases` | `set(string)` | optional | Explicit database selection. |
| `destinations` | `list(object)` | required | Storage destinations in upload order. |
| `destinations[].adapter_id` | `string` | required | Storage destination ID. |
| `destinations[].retention_policy_id` | `string` | optional | Existing retention policy. |
| `enabled` | `bool` | optional, computed | Run on schedule. |
| `encryption_profile_id` | `string` | optional | Existing vault encryption profile ID. |
| `folders` | `list(object)` | optional | Directory sources in backup order. |
| `folders[].adapter_id` | `string` | required | Directory source ID. |
| `folders[].exclude_patterns` | `set(string)` | optional | File exclusion patterns. |
| `folders[].exclude_preset_ids` | `set(string)` | optional | Existing exclusion preset IDs. |
| `folders[].path` | `string` | required | Directory relative to the source. |
| `folders[].stop_containers` | `bool` | optional, computed | Allow stopping containers when backing up a Docker volume. |
| `full_every_days` | `number` | optional, computed | Start a fresh incremental chain every 1 to 365 days. Defaults to 7. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Unique job name. |
| `naming_template_id` | `string` | optional | File naming template. |
| `notification_events` | `string` | optional, computed | Direct channel events, e.g. FAILED or PARTIAL\|FAILED. |
| `notification_ids` | `set(string)` | optional | Direct notification channels. Conflicts with notification templates. |
| `notification_template_ids` | `list(string)` | optional | Notification template IDs in priority order. |
| `pg_compression` | `string` | optional | PostgreSQL dump compression. NONE, GZIP:0–9, LZ4:0–9 or ZSTD:1–22. Omit for legacy compression. |
| `schedule` | `string` | required | Five-field cron in the scheduler time zone, also required with a preset. |
| `schedule_preset_id` | `string` | optional | Linked schedule preset. |
| `skip_verification` | `bool` | optional, computed | Skip backup verification. |
| `source_id` | `string` | optional | Database source. Optional for directory-only jobs. |
| `verify_by_hash` | `bool` | optional, computed | Hash each file when checking for changes. |

## dbackup_notification_channel

A DBackup notification connection. Use a saved credential or write-only secrets.

[Usage and import](resources/notification_channel.md)

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `adapter` | `string` | required | DBackup adapter identifier. Changes replace the connection. |
| `config` | `map(string)` | optional | Non-secret scalar settings using DBackup field names. Booleans and ports are converted on write. |
| `config_lists` | `map(list(string))` | optional | Public ordered lists of strings. Use to for email recipients or database for MySQL, MariaDB, Postgres, MongoDB, MSSQL, Azure SQL, D1 and Firebird. Each key belongs in only one settings map. |
| `credential_id` | `string` | optional | Existing primary credential. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Connection name. |
| `secrets_wo` | `map(string)` | optional, sensitive, write only | Inline secret fields such as password or webhookUrl. Never stored in state. |
| `secrets_wo_version` | `number` | optional | Set alongside the write-only value. Change to rotate the secret. |
| `ssh_credential_id` | `string` | optional | Existing SSH credential. |

## dbackup_source

A DBackup database connection. Use a saved credential or write-only secrets.

[Usage and import](resources/source.md)

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `adapter` | `string` | required | DBackup adapter identifier. Changes replace the connection. |
| `config` | `map(string)` | optional | Non-secret scalar settings using DBackup field names. Booleans and ports are converted on write. |
| `config_lists` | `map(list(string))` | optional | Public ordered lists of strings. Use to for email recipients or database for MySQL, MariaDB, Postgres, MongoDB, MSSQL, Azure SQL, D1 and Firebird. Each key belongs in only one settings map. |
| `credential_id` | `string` | optional | Existing primary credential. |
| `database_files` | `map(string)` | optional | Database names mapped to file paths for SQLite over SSH (DBackup 5.2.0) or Firebird. Use the names in job databases. For a single SQLite file, config.path remains supported instead. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Connection name. |
| `secrets_wo` | `map(string)` | optional, sensitive, write only | Inline secret fields such as password or webhookUrl. Never stored in state. |
| `secrets_wo_version` | `number` | optional | Set alongside the write-only value. Change to rotate the secret. |
| `ssh_credential_id` | `string` | optional | Existing SSH credential. |

## dbackup_tenant

A customer tenant. Requires a home-tenant key. Never forces deletion of a populated tenant.

[Usage and import](resources/tenant.md)

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Tenant name. |
| `shares_with_customers` | `bool` | optional, computed | Allow this tenant to share connections. |

## dbackup_tenant_member

An existing account's membership. Import with tenant_id/user_id.

[Usage and import](resources/tenant_member.md)

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `group_id` | `string` | required | Group within the tenant. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `tenant_id` | `string` | required | Tenant ID. |
| `user_id` | `string` | required | Existing account ID. |

## Data sources

For object lookups, supply exactly one of `name` or `id`. The lookup returns both. Operational and inventory data sources have separate inputs. Names must match exactly and be unique within the visible collection.

- [`dbackup_api_key`](data-sources/api_key.md)
- [`dbackup_connection_health`](data-sources/connection_health.md)
- [`dbackup_credential`](data-sources/credential.md)
- [`dbackup_credentials`](data-sources/credentials.md)
- [`dbackup_database_catalog`](data-sources/database_catalog.md)
- [`dbackup_destination`](data-sources/destination.md)
- [`dbackup_directory_source`](data-sources/directory_source.md)
- [`dbackup_encryption_profile`](data-sources/encryption_profile.md)
- [`dbackup_exclude_pattern_preset`](data-sources/exclude_pattern_preset.md)
- [`dbackup_group`](data-sources/group.md)
- [`dbackup_health`](data-sources/health.md)
- [`dbackup_job`](data-sources/job.md)
- [`dbackup_job_status`](data-sources/job_status.md)
- [`dbackup_jobs`](data-sources/jobs.md)
- [`dbackup_live_databases`](data-sources/live_databases.md)
- [`dbackup_naming_template`](data-sources/naming_template.md)
- [`dbackup_notification_channel`](data-sources/notification_channel.md)
- [`dbackup_notification_channels`](data-sources/notification_channels.md)
- [`dbackup_notification_template`](data-sources/notification_template.md)
- [`dbackup_retention_policy`](data-sources/retention_policy.md)
- [`dbackup_schedule_preset`](data-sources/schedule_preset.md)
- [`dbackup_scheduler`](data-sources/scheduler.md)
- [`dbackup_settings`](data-sources/settings.md)
- [`dbackup_source`](data-sources/source.md)
- [`dbackup_tenant`](data-sources/tenant.md)
- [`dbackup_user`](data-sources/user.md)
