"""Notes that the protocol schema cannot express, based on DBackup 5.1.0 and 5.2.0."""

SHARING = (
    "A sharing-enabled tenant with `platform-sharing:read` and `platform-sharing:write`"
)
STORAGE = "`destinations:read` and `destinations:write`"
CONNECTION = (
    "Keep passwords, tokens and URLs containing secrets out of `config`. "
    "Prefer an existing `credential_id`. To rotate inline secrets, supply the complete "
    "`secrets_wo` map and increment `secrets_wo_version`. An address change may require fresh credentials. "
    "Import cannot recover the local counter. Setting it after import sends the supplied secrets."
)

# Import ID, access and guidance for each resource.
RESOURCES = {
    "job": (
        "JOB_ID",
        "`jobs:read` and `jobs:write`",
        "Replace the source, destination and retention policy IDs. Review the schedule in the scheduler’s time zone before enabling the job. "
        "Choose a database source, folders, or both. For database backups, list the databases or explicitly include future databases with `all_databases = true`.\n\n"
        "Preserve the order of destinations. Use a named retention policy and choose either direct channels or notification templates. "
        "Resolve inline retention or mixed notification settings in DBackup before editing an imported job.",
    ),
    "source": (
        "CONNECTION_ID",
        "`sources:view`, `sources:read` and `sources:write`",
        "Pass the connection ID to a job’s `source_id`. For SQLite over SSH on DBackup 5.2.0 or Firebird, "
        'set `database_files = { orders = "/srv/orders.db", audit = "/srv/audit.db" }`. '
        "Use the map keys in the job’s `databases` set. Keep those names stable when moving files. "
        "For a single SQLite file, you can still set `config.path` and omit `database_files`. "
        "Set up host-local sources in the DBackup UI and reference their IDs where permitted.",
    ),
    "directory_source": (
        "CONNECTION_ID",
        STORAGE,
        "Use this connection as `folders[].adapter_id` on a job. Each folder path is relative to the source. Use a destination connection for uploads.",
    ),
    "destination": (
        "CONNECTION_ID",
        STORAGE,
        "Pass this storage connection’s ID to `destinations[].adapter_id` on a job. Set the endpoint, region and bucket for your storage service.",
    ),
    "notification_channel": (
        "CONNECTION_ID",
        "`notifications:read` and `notifications:write`",
        "Add the channel ID to a job’s `notification_ids` and select events with `notification_events`. For template-based delivery, look up a notification template instead.",
    ),
    "credential": (
        "PROFILE_ID",
        "`credentials:read`, `credentials:write` and `credentials:delete`",
        "Changing `type` replaces the profile. For rotation, supply the complete `data_wo` payload and increment `data_wo_version`. "
        "After import, omit both fields to manage only metadata. Setting the version after import writes the supplied login.",
    ),
    "tenant": (
        "TENANT_ID",
        "A home-tenant key with `platform-tenants:read` and `platform-tenants:write`",
        "Manage customer tenants from the home tenant. The home tenant itself cannot be imported. Review dependencies and remove managed objects before deleting a customer tenant.",
    ),
    "tenant_member": (
        "TENANT_ID/USER_ID",
        "Delegated platform tenant access or `users:read` and `users:write` where tenant self-management is allowed",
        "Import an existing membership before editing it. Changing the group updates the membership in place. Changing the tenant or user replaces it. Destroy removes membership and leaves the user account intact.",
    ),
    "database_assignment": (
        "SOURCE_ID/orders.eu",
        SHARING + " and access to the receiving tenant",
        "Use one resource per source and database. Import existing manual assignments before editing. "
        "The first slash separates the source ID from the exact database name. DBackup keeps historical ownership. "
        "Changing the tenant transfers future backups. Destroy explicitly returns the database to the source tenant, even when a rule matches. "
        "Avoid overlapping rules and concurrent changes. Refresh the source database list before assigning an unlisted name on a source with active rules.",
    ),
    "database_assignment_rule": (
        "SOURCE_ID/RULE_ID",
        SHARING,
        "Use the database connection ID and a customer tenant ID. Review the matching databases before applying. Replacing or destroying a rule ends the previous assignment rule.",
    ),
    "connection_share": (
        "CONNECTION_ID",
        SHARING + " and visibility of all recipients",
        "Import any existing share first. Specify either explicit recipients or `all_tenants = true`. Changing the connection replaces the policy.\n\n"
        "Inspect the impact in DBackup. Apply `allow_unshare = true` separately before destroying the share. This local flag also confirms recipient changes and resets on import. Replan if recipients change outside the provider.",
    ),
}

