# dbackup_notification_channels (Data Source)

All notification channels visible to the tenant API key. Requires notifications:read. Includes shared channels. This read omits configuration and error messages and never sends a test notification. Values reflect the time of the read and can change between plans.

## Example usage

```hcl
data "dbackup_notification_channels" "example" {
}

output "notification_channels_result" {
  value = data.dbackup_notification_channels.example.channel_ids
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `channel_ids` | `set(string)` | computed | IDs of visible channels. Empty when none are visible. |
| `channels` | `map(object)` | computed | Visible channels keyed by ID. Names need not be unique. |
| `channels[].adapter` | `string` | computed | DBackup adapter identifier, such as email. |
| `channels[].credential_id` | `string` | computed | Primary credential ID. Null for provided channels or when no profile is linked. |
| `channels[].last_health_check` | `string` | computed | Time of the last health check (RFC 3339). Null when unavailable. |
| `channels[].last_status` | `string` | computed | Last status reported by DBackup. Null when unavailable. |
| `channels[].name` | `string` | computed | Notification channel name. |
| `channels[].provided` | `bool` | computed | Shared with this tenant by another tenant. |
