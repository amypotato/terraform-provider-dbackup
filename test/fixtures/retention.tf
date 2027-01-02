data "dbackup_retention_policy" "all" {
  name = "Keep All"
}
data "dbackup_encryption_profile" "vault" {
  name = "Lab vault"
  lifecycle {
    postcondition {
      condition     = self.recovery_kit_downloaded && self.recovery_kit_downloaded_at == "2026-01-02T03:04:05.000Z"
      error_message = "Missing recovery kit download record."
    }
  }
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
      condition = (
        self.adapter == "sqlite" && self.host_local && !self.provided &&
        self.config["path"] == "/backups/marker.sqlite" &&
        self.database_files["marker.sqlite"] == self.config["path"]
      )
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

data "dbackup_retention_policy" "simple" {
  name = "Simple - 14 Days"
  lifecycle {
    postcondition {
      condition     = self.mode == "SIMPLE" && self.keep_count == 14 && self.smart_counts == null && self.is_system && self.is_default == false
      error_message = "Unexpected retention count or policy flags."
    }
  }
}

data "dbackup_notification_template" "alerts" {
  name = "Lab failures"
  lifecycle {
    postcondition {
      condition = (
        length(self.job_ids) == 0 &&
        self.channel_ids == toset(["lab-alerts"]) &&
        self.events_by_channel["lab-alerts"] == toset(["PARTIAL", "FAILED"])
      )
      error_message = "Incorrect notification filters."
    }
  }
}

data "dbackup_schedule_preset" "daily" {
  name = "Lab daily"
  lifecycle {
    postcondition {
      condition     = self.schedule == "0 2 * * *"
      error_message = "Missing schedule."
    }
  }
}

data "dbackup_exclude_pattern_preset" "temporary" {
  name = "Lab excludes"
  lifecycle {
    postcondition {
      condition     = contains(self.patterns, "*.tmp") && length(self.groups) == 0
      error_message = "Missing exclusion pattern."
    }
  }
}

data "dbackup_settings" "instance" {
  lifecycle {
    postcondition {
      condition = (
        self.scheduler_timezone == "UTC" &&
        self.system_tasks["system.health_check"].enabled &&
        self.system_tasks["system.config_backup"].platform_admin_only
      )
      error_message = "Missing scheduler or system task settings."
    }
  }
}
