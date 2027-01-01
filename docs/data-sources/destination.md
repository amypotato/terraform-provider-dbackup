# dbackup_destination (Data Source)

Find one destination visible in this tenant. The lookup requires `destinations:read`. Use this storage target in a job’s `destinations` list.

## Example usage

```hcl
data "dbackup_destination" "example" {
  name = "Archive bucket"
}

output "destination_id" {
  value = data.dbackup_destination.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
