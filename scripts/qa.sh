#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

source ./scripts/loop-lib.sh

lane="${1:-all}"

run_core() {
  run_with_log core ./scripts/validate-repo.sh
}

run_research() {
  run_with_log research python3 -m compileall research/python/src
}

case "${lane}" in
  all)
    run_core
    run_research
    ;;
  core)
    run_core
    ;;
  research)
    run_research
    ;;
  *)
    echo "unknown qa lane: ${lane}"
    echo "usage: ./scripts/qa.sh [all|core|research]"
    exit 1
    ;;
esac

