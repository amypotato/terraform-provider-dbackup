# Compatibility and test coverage

The provider uses plugin protocol 6. The acceptance suite runs against DBackup **5.1.0** in a disposable container. These are the versions pinned in [CI](../.github/workflows/ci.yml).

| CLI | Minimum tested | Newer tested | Import coverage |
| --- | --- | --- | --- |
| OpenTofu | 1.11.0 | 1.13.14 | ID blocks and CLI job import on both |
| Terraform | 1.11.0 | 1.17.3 | ID blocks on 1.11.0 and identity blocks on 1.17.3 |

The examples require 1.11 or newer for write-only arguments. Use ID imports on Terraform versions before 1.12. Intermediate releases and other DBackup versions are outside the matrix.

Each CLI runs the same configuration for ten resource types and sixteen lookups. The suite checks creation, import, updates, replacement, drift repair, deletion and clean plans. It scans for synthetic secrets in CLI output, the saved creation plan and state. Jobs stay disabled. No backup, restore, encryption or notification delivery is exercised.

## Build and package coverage

- The preferred toolchain is Go 1.27.5. The module retains Go 1.26.0 as its language minimum. CI runs vet and race-enabled tests on the latest patches of both Go 1.26 and 1.27 with automatic toolchain switching disabled for these tests.
- CI generates the API client and builds releases on the latest Go 1.27 patch. It generates the reference on Terraform 1.17.3.
- Release snapshots package Linux, macOS and Windows binaries on AMD64 and ARM64. Archive checks cover all six targets. CI runs live acceptance on Linux AMD64 only.

## Reproducing a row

Install the indicated CLI on your path, Go, Python 3 and Docker. From the repository root run `python3 test/acceptance.py tofu` or `python3 test/acceptance.py terraform`. The suite builds a temporary mirror and creates its own isolated DBackup database. It ignores caller credentials and endpoints. Add `--schema` to check configuration and validation without Docker.

When changing a version, update the workflow and this table together. For a DBackup upgrade, also review the [API mapping](api-contract.md) and rerun [discovery](../discovery/README.md).

## Provider upgrades

Run `make test-upgrade` from a checkout containing commit `83fe796`. CI runs this scenario on both newer CLI versions. Until the first release, the suite builds that pinned pre-release revision and the working tree into a temporary mirror using local version labels `0.0.1` and `0.1.0`.

The earlier build creates all ten resources from its own configuration. The CLI then selects the current build with `init -upgrade`. A plan with refresh disabled must be empty. A refresh-only apply must preserve the resource attributes and IDs. A normal plan must then be empty and destroy must succeed.

Both builds use resource schema version 0. This exercises backward compatibility with real saved state. When a resource changes schema version, keep the old fixture, implement the migration and check the expected new state explicitly.
