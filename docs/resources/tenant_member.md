# dbackup_tenant_member (Resource)

An existing account's membership. Import with tenant_id/user_id.

**Access** — Delegated platform tenant access or `users:read` and `users:write` where tenant self-management is allowed.

Import an existing membership before editing it. Changing the group updates the membership in place. Changing the tenant or user replaces it. Destroy removes membership and leaves the user account intact.

## Example usage

```hcl
resource "dbackup_tenant_member" "example" {
  tenant_id = "TENANT_ID"
  user_id   = "USER_ID"
  group_id  = "GROUP_ID"
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `group_id` | `string` | required | Group within the tenant. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `tenant_id` | `string` | required | Tenant ID. |
| `user_id` | `string` | required | Existing account ID. |

## Import

Write matching configuration and replace `TENANT_ID/USER_ID` with the actual ID. Run the import command or use an import block, then review the plan.

```sh
tofu import dbackup_tenant_member.example TENANT_ID/USER_ID
```

```hcl
import {
  to = dbackup_tenant_member.example
  id = "TENANT_ID/USER_ID"
}
```

Terraform 1.12 and newer also accept `identity = { id = "TENANT_ID/USER_ID" }` in place of the import block's `id` argument.
