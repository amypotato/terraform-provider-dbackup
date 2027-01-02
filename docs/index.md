# DBackup provider

Manage a DBackup instance with a tenant-scoped API key. This provider supports DBackup 5.1.0 and 5.2.0. It requires OpenTofu or Terraform 1.11 or newer.

## Configure access

Create an API key in **Access Management → API Keys**. Set `DBACKUP_ENDPOINT` to your instance's API URL, for example `https://backup.example.org/api`. Supply the raw key through `DBACKUP_API_KEY` from your secret manager. HTTPS is required except on loopback.

Each key is scoped to its issuing tenant and the owner's current permissions. Use a separate provider alias and key for each tenant. A bearer key cannot act as a platform administrator. Configure host-local connections in the UI when required.

## Try a paused job

This example uses the local development mirror. From the repository root run `make install`, then `tofu -chdir=examples init -plugin-dir="$PWD/.local-mirror"`. The local version is a development label. For a published build, use the source and version from its registry listing.

Grant `jobs:read` and `jobs:write`. Supply existing connection IDs through `TF_VAR_source_id` and `TF_VAR_destination_id`. Run `tofu -chdir=examples plan` and review the database name and schedule before applying.

```hcl
terraform {
  required_version = ">= 1.11.0"
  required_providers {
    dbackup = {
      source  = "local/dbackup"
      version = "0.2.1"
    }
  }
}

# Set DBACKUP_ENDPOINT and DBACKUP_API_KEY in the environment.
provider "dbackup" {}

variable "source_id" {
  type        = string
  description = "ID of an existing database source in this tenant."
}

variable "destination_id" {
  type        = string
  description = "ID of an existing storage destination in this tenant."
}

resource "dbackup_job" "nightly" {
  name      = "orders-nightly"
  source_id = var.source_id
  databases = ["orders"]
  schedule  = "0 2 * * *"
  enabled   = false

  destinations = [{
    adapter_id = var.destination_id
  }]
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `api_key` | `string` | optional, sensitive | Bearer credential. Defaults to DBACKUP_API_KEY. |
| `endpoint` | `string` | optional | HTTPS base URL ending in /api. Defaults to DBACKUP_ENDPOINT. |

## Secrets and changes

Use sensitive, ephemeral inputs for write-only values. Provide those inputs again when applying a saved plan. A version change triggers rotation. The provider cannot detect drift in write-only secrets. Protect state and plans because connection settings and object metadata remain visible.

Before importing an object, write matching configuration and check the key's tenant and permissions. Review the first plan for replacements or changes to sharing. If a write is interrupted, check DBackup and import any object that was created before retrying.

See the [full resource and data source reference](reference.md) for permissions, examples and import IDs.
