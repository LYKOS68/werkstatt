# MyOS → Go: Mechanik-Mapping und Refactoring-Referenz

Stand: 2026-11-28  
Quelle: MyOS-Mechaniken aus der bereitgestellten Vorlage; Zielintegration: `github.com/LYKOS68/werkstatt`.

## Geltungsbereich

Dieses Dokument trennt drei Ebenen:
- **MyOS-Muster:** aus der MyOS-Vorlage übernommene Architekturmechanik.
- **Go-Abbildung:** idiomatische Go-Konstrukte, die dieselbe Verantwortung ausdrücken.
- **Werkstatt-Bestand:** bereits vorhandene Implementierungen im Repository.

Es wird keine Behauptung aufgestellt, dass die Werkstatt bereits eine vollständige Fensterverwaltung oder ein Betriebssystem-Dispatch besitzt. Die Referenzimplementierung ist eine übertragbare Bibliotheksschicht für vergleichbare Zustands-, Ereignis- und Geometrieprobleme.

## 1. Mapping-Tabelle

| MyOS-Mechanik | Technischer Zweck | Idiomatisches Go-Konzept | Werkstatt-Bestand | Übertragungsentscheidung |
|---|---|---|---|---|
| Tabellengetriebener Dispatch (`DISPATCH`) | Nachrichtentyp auf zuständigen Handler abbilden | `map[Kind]Handler` oder indexiertes Handler-Slice; Handler-Signatur als Function Type | `devagent.session` nutzt `switch m.Type`; `backends` ist bereits eine tabellarische Registry | Explizite Registry wählen, wenn Typen dynamisch/erweiterbar sind; `switch` für kleine geschlossene Protokolle nicht pauschal ersetzen |
| Ready-Queue / Nachrichtenfluss | Arbeitseinheiten geordnet an Worker verteilen | Goroutine + typisierter Channel; bei synchronem Ownership alternativ Mutex-geschützte Queue | `session` startet `go c.run`; `sync.WaitGroup` koordiniert stdout/stderr | Channel nur für echte Übergabe/Backpressure; atomarer Busy-Guard bleibt für Ein-Auftrag-pro-Session |
| Ringpuffer-Logging | Letzte N Ereignisse begrenzt halten, alte Einträge überschreiben | Fester Slice-Ring + `sync.Mutex`; optional nicht-blockierender Event-Channel vor einem Logger-Goroutine | `conn.pipe` streamt Zeilen direkt via WebSocket; kein begrenztes Historienfenster belegt | Neue begrenzte Historie als eigenständige Komponente, kein Umbau des Live-Streams |
| Atomare Zustandssicherung | konsistenten Zustand lesen/ersetzen, ohne Teilsicht | `sync.RWMutex` für zusammengesetzte Daten; `sync/atomic` für einzelne Flags/Pointer | `running atomic.Bool`; `claudeSession sync.Mutex`; `conn.mu sync.Mutex` | `atomic` nur für einzelne skalare Zustände; Snapshot mit mehreren Feldern unter Mutex erstellen |
| Datei-Snapshot / Änderungsdetektion | Änderungen zwischen Vorher/Nachher bestimmen | unveränderlicher Snapshot-Wert + Map; sortierte Diffs | `snapshot()` sammelt Größe und ModTime, `report()` vergleicht Maps | Bestehende Mechanik beibehalten; für strengere Erkennung optional Content-Hash statt nur Größe/ModTime |
| Explizites Geometriemanagement | Rechtecke, Schnittmengen, Clamp und Hit-Test eindeutig ausdrücken | eigene Value Types (`Point`, `Rect`), pure Funktionen, Interfaces für Abfrage/Policy | Im Werkstatt-Repo kein entsprechender Geometriekern belegt | Neue Fachdomäne als pure Go-Komponente; keine GUI-Abhängigkeit |
| Z-Order / Hit-Test | oberstes passendes Objekt unter Koordinate finden | geordnete Slice + Rückwärtssuche; optional räumlicher Index nach Profiling | kein Fenster-Z-Order-System im Werkstatt-Code belegt | zunächst lineare, deterministische Suche; Index nur bei gemessenem Bedarf |
| Prozesskontext / Cancellation | laufende Operation begrenzen und abbrechen | `context.Context`, `exec.CommandContext`, Prozessgruppen | `devagent.run` verwendet Context und SIGKILL der Prozessgruppe | Vorhandene Mechanik ist bereits idiomatisch; nicht duplizieren |

