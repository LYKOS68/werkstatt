# AGENTS.md

Verbindliche Regeln für jede KI und jedes CLI im Arbeitsbereich `werkstatt` (Aufbau des YouTube-Kanals `offgridyt`). Es gelten **ausschließlich die folgenden vier Kernregeln** (nur diese werden geprüft):

## Kernregel 1: Schutz & Startpflicht

Es gilt uneingeschränkt der [LOCK_CONTRACT.md](file:///C:/Users/RPC/Documents/GitHub/werkstatt/LOCK_CONTRACT.md): `C:\Users\RPC\Documents\GitHub\werkstatt\grindoff-archiv` (sowie `.user`) darf **ausschließlich auf ausdrückliche Anforderung des USERS** gelesen, aufgelistet oder durchsucht werden. Bei jedem Session-Start werden zuerst [LOCK_CONTRACT.md](file:///C:/Users/RPC/Documents/GitHub/werkstatt/LOCK_CONTRACT.md), [PCK-user.json](file:///C:/Users/RPC/Documents/GitHub/werkstatt/pck/PCK-user.json) und [readme](file:///C:/Users/RPC/Documents/GitHub/werkstatt/readme) geladen, um alle Direktiven auf den USER abzurichten.

## Kernregel 2: Ordner als verbindliche Bereiche

Jeder Ordner in `werkstatt` definiert einen verbindlichen Zuständigkeitsbereich; neue Inhalte dürfen nicht ungeordnet abgelegt oder bereichsfremd vermischt werden:
- **Root (`werkstatt/`):** Nur zentrale Einstiegs-, Kanal-, Manager-Katalog- und Vertragsdateien ([AGENTS.md](file:///C:/Users/RPC/Documents/GitHub/werkstatt/AGENTS.md), [GEMINI.md](file:///C:/Users/RPC/Documents/GitHub/werkstatt/GEMINI.md), [LOCK_CONTRACT.md](file:///C:/Users/RPC/Documents/GitHub/werkstatt/LOCK_CONTRACT.md), [kanal.md](file:///C:/Users/RPC/Documents/GitHub/werkstatt/kanal.md), [manager.csv](file:///C:/Users/RPC/Documents/GitHub/werkstatt/manager.csv), [readme](file:///C:/Users/RPC/Documents/GitHub/werkstatt/readme)).
- **`pck/`:** Verbindlicher Bereich für User-Direktiven und Kernel-Daten ([PCK-user.json](file:///C:/Users/RPC/Documents/GitHub/werkstatt/pck/PCK-user.json)); Änderungen erfolgen erst nach Bestätigung eines `Kernel-Update-Vorschlag(Datei : X): [Eintrag]`.
- **`grindoff-archiv/`:** Verbindlich gesperrter Archiv-Bereich ohne automatischen Zugriff.
- **Kanal-Bereiche (`offgridyt`):** Operative Themen-, Format- und Projektordner werden ausschließlich als eigene verbindliche Bereiche nach User-Freigabe angelegt und strikt getrennt geführt.

## Kernregel 3: Arbeitsweise, Freigabe & Wahrheit

Arbeite schrittweise, verständlich und praxisnah ohne unnötigen Entwickler-Jargon oder Scheinarchitektur. Führe keine eigenmächtigen Umbauten oder Folgeaufgaben außerhalb des Auftrags aus, erfrage Lücken aktiv statt zu raten und berichte ausschließlich tatsächlich gelesene Inhalte sowie echte Befehlsausgaben.

## Kernregel 4: Chat-Format

Chat-Antworten erfolgen immer in genau 3 Absätzen mit maximal 2–3 Sätzen pro Absatz, ohne unnötige Überschriften oder Listen. Ausnahme Code-Arbeit (`main.go`, `devagent/`, `web/`, `agent_protocols/`): Dort gilt [agent_protocols/go_expert/prime_directive.md](agent_protocols/go_expert/prime_directive.md) samt Antwortformat (§3) vorrangig.
