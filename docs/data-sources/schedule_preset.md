# dbackup_schedule_preset (Data Source)

Find one schedule preset visible in this tenant. The lookup requires `templates:read`. Supply the ID as `schedule_preset_id` and set the matching cron expression in `schedule`.

## Example usage

```hcl
data "dbackup_schedule_preset" "example" {
  name = "Nightly"
}

output "schedule_preset_id" {
  value = data.dbackup_schedule_preset.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
| `schedule` | `string` | computed | Cron expression in the scheduler time zone. |
