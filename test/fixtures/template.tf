variable "linked_job_id" {
  type = string
}

data "dbackup_notification_template" "by_name" {
  name = "Lab failures"
  lifecycle {
    postcondition {
      condition = (
        self.is_default == false && self.is_system == false &&
        self.job_ids == toset([var.linked_job_id])
      )
      error_message = "The lab template must list just the explicitly linked paused job."
    }
  }
}
