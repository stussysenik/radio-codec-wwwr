#!/usr/bin/env bash
set -euo pipefail

echo "==> checking gofmt"
UNFORMATTED="$(gofmt -l cmd internal)"
if [[ -n "${UNFORMATTED}" ]]; then
  echo "${UNFORMATTED}"
  echo "gofmt reported unformatted files"
  exit 1
fi

echo "==> running go tests"
go test ./...

echo "==> compiling python research sources"
python3 -m compileall research/python/src

echo "==> validation complete"

