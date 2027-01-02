# Compatibility and test coverage

The provider uses plugin protocol 6. The acceptance suite defaults to DBackup **5.2.0** in a disposable container. CI also runs both newer CLIs against **5.1.0** on Linux AMD64. These are the versions pinned in [CI](../.github/workflows/ci.yml).

| CLI | Minimum tested | Newer tested | Import coverage |
| --- | --- | --- | --- |
| OpenTofu | 1.11.0 | 1.13.14 | ID blocks and CLI job import on both |
| Terraform | 1.11.0 | 1.17.3 | ID blocks on 1.11.0 and identity blocks on 1.17.3 |

The examples require 1.11 or newer for write-only arguments. Use ID imports on Terraform versions before 1.12. Intermediate releases and other DBackup versions are outside the matrix.

Both CLIs run the same resource and lookup fixtures. The suite checks creation, import, updates, replacement, drift repair, deletion and clean plans. It compares channel and credential inventories with the saved fixtures and checks template associations before and after a paused job is deleted. It scans for synthetic secrets in CLI output, the saved creation plan and state. On 5.2.0, the multi-file SQLite fixture checks alias discovery, path changes, preservation of a health check override and import. It uses a synthetic SSH endpoint and needs no SSH server. A separate local single-file SQLite fixture tests encryption and retrieval after job deletion. The test operator runs the job directly with a separate key inside the isolated container. Restore and notification delivery remain untested.

## Build and package coverage

Every row runs native Go vet, compilation and tests on the latest Go 1.27 patch. Each also installs its own GoReleaser ZIP with OpenTofu 1.13.14 and Terraform 1.17.3. AMD64 means x86-64 and ARM64 means AArch64.

| Target | GitHub runner | Go race detector | Live DBackup acceptance |
| --- | --- | --- | --- |
| Linux AMD64 | `ubuntu-24.04` | Yes | Both minimum and newer CLIs |
| Linux ARM64 | `ubuntu-24.04-arm` | Yes | Both newer CLIs |
| macOS AMD64 | `macos-15-intel` | Yes | No |
| macOS ARM64 | `macos-15` | Yes | No |
| Windows AMD64 | `windows-2025` | Yes | No |
| Windows ARM64 | `windows-11-arm` | Unsupported by Go | No |

The [package test](../test/smoke/package_test.go) checks the ZIP digest and the native architecture of each CLI, installs through a filesystem mirror and exercises the example against a loopback HTTP fixture. It checks schema loading, validation, creation, import, a clean plan, deletion and an invalid ID diagnostic. The separate Linux container suites exercise the real DBackup API.

The preferred toolchain is Go 1.27.5. Linux AMD64 also runs vet and race tests on the latest Go 1.26 patch to check the module minimum. Automatic toolchain switching is disabled in both Go test jobs. CI generates the client on Go 1.27 and the reference on Terraform 1.17.3.

## Reproducing a row

For a native check, install both CLIs and run `make snapshot` followed by `make smoke` with the [local packaging tools](releasing.md#rehearse-locally). With a downloaded snapshot artifact extracted under `dist/`, run `go test -tags smoke -count 1 -v ./test/smoke` directly. No Docker or API credentials are required.

For live acceptance, install the indicated CLI on your path, Go, Python 3 and Docker. From the repository root run `python3 test/acceptance.py tofu` or `python3 test/acceptance.py terraform`. The suite builds a temporary mirror and creates its own isolated DBackup database. It ignores caller credentials and endpoints. Add `--dbackup 5.1.0` to exercise the earlier server. Add `--schema` to check configuration and validation without Docker.

When changing a version, update the workflow and this table together. For a DBackup upgrade, also review the [API mapping](api-contract.md) and rerun [discovery](../discovery/README.md).

## Provider upgrades

Run `make test-upgrade` from a checkout containing the `v0.2.1` release commit (`ce457dc`). CI runs this scenario on both newer CLI versions on Linux AMD64 and ARM64. The suite builds the pinned release and the working tree into a temporary mirror as `0.2.1` and `0.3.0`.

The earlier build creates the ten managed objects in its acceptance configuration. The CLI then selects the current build with `init -upgrade`. A plan with refresh disabled must be empty. A refresh-only apply must preserve all existing attributes and IDs. A normal plan must then be empty and destroy must succeed.

Both builds use resource schema version 0. This exercises backward compatibility with real saved state. When a resource changes schema version, keep the old fixture, implement the migration and check the expected new state explicitly.
