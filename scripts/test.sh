#!/usr/bin/env bash
# Runs all tests and fails if total coverage is below the minimum.
set -euo pipefail
cd "$(dirname "$0")/.."

minimum="${MIN_COVERAGE:-80}"

go test -race -coverpkg=./... -coverprofile=coverage.out ./...

total="$(go tool cover -func=coverage.out | awk '/^total:/ { sub("%", "", $3); print $3 }')"
echo "Total coverage: ${total}% (minimum ${minimum}%)"

if ! awk -v total="$total" -v minimum="$minimum" 'BEGIN { exit !(total != "" && total + 0 >= minimum + 0) }'; then
  echo "Coverage is below the minimum." >&2
  exit 1
fi
