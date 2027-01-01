# dbackup_tenant (Resource)

A customer tenant. Requires a home-tenant key. Never forces deletion of a populated tenant.

**Access** — A home-tenant key with `platform-tenants:read` and `platform-tenants:write`.

Manage customer tenants from the home tenant. The home tenant itself cannot be imported. Review dependencies and remove managed objects before deleting a customer tenant.

## Example usage

```hcl
resource "dbackup_tenant" "example" {
  name = "North office"
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Tenant name. |
| `shares_with_customers` | `bool` | optional, computed | Allow this tenant to share connections. |

## Import

Write matching configuration and replace `TENANT_ID` with the actual ID. Run the import command or use an import block, then review the plan.

```sh
tofu import dbackup_tenant.example TENANT_ID
```

```hcl
import {
  to = dbackup_tenant.example
  id = "TENANT_ID"
}
```

Terraform 1.12 and newer also accept `identity = { id = "TENANT_ID" }` in place of the import block's `id` argument.
