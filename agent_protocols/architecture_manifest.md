# Architektur-Manifest

Zentrales Verzeichnis aller Agenten, Module und Begriffe in diesem Repo. Es muss immer zum tatsächlichen Stand passen. Die Pflicht zur Pflege steht in `go_expert/prime_directive.md`, Abschnitt 8.

Go-Modul: `github.com/LYKOS68/werkstatt` (Go 1.24)

Fremdabhängigkeiten (freigegeben, Prime Directive Regel 2):

| Modul | Version | Zweck | Freigabe |
|---|---|---|---|
| `golang.org/x/net/websocket` | v0.50.0 | WebSocket der Agent-Bridge | 2026-11-28; fixiert, ab v0.51 Go ≥ 1.26 nötig |

## 1. Abhängigkeitsbaum

### Code

```
main.go                                   package main
├── Standardbibliothek: bufio, bytes, encoding/json, io/fs, net/http, os, path/filepath, strings, unicode
├── agent_protocols/go_expert/capabilities   package capabilities
│   └── sorting_algorithm.go
│       └── Standardbibliothek: encoding/json, errors, sort, unicode/utf8
└── devagent                                 package devagent (nur Entwicklung, Modus agent)
    ├── devagent.go                          WebSocket-Handler, Agent-Token, Backend-Aliase, Auto-Routing, Chat-Datensatz, Provider-Sitzung, Snapshot, Build-Check
    ├── proc_unix.go                         setProcessGroup: eigene Prozessgruppe per syscall; resolveCLI: Pfad unverändert (Linux/macOS)
    ├── proc_windows.go                      setProcessGroup: Cancel killt nur den CLI-Prozess; resolveCLI: löst npm-`.cmd` über npmTarget zur `.exe` auf (Windows)
    ├── golang.org/x/net/websocket
    └── externe CLIs: claude, opencode, agy

.air.toml               Air: Rebuild + Neustart von serve bei *.go-Änderungen
opencode.json           Instruction-Bündel: Reihenfolge der Ladeschritte (Quelle für §2)

web/index.html          Werkzeugleiste (Wortart-Filter, Linienstil, Kantenstatus), Fenster-Vorlage mit 4 Ankern (Slot 0)
└── web/app.js          Vokal-Sprung ohne a/e/i/o, Filter nach Wortart, Kantenstatus, Agent-Chat (Verlauf von der Bridge, Chat-ID in localStorage)
    ├── web/api.js      → HTTP → main.go serve (/api/...); connectAgent → getAgentToken (/api/agent-token) → WebSocket → main.go agent (/agent?token=…)
    ├── web/rhyme.js
    └── web/canvas.js   Navigation, Verbindungsstatus-Manager (Kanten, Slots pro Fensterseite, Linienstile, localStorage)
```

Datenfluss:

```
Hunspell-Wörterbuch ─┬─► markClass ─► classify ─► docs/word_classes.json ─┐
                     │                                                   ├─► groupClasses ─► classes
                     │
docs/lyrics/*.txt ───┼─► Generator (main.go) ─► SortWords ─► docs/*_one_syllable.json ─► API (main.go serve) ─► web/api.js
docs/*.md (optional) ┘
```

### Agenten-Protokolle

```
agent_protocols/
├── architecture_manifest.md               diese Datei
└── go_expert/
    ├── prime_directive.md                 Betriebssystem des Go-Experten
    ├── skills/routing_handlers.md         Routen, Handler, Statuscodes
    ├── skills/session_guide.md            Sitzungsplan, Phasen, Aufgabengrößen, Kurzschritte
    ├── capabilities/json_serialization.md Payload-Formen, Regeln fürs Marshalling
    ├── capabilities/sorting_algorithm.go  deterministische Sortierung (wird von main.go importiert)
    ├── references/architecture_standards.md  Trennung HTTP ↔ Daten ↔ Generator
    └── references/frontend_standards.md  Modulgrenzen, Performance und Interaktion in web/
```

### Zielstruktur (Module)

Ordner/Package entsteht erst mit echtem Code (Prime Directive §9.2), nie leer auf Vorrat.

