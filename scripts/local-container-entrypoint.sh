#!/bin/sh
# Only the local Compose project uses this adapter. Files are mounted read-only.
set -eu
read_secret() {
  if [ ! -s "/run/secrets/$1" ]; then
    echo "Missing local credential file: $1" >&2
    exit 1
  fi
  cat "/run/secrets/$1"
}
case "$1" in
  relay)
    RELAY_SECRET="$(read_secret relay_secret)"
    export RELAY_SECRET
    DATABASE_URL="$(read_secret database_url)"
    export DATABASE_URL
    exec /docker-entrypoint.sh
    ;;
  *) echo "Unknown local service" >&2; exit 2 ;;
esac
