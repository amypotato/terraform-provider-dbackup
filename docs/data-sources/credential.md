# dbackup_credential (Data Source)

Find one credential visible in this tenant. The lookup requires `credentials:read`. Set a connection’s `credential_id`. This lookup exposes no login data.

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
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