| Modul | Heute | Ziel-Ordner bei Aufteilung | Status |
|---|---|---|---|
| Canvas | `web/canvas.js`, `web/index.html`, `web/style.css` | `web/` (bleibt) | vorhanden |
| Reimarchiv | `main.go` (Generator, Datenebene, API), `web/rhyme.js`, `docs/*_one_syllable.json` | `reimarchiv/` ab > 500 Zeilen `main.go` | vorhanden |
| Modellverwaltung | `devagent/devagent.go` (`backends`, Auto-Routing) | `modelle/` erst mit eigener Logik (z. B. Modellwahl pro Backend) | Ansatz in `devagent` |
| Monitoring | – | `monitoring/` erst mit erstem Messwert | geplant |
| MyOS→Go-Referenz | `agent_protocols/go_expert/capabilities/myos_patterns.go`, `agent_protocols/go_expert/capabilities/myos_patterns_test.go`, `agent_protocols/go_expert/references/myos_go_mapping.md`, `scripts/pipeline.sh`, `.github/workflows/go-ci.yml` | Dispatch, Ringpuffer, Snapshot, Geometrie, JSON-Logger, lokale Build-/Dokumentations-Pipeline, GitHub Actions | Additive Referenz und CI-Pipeline, nicht an Laufzeit verdrahtet | angelegt |

## 2. Ladelogik

| Agent | Schritt | Datei | Pflicht |
|---|---|---|---|
| go_expert | 0 | `go_expert/prime_directive.md` | ja |
| go_expert | 1 | `go_expert/skills/routing_handlers.md` | ja |
| go_expert | 1b | `go_expert/skills/session_guide.md` | ja |
| go_expert | 2 | `go_expert/capabilities/json_serialization.md` | ja |
| go_expert | 3 | `go_expert/capabilities/sorting_algorithm.go` | ja |
| go_expert | 4 | `go_expert/references/architecture_standards.md` | ja |
| go_expert | 5 | `go_expert/references/frontend_standards.md` | ja |
| go_expert | 6 | `architecture_manifest.md` | ja |
| go_expert | 7 | `main.go`, `devagent/devagent.go`, `web/*.js` (Abgleich) | ja |

Zur Laufzeit von `main.go`:

| Aufruf | Ablauf |
|---|---|
| `go run .` | `loadLists` + `readClasses`; fehlt eins → `loadDictionary` (mit `markClass`) → `scanText` für `docs/lyrics/` → `SortWords` → Listen schreiben |
| `go run . <ordner>…` | wie oben, aber mit den angegebenen Ordnern statt `docs/lyrics/` |
| `go run . serve` | API und `web/` auf `localhost:8000` |
| `go run . agent` | Agent-Bridge auf `127.0.0.1:8001`, Route `GET /agent?token=…` (WebSocket); `loadToken` legt das Agent-Token an |

Entwicklungsbetrieb (3 Terminals):

| Befehl | Port | Wirkung |
|---|---|---|
| `~/go/bin/air` | 8000 | Rebuild + Neustart von `serve` bei `*.go`-Änderungen (`.air.toml`) |
| `go run main.go agent` | 8001 | Agent-Bridge; läuft außerhalb von Air, Neustart nur manuell nach Änderung an `devagent/` |
| `npx -y browser-sync@3 start --proxy localhost:8000 --files "web/**/*" --port 3000 --no-open --no-notify --no-ui` | 3000 | Reload bei JS/HTML, CSS-Injektion ohne Reload |

## 3. Datenablage und Lesesperre

| Pfad | Inhalt | Zugriff durch `main.go` | Lesezugriff durch Agenten |
|---|---|---|---|
| `docs/*_one_syllable.json` | Vokallisten | lesen + schreiben (`dataDir`, `listPath`) | verboten |
| `docs/word_classes.json` | Wortarten je Wort | lesen + schreiben | verboten |
| `docs/lyrics/*.txt` | Textquellen des Generators | lesen | verboten |
| `docs/*.md` | Entwürfe, Sammlungen | nur bei explizitem Ordner-Argument | verboten |
| `<UserConfigDir>/werkstatt/chats/<chat-id>.json` | Chat-Datensatz (außerhalb des Repos) | `devagent`: `loadChat`, `saveChat` (atomar: Temp-Datei + Rename) | erlaubt |

**Direktive `DOCS_READ_BLOCK`:**

