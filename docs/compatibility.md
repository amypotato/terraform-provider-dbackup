# Compatibility and test coverage

The provider uses plugin protocol 6. The acceptance suite runs against DBackup **5.1.0** in a disposable container. These are the versions pinned in [CI](../.github/workflows/ci.yml).

| CLI | Minimum tested | Newer tested | Import coverage |
| --- | --- | --- | --- |
| OpenTofu | 1.11.0 | 1.13.14 | ID blocks and CLI job import on both |
| Terraform | 1.11.0 | 1.17.3 | ID blocks on 1.11.0 and identity blocks on 1.17.3 |

The examples require 1.11 or newer for write-only arguments. Use ID imports on Terraform versions before 1.12. Intermediate releases and other DBackup versions are outside the matrix.

Each CLI runs the same configuration for ten resource types and sixteen lookups. The suite checks creation, import, updates, replacement, drift repair, deletion and clean plans. It scans for synthetic secrets in CLI output, the saved creation plan and state. Jobs stay disabled. No backup, restore, encryption or notification delivery is exercised.

## Build and package coverage

- Go 1.26.x and 1.27.x run vet and race-enabled tests on Linux. CI generates the API client on Go 1.27.x and the reference on Terraform 1.17.3.
- Release snapshots package Linux, macOS and Windows binaries on AMD64 and ARM64. Archive checks cover all six targets. CI runs live acceptance on Linux AMD64 only.

## Reproducing a row

Install the indicated CLI on your path, Go, Python 3 and Docker. From the repository root run `python3 test/acceptance.py tofu` or `python3 test/acceptance.py terraform`. The suite builds a temporary mirror and creates its own isolated DBackup database. It ignores caller credentials and endpoints. Add `--schema` to check configuration and validation without Docker.

When changing a version, update the workflow and this table together. For a DBackup upgrade, also review the [API mapping](api-contract.md) and rerun [discovery](../discovery/README.md).
