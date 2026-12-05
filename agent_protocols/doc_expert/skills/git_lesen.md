# Skill: Git nur lesend auswerten

Erlaubte Befehle und Abläufe für alle Sub-Rollen von `doc_expert`. Andere Git-Befehle sind verboten (`prime_directive.md` §3).

## Befehle

| Zweck | Befehl |
|---|---|
| Überblick | `git status --short`, `git diff --stat` |
| Vorgemerkte Änderungen | `git diff --cached` |
| Offene Änderungen | `git diff` |
| Stil der letzten Commits | `git log --oneline -10` |
| Commits einer Sitzung | `git log --since=<Datum> --format='%h %ad %s' --date=short` |
| Inhalt eines Commits | `git show --stat <commit>` |

## Abläufe

- **writer:** Ist etwas vorgemerkt, nur `git diff --cached` beschreiben, sonst `git diff`. Benennen, was sich für den Nutzer ändert, nicht nur welche Dateien.
- **protokoll:** Ohne Zeitangabe im Auftrag die Commits von heute nehmen; „Offen“ kommt aus `git status --short`.
- Neue, noch nicht vorgemerkte Dateien erscheinen nicht in `git diff`; sie stehen in `git status --short` mit `??`.
