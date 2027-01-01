# dbackup_retention_policy (Data Source)

Find one retention policy visible in this tenant. The lookup requires `templates:read`. Use the policy ID in a job’s `destinations[].retention_policy_id`.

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
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
