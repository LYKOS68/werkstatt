# Referenz: Zweck der Pflichtordner

| Ordner | Frage | Inhalt | Beispiel `go_expert` | Beispiel `doc_expert` |
|---|---|---|---|---|
| `skills/` | Wie gehe ich vor? | Abläufe, Reihenfolgen, Entscheidungsregeln | `routing_handlers.md`, `session_guide.md` | `git_lesen.md` |
| `capabilities/` | Was genau kommt heraus? | feste Formate, Schemata, Werkzeug-Code | `json_serialization.md`, `sorting_algorithm.go` | `artefakt_formate.md` |
| `references/` | Was muss ich nachschlagen? | Zuordnungen, Standards, Beispiele | `architecture_standards.md`, `frontend_standards.md` | `bereiche.md` |

## Zuordnungsregel

- Beschreibt der Text Schritte oder Bedingungen („erst …, dann …“, „wenn …, dann …“) → `skills/`.
- Legt er eine Form fest, die genau so ausgegeben wird → `capabilities/`.
- Ist er eine Tabelle oder Liste zum Nachsehen ohne eigene Handlung → `references/`.
- Passt etwas in zwei Ordner, gewinnt der erste Treffer dieser Liste.

## Haupt-Agent oder Subagent

- `go_expert` ist der Haupt-Agent der Sitzung und hat deshalb keine `<rolle>/`-Ordner.
- Subagenten-Experten wie `doc_expert` und `agent_expert` haben zusätzlich je Sub-Rolle einen Ordner mit Agenten-Datei.
