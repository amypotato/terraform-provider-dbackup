# dbackup_credential (Resource)

A saved login. Creation requires data_wo and data_wo_version. Import never reveals credentials.

**Access** — `credentials:read`, `credentials:write` and `credentials:delete`.

Changing `type` replaces the profile. For rotation, supply the complete `data_wo` payload and increment `data_wo_version`. After import, omit both fields to manage only metadata. Setting the version after import writes the supplied login.

## Example usage

```hcl
variable "database_password" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "dbackup_credential" "example" {
  name            = "Orders login"
  type            = "USERNAME_PASSWORD"
  data_wo         = { username = "backup", password = var.database_password }
  data_wo_version = 1
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `data_wo` | `map(string)` | optional, sensitive, write only | Complete profile payload, e.g. username and password. |
| `data_wo_version` | `number` | optional | Set alongside the write-only value. Change to rotate the secret. |
| `description` | `string` | optional | Optional profile description. |
| `id` | `string` | computed | Stable DBackup identifier used for import. |
| `name` | `string` | required | Profile name. |
| `type` | `string` | required | Credential profile type. |

## Import

Write matching configuration and replace `PROFILE_ID` with the actual ID. Run the import command or use an import block, then review the plan.

```sh
tofu import dbackup_credential.example PROFILE_ID
```

```hcl
import {
  to = dbackup_credential.example
  id = "PROFILE_ID"
}
```

Terraform 1.12 and newer also accept `identity = { id = "PROFILE_ID" }` in place of the import block's `id` argument.
