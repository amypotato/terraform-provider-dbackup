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
