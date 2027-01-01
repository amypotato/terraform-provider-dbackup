# dbackup_user (Data Source)

Find one user visible in this tenant. The lookup requires `users:read`. Use the account ID as `user_id` on a tenant membership.

## Example usage

```hcl
data "dbackup_user" "example" {
  name = "Alex Smith"
}

output "user_id" {
  value = data.dbackup_user.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
