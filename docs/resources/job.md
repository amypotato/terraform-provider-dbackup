# dbackup_job (Resource)

A database, file or combined backup job. Starts paused by default.

**Access** — `jobs:read` and `jobs:write`.

Replace the source, destination and retention policy IDs. Review the schedule in the scheduler’s time zone before enabling the job. Choose a database source, folders, or both. For database backups, list the databases or explicitly include future databases with `all_databases = true`.

Preserve the order of destinations. Use a named retention policy and choose either direct channels or notification templates. Resolve inline retention or mixed notification settings in DBackup before editing an imported job.

## Example usage

```hcl
resource "dbackup_job" "example" {
  name      = "orders-archive"
  schedule  = "0 2 * * *"
  enabled   = false
  source_id = "SOURCE_ID"
  databases = ["orders"]

  destinations = [{
    adapter_id          = "DESTINATION_ID"
    retention_policy_id = "POLICY_ID"
  }]
}
```

## Schema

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

## Import

Write matching configuration and replace `JOB_ID` with the actual ID. Run the import command or use an import block, then review the plan.

```sh
tofu import dbackup_job.example JOB_ID
```

```hcl
import {
  to = dbackup_job.example
  id = "JOB_ID"
}
```

Terraform 1.12 and newer also accept `identity = { id = "JOB_ID" }` in place of the import block's `id` argument.
