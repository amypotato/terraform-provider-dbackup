#!/bin/sh
# Runs only against a fresh container. No host paths, published ports or external network.
set -eu
cd "$(dirname "$0")"
suite=${1:-core}
case "$suite" in core|scope|tenant|templates|channels-a|channels-b) ;; *) echo "Use core, scope, tenant, templates, channels-a or channels-b" >&2; exit 2 ;; esac
image=skyfay/dbackup:v5.1.0
docker info --format '{{.ServerVersion}}' >/dev/null
export ENCRYPTION_KEY="$(openssl rand -hex 32)"
export BETTER_AUTH_SECRET="$(openssl rand -base64 32)"
nonce=$(openssl rand -hex 16)
test -n "$nonce" && test -n "$ENCRYPTION_KEY" && test -n "$BETTER_AUTH_SECRET" || exit 1
id=$(docker run --rm --detach --network none \
  --env ENCRYPTION_KEY --env BETTER_AUTH_SECRET --env TRUSTED_PROXIES=none \
  --env BETTER_AUTH_URL=http://127.0.0.1:3000 --env DISABLE_HTTPS=true \
  --env "DBACKUP_DISCOVERY=$nonce" --env "DATABASE_URL=file:/data/db/lab-$nonce.db" "$image")
cleanup() { docker rm --force --volumes "$id" >/dev/null; }
trap cleanup EXIT
trap 'exit 1' INT TERM HUP
digest=$(docker inspect --format '{{.Image}}' "$id")
docker exec -i "$id" node --input-type=commonjs - "$nonce" "$image" "$digest" "$suite" < probe.cjs
