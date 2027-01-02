# dbackup_encryption_profile (Data Source)

Find one encryption profile visible in this tenant. The lookup requires `vault:read`. Use the profile ID as `encryption_profile_id` on a job. Check `recovery_kit_downloaded` before using the profile. A download record cannot establish that the saved kit is still available or usable. The provider never retrieves the kit or key.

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
| `recovery_kit_downloaded` | `bool` | computed | Whether DBackup records this key in a downloaded recovery kit. Null if the API omits kit metadata. |
| `recovery_kit_downloaded_at` | `string` | computed | Time of the latest recorded kit containing this key (RFC 3339), if any. |
