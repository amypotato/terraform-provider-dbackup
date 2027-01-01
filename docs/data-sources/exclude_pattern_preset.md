# dbackup_exclude_pattern_preset (Data Source)

Find one exclude pattern preset visible in this tenant. The lookup requires `templates:read`. Add the preset ID to a job’s `folders[].exclude_preset_ids`.

## Example usage

```hcl
data "dbackup_exclude_pattern_preset" "example" {
  name = "Temporary files"
}

output "exclude_pattern_preset_id" {
  value = data.dbackup_exclude_pattern_preset.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
