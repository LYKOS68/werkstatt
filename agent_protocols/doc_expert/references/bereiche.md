# Referenz: Commit-Bereiche

Zuordnung von Dateien zum `<Bereich>` einer Commit-Message. Berührt ein Commit mehrere Bereiche, gilt der mit der größten Änderung.

| Bereich | Dateien |
|---|---|
| `Canvas` | `web/canvas.js`, Canvas-Teile von `web/app.js`, `web/index.html`, `web/style.css` |
| `Dashboard` | Dashboard-Teile von `web/app.js`, `handleHealth`, `runCoverage` |
| `Backend` | `api.go`, `main.go` (HTTP, Einstieg), `store.go` (Layout) |
| `Bestand` | `store.go` (Tabellen), `data/inventory.json`, `data/lyrics.json`, `data/kanban.json` |
| `Reimarchiv` | `reimarchiv/`, `data/reimarchiv.json`, `web/rhyme.js`, Generator in `main.go` |
| `Pipeline` | `scripts/pipeline.sh`, `.github/workflows/`, `.gitignore` |
| `Agent` | `devagent/`, `agent_protocols/*_expert/`, `agent_protocols/expert.csv`, `.claude/agents/` |
| `Doku` | `agent_protocols/architecture_manifest.md`, `AGENTS.md`, `readme`, `kanal.md` |

Fachbegriffe in der Message nur aus `agent_protocols/architecture_manifest.md` („Fachbegriffe“).
