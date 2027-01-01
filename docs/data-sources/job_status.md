# dbackup_job_status (Data Source)

Whole-job run history for a visible job. Requires jobs:read. Last run fields are null before the first run. Values reflect the time of the read and can change between plans.

## Example usage

```hcl
data "dbackup_job_status" "example" {
  job_id = "JOB_ID"
}

output "job_status_result" {
  value = data.dbackup_job_status.example.last_status
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `failed_30d` | `number` | computed | Failed runs over 30 days. |
| `job_id` | `string` | required | Job ID. |
| `last_started_at` | `string` | computed | Start of the latest run (UTC). |
| `last_status` | `string` | computed | Status of the most recently started run. |
| `last_success_at` | `string` | computed | Start of the latest successful run (UTC), if any. |
| `partial_30d` | `number` | computed | Partially successful runs over 30 days. |
| `succeeded_30d` | `number` | computed | Successful runs over 30 days. |
