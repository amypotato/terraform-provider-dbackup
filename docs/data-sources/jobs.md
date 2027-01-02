# dbackup_jobs (Data Source)

All jobs visible to this tenant API key. Requires jobs:read. Use setsubtract with your managed job IDs to identify unexpected jobs. DBackup does not track Terraform ownership. Values reflect the time of the read and can change between plans.

## Example usage

```hcl
data "dbackup_jobs" "example" {
}

output "jobs_result" {
  value = data.dbackup_jobs.example.job_ids
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `job_ids` | `set(string)` | computed | IDs of visible jobs. Empty when no jobs are visible. |
| `jobs` | `map(object)` | computed | Visible jobs keyed by ID, including paused jobs. Names need not be unique. |
| `jobs[].enabled` | `bool` | computed | Whether the job is enabled. |
| `jobs[].name` | `string` | computed | Job name. |
| `jobs[].schedule` | `string` | computed | Effective cron expression, taking a linked schedule preset into account. |
