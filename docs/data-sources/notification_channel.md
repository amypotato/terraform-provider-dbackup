# dbackup_notification_channel (Data Source)

Find one notification channel visible in this tenant. The lookup requires `notifications:read`. Use the channel ID in a job’s `notification_ids` for direct delivery.

## Example usage

```hcl
data "dbackup_notification_channel" "example" {
  name = "Backup failures"
}

output "notification_channel_id" {
  value = data.dbackup_notification_channel.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `adapter` | `string` | computed | DBackup adapter identifier. |
| `config` | `map(string)` | computed | Allowlisted public settings as strings, including SQLite path, local basePath and SFTP host, port, username and pathPrefix. Null for provided connections. Secrets, URLs and unknown fields are omitted. |
| `credential_id` | `string` | computed | Visible primary credential reference. |
| `host_local` | `bool` | computed | Marked host-local by DBackup. Null for provided connections. |
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
| `provided` | `bool` | computed | Shared with this tenant by another tenant. |
| `ssh_credential_id` | `string` | computed | Visible SSH credential reference. |
