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
| `adapter` | `string` | computed | DBackup adapter identifier. |
| `config` | `map(string)` | computed | Allowlisted public settings as strings, including SQLite path, local basePath and SFTP host, port, username and pathPrefix. Null for provided connections. Secrets, URLs and unknown fields are omitted. |
| `credential_id` | `string` | computed | Visible primary credential reference. |
| `host_local` | `bool` | computed | Marked host-local by DBackup. Null for provided connections. |
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
| `provided` | `bool` | computed | Shared with this tenant by another tenant. |
| `ssh_credential_id` | `string` | computed | Visible SSH credential reference. |
