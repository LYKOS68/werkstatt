#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
TARGET_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd -P)"
SELF_PATH="${SCRIPT_DIR}/$(basename "${BASH_SOURCE[0]}")"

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
trap 'rm -f "${TMP_FILES}" "${TMP_CONFLICTS}"' EXIT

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
if [[ -f "${TARGET_ROOT}/go.mod" ]]; then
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

    if go build ./...; then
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
  -not -path './.git' \
  -not -path './.git/*' \
  -not -path '*/node_modules' \
  -not -path '*/node_modules/*' \
  -type f -name '*.sh' | LC_ALL=C sort > "${TMP_FILES}"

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

# 3b. JSON-Dateien validieren (falls python3 oder jq verfuegbar)
find . \
  -not -path './.git' \
  -not -path './.git/*' \
  -not -path '*/node_modules' \
  -not -path '*/node_modules/*' \
  -type f -name '*.json' | LC_ALL=C sort > "${TMP_FILES}"

json_checked=0
json_errors=0
if command -v python3 >/dev/null 2>&1; then
  while IFS= read -r json_file; do
    [[ -z "${json_file}" ]] && continue
    [[ -f "${json_file}" ]] || continue
    json_checked=$((json_checked + 1))
    if ! python3 -m json.tool "${json_file}" >/dev/null 2>&1; then
      json_errors=$((json_errors + 1))
      fail "Ungueltige JSON-Datei: ${json_file}"
    fi
  done < "${TMP_FILES}"
  if [[ "${json_checked}" -gt 0 ]] && [[ "${json_errors}" -eq 0 ]]; then
    pass "Alle ${json_checked} JSON-Dateien gueltig (python3)."
  fi
elif command -v jq >/dev/null 2>&1; then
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
else
  warn "Weder python3 noch jq gefunden – JSON-Validierung uebersprungen."
fi

# 3c. Merge-Konfliktmarker pruefen
find . \
  -not -path './.git' \
  -not -path './.git/*' \
  -not -path '*/node_modules' \
  -not -path '*/node_modules/*' \
  -type f | LC_ALL=C sort > "${TMP_FILES}"

: > "${TMP_CONFLICTS}"
while IFS= read -r target_file; do
  [[ -z "${target_file}" ]] && continue
  [[ -f "${target_file}" ]] || continue

  abs_file="$(cd "$(dirname "${target_file}")" && pwd -P)/$(basename "${target_file}")"
  if [[ "${abs_file}" == "${SELF_PATH}" ]]; then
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
