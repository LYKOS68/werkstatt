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
├── api.go                                  package main, gesamte HTTP-Ebene: writeJSON/writeError, handleWords/Vowels/Vowel/AgentToken/APIFallback, newMux (alle Routen), serve; Bestand: handleList/Get/Create/Update/Delete[T], readBody, writeStoreError; handleLayoutGet/Put; withErrorLog (5xx/Panic → errlog, Ringpuffer `recent`, Context-Carrier `errorNote`)
│   └── api_test.go                       go test: echter Router über httptest, alle Bestand-Routen, Statuscodes, Header
├── store.go                                package main, Datenebene Bestand: InventoryItem, LyricProject, KanbanTask, table[T] (CRUD, filter, RWMutex, atomares Schreiben), Layout + layoutStore (`data/layout.json`), KANON-Adresse aus LYKOS68/ZTI2
│   ├── Standardbibliothek: encoding/json, errors, fmt, io/fs, os, path/filepath, slices, sync
│   └── store_test.go                     go test: Address, CRUD, abgelehnte Schreibvorgänge, kaputte/handeditierte Datei, Temp-Dateien, Parallelität
├── agent_protocols/go_expert/capabilities   package capabilities
│   └── sorting_algorithm.go
│       └── Standardbibliothek: encoding/json, errors, sort, unicode/utf8
├── reimarchiv                               package reimarchiv, persönliches Reimarchiv aus den Songs im Bestand (ohne I/O)
│   ├── reimarchiv.go                        Key (Reimschlüssel wie rhymeKey in web/rhyme.js), EndWord, Build → Archive (Endwörter, Reimfamilien je Song, Schlüssel über alle Songs)
│   │   └── Standardbibliothek: slices, strings, unicode
│   └── reimarchiv_test.go                   Key, EndWord, Kopfzeilen, Familien, Determinismus
├── errlog                                   package errlog, gemeinsam für serve und agent (zweites Programm, architecture_standards §7)
│   ├── errlog.go                            Entry, Snapshot, Ring, Take, Stack, Append (O_APPEND, eine Zeile = ein Write)
│   │   └── Standardbibliothek: encoding/json, fmt, log, os, path/filepath, runtime, sync, time
│   └── errlog_test.go                       Ring, Payload-Kürzung, Stack, 8 Goroutinen, 2 Prozesse gleichzeitig
└── devagent                                 package devagent (nur Entwicklung, Modus agent)
    ├── devagent.go                          WebSocket-Handler, Agent-Token, Backend-Aliase, Auto-Routing, Snapshot, Build-Check, logRun → errlog
    │   ├── golang.org/x/net/websocket
    │   ├── errlog
    │   └── externe CLIs: claude, opencode, agy
    └── devagent_test.go                     echter WebSocket: CLI-Exit ≠ 0 und Startfehler landen in errors.jsonl

.air.toml               Air: Rebuild + Neustart von serve bei *.go-Änderungen
.claude/agents/         nur Symlinks, damit Claude Code die Subagenten findet → agent_protocols/doc_expert/<rolle>/
agent_protocols/doc_expert/                  Namespace für Text-Artefakte aus Git, aufgebaut wie go_expert
├── prime_directive.md                       gemeinsame Schnittstelle, Verbote, Sprache, Ladereihenfolge
├── skills/git_lesen.md                      erlaubte Git-Befehle, Abläufe je Rolle
├── capabilities/artefakt_formate.md         Formate Commit-Message und Sitzungsprotokoll, Leersätze
├── references/bereiche.md                   Commit-Bereiche → Dateien
├── writer/commit-writer.md                  Sub-Rolle writer (haiku, nur lesend): Commit-Message aus dem Diff
└── protokoll/protokollant.md                Sub-Rolle protokoll (haiku, nur lesend): Sitzungsprotokoll aus Git
agent_protocols/agent_expert/                Bauplan für Experten und Bau-Agent
├── prime_directive.md                       Aufbau (Pflichtordner skills/, capabilities/, references/), Verbote, Ladereihenfolge
├── skills/experte_bauen.md                  Ablauf: Auftrag prüfen, Dateien anlegen, registrieren, prüfen
├── capabilities/vorlagen.md                 Vorlagen: Prime Directive, Agenten-Datei, CSV-Zeile, Rückmeldung
├── references/ordner_rollen.md              Zweck der Pflichtordner, Zuordnungsregel, Haupt- vs. Subagent
└── builder/agent-builder.md                 Sub-Rolle builder (sonnet, schreibt nur in agent_protocols/ und .claude/agents/): baut neue Experten
agent_protocols/expert.csv                   Katalog aller Experten (ID, Name, Ordner, Rolle, Sub-Rollen, Modell, Werkzeuge, Berechtigung, Status)
opencode.json           Instruction-Bündel: Reihenfolge der Ladeschritte (Quelle für §2)

