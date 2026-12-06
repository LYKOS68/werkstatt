#!/usr/bin/env bash
set -euo pipefail

SCRIPT_PATH="${BASH_SOURCE[0]:-$0}"
SCRIPT_DIR="$(cd "$(dirname "${SCRIPT_PATH}")" && pwd -P)"
TARGET_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd -P)"
if [[ "${SCRIPT_DIR}" == "${TARGET_ROOT}" ]]; then
  SELF_REL="./$(basename "${SCRIPT_PATH}")"
else
  SELF_REL="./${SCRIPT_DIR#"${TARGET_ROOT}/"}/$(basename "${SCRIPT_PATH}")"
fi

if [[ ! -d "${TARGET_ROOT}" ]]; then
  echo "Fehler: Zielverzeichnis nicht gefunden: ${TARGET_ROOT}" >&2
  exit 1
fi

cd "${TARGET_ROOT}"
echo "Zielverzeichnis: ${TARGET_ROOT}"

PASS_COUNT=0
WARN_COUNT=0
FAIL_COUNT=0

pass() {
  echo "[OK] $1"
  PASS_COUNT=$((PASS_COUNT + 1))
}

warn() {
  echo "[WARN] $1" >&2
  WARN_COUNT=$((WARN_COUNT + 1))
}

fail() {
  echo "[FEHLER] $1" >&2
  FAIL_COUNT=$((FAIL_COUNT + 1))
}

TMP_FILES="$(mktemp)"
TMP_CONFLICTS="$(mktemp)"
TMP_WORK_DIR="$(mktemp -d)"
trap 'rm -rf "${TMP_FILES}" "${TMP_CONFLICTS}" "${TMP_WORK_DIR}"' EXIT

# 1. Git-Basispruefung
echo "--- [1/3] Git-Basispruefung ---"
if git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  branch="$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo "DETACHED")"
  echo "Aktueller Branch: ${branch}"
  status_out="$(git status --porcelain 2>/dev/null || true)"
  if [[ -n "${status_out}" ]]; then
    warn "Arbeitsverzeichnis enthaelt uncommittete Aenderungen oder ungetrackte Dateien:"
    printf '%s\n' "${status_out}"
  else
    pass "Arbeitsverzeichnis ist sauber (keine uncommitteten Aenderungen)."
  fi
else
  fail "Kein gueltiges Git-Repository in ${TARGET_ROOT} gefunden."
fi

# 2. Go-Checks (falls go.mod vorhanden)
echo "--- [2/3] Go-Checks ---"
if [[ -f "./go.mod" ]]; then
  if command -v go >/dev/null 2>&1; then
    if go vet ./...; then
      pass "go vet ./... erfolgreich."
    else
      fail "go vet ./... fehlgeschlagen."
    fi

    if go test ./...; then
      pass "go test ./... erfolgreich."
    else
      fail "go test ./... fehlgeschlagen."
    fi

    if go build -o "${TMP_WORK_DIR}/werkstatt-check" ./...; then
      pass "go build ./... erfolgreich."
    else
      fail "go build ./... fehlgeschlagen."
    fi
  else
    warn "go.mod gefunden, aber 'go' ist nicht installiert oder nicht im PATH."
  fi
else
  echo "Keine go.mod im Projekt-Stammverzeichnis gefunden – Go-Checks uebersprungen."
fi

# 3. Basis-Syntax- und Konsistenz-Checks
echo "--- [3/3] Syntax- und Konsistenz-Checks ---"

# 3a. Shell-Skripte mit bash -n pruefen
find . \
  \( -path './.git' -o -path './.git/*' -o -path './grindoff-archiv' -o -path './grindoff-archiv/*' -o -path './.user' -o -path './.user/*' -o -path '*/node_modules' -o -path '*/node_modules/*' \) -prune -o \
  -type f -name '*.sh' -print | LC_ALL=C sort > "${TMP_FILES}"

sh_checked=0
sh_errors=0
while IFS= read -r sh_file; do
  [[ -z "${sh_file}" ]] && continue
  [[ -f "${sh_file}" ]] || continue
  sh_checked=$((sh_checked + 1))
  if ! bash -n "${sh_file}"; then
    sh_errors=$((sh_errors + 1))
    fail "Shell-Syntaxfehler in: ${sh_file}"
  fi
done < "${TMP_FILES}"

