# dbackup_database_assignment_rule (Resource)

Assign matching databases to a tenant. Rule edits replace the rule. Import with source_id/rule_id.

**Access** — A sharing-enabled tenant with `platform-sharing:read` and `platform-sharing:write`.

Use the database connection ID and a customer tenant ID. Review the matching databases before applying. Replacing or destroying a rule ends the previous assignment rule.

## Example usage

```hcl
resource "dbackup_database_assignment_rule" "example" {
  source_id = "SOURCE_ID"
  tenant_id = "TENANT_ID"
  pattern   = "orders_*"
  priority  = 10
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `pattern` | `string` | required | Database name pattern, e.g. shop_*. |
| `priority` | `number` | optional, computed | Rule priority from -1000 to 1000. |
| `source_id` | `string` | required | Shared database source. |
| `tenant_id` | `string` | required | Receiving tenant. |

## Import

Write matching configuration and replace `SOURCE_ID/RULE_ID` with the actual ID. Run the import command or use an import block, then review the plan.

```sh
tofu import dbackup_database_assignment_rule.example SOURCE_ID/RULE_ID
```

```hcl
import {
  to = dbackup_database_assignment_rule.example
  id = "SOURCE_ID/RULE_ID"
}
```

Terraform 1.12 and newer also accept `identity = { id = "SOURCE_ID/RULE_ID" }` in place of the import block's `id` argument.