web/index.html          Werkzeugleiste (Tabs Status/Canvas, Wortart-Filter, Linienstil, Kantenstatus), Dashboard `#dash`, Fenster-Vorlage mit 4 Ankern (Slot 0)
└── web/app.js          Tabs (CSS-Umschaltung, Canvas bleibt erhalten), Dashboard (Store mit Polling, Canvas-Diagramme, Tabellen), Vokal-Sprung ohne a/e/i/o, Filter nach Wortart, Kantenstatus, Agent-Chat (Log in sessionStorage)
    ├── web/api.js      → HTTP → main.go serve (/api/...); getHealth (/api/health); getLayout, putLayout (/api/layout); inventory/lyrics/tasks (list, get, create, update, remove); connectAgent → getAgentToken (/api/agent-token) → WebSocket → main.go agent (/agent?token=…)
    ├── web/rhyme.js
    └── web/canvas.js   Navigation, Verbindungsstatus-Manager (Kanten, Slots pro Fensterseite, Linienstile, localStorage), Gruppentabelle, Einrasten, Layout (`setLayout`, `onLayout`)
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
    ├── references/frontend_standards.md  Modulgrenzen, Performance und Interaktion in web/
    └── references/PROTOKOLL.md            Benennungspflicht, fester Tech-Stack, REST-Regeln (Prime Directive geht vor)
```

### Zielstruktur (Module)

Ordner/Package entsteht erst mit echtem Code (Prime Directive §9.2), nie leer auf Vorrat.

| Modul | Heute | Ziel-Ordner bei Aufteilung | Status |
|---|---|---|---|
| Canvas | `web/canvas.js`, `web/index.html`, `web/style.css` | `web/` (bleibt) | vorhanden |
| Reimarchiv | `main.go` (Generator, Datenebene, API), `web/rhyme.js`, `docs/*_one_syllable.json`; persönliches Reimarchiv in `reimarchiv/` | `reimarchiv/` | vorhanden |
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
| go_expert | 5b | `go_expert/references/PROTOKOLL.md` | ja |
| go_expert | 6 | `architecture_manifest.md` | ja |
| go_expert | 7 | `main.go`, `devagent/devagent.go`, `web/*.js` (Abgleich) | ja |
| doc_expert | 0 | `doc_expert/prime_directive.md` | ja, für jede Sub-Rolle |
| doc_expert | 1 | `doc_expert/skills/git_lesen.md` | ja |
| doc_expert | 2 | `doc_expert/capabilities/artefakt_formate.md` | ja |
| doc_expert | 3 | `doc_expert/references/bereiche.md` | nur writer |
| doc_expert/writer | 4 | `doc_expert/writer/commit-writer.md` (über `.claude/agents/`) | ja |
| doc_expert/protokoll | 4 | `doc_expert/protokoll/protokollant.md` (über `.claude/agents/`) | ja |
| agent_expert | 0 | `agent_expert/prime_directive.md` | ja |
| agent_expert | 1 | `agent_expert/skills/experte_bauen.md` | ja |
| agent_expert | 2 | `agent_expert/capabilities/vorlagen.md` | ja |
| agent_expert | 3 | `agent_expert/references/ordner_rollen.md` | ja |
| agent_expert/builder | 4 | `agent_expert/builder/agent-builder.md` (über `.claude/agents/`) | ja |

Zur Laufzeit von `main.go`:

| Aufruf | Ablauf |
|---|---|
| `go run .` | `loadLists` + `readClasses`; fehlt eins → `loadDictionary` (mit `markClass`) → `scanText` für `docs/lyrics/` → `SortWords` → Listen schreiben |
| `go run . <ordner>…` | wie oben, aber mit den angegebenen Ordnern statt `docs/lyrics/` |
| `go run . coverage` | `go test -cover -json ./...` → `runCoverage` → `data/coverage.json` (atomar, nicht in git) für das Dashboard |
| `scripts/pipeline.sh [--quick\|--full\|--build-only\|--lint]` | `lint_text` (Leerraum am Zeilenende, CRLF, Markdown: nur 2-Leerzeichen-Umbruch, ausgeglichene Code-Zäune, `node --check web/*.js`; ohne `docs/`, `grindoff-archiv/`, `data/`) → gofmt → vet → test → build; CI ruft `--lint` als eigenen Schritt; Logs in `.pipeline-logs/` (nicht in git) |
| `go run . reimarchiv` | `lyrics.list()` → `reimarchiv.Build` → `data/reimarchiv.json` (atomar); liest nur den Bestand, nie `docs/` |
| `go run . serve` | API und `web/` auf `localhost:8000`; `go run main.go serve` baut seit `api.go`/`store.go` nicht mehr |
| `go run . agent` | Agent-Bridge auf `127.0.0.1:8001`, Route `GET /agent?token=…` (WebSocket); `loadToken` legt das Agent-Token an |

Entwicklungsbetrieb (3 Terminals):

| Befehl | Port | Wirkung |
|---|---|---|
| `~/go/bin/air` | 8000 | Rebuild + Neustart von `serve` bei `*.go`-Änderungen (`.air.toml`) |
| `go run . agent` | 8001 | Agent-Bridge; läuft außerhalb von Air, Neustart nur manuell nach Änderung an `devagent/` |
| `npx -y browser-sync@3 start --proxy localhost:8000 --files "web/**/*" --port 3000 --no-open --no-notify --no-ui` | 3000 | Reload bei JS/HTML, CSS-Injektion ohne Reload |