if [[ "${sh_checked}" -gt 0 ]] && [[ "${sh_errors}" -eq 0 ]]; then
  pass "Alle ${sh_checked} Shell-Skripte syntaktisch gueltig (bash -n)."
fi

# 3b. JSON-Dateien validieren (jq oder Go, kein Python)
find . \
  \( -path './.git' -o -path './.git/*' -o -path './grindoff-archiv' -o -path './grindoff-archiv/*' -o -path './.user' -o -path './.user/*' -o -path '*/node_modules' -o -path '*/node_modules/*' \) -prune -o \
  -type f -name '*.json' -print | LC_ALL=C sort > "${TMP_FILES}"

json_checked=0
json_errors=0
if command -v jq >/dev/null 2>&1; then
  while IFS= read -r json_file; do
    [[ -z "${json_file}" ]] && continue
    [[ -f "${json_file}" ]] || continue
    json_checked=$((json_checked + 1))
    if ! jq empty "${json_file}" >/dev/null 2>&1; then
      json_errors=$((json_errors + 1))
      fail "Ungueltige JSON-Datei: ${json_file}"
    fi
  done < "${TMP_FILES}"
  if [[ "${json_checked}" -gt 0 ]] && [[ "${json_errors}" -eq 0 ]]; then
    pass "Alle ${json_checked} JSON-Dateien gueltig (jq)."
  fi
elif command -v go >/dev/null 2>&1; then
  cat > "${TMP_WORK_DIR}/checkjson.go" << 'EOF'
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	failed := false
	for _, p := range os.Args[1:] {
		b, err := os.ReadFile(p)
		if err != nil || !json.Valid(b) {
			fmt.Println(p)
			failed = true
		}
	}
	if failed {
		os.Exit(1)
	}
}
EOF
  json_list=()
  while IFS= read -r json_file; do
    [[ -z "${json_file}" ]] && continue
    [[ -f "${json_file}" ]] || continue
    json_list+=("${json_file}")
  done < "${TMP_FILES}"
  json_checked="${#json_list[@]}"
  if [[ "${json_checked}" -gt 0 ]]; then
    if ! bad_json="$(go run "${TMP_WORK_DIR}/checkjson.go" "${json_list[@]}" 2>&1)"; then
      while IFS= read -r bad_file; do
        [[ -z "${bad_file}" ]] && continue
        json_errors=$((json_errors + 1))
        fail "Ungueltige JSON-Datei: ${bad_file}"
      done <<< "${bad_json}"
    fi
    if [[ "${json_errors}" -eq 0 ]]; then
      pass "Alle ${json_checked} JSON-Dateien gueltig (go)."
    fi
  fi
else
  warn "Weder jq noch go gefunden – JSON-Validierung uebersprungen."
fi

# 3c. Merge-Konfliktmarker pruefen
find . \
  \( -path './.git' -o -path './.git/*' -o -path './grindoff-archiv' -o -path './grindoff-archiv/*' -o -path './.user' -o -path './.user/*' -o -path '*/node_modules' -o -path '*/node_modules/*' \) -prune -o \
  -type f -print | LC_ALL=C sort > "${TMP_FILES}"

: > "${TMP_CONFLICTS}"
while IFS= read -r target_file; do
  [[ -z "${target_file}" ]] && continue
  [[ -f "${target_file}" ]] || continue

  if [[ "${target_file}" == "${SELF_REL}" ]]; then
    continue
  fi

  if grep -nE '^(<<<<<<<|=======|>>>>>>>)' "${target_file}" >/dev/null 2>&1; then
    grep -nE '^(<<<<<<<|=======|>>>>>>>)' "${target_file}" | while IFS= read -r hit; do
      printf '%s:%s\n' "${target_file}" "${hit}" >> "${TMP_CONFLICTS}"
    done
  fi
done < "${TMP_FILES}"

if [[ -s "${TMP_CONFLICTS}" ]]; then
  fail "Merge-Konfliktmarker gefunden:"
  cat "${TMP_CONFLICTS}" >&2
else
  pass "Keine Merge-Konfliktmarker gefunden."
fi

# Gesamtbilanz
echo "--- Bilanz ---"
echo "Bestandene Checks: ${PASS_COUNT}"
echo "Warnungen:         ${WARN_COUNT}"
echo "Kritische Fehler:  ${FAIL_COUNT}"

if [[ "${FAIL_COUNT}" -gt 0 ]]; then
  exit 1
fi

exit 0
