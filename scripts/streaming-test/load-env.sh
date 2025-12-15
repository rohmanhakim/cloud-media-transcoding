#!/usr/bin/env sh
set -e

ENV_FILE="${1:-../../.env}"

if [ ! -f "$ENV_FILE" ]; then
  echo "Env file not found: $ENV_FILE"
  exit 1
fi

echo "Loading environment variables from $ENV_FILE"
echo "---------------------------------------------"

# Read keys (ignore comments and blank lines)
ENV_KEYS=$(grep -E '^[A-Za-z_][A-Za-z0-9_]*=' "$ENV_FILE" | cut -d= -f1)

# Export variables
set -a
. "$ENV_FILE"
set +a

# Print what was loaded
for key in $ENV_KEYS; do
  value=$(eval "printf '%s' \"\${$key}\"")
  printf '%s=%s\n' "$key" "$value"
done

echo "---------------------------------------------"
echo "Environment loaded"
