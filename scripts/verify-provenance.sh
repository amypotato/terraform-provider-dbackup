#!/usr/bin/env bash
# Verify the bundle produced in this run, even if an older attestation exists.
set -euo pipefail

bundle=${1:?Supply the GitHub attestation bundle}
assets=(dist/release/*)
binaries=(dist/binaries/*)
if (( ${#assets[@]} != 15 || ${#binaries[@]} != 6 )); then
  echo "Expected fifteen release assets and six binaries" >&2
  exit 1
fi

for file in "${assets[@]}" "${binaries[@]}"; do
  test -s "$file"
  gh attestation verify "$file" \
    --bundle "$bundle" \
    --repo "$GITHUB_REPOSITORY" \
    --signer-workflow "$GITHUB_REPOSITORY/.github/workflows/release.yml" \
    --source-ref "$GITHUB_REF" \
    --source-digest "$GITHUB_SHA" \
    --deny-self-hosted-runners
done
