# DBackup provider reference

Generated with `make docs`. See [the guide](../README.md) for permissions, defaults and import IDs.

## Provider

Manage a DBackup instance with a tenant-scoped API key.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `api_key` | `string` | optional, sensitive | Bearer credential. Defaults to DBACKUP_API_KEY. |
| `endpoint` | `string` | optional | HTTPS base URL ending in /api. Defaults to DBACKUP_ENDPOINT. |

## dbackup_connection_share

Exclusive sharing policy for one channel or destination. Removing a destination share can delete customer backups.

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

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `data_wo` | `map(string)` | optional, sensitive, write only | Complete profile payload, e.g. username and password. |
| `data_wo_version` | `number` | optional | Set alongside the write-only value. Change to rotate the secret. |
| `description` | `string` | optional | Optional profile description. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Profile name. |
| `type` | `string` | required | Credential profile type. |

## dbackup_database_assignment_rule

Assign matching databases to a tenant. Rule edits replace the rule. Import with source_id/rule_id.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `pattern` | `string` | required | Database name pattern, e.g. shop_*. |
| `priority` | `number` | optional, computed | Rule priority from -1000 to 1000. |
| `source_id` | `string` | required | Shared database source. |
| `tenant_id` | `string` | required | Receiving tenant. |

## dbackup_destination

A DBackup storage connection. Use a saved credential or write-only secrets.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `adapter` | `string` | required | DBackup adapter identifier. Changes replace the connection. |
| `config` | `map(string)` | optional | Non-secret scalar settings using DBackup field names. Booleans and ports are converted on write. |
| `credential_id` | `string` | optional | Existing primary credential. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Connection name. |
| `secrets_wo` | `map(string)` | optional, sensitive, write only | Inline secret fields such as password or webhookUrl. Never stored in state. |
| `secrets_wo_version` | `number` | optional | Set alongside the write-only value. Change to rotate the secret. |
| `ssh_credential_id` | `string` | optional | Existing SSH credential. |

## dbackup_directory_source

A DBackup storage connection. Use a saved credential or write-only secrets.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `adapter` | `string` | required | DBackup adapter identifier. Changes replace the connection. |
| `config` | `map(string)` | optional | Non-secret scalar settings using DBackup field names. Booleans and ports are converted on write. |
| `credential_id` | `string` | optional | Existing primary credential. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Connection name. |
| `secrets_wo` | `map(string)` | optional, sensitive, write only | Inline secret fields such as password or webhookUrl. Never stored in state. |
| `secrets_wo_version` | `number` | optional | Set alongside the write-only value. Change to rotate the secret. |
| `ssh_credential_id` | `string` | optional | Existing SSH credential. |

## dbackup_job

A database, file or combined backup job. Starts paused by default.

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

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `adapter` | `string` | required | DBackup adapter identifier. Changes replace the connection. |
| `config` | `map(string)` | optional | Non-secret scalar settings using DBackup field names. Booleans and ports are converted on write. |
| `credential_id` | `string` | optional | Existing primary credential. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Connection name. |
| `secrets_wo` | `map(string)` | optional, sensitive, write only | Inline secret fields such as password or webhookUrl. Never stored in state. |
| `secrets_wo_version` | `number` | optional | Set alongside the write-only value. Change to rotate the secret. |
| `ssh_credential_id` | `string` | optional | Existing SSH credential. |

## dbackup_source

A DBackup database connection. Use a saved credential or write-only secrets.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `adapter` | `string` | required | DBackup adapter identifier. Changes replace the connection. |
| `config` | `map(string)` | optional | Non-secret scalar settings using DBackup field names. Booleans and ports are converted on write. |
| `credential_id` | `string` | optional | Existing primary credential. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Connection name. |
| `secrets_wo` | `map(string)` | optional, sensitive, write only | Inline secret fields such as password or webhookUrl. Never stored in state. |
| `secrets_wo_version` | `number` | optional | Set alongside the write-only value. Change to rotate the secret. |
| `ssh_credential_id` | `string` | optional | Existing SSH credential. |

## dbackup_tenant

A customer tenant. Requires a home-tenant key. Never forces deletion of a populated tenant.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Tenant name. |
| `shares_with_customers` | `bool` | optional, computed | Allow this tenant to share connections. |

## dbackup_tenant_member

An existing account's membership. Import with tenant_id/user_id.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `group_id` | `string` | required | Group within the tenant. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `tenant_id` | `string` | required | Tenant ID. |
| `user_id` | `string` | required | Existing account ID. |

## Data sources

Supply exactly one of `name` or `id`. Each data source returns both attributes. Names are case-sensitive and must be unique within the visible collection.

- `dbackup_api_key`
- `dbackup_credential`
- `dbackup_destination`
- `dbackup_directory_source`
- `dbackup_encryption_profile`
- `dbackup_exclude_pattern_preset`
- `dbackup_group`
- `dbackup_job`
- `dbackup_naming_template`
- `dbackup_notification_channel`
- `dbackup_notification_template`
- `dbackup_retention_policy`
- `dbackup_schedule_preset`
- `dbackup_source`
- `dbackup_tenant`
- `dbackup_user`
