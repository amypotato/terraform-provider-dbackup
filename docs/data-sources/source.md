# dbackup_source (Data Source)

Find one source visible in this tenant. The lookup requires `sources:view`. Set a job’s `source_id` to the database connection ID. For SQLite or Firebird, `keys(data.dbackup_source.example.database_files)` lists the saved database names without contacting the database server. A single SQLite `config.path` uses its filename.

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
| `database_files` | `map(string)` | computed | Saved SQLite or Firebird file paths by database name. A legacy SQLite path uses its filename as the name. Null for other or provided sources. |
| `health_check_interval_minutes` | `number` | computed | Saved override for checks after a successful connection check (DBackup 5.2.0). Null when inherited or unavailable. |
| `host_local` | `bool` | computed | Marked host-local by DBackup. Null for provided connections. |
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
| `provided` | `bool` | computed | Shared with this tenant by another tenant. |
| `ssh_credential_id` | `string` | computed | Visible SSH credential reference. |
| `ssh_host_key` | `single(object)` | computed | Saved SSH pin metadata. Null for provided connections and connections without an SSH endpoint. No live verification or trust changes. |
| `ssh_host_key.algorithm` | `string` | computed | Saved key type. |
| `ssh_host_key.applies_to_endpoint` | `bool` | computed | Verification is enabled and a saved pin matches the configured host and port. Compare its fingerprint with a trusted value. |
| `ssh_host_key.changed_fingerprint` | `string` | computed | Last different fingerprint recorded by DBackup. This is historical information. |
| `ssh_host_key.fingerprint` | `string` | computed | Saved key fingerprint, including stale pins. |
| `ssh_host_key.host` | `string` | computed | Host when the pin was saved. |
| `ssh_host_key.pinned_at` | `string` | computed | Time the key was pinned. |
| `ssh_host_key.pinned_by` | `string` | computed | Pin origin such as first-connect or accepted. |
| `ssh_host_key.port` | `number` | computed | Port when the pin was saved. |
| `ssh_host_key.verification_enabled` | `bool` | computed | DBackup verifies host keys by default. |
