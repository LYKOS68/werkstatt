#!/usr/bin/env bash
set -euo pipefail

SCRIPT_PATH="${BASH_SOURCE[0]:-$0}"
SCRIPT_DIR="$(cd "$(dirname "${SCRIPT_PATH}")" && pwd -P)"
TARGET_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd -P)"

if [[ ! -d "${TARGET_ROOT}" ]]; then
  echo "Fehler: Zielverzeichnis nicht gefunden: ${TARGET_ROOT}" >&2
  exit 1
fi

cd "${TARGET_ROOT}"
echo "Zielverzeichnis: ${TARGET_ROOT}"

COMMIT_MSG=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    -m|--message)
      if [[ $# -lt 2 ]]; then
        echo "Fehler: Option $1 benoetigt eine Commit-Nachricht." >&2
        exit 1
      fi
      COMMIT_MSG="$2"
      shift 2
      ;;
    -h|--help)
      echo "Nutzung: ./pck/tools/sync-push.sh [-m \"Commit-Nachricht\"] [Commit-Nachricht]"
      exit 0
      ;;
    *)
      if [[ -z "${COMMIT_MSG}" ]]; then
        COMMIT_MSG="$1"
      else
        COMMIT_MSG="${COMMIT_MSG} $1"
      fi
      shift
      ;;
  esac
done

# 1. Git-Vorpruefung
echo "--- [1/4] Git-Vorpruefung ---"
if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
  echo "Fehler: Kein gueltiges Git-Repository in ${TARGET_ROOT}." >&2
  exit 1
fi

if ! git remote get-url origin >/dev/null 2>&1; then
  echo "Fehler: Remote 'origin' ist nicht konfiguriert." >&2
  exit 1
fi

if git rev-parse -q --verify MERGE_HEAD >/dev/null 2>&1 || \
   git rev-parse -q --verify CHERRY_PICK_HEAD >/dev/null 2>&1 || \
   git rev-parse -q --verify REBASE_HEAD >/dev/null 2>&1 || \
   [[ -d ".git/rebase-merge" ]] || [[ -d ".git/rebase-apply" ]]; then
  echo "Fehler: Laufender Merge-, Cherry-Pick- oder Rebase-Vorgang erkannt. Bitte zuerst abschliessen oder abbrechen." >&2
  exit 1
fi

BRANCH="$(git rev-parse --abbrev-ref HEAD 2>/dev/null || true)"
if [[ -z "${BRANCH}" ]] || [[ "${BRANCH}" == "HEAD" ]]; then
  echo "Fehler: Detached HEAD erkannt. Bitte auf einen benannten Branch wechseln." >&2
  exit 1
fi
echo "Aktueller Branch: ${BRANCH}"

# 2. Abgleich mit Remote
echo "--- [2/4] Abgleich mit Remote (origin) ---"
git fetch --prune origin

REMOTE_REF="refs/remotes/origin/${BRANCH}"
HAS_UPSTREAM=0
if git rev-parse --abbrev-ref --symbolic-full-name '@{u}' >/dev/null 2>&1; then
  HAS_UPSTREAM=1
fi

AHEAD=0
BEHIND=0
if git show-ref --verify --quiet "${REMOTE_REF}"; then
  COUNTS="$(git rev-list --left-right --count "HEAD...${REMOTE_REF}" 2>/dev/null || echo "0	0")"
  AHEAD="$(printf '%s' "${COUNTS}" | awk '{print $1}')"
  BEHIND="$(printf '%s' "${COUNTS}" | awk '{print $2}')"
  echo "Stand zu origin/${BRANCH}: ${AHEAD} ahead / ${BEHIND} behind"
  if [[ "${BEHIND}" -gt 0 ]]; then
    echo "Fehler: Lokaler Branch liegt hinter origin/${BRANCH} (${BEHIND} Commit(s)). Bitte zuerst sauber pullen/mergen/rebasen, bevor gepusht wird." >&2
    exit 1
  fi
else
  echo "Hinweis: Remote-Branch origin/${BRANCH} existiert noch nicht; wird beim Push angelegt."
fi

# 3. Commit & Push
echo "--- [3/4] Commit & Push ---"
COMMIT_STATUS="Keine neuen Aenderungen zum Committen"
if [[ -n "$(git status --porcelain)" ]]; then
  echo "Uncommittete Aenderungen erkannt:"
  git status --short
  if [[ -z "${COMMIT_MSG}" ]]; then
    COMMIT_MSG="sync: update werkstatt ($(date '+%Y-%m-%d %H:%M:%S'))"
  fi
  git add -A
  git commit -m "${COMMIT_MSG}"
  COMMIT_STATUS="Committed: \"${COMMIT_MSG}\""
else
  echo "Keine uncommitteten Aenderungen vorhanden."
fi

if [[ "${HAS_UPSTREAM}" -eq 1 ]]; then
  git push
  PUSH_STATUS="Gepusht auf Upstream ($(git rev-parse --abbrev-ref '@{u}'))"
else
  git push -u origin "${BRANCH}"
  PUSH_STATUS="Gepusht mit Upstream auf origin/${BRANCH}"
fi

# 4. Rueckmeldung
echo "--- [4/4] Ergebnis ---"
echo "Branch:        ${BRANCH}"
echo "Commit-Status: ${COMMIT_STATUS}"
echo "Push-Status:   ${PUSH_STATUS}"
