# dbackup_scheduler (Data Source)

DBackup scheduler settings. Requires an authenticated API key with no additional permission. Values reflect the time of the read and can change between plans.

## Example usage

```hcl
data "dbackup_scheduler" "example" {
}

output "scheduler_result" {
  value = data.dbackup_scheduler.example.timezone
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `timezone` | `string` | computed | Instance time zone used to evaluate cron schedules. |
