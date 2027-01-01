#!/usr/bin/env bash
# Stage only files covered by the exact inventory checked by the package tests.
set -euo pipefail

tag=${1:?Supply the release tag}
commit=${2:?Supply the release commit}
jq -e --arg tag "$tag" --arg commit "$commit" \
  '.tag == $tag and ("v" + .version) == $tag and .commit == $commit' dist/metadata.json >/dev/null
python3 test/packages.py

base="terraform-provider-dbackup_${tag#v}"
mkdir dist/release
cp terraform-registry-manifest.json "dist/${base}_manifest.json"
cp "dist/${base}_SHA256SUMS" dist/release/
while read -r _ file; do
  cp "dist/$file" dist/release/
done < "dist/${base}_SHA256SUMS"
(cd dist/release && sha256sum -c "${base}_SHA256SUMS")

# Give each binary a platform-specific attestation name. Extract the exact bytes
# from the verified ZIPs and keep these copies out of the published assets.
mkdir dist/binaries
for archive in dist/release/*.zip; do
  filename=${archive##*/}
  unzip -p "$archive" "terraform-provider-dbackup_${tag}*" > "dist/binaries/${filename%.zip}"
done
