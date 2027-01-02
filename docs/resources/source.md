# dbackup_source (Resource)

A DBackup database connection. Use a saved credential or write-only secrets.

**Access** — `sources:view`, `sources:read` and `sources:write`.

Pass the connection ID to a job’s `source_id`. For SQLite over SSH on DBackup 5.2.0 or Firebird, set `database_files = { orders = "/srv/orders.db", audit = "/srv/audit.db" }`. Use the map keys in the job’s `databases` set. Keep those names stable when moving files. For a single SQLite file, you can still set `config.path` and omit `database_files`. Set up host-local sources in the DBackup UI and reference their IDs where permitted.

Keep passwords, tokens and URLs containing secrets out of `config`. Prefer an existing `credential_id`. To rotate inline secrets, supply the complete `secrets_wo` map and increment `secrets_wo_version`. An address change may require fresh credentials. Import cannot recover the local counter. Setting it after import sends the supplied secrets.

## Example usage

```hcl
resource "dbackup_source" "example" {
  name          = "Orders database"
  adapter       = "mysql"
  credential_id = "CREDENTIAL_ID"
  config        = { host = "mysql.example.org", port = 3306 }
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `adapter` | `string` | required | DBackup adapter identifier. Changes replace the connection. |
| `config` | `map(string)` | optional | Non-secret scalar settings using DBackup field names. Booleans and ports are converted on write. |
| `config_lists` | `map(list(string))` | optional | Public ordered lists of strings. Use to for email recipients or database for MySQL, MariaDB, Postgres, MongoDB, MSSQL, Azure SQL, D1 and Firebird. Each key belongs in only one settings map. |
| `credential_id` | `string` | optional | Existing primary credential. |
| `database_files` | `map(string)` | optional | Database names mapped to file paths for SQLite over SSH (DBackup 5.2.0) or Firebird. Use the names in job databases. For a single SQLite file, config.path remains supported instead. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Connection name. |
| `secrets_wo` | `map(string)` | optional, sensitive, write only | Inline secret fields such as password or webhookUrl. Never stored in state. |
| `secrets_wo_version` | `number` | optional | Set alongside the write-only value. Change to rotate the secret. |
| `ssh_credential_id` | `string` | optional | Existing SSH credential. |

## Import

Write matching configuration and replace `CONNECTION_ID` with the actual ID. Run the import command or use an import block, then review the plan.

```sh
tofu import dbackup_source.example CONNECTION_ID
```

```hcl
import {
  to = dbackup_source.example
  id = "CONNECTION_ID"
}
```

Terraform 1.12 and newer also accept `identity = { id = "CONNECTION_ID" }` in place of the import block's `id` argument.
