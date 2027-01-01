# dbackup_group (Data Source)

Find one group visible in this tenant. The lookup requires `groups:read`. Use the group ID as `group_id` on a tenant membership.

## Example usage

```hcl
data "dbackup_group" "example" {
  name = "Backup operators"
}

output "group_id" {
  value = data.dbackup_group.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
