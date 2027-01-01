terraform {
  required_version = ">= 1.11.0"
  required_providers {
    dbackup = {
      source  = "local/dbackup"
      version = "0.1.0"
    }
  }
}

provider "dbackup" {}
