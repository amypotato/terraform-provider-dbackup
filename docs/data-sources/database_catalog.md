# dbackup_database_catalog (Data Source)

Read cached database inventory for one source without contacting the database. Requires sources:view. For coverage assertions grant jobs:read and check coverage_available, last_read_at and last_read_failed before interpreting empty sets. Values reflect the time of the read and can change between plans.

## Example usage

```hcl
data "dbackup_database_catalog" "example" {
  source_id = "SOURCE_ID"
}

output "database_catalog_result" {
  value = data.dbackup_database_catalog.example.uncovered_database_names
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `coverage_available` | `bool` | computed | Whether the key can see job coverage. |
| `database_names` | `set(string)` | computed | Names in the cached inventory. |
| `databases` | `list(object)` | computed | Cached inventory ordered by name. Redis and Valkey appear as whole instances. |
| `databases[].job_ids` | `set(string)` | computed | Enabled covering job IDs, null without coverage access. |
| `databases[].kind` | `string` | computed | database or instance. |
| `databases[].last_backup_at` | `string` | computed | Most recent retained backup reported by DBackup, if visible. |
| `databases[].name` | `string` | computed | Database or instance name. |
| `databases[].size_bytes` | `number` | computed | Reported size when known. |
| `databases[].table_count` | `number` | computed | Reported table count when known. |
| `last_read_at` | `string` | computed | Last complete inventory read, null if never read. |
| `last_read_failed` | `bool` | computed | Whether the last attempt to refresh inventory failed. |
| `source_id` | `string` | required | Saved database source ID. |
| `uncovered_database_names` | `set(string)` | computed | Names without an enabled job. Null when job coverage is unavailable. |
