# Releasing the DBackup provider

A version tag runs [the release workflow](../.github/workflows/release.yml). It checks the tag, runs the full [CI workflow](../.github/workflows/ci.yml), then uses the GitHub `release` environment to sign, attest and verify the packages before publishing a GitHub Release. Pull requests and branch builds receive no signing secrets.

## One-time setup

1. For the OpenTofu Registry, use a public GitHub repository named `OWNER/terraform-provider-dbackup`. The workflow uses the lower-case GitHub owner as the release namespace. The `local/dbackup` examples remain usable with the development mirror. Enable [private vulnerability reporting](https://docs.github.com/en/code-security/security-advisories/working-with-repository-security-advisories/configuring-private-vulnerability-reporting-for-a-repository) and confirm the reporting option in [the security policy](../SECURITY.md) is available.
2. Review distribution rights before publishing. The vendored [DBackup API definition](../internal/client/api/README.md) includes its upstream GPL-3.0 notice. The project’s [MIT license](../LICENSE) covers original work. Keep both licenses in the packages.
3. Restrict creation of `v*` tags to trusted maintainers. Create a GitHub Actions environment named `release`, restrict deployments to matching tags and configure required reviewers where available. Verify the tagged commit before approving a release.
4. Configure the signing subkey below. Remove the old `GPG_PRIVATE_KEY` secret if it was previously configured. Keep the primary private key offline.

### Prepare a signing subkey

On a trusted offline machine, use a dedicated passphrase-protected, certification-only primary key. For a new key, substitute the maintainer's identity and choose a renewal schedule. Record both full uppercase fingerprints.

```sh
gpg --quick-generate-key 'DBackup provider releases <maintainer@example.org>' rsa4096 cert 3y
gpg --list-secret-keys --with-subkey-fingerprint
gpg --quick-add-key PRIMARY_FINGERPRINT rsa3072 sign 1y
gpg --list-secret-keys --with-subkey-fingerprint
```

Use [GnuPG's secret subkey export](https://www.gnupg.org/documentation/manuals/gnupg/Operational-GPG-Commands.html) with the exact signing fingerprint and literal `!`. Transfer the armored output directly to the release secret via a trusted channel. Keep any temporary files private and remove them after transfer.

```sh
umask 077
gpg --armor --output signing-subkey.asc --export-secret-subkeys 'SUBKEY_FINGERPRINT!'
gpg --armor --output provider-public.asc --export PRIMARY_FINGERPRINT
```

Back up the primary key and revocation material offline. Register the **public** certificate including the signing subkey. When rotating, register the refreshed public certificate before switching CI and preserve historical public keys for old releases.

| Environment setting | Value |
|---|---|
| Secret `GPG_SIGNING_SUBKEY` | Contents of `signing-subkey.asc`, including header and footer |
| Secret `GPG_PASSPHRASE` | Passphrase for the signing subkey |
| Variable `GPG_FINGERPRINT` | Full primary fingerprint without spaces |
| Variable `GPG_SUBKEY_FINGERPRINT` | Full signing subkey fingerprint without spaces |

GoReleaser builds the archives without signing credentials. CI uploads the ZIPs, SPDX inventories, checksum list and build metadata as one immutable artifact. All [six native package jobs](compatibility.md#build-and-package-coverage) and the tag publishing job download the same artifact ID from that run. Publication waits for every CI job. The signing runner verifies the tag, commit, file inventory and checksums against the tagged checkout without rebuilding. If the artifact expires after seven days, rerun the full workflow before publishing.

Only the signing step receives the subkey and passphrase. It rejects a private primary key or extra private subkeys, checks both fingerprints against the signature and removes the temporary keyring on exit. A compromised signing step could still use the signing subkey. Keep the primary key offline even for emergency releases.

### Build provenance

The publish job uses GitHub OIDC and [artifact attestations](https://docs.github.com/en/actions/concepts/security/artifact-attestations). The job needs `id-token: write` and `attestations: write` to create provenance and `contents: write` to publish. No additional signing key is needed for provenance.

The workflow attests each of the fifteen release assets and the six provider executables extracted from the verified archives. It [verifies each file](../scripts/verify-provenance.sh) against the bundle from that run, requiring the expected repository, release workflow, tag, commit and a GitHub-hosted runner. A missing file, failed attestation or failed verification stops publication. The executable copies stay on the runner. GitHub stores the attestation.

## Repository checks

The repository allows GitHub-owned actions, verified Marketplace publishers and two exact release tags. When updating `golangci/golangci-lint-action@v10.0.0` or `opentofu/setup-opentofu@v2.0.2`, verify the new release and add its exact tag under **Settings → Actions → General** before running the PR. Remove the superseded entry after the update lands.

Use [CodeQL advanced setup](https://docs.github.com/en/code-security/how-tos/find-and-fix-code-vulnerabilities/configure-code-scanning/configuring-advanced-setup-for-code-scanning) for the [checked-in workflow](../.github/workflows/codeql.yml). Disable default setup if it is active. Run the workflow manually after setup and confirm that the Security tab shows analyses for Go, GitHub Actions, Python and JavaScript. Review alerts before tagging.

Enable the [dependency graph](https://docs.github.com/en/code-security/concepts/supply-chain-security/dependency-review). Confirm that [dependency review](../.github/workflows/dependency-review.yml) runs on a pull request before making it a required check. It fails on newly introduced vulnerabilities rated moderate or higher across runtime, development and unknown scopes.

## Rehearse locally

Use the latest Go 1.27 patch (currently 1.27.5), golangci-lint v2.16.0, GoReleaser v2.20.7 and [Syft v1.58.0](https://github.com/anchore/syft/releases/tag/v1.58.0) to match CI. The acceptance suites need Python 3, Docker, OpenTofu and Terraform. The signing test uses GnuPG and OpenSSL with disposable keys.

```sh
make lint
make vulncheck
make test
make acceptance
make snapshot
make smoke
bash test/signing.sh dist/*_SHA256SUMS
```

The snapshot target replaces the contents of `dist/`, builds unsigned archives and verifies their filenames, contents and checksums, including the registry manifest and one SPDX 2.3 JSON software bill of materials (SBOM) per archive. Syft scans each built archive. Each SBOM records the ZIP digest and compiled Go dependencies. It works without a GitHub remote or credentials. CI also runs `goreleaser check` in the GitHub checkout.

## Publish a version

Before tagging, move the relevant [Unreleased entries](../CHANGELOG.md) under a heading with the version and date. Leave a fresh Unreleased section for the next change. Call out breaking changes, state migrations and any operator actions. Review the notes generated by GitHub for upgrade guidance.

Choose an unused version and tag the reviewed commit. For example, the following commands publish a release candidate after CI and environment approval.

```sh
git tag -a v0.1.0-rc.1 -m "DBackup provider 0.1.0 release candidate 1"
git push origin v0.1.0-rc.1
```

The workflow uses `gh release create --verify-tag` with the built-in token and marks prerelease tags as prereleases. Use a stable tag such as `v0.1.0` for the registry launch. Do not move an existing tag. Publish a new version for any binary change.

For version `0.1.0`, check the GitHub Release contains all fifteen assets.

- Six `terraform-provider-dbackup_0.1.0_OS_ARCH.zip` archives for Linux, macOS and Windows on AMD64 and ARM64
- Six corresponding `*.zip.spdx.json` dependency inventories
- `terraform-provider-dbackup_0.1.0_manifest.json` declaring protocol 6.0
- `terraform-provider-dbackup_0.1.0_SHA256SUMS` covering the archives, SBOMs and manifest
- `terraform-provider-dbackup_0.1.0_SHA256SUMS.sig` containing a detached GPG signature

After downloading the fifteen assets, verify the signature against the expected public key and check the files.

```sh
gpg --verify terraform-provider-dbackup_0.1.0_SHA256SUMS.sig terraform-provider-dbackup_0.1.0_SHA256SUMS
shasum -a 256 -c terraform-provider-dbackup_0.1.0_SHA256SUMS
```

Compare the primary and signing fingerprints with the expected release keys. To independently [verify provenance](https://cli.github.com/manual/gh_attestation_verify) with GitHub CLI, substitute the actual repository and the full commit SHA reviewed for the tag. Run this from the directory containing the downloaded files.

```sh
repo=OWNER/terraform-provider-dbackup
commit=REVIEWED_COMMIT_SHA
for asset in terraform-provider-dbackup_0.1.0_*; do
  gh attestation verify "$asset" --repo "$repo" \
    --signer-workflow "$repo/.github/workflows/release.yml" \
    --source-ref refs/tags/v0.1.0 --source-digest "$commit" \
    --deny-self-hosted-runners || exit 1
done
```

## Register with OpenTofu

[OpenTofu requires the GitHub issue form UI](https://github.com/opentofu/registry#adding-providers-modules-or-gpg-keys-to-the-opentofu-registry). The release workflow prepares the assets. The two initial submissions are manual.

1. Export only the public key using `gpg --armor --export YOUR_FINGERPRINT`. In the [signing key form](https://github.com/opentofu/registry/issues/new?assignees=&labels=provider-key%2Csubmission&projects=&template=provider_key.yml&title=Provider+Key%3A+), enter the owner namespace, provider name `dbackup` and armored public key. If the owner is an organization, follow the form’s public membership instructions.
2. After publishing a stable signed release, enter `OWNER/terraform-provider-dbackup` in the [provider form](https://github.com/opentofu/registry/issues/new?assignees=&labels=provider%2Csubmission&projects=&template=provider.yml&title=Provider%3A+).
3. After approval and indexing, test from a clean directory with the actual namespace and published version. Use `tofu init` without `-plugin-dir` and check the signing key fingerprint in the installation output. Then run `tofu validate` and `tofu providers schema -json`.

```hcl
terraform {
  required_providers {
    dbackup = {
      source  = "your-namespace/dbackup"
      version = "0.1.0"
    }
  }
}

provider "dbackup" {}
```

Subsequent versions use the same signed GitHub Release process. Confirm the new version appears in the registry before updating consumers.
