# Security policy

## Report a vulnerability privately

Use the **Security** tab on the provider's GitHub repository and select **Report a vulnerability**. See [GitHub's private reporting instructions](https://docs.github.com/en/code-security/how-tos/report-and-fix-vulnerabilities/report-privately).

If that option is unavailable, ask a maintainer for a private reporting channel. A public issue for this purpose should contain only the request for a channel. Keep the affected component, impact, reproduction steps and any proposed fix private until disclosure is coordinated.

## What to include

- Provider version or commit, OpenTofu or Terraform version, DBackup version and operating system.
- Expected and observed behavior, including which tenant and permission boundaries were involved. Use fictional names and IDs.
- The smallest reproduction you can provide using disposable data and a description of the possible impact.

Never attach API keys, passwords, webhook URLs, private keys, state files, saved plans, backups or raw debug logs. If a credential was exposed, revoke or rotate it at the issuing service.

## Scope and versions

This project is in preview. Security fixes target the current `main` branch. There are no published release lines or backport commitments yet. The [compatibility matrix](docs/compatibility.md) lists the versions exercised in testing.

Report issues with provider behavior, generated client integration or release artifacts here. Examples include secret exposure, access across tenants and unintended deletion of backups. For issues confined to DBackup itself, use the [upstream project's security guidance](https://github.com/Skyfay/DBackup/security). If you're unsure which component is responsible, describe the behavior privately here.