# Sample exact name, read grant and use of the resulting ID.
LOOKUPS = {
    "source": (
        "Orders database",
        "sources:view",
        "Set a job’s `source_id` to the database connection ID. For SQLite or Firebird, `keys(data.dbackup_source.example.database_files)` lists the saved database names without contacting the database server. A single SQLite `config.path` uses its filename.",
    ),
    "directory_source": (
        "Daily exports",
        "destinations:read",
        "Use this storage source in a job’s `folders` list.",
    ),
    "destination": (
        "Archive bucket",
        "destinations:read",
        "Use this storage target in a job’s `destinations` list.",
    ),
    "credential": (
        "Orders login",
        "credentials:read",
        "Set a connection’s `credential_id`. Use `description` for profile notes and keep secrets out of descriptions. Compare `updated_at` to a trusted timestamp to detect profile changes. A change can include a rename. The API omits webhook URL presence in DBackup 5.1.0, so an empty `secret_status` cannot establish whether a URL is configured or a notification was delivered.",
    ),
    "notification_channel": (
        "Backup failures",
        "notifications:read",
        "Use the channel ID in a job’s `notification_ids` for direct delivery.",
    ),
    "job": (
        "orders-nightly",
        "jobs:read",
        "Resolve an existing backup job without taking ownership of its schedule.",
    ),
    "tenant": (
        "North office",
        "platform-tenants:read",
        "Use a home-tenant key with visibility of the customer tenant.",
    ),
    "api_key": (
        "Reporting",
        "api-keys:read",
        "This returns key metadata only. Supply the actual bearer secret separately when configuring the provider.",
    ),
    "encryption_profile": (
        "Archive vault",
        "vault:read",
        "Use the profile ID as `encryption_profile_id` on a job. Check `recovery_kit_downloaded` before using the profile. A download record cannot establish that the saved kit is still available or usable. The provider never retrieves the kit or key.",
    ),
    "user": (
        "Alex Smith",
        "users:read",
        "Use the account ID as `user_id` on a tenant membership.",
    ),
    "group": (
        "Backup operators",
        "groups:read",
        "Use the group ID as `group_id` on a tenant membership.",
    ),
    "retention_policy": (
        "Keep All",
        "templates:read",
        "Check `is_default` and `is_system` independently. A built-in policy need not be the default. Check `mode`, `keep_count` or `smart_counts` before using the policy ID in a job’s `destinations[].retention_policy_id`.",
    ),
    "schedule_preset": (
        "Nightly",
        "templates:read",
        "Supply the ID as `schedule_preset_id` and set the matching cron expression in `schedule`.",
    ),
    "naming_template": (
        "Standard",
        "templates:read",
        "Set a job’s `naming_template_id` to the template ID.",
    ),
    "notification_template": (
        "Failed jobs",
        "templates:read",
        "Check `events_by_channel` by channel ID and `job_ids` for explicit associations. A default template does not establish global event routing. Use the template ID in `notification_template_ids` and omit direct notification channels from that job.",
    ),
    "exclude_pattern_preset": (
        "Temporary files",
        "templates:read",
        "Add the preset ID to a job’s `folders[].exclude_preset_ids`.",
    ),
}
