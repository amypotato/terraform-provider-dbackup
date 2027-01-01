data "dbackup_retention_policy" "all" {
  name = "Keep All"
}
data "dbackup_encryption_profile" "vault" {
  name = "Lab vault"
}
resource "dbackup_job" "archive" {
  name                  = "Retention test"
  schedule              = "0 1 * * *"
  enabled               = false
  encryption_profile_id = data.dbackup_encryption_profile.vault.id
  source_id             = "lab-source"
  databases             = ["marker.sqlite"]
  destinations = [{
    adapter_id          = "lab-target"
    retention_policy_id = data.dbackup_retention_policy.all.id
  }]
}

data "dbackup_database_catalog" "cached" {
  source_id = "lab-source"
  lifecycle {
    postcondition {
      condition = (
        self.last_read_at != null && !self.last_read_failed && self.coverage_available &&
        self.database_names == toset(["marker.sqlite"]) &&
        self.uncovered_database_names == self.database_names
      )
      error_message = "The paused job must leave the fixture database uncovered."
    }
  }
}

data "dbackup_live_databases" "sqlite" {
  source_id = "lab-source"
  lifecycle {
    postcondition {
      condition     = self.database_names == toset(["marker.sqlite"])
      error_message = "The live SQLite adapter did not return the fixture."
    }
  }
}

data "dbackup_source" "sqlite" {
  id = "lab-source"
  lifecycle {
    postcondition {
      condition     = self.adapter == "sqlite" && self.host_local && !self.provided && self.config["path"] == "/backups/marker.sqlite"
      error_message = "Missing local SQLite configuration."
    }
  }
}

data "dbackup_destination" "local" {
  name = "Archive"
  lifecycle {
    postcondition {
      condition     = self.config["basePath"] == "/backups/lab-target"
      error_message = "Missing local archive root."
    }
  }
}

data "dbackup_destination" "box" {
  id = "lab-sftp"
  lifecycle {
    postcondition {
      condition = (
        self.config["pathPrefix"] == "/archive" && self.ssh_host_key.verification_enabled &&
        self.ssh_host_key.applies_to_endpoint && self.ssh_host_key.port == 23 &&
        self.ssh_host_key.fingerprint == "SHA256:fixture"
      )
      error_message = "The saved SSH key must match the Storage Box endpoint."
    }
  }
}
