# dbackup_connection_health (Data Source)

Latest recorded check for a visible connection. No active probe is triggered. Requires read access to that connection type. Fields are null before the first check. Values reflect the time of the read and can change between plans.

## Example usage

```hcl
data "dbackup_connection_health" "example" {
  adapter_id = "CONNECTION_ID"
}

output "connection_health_result" {
  value = data.dbackup_connection_health.example.status
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `adapter_id` | `string` | required | Connection ID. |
| `last_passed_at` | `string` | computed | Last successful check (UTC), if any. |
| `latency_ms` | `number` | computed | Most recent check duration in milliseconds. |
| `since` | `string` | computed | Start of the current status (UTC). |
| `status` | `string` | computed | ONLINE, DEGRADED or OFFLINE. |
