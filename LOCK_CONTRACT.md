# LOCK_CONTRACT.md

Verbindlicher Schutz-, Start- und Bereichsvertrag für jede KI, jedes CLI und jede Automatisierung in `C:\Users\RPC\Documents\GitHub\werkstatt`. Es gelten **ausschließlich die folgenden vier Kernregeln** (nur diese werden geprüft):

## Kernregel 1: Hartes Zugriffsverbot (`grindoff-archiv` & `.user`)

Der Ordner `C:\Users\RPC\Documents\GitHub\werkstatt\grindoff-archiv` sowie alle enthaltenen Unterordner und Dateien sind **strikt gesperrt** und dürfen **ausschließlich auf ausdrückliche Anforderung des USERS** gelesen, aufgelistet, indexiert, durchsucht (`rg`, `grep`, `glob`, `Get-ChildItem -Recurse` etc.) oder ausgeführt werden — auch nicht versehentlich oder über alte Verweise. Bei jeder Suche ab dem Root-Ordner muss `grindoff-archiv` explizit ausgeschlossen werden; das globale Zugriffsverbot auf `.user` gilt unverändert weiter.

## Kernregel 2: Pflicht-Startladung (`PCK-user.json`)

Die Datei [PCK-user.json](file:///C:/Users/RPC/Documents/GitHub/werkstatt/pck/PCK-user.json) **muss bei jedem Session-Start vollständig geladen werden**, bevor Aufgaben geplant, bewertet oder umgesetzt werden, damit alle Direktiven, Prioritäten, Grenzen und Tool-Entscheidungen verbindlich auf den USER ausgerichtet sind. Ergänzend wird [readme](file:///C:/Users/RPC/Documents/GitHub/werkstatt/readme) für den aktuellen Kanal-Kontext (`offgridyt`) gelesen.

## Kernregel 3: Ordner als verbindliche Bereiche

Jeder Ordner in `C:\Users\RPC\Documents\GitHub\werkstatt` bildet einen verbindlichen Zuständigkeitsbereich; Inhalte dürfen weder ungeordnet im Root abgelegt noch bereichsfremd vermischt werden:
- **Root (`werkstatt/`):** Nur zentrale Einstiegs-, Kanal-, Manager-Katalog- und Vertragsdateien ([AGENTS.md](file:///C:/Users/RPC/Documents/GitHub/werkstatt/AGENTS.md), [GEMINI.md](file:///C:/Users/RPC/Documents/GitHub/werkstatt/GEMINI.md), [LOCK_CONTRACT.md](file:///C:/Users/RPC/Documents/GitHub/werkstatt/LOCK_CONTRACT.md), [kanal.md](file:///C:/Users/RPC/Documents/GitHub/werkstatt/kanal.md), [manager.csv](file:///C:/Users/RPC/Documents/GitHub/werkstatt/manager.csv), [readme](file:///C:/Users/RPC/Documents/GitHub/werkstatt/readme)).
- **`pck/`:** Verbindlicher Bereich für User-Direktiven und Kernel-Daten ([PCK-user.json](file:///C:/Users/RPC/Documents/GitHub/werkstatt/pck/PCK-user.json)); Änderungen erfolgen erst nach Bestätigung durch den USER.
- **`grindoff-archiv/`:** Verbindlich gesperrter Archiv-Bereich ohne automatischen Zugriff.
- **Kanal-Bereiche (`offgridyt`):** Operative Themen-, Format- und Projektordner werden ausschließlich als eigene verbindliche Bereiche nach User-Freigabe angelegt und strikt getrennt geführt.

## Kernregel 4: Vorrang-, Konflikt- & Freigabepflicht

Bei Widersprüchen zwischen veralteten Restinhalten und dem aktuellen Stand haben dieser Vertrag, [PCK-user.json](file:///C:/Users/RPC/Documents/GitHub/werkstatt/pck/PCK-user.json) und die explizite User-Anweisung immer Vorrang. Droht ein Zugriff auf `grindoff-archiv` oder ist ein Bereich unklar, stoppt jede KI sofort, informiert den USER und wartet auf eine ausdrückliche Freigabe, statt zu raten oder eigenmächtig zu handeln.