## 3. Datenablage und Lesesperre

| Pfad | Inhalt | Zugriff durch `main.go` | Lesezugriff durch Agenten |
|---|---|---|---|
| `docs/*_one_syllable.json` | Vokallisten | lesen + schreiben (`dataDir`, `listPath`) | verboten |
| `docs/word_classes.json` | Wortarten je Wort | lesen + schreiben | verboten |
| `docs/lyrics/*.txt` | Textquellen des Generators | lesen | verboten |
| `docs/*.md` | Entwürfe, Sammlungen | nur bei explizitem Ordner-Argument | verboten |
| `data/coverage.json` | Testabdeckung je Package (`coverageReport`), nicht in git | schreiben (`go run . coverage`, `writeCoverage`), lesen (`readCoverage`) | erlaubt |
| `data/errors.jsonl` | Fehlerprotokoll von `serve` und `agent`: eine Zeile je 5xx, Absturz oder fehlgeschlagenem Agent-Lauf, nicht in git | anhängen (`errlog.Append`) | erlaubt |
| `data/layout.json` | Canvas-Layout (`Layout`: `pos`, `groups`), entsteht beim ersten PUT | lesen + schreiben (`layoutStore`, atomar) | erlaubt |
| `data/reimarchiv.json` | Persönliches Reimarchiv (`reimarchiv.Archive`), abgeleitet aus `data/lyrics.json`, getrennt von `docs/*_one_syllable.json` | schreiben (`go run . reimarchiv`) | erlaubt |
| `data/inventory.json`, `data/lyrics.json`, `data/kanban.json` | Bestand (`{next_id, records}`), versioniert in git; `data/*.tmp` in `.gitignore` | lesen + schreiben (`store.go`, `storeDir`) | erlaubt |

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
| Gruppentabelle | `groups` in `canvas.js`: Fenster-ID → Gruppen-ID (kleinste Mitglieds-ID); einzige Quelle für gemeinsames Ziehen; jede Gruppe ≥ 2 Fenster, über Kanten-Kontakt zusammenhängend |
| Einrasten | Beim Ziehen rastet eine bewegte Fensterkante innerhalb 12 Bildschirm-px bündig an einer fremden Kante ein; Kontakt mit Überlappung > 0 beim Loslassen verbindet die Gruppen, Eckkontakt nie |
| Lösen | Tipp auf einen Anker, an dem ein Gruppenfenster anliegt, zeigt den Knopf `−` (`.unlink`), Tipp darauf trennt dieses Fenster; alternativ Alt oder Doppeltipp auf die Kopfzeile zieht ein Fenster allein; beim Loslassen hält es mindestens 24 Bildschirm-px Abstand zur Bounding Box der Restgruppe; die Restgruppe zerfällt in ihre zusammenhängenden Teile |
| Layout | `{ pos: { <id>: [x, y] }, groups: [[<id>, …]] }`; Quelle `GET /api/layout` beim Start (`canvas.setLayout` vor `add`), nach jedem Loslassen ganzer Stand per `PUT /api/layout` (`createLayoutSync` in `app.js`: ein PUT zur Zeit, neuester Stand gewinnt); `pointercancel` stellt den Startzustand her |
| Fensterleiste | `#wins` unten links, nur im Tab Canvas: ein Umschalter je Fenster (`aria-pressed` = offen); Schließen = `canvas.setClosed(el, true)` (verlässt die Gruppe, kein Einrastziel, keine Kanten gezeichnet), Öffnen zeigt und fokussiert; nicht gespeichert |
| Song-Fenster | Ein Fenster je LyricProject aus `GET /api/lyrics` (`createSongWindow` in `app.js`), ID `song-<id>`, Text per `textContent`; liegt im Song-Bereich unter den Vokal-Fenstern (Beschriftung `.zone`), in der Fensterleiste nach dem Trenner |
| Endwort | Letztes Wort einer Textzeile (nur Buchstaben); Zeilen, die mit `*`, `(`, `[` oder `#` beginnen, sind Kopfzeilen und zählen nicht |
| Reimfamilie | Endwörter mit gleichem Reimschlüssel (`Key`, wie `rhymeKey`) in ≥ 2 Zeilen; je Song (`families`) und über alle Songs (`keys`) |
| Agent-Bridge | Prozess `main.go agent`: nimmt Chat-Befehle per WebSocket an, startet ein CLI, streamt dessen Ausgabe zurück |
| Backend-Alias | Name eines CLI in der Bridge: `claude`, `opencode`, `agy` |
| Auto-Routing | Backend-Wahl `auto`: Architektur-Stichwörter oder > 300 Zeichen → `claude`, sonst `opencode` |
| Agent-Token | Geheimnis für `/agent`: `WERKSTATT_TOKEN` oder `<UserConfigDir>/werkstatt/agent.token` (0600, 64 Hex-Zeichen); `loadToken` legt es an, `ReadToken` liest es; die Seite holt es über `GET /api/agent-token` |
| Zielstruktur | Geplante Aufteilung in Module Canvas, Reimarchiv, Modellverwaltung, Monitoring (§1) |
| Snapshot | Größe + Änderungszeit aller Repo-Dateien vor einem Lauf; Differenz = gemeldete Änderungen |
| Chat-Panel | Zustand `open`, `collapsed`, `max`, `w`, `h` in `localStorage` (`einsilber-chat-ui`); Griff oben links, da unten rechts verankert |
| Live-Reload | Air (Go, Prozessneustart) und Browser-Sync (Web, Seiten-Reload/CSS-Injektion) |
| Fragmentierung | Logik verteilt auf unnötig viele Dateien oder doppelte Symbole |
| Lesesperre (`DOCS_READ_BLOCK`) | Verbot für Agenten, Inhalte unter `docs/` zu lesen (§3) |
| Sitzung | Arbeitseinheit von ca. 2 h nach `session_guide.md`: Plan (Teil A, Nutzer), Leitfaden (Teil B, Agent), Rückmeldung |
| Phase | Abschnitt einer Sitzung (0 Start, 1 Altlast, 2 Kern, 3 Anbindung, 4 Abschluss) mit Zeit- und Größenlimit |
| Aufgabengröße | `S` (≤ 10 min), `M` (≤ 30 min), `L` (verboten, wird zerlegt) |
| Eingabenbudget | Feste Zahl von Nutzer-Eingaben pro Sitzung mit festem Ergebnis je Eingabe (`session_guide.md`) |
| Kurzschritt | Eine Zeile: Aktion → Prüfkriterium → Reaktion bei Fehlschlag |
| Zustandsprüfung | Pflichtprüfung vor jeder Code-Generierung (`prime_directive.md` §9) |
| Bestand | Die drei Tabellen in `data/`: InventoryItem (Wort), LyricProject (Text + `inventory_item_ids`), KanbanTask (Aufgabe + `lyric_project_id`) |
| Kanban-Status | `backlog` (Standard), `in_progress`, `done` |
| Atomares Schreiben | Temp-Datei im selben Ordner, `Sync`, `os.Rename` über die alte Datei; nie halb geschriebene Daten |
| `next_id` | Zähler je Tabelle; gelöschte IDs werden nie neu vergeben |
| Kumulativer Fluss | Kanban-Diagramm: je Zeitpunkt die Zahl der Aufgaben in Fertig / In Arbeit / Backlog als gestapelte Flächen, aus `created_at`, `started_at`, `done_at` |
| Durchlaufzeit | Mittel von `done_at − started_at` über alle fertigen Aufgaben |
| Dashboard | Tab Status (erster Tab): Kacheln, Diagramme (Testabdeckung gestapelt, Speicher als glatte Linie, Kanban als kumulativer Fluss) und Tabellen (Tests, letzte Anfragen) aus `GET /api/health` + Bestand-Listen |
| Tab | Bereich der Oberfläche (`status`, `canvas`), umgeschaltet über `body[data-view]`; gespeichert in `einsilber-view` |
| Fehlerprotokoll | `data/errors.jsonl`, Zeile = `errlog.Entry` (time, source `web`/`agent`, method, path, status, error, panic, context, payload ≤ 4 KiB, output, stack, snapshot); web: nur 5xx und Absturz, 4xx nie; agent: Lauf `failed` (Bundle, Start, Exit ≠ 0) und Absturz, abgelehnte Eingaben nie |
| Session-Snapshot | Laufzeitzustand des schreibenden Prozesses beim Fehler: `uptime_s`, `goroutines`, `heap_bytes`, `recent` (Ringpuffer) |
| Ringpuffer (`recent`) | `errlog.Ring`, je Prozess die letzten 32 Ereignisse (`what`, `result`, `ms`): web = Anfragen, agent = Läufe und `read`; feste Speichergröße |
| Context-Carrier | web: `errorNote` im Request-Kontext (Ursache + Stack der Fehlerstelle); agent: `runState` je Lauf (Backend, letzte 20 Ausgabezeilen) |
| KANON-Positionsmodell | Aus LYKOS68/ZTI2 `Main.go`, englisch: Layer `Object` (State, Transformation, Information, SyncPoint), `Operator` (Alpha identify, Bravo generate, Charlie validate, Delta integrate), `Zoom` (Position 0–3, Beschriftung offen) |
| Address (`Addr`) | 1 Byte `Object<<4 \| Operator<<2 \| Zoom`, 0x00–0x3f; Feld `address` an InventoryItem und LyricProject; ordnet ein, die ID bleibt die Identität |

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
| 2026-11-28 | `store.go`: Datenebene Bestand (InventoryItem, LyricProject, KanbanTask), generische `table[T]` mit list/get/create/update/remove, Mutex, atomares Schreiben nach `data/`; noch keine Routen |
| 2026-11-28 | Dashboard: Testabdeckung als gestapelte Balken (abgedeckt/nicht abgedeckt), Speicher als monotone Kurve (`smoothTo`), Kanban als kumulativer Fluss + Ø Durchlaufzeit; `KanbanTask` + `created_at`/`started_at`/`done_at` (server-gesetzt, `stampTask`, `table.stamp`); Raster mit breiten Zeitreihen-Karten; Store-Zustand eingefroren |
| 2026-11-28 | Dashboard: Tab Status (erster Tab) + Canvas; `GET /api/health`, `go run . coverage` → `data/coverage.json`; `createStore`, `drawChart`, `updateRows` in `web/app.js` (Canvas 2D, keine Bibliothek); `writeAtomic` aus `table.save` gelöst; `frontend_standards.md` erlaubt Dashboard-Zeichnen in `app.js` |
| 2026-11-28 | Package `errlog` (gemeinsam für serve und agent); Agent-Bridge schreibt fehlgeschlagene Läufe und Abstürze mit Prompt, Ausgabe-Ende, Kontext und Snapshot; Panic im Lauf beendet die Bridge nicht mehr; `read` liefert Ergebnis für den Ring |
| 2026-11-28 | Fehlerprotokoll `data/errors.jsonl` (`.gitignore`): `withErrorLog` um den Router, Panic → JSON 500, Stack per `runtime.Callers` an der Fehlerstelle, Payload, Session-Snapshot mit Ringpuffer; `writeStoreError(w, r, err)` |
| 2026-11-28 | Bestand-API: 15 Routen (`/api/inventory`, `/api/lyrics`, `/api/tasks`; GET, POST 201, PUT, DELETE 204) in `api.go`, Router in `newMux()`, `api_test.go`, `web/api.js` `crud`; Fallback „method not allowed“; Startbefehl `go run .` |
| 2026-11-28 | `store.go`: `table.dir` (Tests im Temp-Ordner), `next_id` wird beim Laden gegen die höchste ID repariert, Edge Cases im Code dokumentiert; `store_test.go` mit 11 Tests |
| 2026-11-28 | `store.go`: KANON-Positionsmodell aus LYKOS68/ZTI2 englisch übernommen (`Object`, `Operator`, `Zoom`, `Address`, `Addr`), Feld `address` an InventoryItem und LyricProject, `filter`, `sync.RWMutex` |
| 2026-11-28 | `PROTOKOLL.md` aus dem Root nach `go_expert/references/` verschoben, Ladeschritt 5b; `manager.csv` im Root angelegt |
| 2026-11-28 | Slot-System in `web/canvas.js`: Slot-Schlüssel mit optionalem Index, dynamische Anker pro Fensterseite, mehrere Kanten pro Seite; Ladelogik an `opencode.json` angeglichen |

