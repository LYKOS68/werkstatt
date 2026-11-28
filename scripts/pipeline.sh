#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

usage() {
  cat <<'USAGE'
Usage:
  scripts/pipeline.sh [--quick|--full|--build-only]

Modes:
  --quick       gofmt check, vet, tests, build (default)
  --full        quick checks plus race tests and coverage
  --build-only  go build ./...
USAGE
}

MODE="quick"
case "${1:-}" in
  "") ;;
  --quick) MODE="quick" ;;
  --full) MODE="full" ;;
  --build-only) MODE="build-only" ;;
  -h|--help) usage; exit 0 ;;
  *) usage >&2; exit 2 ;;
esac

RUN_ID="${GITHUB_RUN_ID:-local-$(date -u +%Y%m%dT%H%M%SZ)}"
LOG_DIR="${LOG_DIR:-$ROOT/.pipeline-logs}"
mkdir -p "$LOG_DIR"
LOG_FILE="$LOG_DIR/run-$RUN_ID.jsonl"
SUMMARY_FILE="$LOG_DIR/summary-$RUN_ID.md"

log() {
  local level="$1" component="$2" event="$3" message="$4"
  shift 4
  local timestamp
  timestamp="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  printf '{"time":"%s","level":"%s","run_id":"%s","component":"%s","event":"%s","message":"%s"}\n' \
    "$timestamp" "$level" "$RUN_ID" "$component" "$event" "$message" | tee -a "$LOG_FILE"
}

run_step() {
  local name="$1"
  shift
  local start end duration
  start="$(date +%s)"
  log info pipeline step_started "$name"
  if "$@" 2>&1 | tee -a "$LOG_DIR/console-$RUN_ID.log"; then
    end="$(date +%s)"
    duration=$((end-start))
    log info pipeline step_passed "$name duration_seconds=$duration"
    printf '| %s | pass | %ss |\n' "$name" "$duration" >> "$SUMMARY_FILE"
  else
    end="$(date +%s)"
    duration=$((end-start))
    log error pipeline step_failed "$name duration_seconds=$duration"
    printf '| %s | fail | %ss |\n' "$name" "$duration" >> "$SUMMARY_FILE"
    return 1
  fi
}

GO_VERSION="$(go version)"
COMMIT="$(git rev-parse --short=12 HEAD)"
BRANCH="$(git branch --show-current)"
{
  echo "# Pipeline summary"
  echo
  echo "- Run: $RUN_ID"
  echo "- Commit: $COMMIT"
  echo "- Branch: $BRANCH"
  echo "- Go: $GO_VERSION"
  echo
  echo "| Stage | Result | Duration |"
  echo "|---|---:|---:|"
} > "$SUMMARY_FILE"

log info pipeline run_started "commit=$COMMIT branch=$BRANCH go=$GO_VERSION"

if [[ "$MODE" == "build-only" ]]; then
  run_step build go build ./...
else
  files="$(gofmt -l .)"
  if [[ -n "$files" ]]; then
    printf '%s\n' "$files" >&2
    log error formatting gofmt_required "$files"
    exit 1
  fi
  log info formatting gofmt_clean "all Go files formatted"
  run_step vet go vet ./...
  run_step test go test -count=1 ./...
  run_step build go build ./...
  if [[ "$MODE" == "full" ]]; then
    run_step race go test -race -count=1 ./...
    run_step coverage go test -coverprofile="$LOG_DIR/coverage-$RUN_ID.out" ./...
  fi
fi

log info pipeline run_passed "summary=$SUMMARY_FILE log=$LOG_FILE"
echo
echo "Summary: $SUMMARY_FILE"
echo "Log: $LOG_FILE"
