# dbackup_connection_share (Resource)

Exclusive sharing policy for one channel or destination. Removing a destination share can delete customer backups.

**Access** — A sharing-enabled tenant with `platform-sharing:read` and `platform-sharing:write` and visibility of all recipients.

Import any existing share first. Specify either explicit recipients or `all_tenants = true`. Changing the connection replaces the policy.

Inspect the impact in DBackup. Apply `allow_unshare = true` separately before destroying the share. This local flag also confirms recipient changes and resets on import. Replan if recipients change outside the provider.

## Example usage

```hcl
resource "dbackup_connection_share" "example" {
  adapter_id = "CHANNEL_ID"
  tenant_ids = ["TENANT_ID"]
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `adapter_id` | `string` | required | Owned connection ID. |
| `all_tenants` | `bool` | optional, computed | Share with all current and future tenants. |
| `allow_unshare` | `bool` | optional, computed | Allow destructive withdrawal, including deletion of customer backups. Apply before destroying. |
| `encrypted_only` | `bool` | optional, computed | Require encryption on a shared destination. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `own_recipients` | `bool` | optional, computed | Allow recipients on shared email channels. |
| `tenant_ids` | `set(string)` | optional | Recipient tenant IDs. |

## Import

Write matching configuration and replace `CONNECTION_ID` with the actual ID. Run the import command or use an import block, then review the plan.

```sh
tofu import dbackup_connection_share.example CONNECTION_ID
```

```hcl
import {
  to = dbackup_connection_share.example
  id = "CONNECTION_ID"
}
```

Terraform 1.12 and newer also accept `identity = { id = "CONNECTION_ID" }` in place of the import block's `id` argument.
