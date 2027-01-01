# Generated DBackup API

`openapi.yaml` is an unmodified copy of the [DBackup v5.1.0 specification](https://github.com/Skyfay/DBackup/blob/v5.1.0/api-docs/openapi.yaml), copyright the DBackup contributors, distributed under [GPL-3.0](LICENSE). Its SHA-256 is `bf7c75382f3df662225ded0fedc01c0c9f76c309205ba650772c45a9ad620277`.

Run `go generate ./...` at the project root to regenerate `client.gen.go` using the tool pinned in go.mod. Keep provider-specific behavior outside the generated package. Recheck the live response shapes in the disposable lab before updating the snapshot.

The [regeneration workflow](../../../.github/workflows/regenerate-api.yml) checks the latest stable upstream release weekly. Run it manually with `latest` or a tag such as `v5.1.0` to compare a specific release. A difference fails the final check. The summary records the upstream tag and digest and the artifact contains `api.patch`.

Inspect the patch and verify the upstream release before applying it with `git apply --check api.patch` and `git apply api.patch`. Update provenance and compatibility notes, run `make generate` and test against the target release. The workflow never pushes changes.
