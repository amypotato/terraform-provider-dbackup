#!/usr/bin/env bash
# Exercise the release signer with ephemeral keys and the real snapshot checksums.
set -euo pipefail
GNUPGHOME=$(mktemp -d)
export GNUPGHOME
cleanup() {
  gpgconf --kill gpg-agent || true
  rm -rf -- "$GNUPGHOME"
}
trap cleanup EXIT
sums=$GNUPGHOME/SHA256SUMS
cp "${1:?Supply the snapshot SHA256SUMS file}" "$sums"
GPG_PASSPHRASE=$(openssl rand -hex 24)
export GPG_PASSPHRASE
test_gpg() {
  printf '%s\n' "$GPG_PASSPHRASE" | gpg --batch --pinentry-mode loopback --passphrase-fd 0 "$@"
}
test_gpg --quick-generate-key 'Release test <release@example.invalid>' rsa2048 cert 1d
GPG_FINGERPRINT=$(gpg --batch --with-colons --list-secret-keys | awk -F: '$1=="fpr" {print $10}')
test_gpg --quick-add-key "$GPG_FINGERPRINT" rsa2048 sign 1d
GPG_SUBKEY_FINGERPRINT=$(gpg --batch --with-colons --list-secret-keys | awk -F: '$1=="fpr" {f=$10} END {print f}')
export GPG_FINGERPRINT GPG_SUBKEY_FINGERPRINT GPG_SIGNING_SUBKEY

expect_rejection() {
  if bash scripts/sign-release.sh "$sums" || [[ -e "$sums.sig" ]]; then
    echo "Unexpected acceptance of an invalid signing key" >&2
    exit 1
  fi
}
GPG_SIGNING_SUBKEY=$(test_gpg --armor --export-secret-keys "$GPG_FINGERPRINT")
expect_rejection
GPG_SIGNING_SUBKEY=$(test_gpg --armor --export-secret-subkeys "${GPG_SUBKEY_FINGERPRINT}!")
GPG_SUBKEY_FINGERPRINT="$GPG_FINGERPRINT" expect_rejection
bash scripts/sign-release.sh "$sums"
gpg --batch --verify "$sums.sig" "$sums"
echo changed >> "$sums"
if gpg --batch --verify "$sums.sig" "$sums" 2>/dev/null; then
  echo "Accepted a modified checksum list" >&2
  exit 1
fi
echo "Signing and tamper checks passed"
