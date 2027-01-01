# dbackup_notification_template (Data Source)

Find one notification template visible in this tenant. The lookup requires `templates:read`. Check `events_by_channel` by channel ID, then use the template ID in `notification_template_ids`. Omit direct notification channels from that job.

## Example usage

```hcl
data "dbackup_notification_template" "example" {
  name = "Failed jobs"
}

output "notification_template_id" {
  value = data.dbackup_notification_template.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `channel_ids` | `set(string)` | computed | Bound notification channel IDs. |
| `events_by_channel` | `map(set(string))` | computed | Event filters keyed by channel ID, e.g. FAILED and PARTIAL. No channel settings. |
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
