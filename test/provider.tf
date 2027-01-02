terraform {
  required_version = ">= 1.11.0"
  required_providers {
    dbackup = {
      source  = "local/dbackup"
      version = "0.2.1"
    }
  }
}

provider "dbackup" {}
