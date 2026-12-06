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
echo "Zielverzeichnis (relativ zum Skript): ${TARGET_ROOT}"

if command -v sha256sum >/dev/null 2>&1; then
  HASH_CMD=(sha256sum)
elif command -v shasum >/dev/null 2>&1; then
  HASH_CMD=(shasum -a 256)
else
  echo "Fehler: Weder sha256sum noch shasum verfuegbar." >&2
  exit 1
fi

echo "--- [1/4] Leere Dateien entfernen ---"
find . \
  -not -path './.git' \
  -not -path './.git/*' \
  -not -path './grindoff-archiv' \
  -not -path './grindoff-archiv/*' \
  -not -path './.user' \
  -not -path './.user/*' \
  -not -path '*/node_modules' \
  -not -path '*/node_modules/*' \
  -type f -empty \
  ! -path "${SELF_REL}" \
  -print -delete

echo "--- [2/4] Temporaere Dateien und Backups entfernen ---"
find . \
  -not -path './.git' \
  -not -path './.git/*' \
  -not -path './grindoff-archiv' \
  -not -path './grindoff-archiv/*' \
  -not -path './.user' \
  -not -path './.user/*' \
  -not -path '*/node_modules' \
  -not -path '*/node_modules/*' \
  -type f \( \
    -name '*.tmp' -o \
    -name '*.bak' -o \
    -name '*.old' -o \
    -name '*.orig' -o \
    -name '*.swp' -o \
    -name '*.swo' -o \
    -name '*~' -o \
    -name 'Thumbs.db' -o \
    -name 'desktop.ini' \
  \) \
  ! -path "${SELF_REL}" \
  -print -delete

echo "--- [3/4] Eindeutige Duplikate pruefen und loeschen ---"
TMP_MAP="$(mktemp)"
FILE_LIST="$(mktemp)"
trap 'rm -f "${TMP_MAP}" "${FILE_LIST}"' EXIT

find . \
  \( -path './.git' -o -path './.git/*' -o -path './grindoff-archiv' -o -path './grindoff-archiv/*' -o -path './.user' -o -path './.user/*' -o -path '*/node_modules' -o -path '*/node_modules/*' \) -prune -o \
  -type f -print | LC_ALL=C sort > "${FILE_LIST}"

while IFS= read -r file; do
  [[ -z "${file}" ]] && continue
  [[ -e "${file}" ]] || continue

  if [[ "${file}" == "${SELF_REL}" ]] || [[ ! -s "${file}" ]]; then
    continue
  fi

  digest="$("${HASH_CMD[@]}" "${file}" | awk '{print $1}')"
  if grep -q "^${digest} " "${TMP_MAP}" 2>/dev/null; then
    original="$(grep "^${digest} " "${TMP_MAP}" | head -n 1 | cut -d' ' -f2-)"
    echo "Duplikat geloescht: ${file} (Original: ${original})"
    rm -f -- "${file}"
  else
    printf '%s %s\n' "${digest}" "${file}" >> "${TMP_MAP}"
  fi
done < "${FILE_LIST}"

echo "--- [4/4] Dateien aelter als 30 Tage (nur Liste, kein Loeschen) ---"
find . \
  \( -path './.git' -o -path './.git/*' -o -path './grindoff-archiv' -o -path './grindoff-archiv/*' -o -path './.user' -o -path './.user/*' -o -path '*/node_modules' -o -path '*/node_modules/*' \) -prune -o \
  -type f -mtime +30 -print | LC_ALL=C sort
