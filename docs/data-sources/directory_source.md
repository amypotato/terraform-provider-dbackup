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
| `adapter` | `string` | computed | DBackup adapter identifier. |
| `config` | `map(string)` | computed | Allowlisted public settings as strings, including SQLite path, local basePath and SFTP host, port, username and pathPrefix. Null for provided connections. Secrets, URLs and unknown fields are omitted. |
| `credential_id` | `string` | computed | Visible primary credential reference. |
| `host_local` | `bool` | computed | Marked host-local by DBackup. Null for provided connections. |
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
| `provided` | `bool` | computed | Shared with this tenant by another tenant. |
| `ssh_credential_id` | `string` | computed | Visible SSH credential reference. |
