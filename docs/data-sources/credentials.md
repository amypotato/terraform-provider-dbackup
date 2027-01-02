# dbackup_credentials (Data Source)

All credential profiles visible to the tenant API key. Requires credentials:read. Reads metadata and presence flags only. Keep secrets out of descriptions because they are stored in state. Values reflect the time of the read and can change between plans.

## Example usage

```hcl
data "dbackup_credentials" "example" {
}

output "credentials_result" {
  value = data.dbackup_credentials.example.credential_ids
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `credential_ids` | `set(string)` | computed | Credential profile IDs. Empty when none are visible. |
| `credentials` | `map(object)` | computed | Visible profiles keyed by ID. Names need not be unique. |
| `credentials[].created_at` | `string` | computed | Profile creation time (RFC 3339). |
| `credentials[].description` | `string` | computed | Profile description as saved in DBackup. Null when absent. Descriptions are stored in state. |
| `credentials[].name` | `string` | computed | Credential profile name. |
| `credentials[].secret_status` | `map(bool)` | computed | Presence flags for known secret fields, keyed by DBackup field name. Missing keys are unreported. Null if the server supplies no status map. |
| `credentials[].type` | `string` | computed | DBackup credential type, such as WEBHOOK or USERNAME_PASSWORD. |
| `credentials[].updated_at` | `string` | computed | Latest profile modification time (RFC 3339), including metadata changes. |