## 2. Zuständigkeiten und Grenzen

- **Dispatch** entscheidet nur, welcher Handler eine Nachricht erhält. Validierung und Ausführung bleiben Aufgaben des Handlers.
- **Channel** transportiert Werte und signalisiert Ownership/Backpressure. Er ersetzt nicht automatisch einen Mutex für gemeinsam gelesene zusammengesetzte Zustände.
- **Mutex** schützt eine Invariante über mehrere Felder oder eine Datenstruktur. Lock-Dauer klein halten; keine unbekannten Callbacks unter Lock ausführen.
- **Atomic** schützt einzelne atomare Werte und Compare-and-Swap-Übergänge. Es macht mehrere unabhängige Felder nicht gemeinsam atomar.
- **Snapshot** ist eine konsistente Kopie, nicht bloß ein Pointer auf veränderliche Live-Daten.
- **Geometry** bleibt reine Berechnung: Koordinaten rein, Resultat raus; Rendering und UI gehören außerhalb des Geometriekerns.

## 3. Refactoring-Schritte für die Werkstatt

1. **Bestand sichern:** Vorhandene `session`-Nachrichten und `backends` als geschlossenes Protokoll behandeln. Kein Austausch des `switch` ohne konkreten Erweiterungsbedarf.
2. **Dispatch isolieren:** Wenn neue Nachrichtenarten hinzukommen, eine `HandlerRegistry` mit registriertem Handler und eindeutigem Fehler für unbekannte Typen einsetzen; Registry nach Initialisierung nicht mehr mutieren.
3. **Begrenzte Ereignishistorie ergänzen:** Ringpuffer als eigenständiger Typ mit fixer Kapazität, `Add`, `Snapshot` und `Len`. Live-Ausgabe bleibt direkt; Historie ist eine getrennte Abfrage.
4. **Snapshot-Invariante definieren:** Für Map/mehrfeldrige Zustände Snapshot-Kopie innerhalb eines `RLock` erzeugen. Danach Lock freigeben und erst dann sortieren/serialisieren.
5. **Geometrie als Value Types abbilden:** `Point` und `Rect` mit halb-offenen Grenzen [left,right) × [top,bottom); Operationen `Valid`, `Contains`, `Intersects`, `Intersection`, `Clamp`. Die Grenzkonvention muss einheitlich sein.
6. **Hit-Test deterministisch halten:** Geordnete Objekte von vorne nach hinten prüfen; erstes enthaltendes Objekt gewinnt. Räumliche Raster-/Indexstruktur erst nach Messung ergänzen.
7. **Verträge testen:** Tabellen-Dispatch für unbekannten Typ, Ringpuffer bei Wrap-around, Snapshot unter parallelen Schreibzugriffen, Geometrie an Randkoordinaten und leeren Rechtecken testen.
8. **Qualitätssicherung:** `gofmt`, `go vet ./...`, `go test ./...`, `go build ./...`; Race-Tests gezielt mit `go test -race ./...`.

## 4. Referenzimplementierung

Datei: `agent_protocols/go_expert/capabilities/myos_patterns.go`  
Package: `capabilities`  
Keine zusätzlichen Fremdpakete erforderlich.

Die Implementierung enthält vier wiederverwendbare Mechaniken:
- tabellengesteuerten, typisierten Dispatch,
- Mutex-geschützten begrenzten Ringpuffer,
- atomaren Austausch konsistenter Snapshots über `atomic.Pointer`,
- reine Rechteckoperationen mit expliziten halb-offenen Grenzen.

## 5. Integrationshinweise

