# dbackup_tenant (Data Source)

Find one tenant visible in this tenant. The lookup requires `platform-tenants:read`. Use a home-tenant key with visibility of the customer tenant.

## Example usage

```hcl
data "dbackup_tenant" "example" {
  name = "North office"
}

output "tenant_id" {
  value = data.dbackup_tenant.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
