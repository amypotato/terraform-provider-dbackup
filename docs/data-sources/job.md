# dbackup_job (Data Source)

Find one job visible in this tenant. The lookup requires `jobs:read`. Resolve an existing backup job without taking ownership of its schedule.

## Example usage

```hcl
data "dbackup_job" "example" {
  name = "orders-nightly"
}

output "job_id" {
  value = data.dbackup_job.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `enabled` | `bool` | computed | Whether the job is enabled. |
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
| `next_run_at` | `string` | computed | Next execution calculated by DBackup (RFC 3339). Null when paused or no next occurrence is known. |
| `schedule` | `string` | computed | Effective cron expression in the scheduler time zone. A linked preset takes precedence. |