- Bestehende `devagent.conn.send`-Synchronisierung bleibt bestehen: WebSocket-Schreibzugriffe werden bereits mit `sync.Mutex` serialisiert.
- Bestehendes `running atomic.Bool` bleibt ein einzelner atomarer Busy-Zustand.
- Bestehende `claudeSession` bleibt Mutex-geschützt, weil `id` und `started` eine gemeinsame Invariante bilden.
- Bestehendes `snapshot()`/`report()` bleibt bestehen; die neue Snapshot-Zelle demonstriert eine konsistente In-Memory-Zustandsveröffentlichung, nicht den Ersatz des Dateisystem-Scans.
- Keine Inhalte unter `docs/` werden für diese Integration gelesen oder verändert.

## 6. Nicht-Ziele

- Keine Umstellung des gesamten Werkstatt-Servers auf Goroutines/Channels: Go-HTTP-Server und Agent-Bridge verwenden bereits parallele Ausführung.
- Kein GUI-Framework, kein Renderer und keine Fensterverwaltung.
- Kein Ringpuffer für Prozess-stdout/stderr ohne ausdrückliche Produktanforderung.
- Keine Änderung an REST-Routen, JSON-Verträgen, Agent-Token oder CLI-Berechtigungen.

## 7. Zusätzliche MyOS-Vorlagenmuster: Build, Log und Profiler

Die gelieferten MyOS-Dateien enthalten **keine Python-Dateien**. Das Makefile referenziert optionale Skripte unter `tools/` (unter anderem `myos_build_id.py`, `sdk_app_hygiene.py`, `riscv64_sdk_abi.py`), die im ZIP nicht enthalten sind. Deren Innenlogik wird daher nicht rekonstruiert oder kopiert. Übertragbar sind nur die sichtbaren Aufrufverträge und die umgebenden Mechanismen.

| Quellmuster | Beobachtbares Verhalten im MyOS-Archiv | Werkstatt-Übertragung |
|---|---|---|
| Build-ID-Fallback | `MYOS_BUILD_LABEL` ruft `tools/myos_build_id.py --root . --print-label` auf, wenn vorhanden; sonst `v1256-source-only` | Git-SHA + Go-Version + Buildzeit als Build-Metadaten; fallback auf Versions-/SHA-Wert |
| Opt-in Gates | `MYOS_ENABLE_GATES`, `MYOS_ENABLE_SMOKE`, `MYOS_ENABLE_CONFORMANCE`, `MYOS_ENABLE_VERIFICATION` sind standardmäßig 0 | CI prüft immer Format, Vet, Build und Tests; teurere Zusatzgates als explizite Jobs/Workflow-Inputs |
| Missing-tool failure | Gate meldet `ERROR: missing ...` und beendet mit Exitcode 2, wenn Gate aktiv, Pflichtskript aber fehlt | Fehlende konfigurierte Pipeline-Komponente als Buildfehler behandeln; nicht still überspringen |
| Status-Transparenz | `optional-status` druckt Pfade, Präsenz und aktivierte Gates | Pipeline-Preflight gibt strukturierte Key-Value-Zeilen und eine abschließende Statuszusammenfassung aus |
| Launcher-Vertrag | `run.sh` nutzt `set -euo pipefail`, unterstützt `--rebuild`, `--no-build`, `--build-only`, `--sdk-selftest`, `--smoke` | Go-Task-Kommandos mit Fail-fast-Semantik; dieselben Ziele lokal und in CI |
| Ressourcenparallelität | `nproc_safe` priorisiert `nproc`, danach `getconf`, sonst Fallback 4 | Go-Test/build parallelism nur über explizite CI-/CLI-Einstellung, nie blind unbounded |
| Passive Feature-Auditlogs | `gpu_features_log.c` schreibt timestamp-/PID-individuelle Logdatei und aktualisiert zusätzlich `gpu_features_latest.log` | Go-Logger mit Run-ID, UTC-Zeit, Level, Component, Event, Key-Value-Feldern und optionalem latest pointer |
| Log-Verzeichnis-Fallback | `MYOS_LOG_DIR`, Default `logs`, bei Fehler `/tmp/myos_logs` | konfigurierbares Logziel; im CI stdout/stderr als Primärziel, Datei nur zusätzlich |
| Zusammenfassende Auditfelder | Schlüsselpräfixe `summary.*`, `fatal.*`, plus `system.*`, `process.*`, `drm.*`, `egl.*`, `gl.*` | Namespaced Logfelder und abschließendes Pipeline Summary mit pass/fail |
| Profiling | `_FRAME_PROFILER_AUDIT` sammelt Total/Average/Max/Last-Zeiten, Zähler und Prozentwerte | Go-Timer/Histogramme oder strukturierte Duration-Felder; EWMA nur bei konkretem Bedarf |
| EWMA | `(old*7 + sample)/8` für laufende Durchschnittswerte | optional geglättete Laufzeitindikatoren; Rohwerte und Maxima nicht verlieren |
| HUD/Log-Darstellung | getrennte Formatierer `_FrameProfilerFormatHud` und `_FrameProfilerFormatLog` | internes Telemetriemodell getrennt von Ausgabeformaten; JSON-Log und Markdown-Bericht aus gleichen Daten |
| Dokumentationsautomation | In der ZIP wurde kein Markdown-Generator-Python-Skript gefunden | Markdown-Summary aus dem lokalen Pipeline-Run wird als eigener Bericht erzeugt; CI schreibt zusätzlich GitHub Step Summary aus Build-Metadaten; nicht behaupten, dieses Muster aus nicht enthaltenen Skripten extrahiert zu haben |

