# dbackup_credential (Data Source)

Find one credential visible in this tenant. The lookup requires `credentials:read`. Set a connection’s `credential_id`. Use `description` for profile notes and keep secrets out of descriptions. Compare `updated_at` to a trusted timestamp to detect profile changes. A change can include a rename. The API omits webhook URL presence in DBackup 5.1.0, so an empty `secret_status` cannot establish whether a URL is configured or a notification was delivered.

## Example usage

```hcl
data "dbackup_credential" "example" {
  name = "Orders login"
}

output "credential_id" {
  value = data.dbackup_credential.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `created_at` | `string` | computed | Profile creation time (RFC 3339). |
| `description` | `string` | computed | Profile description as saved in DBackup. Null when absent. Descriptions are stored in state. |
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
| `secret_status` | `map(bool)` | computed | Presence flags for known secret fields, keyed by DBackup field name. Missing keys are unreported. Null if the server supplies no status map. |
| `type` | `string` | computed | DBackup credential type, such as WEBHOOK or USERNAME_PASSWORD. |
| `updated_at` | `string` | computed | Latest profile modification time (RFC 3339), including metadata changes. |
