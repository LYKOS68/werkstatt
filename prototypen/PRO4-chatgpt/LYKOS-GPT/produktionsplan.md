# Produktionsplan · GENESIS-01
STATUS: QUELLCODE ERSTELLT ≠ GEPRÜFT. Keine automatische Ticketabarbeitung.

| ID | ZWECK | IST | SOLL / AUFGABE | DATEIEN / ABHÄNGIGKEIT | NICHT-ZIEL | ABNAHME | STATUS |
|---|---|---|---|---|---|---|---|
| S1 | Core/Persistenz | Main.go, Tests | Build und Tests ausführen | Main.go, Main_test.go, SQLite | kein Kernel | Persistenz, Fehler, Korrelation | lokal offen |
| S2 | Cockpit | 14 Ansichten | UI-Abnahme | frontend, Core | keine Fakedaten | Navigation, Theme | lokal offen |
| S3 | Planung | PH-Mapping | IDs prüfen | dieses Dokument | kein Ausbau ohne Auftrag | IDs identisch | erstellt |
| PH-01 | CODEZUSTAND / DIFFS | Gerüst | Projektpfad freigeben; Hash-Snapshots vergleichen; .git, Secrets, Builds, Daten, Symlinks ausschließen | Main.go/frontend; S1 | kein Zeilendiff/Schreibzeit | Fixtures add/change/remove | GEPLANT |
| PH-02 | CHECK-ANBINDUNG | Gerüst | Test-/Buildnachweise mit Codezustand, Zeit, Exitcode übernehmen | PH-01; Main.go/frontend | keine freie Shell | echte Erfolgs-/Fehlernachweise | GEPLANT |
| PH-03 | RAP-LAB / REIMARCHIV | Gerüst | eigene Reime/Lyrics/Notizen; universelle Sammlung getrennt mit Quellen/Rechten | S1; SQLite/frontend | kein ungeprüftes Scraping | CRUD, Suche, Provenienz | GEPLANT |
| PH-04 | BAUSTEINE / GENERATOR | Gerüst | Phrasen getrennt speichern, regelbasiert kombinieren | S1 | kein LLM | deterministische Fixtures | GEPLANT |
| PH-05 | PROMPT-ARCHIV / GRIMOIRE | Gerüst | Prompts, Skills, Tags, Beziehungen versionieren | S1 | kein KI-Kern | Versionen abrufen | GEPLANT |
| PH-06 | SESSIONPROTOKOLLE | Gerüst | Entscheidungen/Befunde/Nächste Schritte getrennt erfassen | S1 | kein Laufzeitlog-Ersatz | Sitzung wieder öffnen | GEPLANT |
| PH-07 | AUTOMATIONEN | Gerüst | begrenzte, freigegebene Abläufe | S1, PH-02 | keine autonomen destruktiven Aktionen | Freigabe und Fehlerabbruch | GEPLANT |
| PH-08 | ZIELE / PRODUKTE / RESSOURCEN | Gerüst | Aufwand, Budget, Ziele, Experimente erfassen | S1 | keine Einkommensversprechen | echte Datensätze | GEPLANT |
| PH-09 | REST/SSE | nicht vorhanden | Bedarf prüfen; nur bei autorisiertem externem Zugriff umsetzen | S1 | kein offener Port | Vertrag/Sicherheit/Integration | GEPLANT |
| PH-10 | Betriebsnachweise | nicht gemessen | Windows-Start, p95, RAM, CPU, Determinismus und Datenverlust messen; Mehrfachstart absichern | S1/S2 | keine erfundenen Messwerte | Messprotokoll | GEPLANT |

Zielwerte (nicht gemessen): Erfolg ≥99%, Determinismus 100%, Pflichtchecks 100%, Invariantenverletzung/Datenverlust 0, Start ≤2s, p95 ≤100ms, RAM ≤100MiB, CPU ≤1%. Reihenfolge: S1 → S2 → PH-10 → PH-01 → PH-02; weitere Stationen nur nach Nutzerauftrag.
