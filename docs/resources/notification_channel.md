# dbackup_notification_channel (Resource)

A DBackup notification connection. Use a saved credential or write-only secrets.

**Access** — `notifications:read` and `notifications:write`.

Add the channel ID to a job’s `notification_ids` and select events with `notification_events`. For template-based delivery, look up a notification template instead.

Keep passwords, tokens and URLs containing secrets out of `config`. Prefer an existing `credential_id`. To rotate inline secrets, supply the complete `secrets_wo` map and increment `secrets_wo_version`. An address change may require fresh credentials. Import cannot recover the local counter. Setting it after import sends the supplied secrets.

## Example usage

```hcl
resource "dbackup_notification_channel" "example" {
  name    = "Email alerts"
  adapter = "email"
  config = {
    host   = "smtp.example.org"
    port   = "587"
    secure = "starttls"
    from   = "backup@example.org"
  }
  config_lists = { to = ["ops@example.org", "alerts@example.org"] }
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `adapter` | `string` | required | DBackup adapter identifier. Changes replace the connection. |
| `config` | `map(string)` | optional | Non-secret scalar settings using DBackup field names. Booleans and ports are converted on write. |
| `config_lists` | `map(list(string))` | optional | Public ordered lists of strings. Use to for email recipients or database for MySQL, MariaDB, Postgres, MongoDB, MSSQL, Azure SQL, D1 and Firebird. Each key belongs in only one settings map. |
| `credential_id` | `string` | optional | Existing primary credential. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Connection name. |
| `secrets_wo` | `map(string)` | optional, sensitive, write only | Inline secret fields such as password or webhookUrl. Never stored in state. |
| `secrets_wo_version` | `number` | optional | Set alongside the write-only value. Change to rotate the secret. |
| `ssh_credential_id` | `string` | optional | Existing SSH credential. |

## Import

Write matching configuration and replace `CONNECTION_ID` with the actual ID. Run the import command or use an import block, then review the plan.

```sh
tofu import dbackup_notification_channel.example CONNECTION_ID
```

```hcl
import {
  to = dbackup_notification_channel.example
  id = "CONNECTION_ID"
}
```

Terraform 1.12 and newer also accept `identity = { id = "CONNECTION_ID" }` in place of the import block's `id` argument.
