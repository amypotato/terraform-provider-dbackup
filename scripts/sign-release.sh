#!/usr/bin/env bash
# Sign only the prepared checksum list. Never use the caller's GPG keyring.
set -euo pipefail

sums=${1:?Supply the release SHA256SUMS file}
: "${GPG_SIGNING_SUBKEY:?Missing armored signing subkey}"
: "${GPG_PASSPHRASE:?Missing signing passphrase}"
: "${GPG_FINGERPRINT:?Missing primary fingerprint}"
: "${GPG_SUBKEY_FINGERPRINT:?Missing signing subkey fingerprint}"

key=$GPG_SIGNING_SUBKEY
passphrase=$GPG_PASSPHRASE
unset GPG_SIGNING_SUBKEY GPG_PASSPHRASE
GNUPGHOME=$(mktemp -d)
export GNUPGHOME
cleanup() {
  gpgconf --kill gpg-agent || true
  rm -rf -- "$GNUPGHOME"
}
trap cleanup EXIT

printf '%s\n' "$key" | gpg --batch --import
unset key
# GnuPG colon field 15 is '#' for a missing secret and '+' for a local one.
# Reject a private primary, additional private keys and non-signing subkeys.
gpg --batch --with-colons --list-secret-keys |
  awk -F: -v primary="$GPG_FINGERPRINT" -v signing="$GPG_SUBKEY_FINGERPRINT" '
    $1 == "sec" { primaries++; kind = "primary"; if ($15 != "#") bad = 1 }
    $1 == "ssb" {
      kind = ""
      if ($15 != "#") {
        secrets++
        if ($15 != "+" || $12 !~ /s/ || $12 ~ /[eca]/) bad = 1
        kind = "signing"
      }
    }
    $1 == "fpr" {
      if (kind == "primary") owner = $10
      if (kind == "signing") subkey = $10
      kind = ""
    }
    END { exit bad || primaries != 1 || secrets != 1 || owner != primary || subkey != signing }
  ' || { echo "Expected only the configured signing subkey and an offline primary" >&2; exit 1; }

printf '%s\n' "$passphrase" | gpg --batch --pinentry-mode loopback --passphrase-fd 0 \
  --local-user "${GPG_SUBKEY_FINGERPRINT}!" --detach-sign --output "$sums.sig" "$sums"
unset passphrase

# Require a valid signature from this exact subkey under the configured primary.
gpg --batch --status-fd 1 --verify "$sums.sig" "$sums" |
  awk -v primary="$GPG_FINGERPRINT" -v signing="$GPG_SUBKEY_FINGERPRINT" '
    $2 == "VALIDSIG" { count++; valid = ($3 == signing && $NF == primary) }
    END { exit count != 1 || !valid }
  '
