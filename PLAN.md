# DBackup provider for OpenTofu

**POC status, 1 January 2027** — The [implementation guide](README.md) and [generated schema](docs/reference.md) cover ten resources and sixteen data sources. The CLI suites passed on OpenTofu 1.13.14 and Terraform 1.17.3 against disposable v5.1.0 instances. The original design follows. Unchecked items include partly completed work and release checks.

**Proposed v0.1 goal** — Manage a scheduled database backup job on an existing DBackup instance. A user can create a job, import one, change its schedule, detect changes made in the UI and remove it while keeping existing backups.

Start with a job because it delivers useful automation without requiring OpenTofu to hold database passwords, storage credentials or encryption key material. Assume the operator has already configured the connections and retention policies in DBackup. Target [DBackup v5.1.0](https://github.com/Skyfay/DBackup/releases/tag/v5.1.0) for the first test environment. Record the versions actually tested before claiming compatibility.

## Proposed user experience

This is a design sketch. The v5.1.0 lab verified the main job fields. Confirm remaining optional settings before making the schema public.

```hcl
provider "dbackup" {
  endpoint = "https://backup.example.com/api"
  # Supply DBACKUP_API_KEY through the environment.
}

resource "dbackup_job" "nightly" {
  name      = "orders-nightly"
  source_id = "existing-database-connection-id"
  databases = ["orders"]
  schedule  = "0 2 * * *"
  enabled   = false

  destinations = [
    {
      adapter_id          = "existing-storage-connection-id"
      retention_policy_id = "existing-retention-policy-id"
    }
  ]
}
```

The example starts paused. Set `enabled = true` to run at 02:00 in the [DBackup scheduler time zone](https://docs.dbackup.app/user-guide/jobs/scheduling). Use an ordered list for destinations because [DBackup uploads in order and applies retention to each copy](https://docs.dbackup.app/user-guide/jobs/). Require explicit database selection initially. Never interpret an empty list as permission to back up every database.

| Interface | First release |
| --- | --- |
| Provider `dbackup` | `endpoint` or `DBACKUP_ENDPOINT` with the full instance API base URL. Sensitive `api_key` or `DBACKUP_API_KEY`. Explicit settings take precedence. |
| Resource `dbackup_job` | Computed stable ID, name, database source, selected databases, cron schedule, enabled flag and one or more destinations. Support an existing encryption profile by ID if the API can read and write it reliably. |
| Data sources `dbackup_source` and `dbackup_destination` | Look up existing adapters by ID or exact name within the correct kind. Return only ID, name and type. Reject ambiguous matches. Users with IDs can skip these lookups. |

## Implementation milestones

### 1. Verify the API contract

See the [bearer-key coverage review and disposable test runner](discovery/README.md). The v5.1.0 lab verified the job lifecycle using only `jobs:read` and `jobs:write` with preconfigured IDs. Keep the provider API-key-only for the first release and reference preconfigured host-local connections by ID where the home tenant permits it.

- [ ] Start an isolated instance from `skyfay/dbackup:v5.1.0` with a disposable database, two storage destinations and test retention policies. Create a tenant-scoped [API key](https://docs.dbackup.app/user-guide/features/api-keys). Test `jobs:read` and `jobs:write` for jobs and `sources:view` and `destinations:read` for lookups. Document the minimum working permissions for each operation.
- [ ] Compare the [interactive reference](https://api.dbackup.app/) with the instance's `/docs/api` and actual responses. The [REST overview](https://docs.dbackup.app/user-guide/features/api-reference) identifies `/api/jobs` and `/api/adapters`. Verify exact item paths, ID placement, pagination, response envelopes, defaults and required fields. Identify a reliable read by ID, including how to distinguish a missing job from restricted visibility.
- [x] Created a paused job and confirmed a schedule-only PUT preserved the source, selected database, paused state, destination order and retention link. Deleting the job removed it from the active list. See [live checks](discovery/results/scope.json).
- [x] Verified job links to all five template types and direct channels survive a rename. Empty arrays detach notifications. See [template checks](discovery/results/templates.json).
- [x] Confirm a paused job retains its encryption profile ID through update, refresh and import with a metadata-only profile.
- [ ] Verify real backup encryption and backup retention on delete.
- [x] Represent notification templates and direct channel IDs as alternative job settings. Reject mixed imports to avoid detaching either method implicitly.
- [x] Record the [API mapping](docs/api-contract.md) and add a [synthetic job fixture](internal/provider/testdata/job.json) covering encryption profile references, notification templates and advanced settings. Check the exact payload on schedule changes.

**Exit criterion** — A repeatable sequence proves that a supported job can be managed by ID without starting a run or resetting unrelated settings. If any change cannot be applied safely, reject that change with a specific diagnostic.

### 2. Build the provider and HTTP client

- [x] Use Go and the [Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework) with protocol 6. Put the server entry point in `main.go`, generated OpenAPI types and HTTP calls in `internal/client/`, and schemas, state mapping and diagnostics in `internal/provider/`.
- [x] Pin the [release spec](https://github.com/Skyfay/DBackup/blob/v5.1.0/api-docs/openapi.yaml). Add tested extensions for `retentionPolicyId` and missing reads such as `GET /api/templates` identified in the [live matrix](discovery/COVERAGE.md).
- [x] Validate configuration, preserve reverse-proxy path prefixes and append each API path once. Send the key as a bearer token only to the configured origin. Use verified HTTPS by default and allow loopback HTTP for local tests. Keep credentials and raw response bodies out of logs, diagnostics and resource state.
- [x] Use context deadlines and bounded backoff for rate-limited or transient reads. Distinguish invalid credentials, insufficient permissions, validation failures and conflicts. Never blindly replay a create after a timeout. Explain how to check for and import a job whose creation may have succeeded.
- [x] Cover these behaviors with Go `httptest` and run the binary through a local [OpenTofu filesystem mirror](https://opentofu.org/docs/language/providers/requirements/).

**Exit criterion** — `go test ./...`, `tofu init`, `tofu providers schema -json` and `tofu validate` succeed against a local example.

### 3. Implement lookups and the job lifecycle

- [ ] Filter adapters by kind and resolve lookups across all pages. Treat shared destinations as references only. Test absent, duplicate and wrong-kind matches.
- [x] Validate nonempty IDs, explicit database selection and destination uniqueness. Match DBackup's cron syntax, including its last-day extension. Reject invalid configurations before sending writes where possible.
- [ ] On create, persist the returned ID and refresh from the server. Normalize defaults and unordered database selections consistently. Preserve destination order. Keep run status, timestamps and execution history out of desired state.
- [ ] Implement `tofu import dbackup_job.nightly <job-id>` using the same read path. Reject unsupported job shapes on import if editing them would lose settings. On update, preserve unmanaged fields, including encryption and notification settings. Fail safely when the server omits values required for a lossless update.
- [ ] Remove a job from state only on confirmed absence or successful deletion. Keep state on authorization and transient errors. Use the normal [Recently deleted](https://docs.dbackup.app/user-guide/admin/recently-deleted) behavior. Never request permanent deletion, delete backup files or remove referenced connections. Explain how to reimport a restored job.

**Exit criterion** — Applying twice gives an empty second plan. Importing matching configuration also gives an empty plan. A schedule change keeps the same job ID and preserves all other settings.

### 4. Test and package v0.1

- [ ] Run unit and fixture tests on every change. Include invalid keys, permission failures, rate limits, malformed responses, ambiguous writes and redaction checks.
- [x] Run [acceptance tests](test/acceptance.py) against disposable infrastructure using both CLIs directly. Use a temporary filesystem mirror with the matching registry host for each CLI.
- [ ] Exercise create, refresh, import into clean state, pause/resume, destination reordering, policy changes, UI drift, external deletion and destroy. Assert `tofu plan -detailed-exitcode` returns 0 after convergence and 2 after a deliberate edit. Check that a pre-existing backup remains accessible after destroy and that no provider operation calls run, restore or purge endpoints.
- [ ] Ship installation instructions, tested versions, a permissions table, examples for creation and import, and recovery guidance. Verify a clean install from packaged binaries. For optional public distribution, choose a namespace, use `<namespace>/terraform-provider-dbackup`, prepare signed checksums and follow the [OpenTofu registry submission process](https://github.com/opentofu/registry#adding-providers-modules-or-gpg-keys-to-the-opentofu-registry).

## Original follow-up proposals

The POC already includes lookups, connection resources and incremental job settings. Adapter-specific schemas and live backup tests remain open.

1. Add template and encryption-profile lookups. The v5.1.0 HTTP API only exposes reads for these objects. Revisit management when upstream adds write routes.
2. Add typed resources for selected source and destination adapters, plus a notification channel resource. [All ten channel types](discovery/README.md#templates-and-notification-channels) passed configuration lifecycle tests. Prefer references to existing [credential profiles](https://docs.dbackup.app/user-guide/security/credential-profiles). Verify how masked values behave during refresh, import and credential rotation before accepting secrets.
3. Extend jobs to directory sources, combined backups and incremental chains. Keep one-off runs, downloads, restores and purges outside the normal plan/apply lifecycle.
