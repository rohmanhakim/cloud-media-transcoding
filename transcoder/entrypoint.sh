#!/usr/bin/env bash
set -euo pipefail

required_vars=(
  RUSTFS_ACCESS_KEY
  RUSTFS_SECRET_KEY
  RUSTFS_ENDPOINT
  MEDIA_UPLOADS_BUCKET
  MEDIA_TRANSCODED_BUCKET
)

for v in "${required_vars[@]}"; do
  if [[ -z "${!v:-}" ]]; then
    echo "Missing required env var: $v" >&2
    exit 1
  fi
done

exec /app/transcoder