## 6. Komponentenstatus

| Komponente | Datei | Status | Geprüft |
|---|---|---|---|
| Generator + Sortierung | `main.go`, `sorting_algorithm.go` | fertig | 2 Läufe identisch |
| Wortarten | `main.go` (`markClass`, `classify`) | fertig, heuristisch | Verteilung per API |
| REST-API | `main.go` (`newMux`, `serve`) | fertig | curl |
| Dashboard | `web/app.js`, `web/index.html`, `web/style.css`, `api.go` (`handleHealth`), `main.go` (`runCoverage`) | fertig | `go test` (TestHealth); Headless-Browser Desktop hell + Handy dunkel: Daten geladen, Tab-Wechsel behält Zoom, Reload behält Tab, kein Konsolenfehler, kein Querscrollen |
| Fehlerprotokoll | `errlog/errlog.go`, `api.go` (`withErrorLog`), `devagent.go` (`logRun`) | fertig für serve und agent | `go test ./...`: TestErrorLog, errlog (2 Prozesse × 300 Zeilen ohne Vermischung), TestRunErrorsLogged (echter WebSocket) |
| Bestand-API | `api.go`, `web/api.js` | fertig, ohne UI | `go test` (TestAPI, 25 Anfragen über httptest); curl gegen `go run . serve`: 24/24 Statuscodes, `Location`, alte Routen unverändert |
| Kanten-Logik, Anker, Slots, Linienstile | `web/canvas.js`, `web/index.html`, `web/style.css` | fertig, Slots ohne Browsercheck | `node --check`; Headless-Browser für Alt-Kanten: verbinden, lösen, umhängen, Reload |
| Wortart-Filter, Statusanzeigen | `web/app.js` | fertig | Headless-Browser |
| Agent-Chat | `web/app.js`, `web/api.js` | fertig | Headless-Browser (Pixel 7): ohne Link, Reload mit leerem Speicher, fremde Seite liest Token nicht |
| Chat-Panel (einklappen, maximieren, Größe) | `web/app.js`, `web/style.css` | fertig | Desktop + Touch, Zustand nach Reload |
| Agent-Bridge | `devagent/devagent.go` | fertig | claude, opencode, agy; Origin-Sperre 403; Token: ohne/falsch 403, richtig 101 (curl); `/lies` + `docs/`-Sperre |
| Live-Reload | `.air.toml`, Browser-Sync | fertig | Air-Neustart bei `*.go`, CSS-Injektion |
| Bestand (Datenebene) | `store.go`, `store_test.go` | fertig, ohne Routen | `go test`: 11/11 pass; vorher Scratchpad-Lauf: CRUD, Statusprüfung, `next_id` nach Löschen, 50 parallele `create` → 51 eindeutige IDs; `Addr(State, Bravo, 0)` = 0x04, alle 64 Adressen hin und zurück, 0x40 abgelehnt |
| Sitzungsfortsetzung | `devagent` | nur `claude` (`--session-id`/`--resume`) | – |
