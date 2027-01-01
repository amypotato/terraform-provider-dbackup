# dbackup_live_databases (Data Source)

Ask DBackup to connect to the saved database source during refresh and list names. Requires sources:view. This audited read may open a remote connection. An unsupported adapter may return an empty set. Values reflect the time of the read and can change between plans.

## Example usage

```hcl
data "dbackup_live_databases" "example" {
  source_id = "SOURCE_ID"
}

output "live_databases_result" {
  value = data.dbackup_live_databases.example.database_names
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `database_names` | `set(string)` | computed | Names reported by the live adapter. |
| `source_id` | `string` | required | Saved database source ID. |
