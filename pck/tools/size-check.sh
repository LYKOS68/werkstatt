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

MAX_KB="${MAX_KB:-500}"
if ! [[ "${MAX_KB}" =~ ^[0-9]+$ ]] || [[ "${MAX_KB}" -le 0 ]]; then
  echo "Fehler: MAX_KB muss eine positive Ganzzahl sein (aktuell: '${MAX_KB}')." >&2
  exit 1
fi
MAX_BYTES=$((MAX_KB * 1024))

if [[ ! -d "${TARGET_ROOT}" ]]; then
  echo "Fehler: Zielverzeichnis nicht gefunden: ${TARGET_ROOT}" >&2
  exit 1
fi

cd "${TARGET_ROOT}"
echo "Zielverzeichnis: ${TARGET_ROOT}"
echo "Schwellenwert fuer grosse Dateien: ${MAX_KB} KB (${MAX_BYTES} Bytes)"

format_size() {
  local bytes="$1"
  if [[ "${bytes}" -ge 1048576 ]]; then
    awk -v b="${bytes}" 'BEGIN { printf "%.2f MB", b / 1048576 }'
  elif [[ "${bytes}" -ge 1024 ]]; then
    awk -v b="${bytes}" 'BEGIN { printf "%.1f KB", b / 1024 }'
  else
    printf '%d B' "${bytes}"
  fi
}

get_file_bytes() {
  local f="$1"
  if stat -c '%s' "${f}" >/dev/null 2>&1; then
    stat -c '%s' "${f}"
  elif stat -f '%z' "${f}" >/dev/null 2>&1; then
    stat -f '%z' "${f}"
  else
    wc -c < "${f}" | tr -d '[:space:]'
  fi
}

TMP_FILES="$(mktemp)"
TMP_ALL="$(mktemp)"
TMP_SORTED="$(mktemp)"
TMP_DIR_AGG="$(mktemp)"
TMP_EXT_AGG="$(mktemp)"
trap 'rm -f "${TMP_FILES}" "${TMP_ALL}" "${TMP_SORTED}" "${TMP_DIR_AGG}" "${TMP_EXT_AGG}"' EXIT

find . \
  \( -path './.git' -o -path './.git/*' -o -path './grindoff-archiv' -o -path './grindoff-archiv/*' -o -path './.user' -o -path './.user/*' -o -path '*/node_modules' -o -path '*/node_modules/*' \) -prune -o \
  -type f -print | LC_ALL=C sort > "${TMP_FILES}"

TOTAL_FILES=0
TOTAL_BYTES=0
LARGE_COUNT=0

while IFS= read -r file; do
  [[ -z "${file}" ]] && continue
  [[ -f "${file}" ]] || continue

  if [[ "${file}" == "${SELF_REL}" ]]; then
    continue
  fi

  bytes="$(get_file_bytes "${file}")"
  [[ -n "${bytes}" ]] || bytes=0

  TOTAL_FILES=$((TOTAL_FILES + 1))
  TOTAL_BYTES=$((TOTAL_BYTES + bytes))

  top_dir="$(printf '%s\n' "${file#./}" | awk -F'/' '{ if (NF > 1) print $1; else print "." }')"
  base_name="$(basename "${file}")"
  if [[ "${base_name}" == *.* ]]; then
    ext="${base_name##*.}"
    ext="$(printf '%s' "${ext}" | tr '[:upper:]' '[:lower:]')"
    ext_label=".${ext}"
  else
    ext_label="[ohne Endung]"
  fi

  printf '%d\t%s\n' "${bytes}" "${file}" >> "${TMP_ALL}"
  printf '%s\t%d\n' "${top_dir}" "${bytes}" >> "${TMP_DIR_AGG}"
  printf '%s\t%d\n' "${ext_label}" "${bytes}" >> "${TMP_EXT_AGG}"
done < "${TMP_FILES}"

sort -t$'\t' -k1,1nr -k2,2 "${TMP_ALL}" > "${TMP_SORTED}"

echo "--- [1/3] Dateien nach Groesse sortiert (groesste zuerst) ---"
if [[ "${TOTAL_FILES}" -eq 0 ]]; then
  echo "Keine Dateien gefunden."
else
  while IFS=$'\t' read -r bytes file; do
    human="$(format_size "${bytes}")"
    if [[ "${bytes}" -ge "${MAX_BYTES}" ]]; then
      echo "[GROSS >= ${MAX_KB}KB] ${human} (${bytes} B)  ${file}"
      LARGE_COUNT=$((LARGE_COUNT + 1))
    else
      echo "                   ${human} (${bytes} B)  ${file}"
    fi
  done < "${TMP_SORTED}"
fi

echo "--- [2/3] Uebersicht nach Ordner und Dateityp ---"
echo "Nach Top-Ordner:"
if [[ -s "${TMP_DIR_AGG}" ]]; then
  awk -F'\t' '
    {
      count[$1]++
      sum[$1] += $2
    }
    END {
      for (k in sum) {
        printf "%d\t%d\t%s\n", sum[k], count[k], k
      }
    }
  ' "${TMP_DIR_AGG}" | sort -t$'\t' -k1,1nr -k3,3 | while IFS=$'\t' read -r d_bytes d_cnt d_name; do
    printf '  %-18s %4d Dateien   %s\n' "${d_name}" "${d_cnt}" "$(format_size "${d_bytes}")"
  done
else
  echo "  Keine Ordnerdaten vorhanden."
fi

echo "Nach Dateityp (Top 10):"
if [[ -s "${TMP_EXT_AGG}" ]]; then
  awk -F'\t' '
    {
      count[$1]++
      sum[$1] += $2
    }
    END {
      for (k in sum) {
        printf "%d\t%d\t%s\n", sum[k], count[k], k
      }
    }
  ' "${TMP_EXT_AGG}" | sort -t$'\t' -k1,1nr -k3,3 | head -n 10 | while IFS=$'\t' read -r e_bytes e_cnt e_name; do
    printf '  %-18s %4d Dateien   %s\n' "${e_name}" "${e_cnt}" "$(format_size "${e_bytes}")"
  done
else
  echo "  Keine Dateitypdaten vorhanden."
fi

echo "--- [3/3] Zusammenfassung ---"
echo "Gesamtanzahl Dateien:      ${TOTAL_FILES}"
echo "Gesamtgroesse:             $(format_size "${TOTAL_BYTES}") (${TOTAL_BYTES} Bytes)"
echo "Treffer >= ${MAX_KB} KB:        ${LARGE_COUNT}"
