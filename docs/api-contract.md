# DBackup v5.1.0 API mapping

The provider builds on the [generated client](../internal/client/api/README.md). The [HTTP wrapper](../internal/client/client.go) owns authentication, timeouts, retries and response checks. Resource-specific mappings live in [internal/provider](../internal/provider). Paths below are relative to the configured endpoint, including its `/api` suffix.

## Ownership and refresh

| Object | Read | Write behavior |
|---|---|---|
| Job | Filter `GET /jobs` by ID locally | POST the collection, PUT changed fields or DELETE the individual job |
| Source, directory, destination or channel | Filter `GET /adapters` by type, storage role and ID | POST the collection. Updating a connection can send the full config. Adapter changes replace the connection |
| Saved credential | `GET /credentials/{id}` | Create or rotate with write-only data. Refresh metadata only |
| Customer tenant | `GET /tenants/{id}` | POST, PATCH and ordinary DELETE. A 404 can mean lost access |
| Membership | `GET /tenants/{tenant}/members` | Check before POST because it can change an existing user. Update the group in place |
| Assignment rule | `GET /adapters/{source}/database-assignments/rules` | Ignore ended rules. Replace a rule on edit |
| Sharing policy | `GET /adapters/{id}/share` | PUT the recipient set. Removal is an explicitly confirmed PUT with no recipients |

Each managed object has a stable string `id` and an equivalent Terraform identity field. Creates save the returned or composite ID alongside the plan. Updates preserve the ID. The next refresh reads server values. Authorization and transport errors stop refresh. An absent item in a valid collection drops out of state. Never reuse state across tenants.

The provider uses fixed additional reads for `/templates`, `/vault/keys` and `/api-keys`. No provider operation calls a UI server action. The [live method matrix](../discovery/COVERAGE.md) records which calls the release specification omits.

## Job fields

[Example response fixture](../internal/provider/testdata/job.json) · [Request and response mapping](../internal/provider/job.go)

| Provider field | DBackup field | Handling |
|---|---|---|
| `name`, `enabled`, `schedule` | Same names | Preserve omitted fields on PUT |
| `source_id`, `databases`, `all_databases` | `sourceId`, `databases` | Send a list and parse a JSON string on read. An empty list means all databases when a source exists |
| `destinations` | `destinations` | Convert ordered entries to `configId`, zero-based `priority` and nullable `retentionPolicyId`. The latter is missing from the generated input schema |
| `folders` | `sources` | Ordered directories with `configId`, `priority`, `path`, `excludePatterns`, `excludePatternPresetIds` and `stopContainers` |
| `schedule_preset_id`, `naming_template_id`, `encryption_profile_id` | `schedulePresetId`, `namingTemplateId`, `encryptionProfileId` | Clear links explicitly with null |
| `notification_ids`, `notification_template_ids` | `notificationIds`, `notificationTemplateIds` | Read `notifications[].id` and `notificationTemplates[].templateId`. Clear using empty arrays |
| `notification_events` | `notificationEvents` | Direct channel event filter |
| `compression`, `pg_compression` | `compression`, `pgCompression` | Empty PostgreSQL value restores the legacy setting |
| `backup_mode`, `full_every_days`, `verify_by_hash`, `skip_verification` | `backupMode`, `fullEveryDays`, `verifyByHash`, `skipVerification` | File chain and verification settings |

Partial writes use generated methods that accept a request body. This preserves the distinction between an omitted field, an explicit null and an empty collection. A schedule-only change sends just the schedule. An edit within an ordered list sends the complete list.
