#!/usr/bin/env bash
set -euo pipefail

timestamp_utc() {
  date -u +"%Y%m%dT%H%M%SZ"
}

make_log_path() {
  local lane="$1"
  mkdir -p ".omx/logs/${lane}"
  printf ".omx/logs/%s/%s.log" "${lane}" "$(timestamp_utc)"
}

run_with_log() {
  local lane="$1"
  shift
  local log_path
  log_path="$(make_log_path "${lane}")"
  echo "==> lane=${lane} log=${log_path}"
  "$@" 2>&1 | tee "${log_path}"
}

