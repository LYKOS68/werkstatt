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

TMP_FILES="$(mktemp)"
TMP_CANDIDATES="$(mktemp)"
TMP_BROKEN_SYMLINKS="$(mktemp)"
TMP_DEAD_REFS="$(mktemp)"
trap 'rm -f "${TMP_FILES}" "${TMP_CANDIDATES}" "${TMP_BROKEN_SYMLINKS}" "${TMP_DEAD_REFS}"' EXIT

# 1. Defekte Symlinks suchen
echo "--- [1/3] Defekte Symlinks pruefen ---"
find . \
  \( -path './.git' -o -path './.git/*' -o -path './grindoff-archiv' -o -path './grindoff-archiv/*' -o -path './.user' -o -path './.user/*' -o -path '*/node_modules' -o -path '*/node_modules/*' \) -prune -o \
  -xtype l -print | LC_ALL=C sort > "${TMP_BROKEN_SYMLINKS}"

BROKEN_SYMLINK_COUNT=0
while IFS= read -r link_path; do
  [[ -z "${link_path}" ]] && continue
  echo "Defekter Symlink: ${link_path}"
  BROKEN_SYMLINK_COUNT=$((BROKEN_SYMLINK_COUNT + 1))
done < "${TMP_BROKEN_SYMLINKS}"

# 2. Relevante Text-/Code-/Doku-/Web-/Config-Dateien erfassen
find . \
  \( -path './.git' -o -path './.git/*' -o -path './grindoff-archiv' -o -path './grindoff-archiv/*' -o -path './.user' -o -path './.user/*' -o -path '*/node_modules' -o -path '*/node_modules/*' \) -prune -o \
  -type f \( \
    -name '*.go' -o \
    -name '*.md' -o \
    -name '*.json' -o \
    -name '*.js' -o \
    -name '*.ts' -o \
    -name '*.html' -o \
    -name '*.css' -o \
    -name '*.svg' -o \
    -name '*.txt' -o \
    -name '*.sh' -o \
    -name '*.yml' -o \
    -name '*.yaml' -o \
    -name '*.toml' -o \
    -name '*.cfg' -o \
    -name '*.conf' -o \
    -name 'go.mod' -o \
    -name 'go.sum' -o \
    -name 'readme' \
  \) -print | LC_ALL=C sort > "${TMP_FILES}"

echo "--- [2/3] Pfad-Referenzen in Dateien pruefen ---"
CHECKED_FILES=0
DEAD_REF_COUNT=0

while IFS= read -r file; do
  [[ -z "${file}" ]] && continue
  [[ -f "${file}" ]] || continue

  if [[ "${file}" == "${SELF_REL}" ]]; then
    continue
  fi

  CHECKED_FILES=$((CHECKED_FILES + 1))
  file_dir="$(dirname "${file}")"

  : > "${TMP_CANDIDATES}"
  awk '
    {
      line = $0
      while (match(line, /(\.\.?\/|[A-Za-z0-9_.-]+\/)+[A-Za-z0-9_.-]+|[A-Za-z0-9_.-]+\.(md|json|go|js|ts|html|css|svg|txt|sh|yml|yaml|toml|png|jpg|jpeg|webp|gif|fst|csv)/)) {
        token = substr(line, RSTART, RLENGTH)
        gsub(/^["'\''`(\[<]+|["'\''`)\]>.,:;!?]+$/, "", token)
        if (length(token) > 0) {
          printf "%d\t%s\n", NR, token
        }
        line = substr(line, RSTART + RLENGTH)
      }
    }
  ' "${file}" > "${TMP_CANDIDATES}"

  while IFS=$'\t' read -r line_no cand; do
    [[ -z "${cand}" ]] && continue

    # Offensichtliche URLs, Variablen, Platzhalter und reine Code-Tokens filtern
    case "${cand}" in
      http://* | https://* | ftp://* | file://* | mailto://* | *"://"* | *"$"* | *"{"* | *"}"* | *"<"* | *">"* | *"*"* | *"?"* | *"["* | *"]"* | *"|"* | *"\\"* )
        continue
        ;;
      ./* | ../* | docs/* | web/* | pck/* | src/* | cmd/* | pkg/* | internal/* | test/* | tests/* | scripts/* | tools/* | */* )
        ;;
      *.* )
        ext="${cand##*.}"
        case "${ext}" in
          md|json|go|js|ts|html|css|svg|txt|sh|yml|yaml|toml|png|jpg|jpeg|webp|gif|fst|csv)
            ;;
          *)
            continue
            ;;
        esac
        ;;
      *)
        continue
        ;;
    esac

    # Reine Versions-/Zahlen-/Domain-/Dateiendungs-Tokens abweisen
    case "${cand}" in
      [0-9]*.[0-9]* | v[0-9]*.[0-9]* | *..* | *.com | *.org | *.net | *.io | *.dev | *.local )
        continue
        ;;
    esac

    rel_to_file="${file_dir}/${cand}"
    rel_to_root="${cand#./}"

    if [[ -e "${rel_to_file}" ]] || [[ -e "${rel_to_root}" ]]; then
      continue
    fi

    echo "${file}:${line_no}: ${cand}"
    printf '%s:%s: %s\n' "${file}" "${line_no}" "${cand}" >> "${TMP_DEAD_REFS}"
    DEAD_REF_COUNT=$((DEAD_REF_COUNT + 1))
  done < "${TMP_CANDIDATES}"
done < "${TMP_FILES}"

echo "--- [3/3] Zusammenfassung ---"
echo "Gepruefte Dateien:      ${CHECKED_FILES}"
echo "Defekte Symlinks:       ${BROKEN_SYMLINK_COUNT}"
echo "Tote Pfad-Referenzen:   ${DEAD_REF_COUNT}"
