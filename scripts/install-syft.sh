#!/usr/bin/env bash
# Install the pinned Syft archive for GitHub's Linux AMD64 runners.
set -euo pipefail

version=1.58.0
sha256=8bf6b1b9f1cd0b9eaca595f8f4b45f5d2815850a5b0f78d31fac0023772d24e8
dir=$(mktemp -d "$RUNNER_TEMP/syft.XXXXXXXX")
cd "$dir"
curl -fsSL --retry 3 -o syft.tar.gz \
  "https://github.com/anchore/syft/releases/download/v${version}/syft_${version}_linux_amd64.tar.gz"
echo "$sha256  syft.tar.gz" | sha256sum -c -
tar -xzf syft.tar.gz syft
echo "$dir" >> "$GITHUB_PATH"