1. Kein Agent liest Inhalte unter `docs/`: kein `cat`, `head`, `grep`, `Read`, kein Öffnen im Editor.
2. Erlaubt sind nur Metadaten: Dateiname, Existenz, Größe, Anzahl (`ls`, `wc -c`, `test -f`).
3. Struktur der Vokallisten ergibt sich aus `json_serialization.md` (`[]string`), nicht aus dem Dateiinhalt.
4. Prüfungen auf Inhalt laufen über Code (`go run .`, `go test`, API-Call), deren Ausgabe auf Zusammenfassungen begrenzt ist (Anzahl, `pass`/`fail`).
5. Ausnahme nur auf ausdrückliche Anweisung des Nutzers für genau eine Datei.
6. Verstoß → `status: "error"`, Code `DOCS_READ_BLOCKED`.

## 4. Fachbegriffe

| Begriff | Bedeutung |
|---|---|
| Silbenkern (`nucleus`) | Vokal oder Vokalgruppe, die als eine Silbe gesprochen wird (z. B. „au“ in *Haus*) |
| Einsilber | Wort mit genau einem Silbenkern; nur diese kommen in die Listen |
| Diphthong | Doppellaut wie ai, au, ei, eu, äu |
| Vokalliste | Die JSON-Datei mit allen Einsilbern zu einem Vokal (`docs/<vokal-id>_one_syllable.json`, Pfad über `listPath`) |
| Vokal-ID | Dateiname-taugliche Form des Vokals (`a`, `ae`, `oe` …) |
| Wörterbuch | Hunspell de_DE (LibreOffice), Kodierung ISO-8859-1 |
| Reimanker | Das Wort, auf das sich eine Zeile reimen soll |
| Payload | Der JSON-Inhalt einer Antwort |
| Codepoint-Ordnung | Sortierung nach Unicode-Nummer: Großbuchstaben vor Kleinbuchstaben, Umlaute nach z |
| Deterministisch | Gleiche Eingabe ergibt bei jedem Lauf genau dieselbe Ausgabe |
| Filterkaskade | Die drei Prüfungen, durch die jeder API-Call läuft (Routing, Serialisierung, Architektur) |
| Ladeschritt | Ein Schritt der Initialisierung aus Abschnitt 2 |
| Wortart (`noun`, `verb`, `adj`, `other`) | Metadatum je Wort. Nomen: Großschreibung. Adjektiv: Hunspell-Flag `A`/`C`. Verb: Infinitiv mit Flag `W`–`Z` oder dessen Stamm (laufen → lauf). Sonst `other` |
| Anker | Andockpunkt an einer Fensterseite (`top`, `right`, `bottom`, `left`); Slot 0 stammt aus der Vorlage, weitere Slots entstehen aus Kanten |
| Slot | Dynamischer Anschlusspunkt pro Fensterseite, Index 0–7; belegte Slots werden gleichmäßig entlang der Seite verteilt |
| Slot-Schlüssel | `<vokal-id>:<seite>[:<slot>]`; ohne Suffix = Slot 0 (Alt-Form aus `einsilber-edges`) |
| Kante | Verbindung zweier Slot-Schlüssel verschiedener Fenster; Felder `a`, `b`, `style`; eine Seite trägt mehrere Kanten über getrennte Slots |
| Linienstil | `solid`, `dashed`, `dotted`; gilt für neue Kanten, bleibt beim Umhängen erhalten |
| Verbindungsstatus | Zustand des Kanten-Managers: `idle`, `connecting` (neue Kante), `detaching` (Kante aufgenommen) |
| Agent-Bridge | Prozess `main.go agent`: nimmt Chat-Befehle per WebSocket an, startet ein CLI, streamt dessen Ausgabe zurück |
| Backend-Alias | Name eines CLI in der Bridge: `claude`, `opencode`, `agy` |
| Auto-Routing | Backend-Wahl `auto`: Architektur-Stichwörter oder > 300 Zeichen → `claude`, sonst `opencode`; nur bei der ersten Nachricht eines Chats |
| Chat | Konversation mit fester Chat-ID (UUID); an ein Backend und eine Provider-Sitzung gebunden; höchstens ein Lauf gleichzeitig |
| Chat-Datensatz | `chatRecord { ID, Backend, Session string; Entries []outMsg }`; `Entries` nur zur Anzeige, nie an den Provider |
| Provider-Sitzung | Native Sitzung des CLI (`claude --resume`, `opencode run -s`, `agy --conversation`); ID aus dem JSON-Stream des ersten Laufs |
| Agent-Token | Geheimnis für `/agent`: `WERKSTATT_TOKEN` oder `<UserConfigDir>/werkstatt/agent.token` (0600, 64 Hex-Zeichen); `loadToken` legt es an, `ReadToken` liest es; die Seite holt es über `GET /api/agent-token` |
| Zielstruktur | Geplante Aufteilung in Module Canvas, Reimarchiv, Modellverwaltung, Monitoring (§1) |
| Snapshot | Größe + Änderungszeit aller Repo-Dateien vor einem Lauf; Differenz = gemeldete Änderungen |
| Chat-Panel | Zustand `open`, `collapsed`, `max`, `w`, `h` in `localStorage` (`einsilber-chat-ui`); Griff oben links, da unten rechts verankert |
| Live-Reload | Air (Go, Prozessneustart) und Browser-Sync (Web, Seiten-Reload/CSS-Injektion) |
| Gemeinsame-Wörter-Linie | Automatische Linie zwischen Fenstern mit gemeinsamen Wörtern, keine Kante |
| Fragmentierung | Logik verteilt auf unnötig viele Dateien oder doppelte Symbole |
| Lesesperre (`DOCS_READ_BLOCK`) | Verbot für Agenten, Inhalte unter `docs/` zu lesen (§3) |
| Sitzung | Arbeitseinheit von ca. 2 h nach `session_guide.md`: Plan (Teil A, Nutzer), Leitfaden (Teil B, Agent), Rückmeldung |
| Phase | Abschnitt einer Sitzung (0 Start, 1 Altlast, 2 Kern, 3 Anbindung, 4 Abschluss) mit Zeit- und Größenlimit |
| Aufgabengröße | `S` (≤ 10 min), `M` (≤ 30 min), `L` (verboten, wird zerlegt) |
| Eingabenbudget | Feste Zahl von Nutzer-Eingaben pro Sitzung mit festem Ergebnis je Eingabe (`session_guide.md`) |
| Kurzschritt | Eine Zeile: Aktion → Prüfkriterium → Reaktion bei Fehlschlag |
| Zustandsprüfung | Pflichtprüfung vor jeder Code-Generierung (`prime_directive.md` §9) |

