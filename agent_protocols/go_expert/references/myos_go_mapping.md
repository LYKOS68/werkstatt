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
