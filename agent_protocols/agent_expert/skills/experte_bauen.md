# Skill: Experten bauen

Ablauf vom Auftrag bis zur Prüfung. Jeder Schritt ist erst fertig, wenn sein Ergebnis da ist.

## 1. Auftrag prüfen

Pflichtangaben: Name (`<name>_expert`), Zweck in einem Satz, Sub-Rollen mit je einem Artefakt, Modell und Werkzeuge je Sub-Rolle, Berechtigung. Fehlt eine, wird nichts gebaut, und die Antwort nennt die fehlenden Angaben.

Name und Agentennamen dürfen weder in `agent_protocols/expert.csv` noch in `.claude/agents/` vorkommen.

## 2. Dateien anlegen

1. `agent_protocols/<name>_expert/prime_directive.md` nach `capabilities/vorlagen.md`.
2. Je eine Datei mit echtem Inhalt in `skills/`, `capabilities/`, `references/` (Zuordnung: `references/ordner_rollen.md`).
3. Je Sub-Rolle `<rolle>/<agentenname>.md` nach `capabilities/vorlagen.md`.

## 3. Registrieren

| Ort | Eintrag |
|---|---|
| `agent_protocols/expert.csv` | neue Zeile nach `capabilities/vorlagen.md` |
| `agent_protocols/architecture_manifest.md` §1 | Baum-Eintrag nach dem letzten Experten (vor `expert.csv`), im Stil der bestehenden |
| `agent_protocols/architecture_manifest.md` §2 | Ladelogik: eine Zeile je Datei der Ladereihenfolge, dazu je Sub-Rolle eine Zeile |
| `.claude/agents/` | `ln -s ../../agent_protocols/<name>_expert/<rolle>/<agentenname>.md .claude/agents/<agentenname>.md` |

## 4. Prüfen

| Prüfung | Befehl |
|---|---|
| Code-Zäune gerade | `grep -c '^[[:space:]]*```' <datei>` ist gerade |
| Leerraum am Zeilenende | `grep -nP '(\t$\|(^\|\S) $\|\S {3,}$)' <datei>` ohne Treffer |
| CSV-Spalten | jede Zeile von `expert.csv` hat 9 Spalten |
| Symlinks | `for l in .claude/agents/*; do [ -e "$l" ] \|\| echo kaputt "$l"; done` ohne Ausgabe |
| Pflichtordner | `skills/`, `capabilities/`, `references/` enthalten je ≥ 1 Datei |
