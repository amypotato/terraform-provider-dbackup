# dbackup_naming_template (Data Source)

Find one naming template visible in this tenant. The lookup requires `templates:read`. Set a job’s `naming_template_id` to the template ID.

## Example usage

```hcl
data "dbackup_naming_template" "example" {
  name = "Standard"
}

output "naming_template_id" {
  value = data.dbackup_naming_template.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
| `pattern` | `string` | computed | Backup file name pattern. |
