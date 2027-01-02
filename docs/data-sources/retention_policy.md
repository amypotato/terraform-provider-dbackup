# dbackup_retention_policy (Data Source)

Find one retention policy visible in this tenant. The lookup requires `templates:read`. Check `is_default` and `is_system` independently. A built-in policy need not be the default. Check `mode`, `keep_count` or `smart_counts` before using the policy ID in a job’s `destinations[].retention_policy_id`.

## Example usage

```hcl
data "dbackup_retention_policy" "example" {
  name = "Keep All"
}

output "retention_policy_id" {
  value = data.dbackup_retention_policy.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | optional, computed | Object ID. |
| `is_default` | `bool` | computed | Whether this is the tenant default retention policy. |
| `is_system` | `bool` | computed | Whether this policy is built into DBackup. |
| `keep_count` | `number` | computed | Number of backups kept in SIMPLE mode. Null otherwise. |
| `mode` | `string` | computed | NONE, SIMPLE or SMART. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
| `smart_counts` | `map(number)` | computed | SMART retention limits by tier (hourly through yearly). Zero disables a tier. Null for other modes. |
