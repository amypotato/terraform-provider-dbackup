# dbackup_notification_template (Data Source)

Find one notification template visible in this tenant. The lookup requires `templates:read`. Use the ID in `notification_template_ids`. Omit direct notification channels from that job.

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
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
