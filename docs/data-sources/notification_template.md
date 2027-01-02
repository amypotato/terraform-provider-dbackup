# dbackup_notification_template (Data Source)

Find one notification template visible in this tenant. The lookup requires `templates:read`. Check `events_by_channel` by channel ID and `job_ids` for explicit associations. A default template does not establish global event routing. Use the template ID in `notification_template_ids` and omit direct notification channels from that job.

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
| `is_default` | `bool` | computed | Whether this is the tenant default notification template. Null if unreported. |
| `is_system` | `bool` | computed | Whether DBackup supplies this template. Null if unreported. |
| `job_ids` | `set(string)` | computed | Jobs explicitly linked to this template, including paused jobs. Empty when there are no links. Requires only templates:read. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