### Pipeline-Ziel für Werkstatt

1. **Preflight:** Go-Version, Git-SHA, Branch und verfügbare Tools erfassen; Pflicht-Tool fehlt → klarer Fehler.
2. **Build:** `gofmt`, `go vet ./...`, `go test ./...`, `go build ./...` in fester Reihenfolge.
3. **Erweiterte Gates:** `go test -race ./...` sowie optionale Benchmark-/Coverage-Jobs getrennt schalten.
4. **Build-Metadaten:** einen Build-Info-Wert zur Compile-Zeit setzen und als CI-Artefakt/Release-Metadatum speichern.
5. **Log-Schema:** eine Zeile pro Ereignis, als maschinenlesbares JSONL im Go-Logger; der lokale Shell-Runner schreibt bewusst dependency-freie Key-Value-Zeilen; Pflichtfelder `time`, `level`, `run_id`, `component`, `event`, `message`; Fehler zusätzlich mit `error`.
6. **Run-Summary:** Build-ID, Commit, Dauer pro Schritt, Ergebnis, Testanzahl und Artefaktpfade aggregieren.
7. **Markdown-Bericht:** aus derselben maschinenlesbaren Run-Summary generieren; keine zweite unabhängige Datenquelle.
8. **Archivierung:** CI-Artefakte nach Run-ID ablegen; keine dauerhafte Abhängigkeit von einem überschreibbaren `latest`-Log.

### Operative Extraktionsregel für weitere MyOS-Werkzeuge

- Zuerst ZIP-Dateiliste nach `*.py`, `*.sh`, `Makefile`, `*.mk`, `*.yml`, `*.yaml`, `*.md` durchsuchen.
- Nur tatsächlich vorhandene Dateien lesen.
- In Makefile-Befehle referenzierte, aber fehlende Skripte als **nicht enthalten** markieren.
- Daten-/Produktdateien aus MyOS nicht kopieren; nur Build-Verträge, Log-Schema-Prinzipien, Messmethoden und Dokumentationsmechaniken abstrakt nachbilden.

### Umgesetzte Werkstatt-Dateien

- `agent_protocols/go_expert/capabilities/myos_patterns.go`: `Dispatcher`, `EventRing`, `SnapshotCell`, `SnapshotStore`, `Point`, `Rect`, `BuildInfo`, `Logger`, `LogRecord`, `JSONLogger`.
- `agent_protocols/go_expert/capabilities/myos_patterns_test.go`: Dispatch-Fehler, Ring-Wrap-around, parallele Snapshot-Updates, halboffene Geometrie, Clamp und JSON-Logrecord.
- `scripts/pipeline.sh`: lokale Modi `--quick`, `--full`, `--build-only`; protokolliert Lauf, Prüfschritte, Zeiten und Markdown-Zusammenfassung.
- `.github/workflows/go-ci.yml`: PR-/Push-/manueller Workflow mit gofmt, vet, Race-Tests, Build und GitHub Step Summary.

Die Umsetzung ist additiv und wird nicht automatisch in die Agent-Bridge oder HTTP-Laufzeitpfade eingebunden.
