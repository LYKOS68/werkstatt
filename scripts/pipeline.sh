#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

usage() {
  cat <<'USAGE'
Usage: scripts/pipeline.sh [--quick|--full|--build-only]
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
command -v go >/dev/null 2>&1 || { echo "ERROR: go toolchain missing" >&2; exit 127; }
command -v python3 >/dev/null 2>&1 || { echo "ERROR: python3 missing (used for JSON log encoding)" >&2; exit 127; }
LOG_FILE="$LOG_DIR/run-$RUN_ID.jsonl"
CONSOLE_FILE="$LOG_DIR/console-$RUN_ID.log"
SUMMARY_FILE="$LOG_DIR/summary-$RUN_ID.md"
: > "$LOG_FILE"
: > "$CONSOLE_FILE"

log() {
  local level="$1" component="$2" event="$3" message="$4"
  shift 4
  python3 - "$LOG_FILE" "$RUN_ID" "$level" "$component" "$event" "$message" <<'PY'
import datetime, json, pathlib, sys
path, run_id, level, component, event, message = sys.argv[1:]
record = {
    "time": datetime.datetime.now(datetime.timezone.utc).isoformat(),
    "level": level, "run_id": run_id, "component": component,
    "event": event, "message": message,
}
with pathlib.Path(path).open("a", encoding="utf-8") as stream:
    stream.write(json.dumps(record, ensure_ascii=False, separators=(",", ":")) + "\\n")
PY
  printf '%s level=%s component=%s event=%s message=%s\\n' \
    "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$level" "$component" "$event" "$message" | tee -a "$CONSOLE_FILE"
}

run_step() {
  local name="$1"
  shift
  local start end duration rc=0
  start="$(date +%s)"
  log info pipeline step_started "$name"
  "$@" 2>&1 | tee -a "$CONSOLE_FILE" || rc=$?
  end="$(date +%s)"
  duration=$((end-start))
  if [[ "$rc" -eq 0 ]]; then
    log info pipeline step_passed "$name duration_seconds=$duration"
    printf '| %s | pass | %ss |\\n' "$name" "$duration" >> "$SUMMARY_FILE"
    return 0
  fi
  log error pipeline step_failed "$name exit_code=$rc duration_seconds=$duration"
  printf '| %s | fail (exit %s) | %ss |\\n' "$name" "$rc" "$duration" >> "$SUMMARY_FILE"
  return "$rc"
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

finish() {
  local rc=$?
  if [[ "$rc" -eq 0 ]]; then
    log info pipeline run_passed "summary=$SUMMARY_FILE log=$LOG_FILE"
  else
    log error pipeline run_failed "exit_code=$rc summary=$SUMMARY_FILE log=$LOG_FILE"
  fi
  echo
  echo "Summary: $SUMMARY_FILE"
  echo "Log: $LOG_FILE"
  return "$rc"
}
trap finish EXIT

if [[ "$MODE" == "build-only" ]]; then
  run_step build go build ./...
else
  files="$(gofmt -l .)"
  if [[ -n "$files" ]]; then
    printf '%s\\n' "$files" >&2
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
