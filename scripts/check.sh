#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

go test ./...
go vet ./...
go build ./...

unformatted="$(git ls-files '*.go' | xargs -r gofmt -l)"
if [ -n "$unformatted" ]; then
  echo "gofmt needed:" >&2
  echo "$unformatted" >&2
  exit 1
fi
