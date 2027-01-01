# DBackup v5.1.0 bearer-key discovery

**A non-admin owner with just `jobs:read` and `jobs:write` managed a paused database job by ID.** The key could create, read, reschedule, clone and delete it, even though it could not list connections or templates. Users can supply existing IDs directly. Additional lookups require additional permissions.

Tested 31 December 2026 and 1 January 2027 on six network-isolated containers running [v5.1.0](https://github.com/Skyfay/DBackup/releases/tag/v5.1.0), the latest stable release reported by GitHub at test time. Image ID `sha256:eb3e9e3814b06de78e38767e4fe7180c8662bd4c57c28c2056b99f856ccc1634`.

[Full method matrix](COVERAGE.md) · [Resource tests](results/core.json) · [Permission and job tests](results/scope.json) · [Tenant tests](results/tenant.json)

The six runs recorded **266 bearer requests** plus twelve anonymous controls. Of 167 method and path combinations across 136 route patterns, 72 were tested and 66 returned success for at least one key. This includes public health. The other 95 combinations are untested. Some routes have both allowed and denied variants. The counts measure HTTP operations, not fully implemented resources.

## What to build

Paths are relative to `/api`. Grant names below come from the [release source](https://github.com/Skyfay/DBackup/tree/v5.1.0/src/app/api). Only the two-grant job profile was exercised as a dedicated non-admin role. The other positive tests establish sufficient combinations, not minimum grants.

| Resource or lookup | Live results | Provider design |
|---|---|---|
| Backup job | POST 201, GET 200, PUT 200, clone 201, DELETE 200. The deleted ID disappeared from GET. Reader POST returned 403. | Implement first. Use `GET /jobs/list?id=…` for ID lookup, verified with a matching row, or filter `GET /jobs`. There is no GET on `/jobs/{id}`. |
| Database, storage, notification connections | MySQL, S3-compatible storage and generic webhook each passed create, rename, readback, delete and absence checks. | Use `GET /adapters?type=database\|storage\|notification`. Lookups require `sources:view`, `destinations:read` or `notifications:read`. Changes use the corresponding write permission. See below for all ten channel configurations tested. |
| Saved credentials | A username/password profile passed create, detail, usage, rename, readback and delete. Detail returned 404 afterwards. | Use `credentials:read`, `credentials:write` and `credentials:delete`. Prefer existing credential IDs. Never use reveal for drift detection. |
| Tenants | Create, list, detail, PATCH rename, readback and delete of an empty tenant succeeded. Detail then returned 404. | Separate home-tenant provider alias with delegated `platform-tenants:read` and `platform-tenants:write`. Treat tenant deletion as destructive. Never force-confirm automatically. |
| Memberships and invitations | Read members, change group, remove and re-add a member succeeded. Created, listed and revoked a disposable invitation. | Use tenant subroutes. Keep one-time invitation tokens out of diagnostics. Test restricted owner reach separately. |
| Sharing | In a sharing-enabled home tenant, a webhook channel was shared with a customer, read back with its ID, then unshared. A MySQL assignment rule was created, removed and the rules list read. Reader share lookup returned 403. | Use explicit `platform-sharing:read` and `platform-sharing:write` grants in an eligible tenant. Keep shared connections as references for recipients. |
| Scheduled system tasks | GET 200. POST to disable the ordinary update check returned 200. Changing the configuration-backup task returned 403. | Restrict changes to ordinary task settings. No task was started by the probe. |
| Reporting | History, job runs, dashboard, search, notification logs, storage and database explorers, audit and time zone returned 200 with appropriate test profiles. | Read-only candidates. Some responses were empty on the fresh instance. |

### Job update and state

The non-admin key referenced a MySQL source, two ordered S3 destinations and an existing retention policy. The wider key created the connections and a reader found the policy. A PUT containing only `{"schedule":"0 3 * * *"}` preserved the job ID, paused state, source, selected database, destination order and linked policy. Send just the changed fields. When replacing destinations, send the complete ordered list with `configId`, `priority` and `retentionPolicyId`. Encryption and notification preservation still need separate tests.

Removing the operator's membership changed the same key's GET on `/jobs` from 200 to 403. Restoring membership brought back 200. DBackup [caps keys to the owner's current permissions](https://docs.dbackup.app/user-guide/features/api-keys). Preserve state on 401/403. A tenant outside the owner's reach can appear absent, so investigate ambiguous 404s before inferring deletion. Normal job, adapter and credential deletes use [Recently deleted](https://docs.dbackup.app/user-guide/admin/recently-deleted). The probe never requests a purge.

### REST reads with no corresponding management routes

The following lists returned 200. The pinned app manifest and release handlers expose no ordinary create/update/delete verbs for these objects. The UI uses server actions. Treat them as data sources until a supported API exists.

| GET path | Candidate grant | UI implementation |
|---|---|---|
| `/templates` | `templates:read` | [Template actions](https://github.com/Skyfay/DBackup/blob/v5.1.0/src/app/actions/templates.ts) |
| `/vault/keys` | `vault:read` | [Encryption profile actions](https://github.com/Skyfay/DBackup/blob/v5.1.0/src/app/actions/backup/encryption.ts) |
| `/api-keys` | `api-keys:read` | [API key actions](https://github.com/Skyfay/DBackup/blob/v5.1.0/src/app/actions/auth/api-key.ts) |
| `/users`, `/groups` and individual details | `users:read`, `groups:read` | [User actions](https://github.com/Skyfay/DBackup/blob/v5.1.0/src/app/actions/auth/user.ts) and [group actions](https://github.com/Skyfay/DBackup/blob/v5.1.0/src/app/actions/auth/group.ts). Memberships are separate. |

### Verified restrictions

- Creating local filesystem, local SQLite, direct Docker volume or direct MySQL with extra options returned **400 with an explicit platform-admin reason**. The same key created normal remote adapters. A generic 400 alone is inconclusive. Use a diagnostic explaining the [host-local restrictions](https://github.com/Skyfay/DBackup/blob/v5.1.0/src/lib/adapters/host-local.ts) when the server identifies them. Existing eligible connections can be referenced by ID in the home tenant per the [tenant guide](https://docs.dbackup.app/user-guide/admin/tenants).
- `/platform/users`, `/platform/groups`, `/platform/platform-groups` and `/sso-providers` returned 403 even for the broad key with a platform-admin owner. Platform account read permission does not unlock these session-only pages.
- GET `/settings/database/download` without any download token returned 403 and GET `/system/filesystem` returned 401. No database or host files were retrieved. Do not retry these with a different bearer scope.

## Templates and notification channels

**Channel configuration CRUD passed for all ten notification adapters** using a key with only `notifications:read` and `notifications:write` owned by the synthetic admin. Each POST returned 201, a name-only PUT returned 200, the typed list showed the new name and type, DELETE returned 200, and the next list omitted the ID. These were isolated configuration tests with dummy destinations. No delivery or credential rotation was tested.

- [Channel suite A](results/channels-a.json) covers Discord, Slack, Teams, generic webhook and Gotify.
- [Channel suite B](results/channels-b.json) covers ntfy, Pushover, Telegram, Twilio SMS and SMTP email.

**Template definitions are read-only through this release's REST API.** The templates key held `templates:read` and `templates:write`. GET `/templates` returned all five types, channel summaries, and the event filters for a notification template. GET `/adapters?type=notification` returned 403 with that key. The channels key saw the opposite results. The [route](https://github.com/Skyfay/DBackup/blob/v5.1.0/src/app/api/templates/route.ts) exports GET only. Template writes use [server actions](https://github.com/Skyfay/DBackup/blob/v5.1.0/src/app/actions/templates.ts).

| Template kind | GET /templates collection under data | Job write field |
|---|---|---|
| Retention | `retention` | `destinations[].retentionPolicyId` |
| File naming | `naming` | `namingTemplateId` |
| Schedule | `schedules` | `schedulePresetId` and a required cron `schedule` on create |
| Notification | `notifications` | `notificationTemplateIds` |
| File exclusions | `excludes` | `sources[].excludePatternPresetIds` |

The [template suite](results/templates.json) used four built-in template types and one synthetic notification template linked to a Slack channel for failed runs. That template and its channel mapping were seeded in SQLite to represent an existing definition. The job-only key attached all five references and a separate direct webhook by ID. They survived a rename. Sending empty arrays for `notificationIds` and `notificationTemplateIds` cleared both links while preserving the other four template references.

**Delivery precedence matters.** The API saves both lists, but the [completion handler](https://github.com/Skyfay/DBackup/blob/v5.1.0/src/lib/runner/steps/04-completion.ts#L179-L208) uses template channels exclusively whenever a job has notification templates. Direct `notificationIds` and the job-wide `notificationEvents` apply only without templates. This is a source finding. Warn on existing mixed jobs and prevent new ambiguous configurations.

## Implications for generation

The [release OpenAPI file](https://github.com/Skyfay/DBackup/blob/v5.1.0/api-docs/openapi.yaml) covers 105 of 167 method/path pairs. **13 successful GET operations are absent**, including templates, vault keys, API keys, adapter details and credential inventory. Generate the documented client and maintain a small tested extension for missing provider operations. Also check fields. The job destination input omits `retentionPolicyId` in the YAML, while the [route](https://github.com/Skyfay/DBackup/blob/v5.1.0/src/app/api/jobs/route.ts) accepts it and live readback confirmed it. The matrix includes UI, authentication and callback routes, so missing operations are not all provider candidates.

## Reproduction and limits

Run from the workspace with local Docker access. Each suite uses a new container with no published ports, external network or host volumes. The cleanup trap removes it and its anonymous volumes. No existing DBackup endpoint or key is needed.

```sh
./discovery/run.sh core > core.json
./discovery/run.sh scope > scope.json
./discovery/run.sh tenant > tenant.json
./discovery/run.sh templates > templates.json
./discovery/run.sh channels-a > channels-a.json
./discovery/run.sh channels-b > channels-b.json
node --test discovery/probe.test.cjs
```

The runner seeds random keys, test identities and role fixtures directly into the empty database using the [release key format](https://github.com/Skyfay/DBackup/blob/v5.1.0/src/services/auth/api-key-service.ts). All measured calls go over HTTP without session cookies. All keys were issued in the home tenant. The reader and broad profiles have a platform-admin owner. The jobs profile belongs to a separate non-admin user. Exact grant arrays are in the JSON. No raw tokens or response bodies are retained.

The experiment covers stored configuration and HTTP authorization. It does not validate UI key issuance, customer-issued keys, external connectivity, real backups, restores, secret rotation, or every possible adapter mode. Offline tests use mocks. For the full matrix, put the six reports in `discovery/results/` under their suite names and run `python3 discovery/coverage.py /path/to/DBackup-v5.1.0` against the matching upstream source tree.