## 5. Änderungsprotokoll

| Datum | Änderung |
|---|---|
| 2026-11-28 | MyOS→Go-Mapping, Build-/Log-/Profiler-Muster, Go-Referenzmechaniken und lokale/CI-Pipeline ergänzt. Keine MyOS-Daten übernommen. |
| 2026-11-28 | Manifest angelegt; `go.mod` angelegt; `sorting_algorithm.go` in `main.go` eingebunden |
| 2026-11-28 | `prime_directive.md`: Antwortregeln (§3), Warnungscodes (§4), Datei- und Dokumentationsdisziplin (§9) |
| 2026-11-28 | Vokallisten und Lyrics nach `docs/` verschoben; `dataDir`, `listPath` in `main.go`; Lesesperre `DOCS_READ_BLOCK` (§3) |
| 2026-11-28 | Wortarten: `markClass`, `classify`, `docs/word_classes.json`, Feld `classes` in `/api/words`; Frontend: Wortart-Filter, Anker, Kanten, Linienstile, Verbindungsstatus |
| 2026-11-28 | Live-Reload (Air, Browser-Sync); Agent-Bridge `devagent` mit `x/net/websocket`; Chat in `web/`; §6 Komponentenstatus |
| 2026-11-28 | Chat-Panel: einklappen, maximieren, Größe per Griff (Pointer Events, touchfähig); `Cache-Control: no-cache` für `web/` |
| 2026-11-28 | Kopfnavigation: Vokal-Sprung ohne a/e/i/o in `web/app.js` |
| 2026-11-28 | Route `GET /api/agent-token` (`handleAgentToken`, `devagent.ReadToken`); Token-Link `#token=` und `localStorage` entfallen |
| 2026-11-28 | Chat: Status `kein Token` statt stiller Trennung; Token aus `#token=` auch im offenen Tab (`hashchange`) |
| 2026-11-28 | `session_guide.md`: Eingabenbudget (5 normal, max. 7; Planung ≤ 2; 1 Eingabe = 1 Phase = 1 Commit) |
| 2026-11-28 | Skill `session_guide.md` (Ladeschritt 1b): Sitzung in Plan + Leitfaden, Phasen, Aufgabengrößen, Kurzschritte; §3-Ausnahme für Plan und Rückmeldung |
| 2026-11-28 | Windows-Pfade in `AGENTS.md`, `LOCK_CONTRACT.md`, `readme`, `kanal.md` durch relative Pfade ersetzt (PC + Handy) |
| 2026-11-28 | `AGENTS.md` Kernregel 4: Vorrang der Prime Directive bei Code-Arbeit |
| 2026-11-28 | GitHub-`main` (Kanal-Dateien: `AGENTS.md`, `GEMINI.md`, `LOCK_CONTRACT.md`, `kanal.md`, `readme`, `pck/`) eingemischt, ohne gemeinsame Historie; nichts gelöscht |
| 2026-11-28 | Branch `frontend` auf GitHub; `.gitignore` (Binary `werkstatt`); Agent-Token für `/agent` (`handshake`, `loadToken`, `web/api.js`); Zielstruktur der Module (§1) |
| 2026-11-28 | Slot-System in `web/canvas.js`: Slot-Schlüssel mit optionalem Index, dynamische Anker pro Fensterseite, mehrere Kanten pro Seite; Ladelogik an `opencode.json` angeglichen |
| 2026-12-05 | Persistenter Agent-Chat: Chat-Datensatz in `<UserConfigDir>/werkstatt/chats/`, Nachrichtentypen `chat`/`new`/`history`/`user`, Backend-Bindung pro Chat, Resume über Provider-Sitzung; `claudeSession` und `sessionStorage`-Log entfallen; Button `#chat-new` |
| 2026-12-05 | `devagent` plattformgetrennt: `proc_unix.go` / `proc_windows.go` für `setProcessGroup`; Linux/macOS behalten die Prozessgruppe, Windows baut und startet jetzt (`syscall`-Referenzen aus `devagent.go` entfernt) |
| 2026-12-05 | `resolveCLI` (Windows) löst npm-`.cmd`-Wrapper über `npmTarget` zur dahinterliegenden `.exe` auf; direkt gegen echte `claude.cmd`/`opencode.cmd` und im Startlog von 8011/8001 verifiziert. Abnahme nur teilweise: Schritte 0 und 2–6 bestanden, Schritt 1 Plan-Sichtbarkeit fehlerhaft, Schritte 7–8 und Z1–Z7 nicht ausgeführt |

