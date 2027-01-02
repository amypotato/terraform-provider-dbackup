# dbackup_settings (Data Source)

Read global scheduler and system task settings with settings:read. Use dbackup_scheduler if you only need the time zone. DBackup 5.1.0 manages global notification routing through the UI. Values reflect the time of the read and can change between plans.

## Example usage

```hcl
data "dbackup_settings" "example" {
}

output "settings_result" {
  value = data.dbackup_settings.example.system_tasks
}
```

## Schema

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `scheduler_timezone` | `string` | computed | Time zone DBackup uses for scheduled tasks. |
| `system_tasks` | `map(object)` | computed | System tasks keyed by DBackup task ID, such as system.health_check. |
| `system_tasks[].enabled` | `bool` | computed | Whether the task is enabled. |
| `system_tasks[].name` | `string` | computed | Task display name. |
| `system_tasks[].platform_admin_only` | `bool` | computed | Whether changing or starting the task requires a platform administrator session. |
| `system_tasks[].run_on_startup` | `bool` | computed | Whether the task runs at startup. |
| `system_tasks[].schedule` | `string` | computed | Cron expression in the scheduler time zone. |
