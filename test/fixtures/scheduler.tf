data "dbackup_scheduler" "instance" {
  lifecycle {
    postcondition {
      condition     = self.timezone == "UTC"
      error_message = "Unexpected disposable scheduler timezone."
    }
  }
}

data "dbackup_job" "scheduled" {
  name = "Acceptance backup"
  lifecycle {
    postcondition {
      condition = (
        self.schedule == dbackup_job.backup.schedule &&
        self.enabled == (var.resume_schedule != null) &&
        (self.next_run_at != null) == self.enabled
      )
      error_message = "Schedule or next run did not follow pause and resume."
    }
  }
}

data "dbackup_job_status" "scheduled" {
  job_id = data.dbackup_job.scheduled.id
  lifecycle {
    postcondition {
      condition     = self.next_run_at == data.dbackup_job.scheduled.next_run_at
      error_message = "Job status and job lookup disagree about the next run."
    }
  }
}

data "dbackup_jobs" "inventory" {
  lifecycle {
    postcondition {
      condition = (
        self.job_ids == toset([dbackup_job.backup.id]) &&
        self.jobs[dbackup_job.backup.id].name == dbackup_job.backup.name &&
        self.jobs[dbackup_job.backup.id].enabled == dbackup_job.backup.enabled &&
        self.jobs[dbackup_job.backup.id].schedule == dbackup_job.backup.schedule
      )
      error_message = "The inventory must include the job both before and after pausing."
    }
  }
}
