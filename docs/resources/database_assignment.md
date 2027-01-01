# dbackup_database_assignment (Resource)

Manually assign one database to a customer tenant. Destroy takes the database back for future backups.

**Access** — A sharing-enabled tenant with `platform-sharing:read` and `platform-sharing:write` and access to the receiving tenant.

Use one resource per source and database. Import existing manual assignments before editing. The first slash separates the source ID from the exact database name. DBackup keeps historical ownership. Changing the tenant transfers future backups. Destroy explicitly returns the database to the source tenant, even when a rule matches. Avoid overlapping rules and concurrent changes. Refresh the source database list before assigning an unlisted name on a source with active rules.

## Example usage

```hcl
resource "dbackup_database_assignment" "example" {
  source_id = "SOURCE_ID"
  database  = "orders.eu"
  tenant_id = "CUSTOMER_ID"
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `database` | `string` | required | Exact database name. Changes replace the assignment. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `source_id` | `string` | required | Shared database source. Changes replace the assignment. |
| `tenant_id` | `string` | required | Customer tenant receiving future backups. |

## Import

Write matching configuration and replace `SOURCE_ID/orders.eu` with the actual ID. Run the import command or use an import block, then review the plan.

```sh
tofu import dbackup_database_assignment.example SOURCE_ID/orders.eu
```

```hcl
import {
  to = dbackup_database_assignment.example
  id = "SOURCE_ID/orders.eu"
}
```

Terraform 1.12 and newer also accept `identity = { id = "SOURCE_ID/orders.eu" }` in place of the import block's `id` argument.