## 6. Komponentenstatus

| Komponente | Datei | Status | Geprüft |
|---|---|---|---|
| Generator + Sortierung | `main.go`, `sorting_algorithm.go` | fertig | 2 Läufe identisch |
| Wortarten | `main.go` (`markClass`, `classify`) | fertig, heuristisch | Verteilung per API |
| REST-API | `main.go` (`serve`) | fertig | curl |
| Kanten-Logik, Anker, Slots, Linienstile | `web/canvas.js`, `web/index.html`, `web/style.css` | fertig, Slots ohne Browsercheck | `node --check`; Headless-Browser für Alt-Kanten: verbinden, lösen, umhängen, Reload |
| Wortart-Filter, Statusanzeigen | `web/app.js` | fertig | Headless-Browser |
| Agent-Chat | `web/app.js`, `web/api.js` | fertig | Headless-Browser (Pixel 7): ohne Link, Reload mit leerem Speicher, fremde Seite liest Token nicht |
| Chat-Panel (einklappen, maximieren, Größe) | `web/app.js`, `web/style.css` | fertig | Desktop + Touch, Zustand nach Reload |
| Agent-Bridge | `devagent/devagent.go`, `devagent/proc_unix.go`, `devagent/proc_windows.go` | gebaut, Windows-Start und opencode-Lauf verifiziert; claude/agy über Bridge und Z-Tests offen | `go build`/`go vet`/`gofmt`; Cross-Build linux/darwin; `node --check`; `resolveCLI` gegen echte npm-Wrapper; Startlog 8011/8001 ohne `.cmd`; Token/WebSocket; opencode Chat 0–6 |
| Live-Reload | `.air.toml`, Browser-Sync | fertig | Air-Neustart bei `*.go`, CSS-Injektion |
| Sitzungsfortsetzung | `devagent/devagent.go`, `web/app.js` | `opencode` über Bridge verifiziert (Schritte 0, 2–6); Schritt 1 Plan-Sichtbarkeit fehlerhaft; `claude`/`agy` über Bridge und Schritte 7–8/Z1–Z7 offen | Chat 0–6: gleiche `ses_…` über Folgenachrichten, Reload und Bridge-Neustart; Kontextzuordnung 1B/2B/3A korrekt |
