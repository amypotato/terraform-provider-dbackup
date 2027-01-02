variable "secret" {
  type      = string
  sensitive = true
  ephemeral = true
}

variable "expected_interval" {
  type    = number
  default = null
}

resource "dbackup_source" "sqlite" {
  name    = "Multiple SQLite files"
  adapter = "sqlite"
  config = {
    mode     = "ssh"
    host     = "sqlite.invalid"
    username = "lab"
    authType = "password"
  }
  database_files = {
    orders = "/data/orders.db"
    logs   = "/data/logs.db"
  }
  secrets_wo         = { password = var.secret }
  secrets_wo_version = 1
}

data "dbackup_source" "sqlite" {
  id         = dbackup_source.sqlite.id
  depends_on = [dbackup_source.sqlite]
  lifecycle {
    postcondition {
      condition     = self.health_check_interval_minutes == var.expected_interval
      error_message = "Editing database files must preserve the saved health check interval."
    }
    postcondition {
      condition     = self.database_files == dbackup_source.sqlite.database_files
      error_message = "The saved SQLite aliases must match the configured files."
    }
  }
}

data "dbackup_live_databases" "files" {
  source_id = dbackup_source.sqlite.id
  lifecycle {
    postcondition {
      condition     = self.database_names == toset(["orders", "logs"])
      error_message = "Discovery must report the aliases used by jobs."
    }
  }
}
