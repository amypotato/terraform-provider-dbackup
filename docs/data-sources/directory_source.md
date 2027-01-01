# dbackup_directory_source (Data Source)

Find one directory source visible in this tenant. The lookup requires `destinations:read`. Use this storage source in a job’s `folders` list.

## Example usage

```hcl
data "dbackup_directory_source" "example" {
  name = "Daily exports"
}

output "directory_source_id" {
  value = data.dbackup_directory_source.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
