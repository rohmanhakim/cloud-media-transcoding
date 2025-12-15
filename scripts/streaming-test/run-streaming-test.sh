#!/usr/bin/env sh
set -e

. "$(dirname "$0")/load-env.sh"

exec go run main.go
