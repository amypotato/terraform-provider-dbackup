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
