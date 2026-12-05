# LOCK_CONTRACT.md

Verbindlicher Schutz-, Start- und Bereichsvertrag für jede KI, jedes CLI und jede Automatisierung in `werkstatt/`. Es gelten **ausschließlich die folgenden vier Kernregeln** (nur diese werden geprüft):

## Kernregel 1: Hartes Zugriffsverbot (`grindoff-archiv` & `.user`)

Der Ordner `grindoff-archiv/` sowie alle enthaltenen Unterordner und Dateien sind **strikt gesperrt** und dürfen **ausschließlich auf ausdrückliche Anforderung des USERS** gelesen, aufgelistet, indexiert, durchsucht (`rg`, `grep`, `glob`, `Get-ChildItem -Recurse` etc.) oder ausgeführt werden — auch nicht versehentlich oder über alte Verweise. Bei jeder Suche ab dem Root-Ordner muss `grindoff-archiv` explizit ausgeschlossen werden; das globale Zugriffsverbot auf `.user` gilt unverändert weiter.

## Kernregel 2: Pflicht-Startladung (`PCK-user.json`)

Die Datei [PCK-user.json](pck/PCK-user.json) **muss bei jedem Session-Start vollständig geladen werden**, bevor Aufgaben geplant, bewertet oder umgesetzt werden, damit alle Direktiven, Prioritäten, Grenzen und Tool-Entscheidungen verbindlich auf den USER ausgerichtet sind. Ergänzend wird [readme](readme) für den aktuellen Kanal-Kontext (`offgridyt`) gelesen.

## Kernregel 3: Ordner als verbindliche Bereiche

Jeder Ordner in `werkstatt/` bildet einen verbindlichen Zuständigkeitsbereich; Inhalte dürfen weder ungeordnet im Root abgelegt noch bereichsfremd vermischt werden:
- **Root (`werkstatt/`):** Zentrale Einstiegs-, Kanal-, Vertrags- und Projekt-Steuerdateien ([AGENTS.md](AGENTS.md), [GEMINI.md](GEMINI.md), [LOCK_CONTRACT.md](LOCK_CONTRACT.md), [kanal.md](kanal.md), [readme](readme), [PROTOKOLL.md](PROTOKOLL.md), [main.go](main.go), [go.mod](go.mod), [go.sum](go.sum), [opencode.json](opencode.json), [.air.toml](.air.toml), [.gitignore](.gitignore)).
- **`pck/`:** Verbindlicher Bereich für User-Direktiven und Kernel-Daten ([PCK-user.json](pck/PCK-user.json)); Änderungen erfolgen erst nach Bestätigung durch den USER.
- **`grindoff-archiv/`:** Verbindlich gesperrter Archiv-Bereich ohne automatischen Zugriff.
- **Aktive Projekt- & Protokollbereiche (`agent_protocols/`, `devagent/`, `docs/`, `scripts/`, `web/`, `.github/`):** Verbindliche Bereiche für **REIMARCHIV & GENERATOR**, Agenten-Protokolle, Wortdaten/Lyrics, Pipeline-Skripte und CI gemäß [PROTOKOLL.md](PROTOKOLL.md) und [architecture_manifest.md](agent_protocols/architecture_manifest.md).
- **Weitere Kanal-Bereiche (`offgridyt`):** Weitere Themen-, Format- und Projektordner werden ausschließlich als eigene verbindliche Bereiche nach User-Freigabe angelegt und strikt getrennt geführt.

## Kernregel 4: Vorrang-, Konflikt- & Freigabepflicht

Bei Widersprüchen zwischen veralteten Restinhalten und dem aktuellen Stand haben dieser Vertrag, [PCK-user.json](pck/PCK-user.json) und die explizite User-Anweisung immer Vorrang. Droht ein Zugriff auf `grindoff-archiv` oder ist ein Bereich unklar, stoppt jede KI sofort, informiert den USER und wartet auf eine ausdrückliche Freigabe, statt zu raten oder eigenmächtig zu handeln.
