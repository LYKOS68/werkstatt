# API / HAWKING v1
Wails IPC: window.go.main.Core. Kein HTTP-Port, kein REST/SSE im MVP (PH-09). Alle Fehler werden als Promise-Rejection angezeigt. Zustandsänderungen erst nach SQLite-Commit bestätigt.

| Name | Eingabe | Ausgabe |
|---|---|---|
| Snapshot | keine | State: system_id, session_id, data_path, theme, schema, starts, success, failures, uptime (Sekunden), events[], goals[], history[] |
| Signal | string, max 8192 UTF-8-Bytes | words:int, status:string, correlation_id:string, message:string |
| SetTheme | red/blue/green | void oder Fehler |
| Navigate | definierter Bereichsschlüssel | void oder Fehler |
| SetGoal | id:string, status:string, evidence:string | void oder Fehler |

Event JSON: id, timestamp (UTC RFC3339Nano), session_id, correlation_id, source, event_type, status, duration_ms (optional int), message. IDs zufällig; Fachberechnung countWords deterministisch; Zeit, ID und I/O bewusst getrennte Effekte. Keine Eingabetexte im Signaljournal. Fehlerpfad: received/result ERROR. Erfolg: received/validated/processed/result OK. Transaktion pro Operation. Filter sind rein visuelle Abfragen auf bestätigtem Snapshot; keine Mutation. Journalansicht max. 500 jüngste Ereignisse; Gesamtzähler über gesamte DB. Zeitdiagramm nur über angezeigten Ausschnitt. Laufzeit seit Core-Öffnung. Keine Live-Überwachung.

## Sechs-Punkte-Vertrag (Einheiten)
| Einheit/Aufgabe | Eingabe | Zustand | Wirkung | Abhängigkeit | Prüfung |
|---|---|---|---|---|---|
| openCore/öffnen | Pfad | DB schreiben | Core oder Fehler | SQLite/FS | TestPersistence |
| initialize/initialisieren | Core | Schema/Identität | Start-Ereignis atomar | SQLite | TestPersistence |
| appendEvent/protokollieren | Tx, Korrelation, Quelle, Typ, Status, Meldung, Dauer | Tx schreiben | Event oder Fehler | SQLite, Uhr, Zufall | TestPersistence |
| countWords/zählen | Text | keiner | Anzahl/Fehler | strings | TestCountWords |
| Signal/verarbeiten | Text | Ereignisse schreiben | Ergebnis, Commit | countWords, SQLite | TestPersistence, TestWriteFailure |
| SetTheme/speichern | Farbkennung | settings/events schreiben | Commit | SQLite | TestPersistence |
| Navigate/protokollieren | Bereich | events schreiben | Commit | SQLite | lokale UI-Abnahme |
| SetGoal/aktualisieren | ID, Status, Nachweis | goals/history/events schreiben | Commit | SQLite | TestPersistence |
| Snapshot/lesen | Core | DB lesen | State | SQLite/Uhr | TestPersistence |
| newID/erzeugen | keine | keiner | Zufalls-ID oder Fehler | crypto/rand | Ereigniszuordnung |
| stamp/datieren | keine | Uhr lesen | UTC-Text | time | Zeitformat-Abnahme |
| main/starten | AppData | Core öffnen | Desktopfenster | Wails | Windows-Abnahme |
