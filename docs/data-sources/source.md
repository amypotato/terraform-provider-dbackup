# dbackup_source (Data Source)

Find one source visible in this tenant. The lookup requires `sources:view`. Set a job’s `source_id` to the database connection ID.

## Example usage

```hcl
data "dbackup_source" "example" {
  name = "Orders database"
}

output "source_id" {
  value = data.dbackup_source.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
