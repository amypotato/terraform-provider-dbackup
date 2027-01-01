# dbackup_encryption_profile (Data Source)

Find one encryption profile visible in this tenant. The lookup requires `vault:read`. Use the profile ID as `encryption_profile_id` on a job. The encryption key remains in DBackup.

## Example usage

```hcl
data "dbackup_encryption_profile" "example" {
  name = "Archive vault"
}

output "encryption_profile_id" {
  value = data.dbackup_encryption_profile.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
