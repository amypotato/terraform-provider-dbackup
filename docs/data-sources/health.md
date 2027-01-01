# dbackup_health (Data Source)

DBackup process and database health. An unavailable service fails the read. The health endpoint requires no extra grants. Values reflect the time of the read and can change between plans.

## Example usage

```hcl
data "dbackup_health" "example" {
}

output "health_result" {
  value = data.dbackup_health.example.status
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `database` | `string` | computed | Database connection status. |
| `status` | `string` | computed | Service status. |
| `uptime_seconds` | `number` | computed | Process uptime in seconds at read time. |
