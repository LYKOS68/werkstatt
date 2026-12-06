# ARCHITEKTUR · Ereignisvertrag · Kennzahlen

## SYSTEM
SYSTEM = LYKOS-OS.exe (austauschbar) + Datenverzeichnis (bleibend)
CORE = HAWKING · Code-Logik · kein LLM/KI-Aufruf
WIRT = Roman · ANKER = LYKOS (in `meta`-Tabelle, Profil ab Schema v1)

## LAUFZEIT
EXE → `127.0.0.1:<zufallsport>` (REST+SSE) → Edge `--app` Fenster (eigenes Profil im Datenverzeichnis)
FENSTER ZU → Edge-Prozess endet → CORE fährt herunter (`app.stop`)
KEIN EDGE → Standardbrowser; Beenden über Button BEENDEN
ZWEITSTART → `instance.json` + Statusprobe → vorhandene Instanz öffnet neues Fenster; kein zweiter CORE
ENTSCHEIDUNG: Edge-App-Fenster statt Wails. GRUND: keine weitere Go-Abhängigkeit, kein Wails-CLI/Node nötig, WebView2-Engine identisch, in dieser Umgebung baubar. WAILS = Ticket T-003 (optional).

## DATENPFAD (Priorität)
`-data <pfad>` > Env `LYKOS_DATA_DIR` > `<exe-ordner>\lykos-data`. Nie CWD. Cockpit zeigt Pfad.
Desktop-Verknüpfung setzt `-data %USERPROFILE%\Documents\LYKOS-OS-DATA` (außerhalb Repo + dist).
INHALT: `lykos.db` (+wal/shm) · `instance.json` (Port+Token, 0600) · `window-profile\` (Edge-Cache) · `lykos-fatal.log`

## SICHERHEIT
NUR 127.0.0.1 · Host-Header-Prüfung (DNS-Rebinding) · Start-Token pro Prozess (32 Byte) → HttpOnly SameSite=Strict Cookie
POST/PUT nur `application/json`, max 16 KiB, unbekannte Felder = 400 · CSP `'self'` · nosniff · no-referrer
KEINE Shell aus Frontend · exec nur fester Edge-Pfad mit festen Argumenten · Signalinhalt wird NIE protokolliert (nur Bytes)

## PERSISTENZ
SQLite (modernc.org/sqlite, pure Go, CGO=0) · WAL · busy_timeout 5000 · 1 Verbindung/Prozess
START: `quick_check` ≠ ok → DEGRADIERT (Cockpit zeigt Fehler, Datei bleibt unberührt)
SCHEMA: `meta.schema_version`; DB neuer als App → DEGRADIERT; Migrationen = Ticket T-004 (vorher Backup)
TABELLEN: meta · events · goals · goal_transitions · settings

## EREIGNISVERTRAG (einzige Schreibschnittstelle `Core.record`)
| Feld | Typ | Regel |
|---|---|---|
| id | int | autoincrement |
| ts_ms | int | Unix-ms UTC |
| session_id | text | pro Prozessstart |
| correlation_id | text | pro Vorgang |
| unit | text | APP·INPUT·VALIDATOR·PROCESSOR·SOLL-IST·SETTINGS |
| type | text | siehe unten |
| status | text | OK·WARNING·CRITICAL·UNKNOWN |
| duration_ms | real? | nur messbare Verarbeitung + app.start |
| detail | text | bereinigt, ≤240 Zeichen, kein Rohinhalt |

TYPEN: app.start · app.stop · signal.received · signal.validated · signal.rejected · signal.processed · signal.completed(TERMINAL) · signal.failed(TERMINAL) · goal.transition · settings.theme
VORGANG OK = received→validated→processed→completed · VORGANG FEHLER = received→rejected→failed
SPEICHERFEHLER = HTTP 500 + Banner; kein Ergebnis wird als Erfolg gezeigt.

## KENNZAHLEN
| Kennzahl | Definition | Quelle | Zeitraum | Grenzen |
|---|---|---|---|---|
| App-Starts | Anzahl `app.start` | events | 7/30/90 Tage, lokale Zeitzone, Tagesgrenze 00:00 | 1 pro Prozess, Refresh zählt nicht |
| Tests abgeschlossen | Anzahl `signal.completed` | events | wie oben | 1 pro Vorgang |
| Tests fehlgeschlagen | Anzahl `signal.failed` | events | wie oben | 1 pro Vorgang, nicht pro Logzeile |
| Letzte Startzeit | duration_ms des neuesten `app.start` | events | Zeitraum | Prozessstart→Listener bereit; Fenster nicht enthalten |
| Verarbeitung p95 | Nearest-Rank p95 über `signal.processed.duration_ms` | events | Zeitraum | nur Analysefunktion, nicht HTTP-Latenz |
| Prozesslaufzeit | jetzt − Prozessstart | Speicher | aktuell | nicht persistiert |
| Tag „·“ | Tag vor Systemerstellung | meta.created_ms | – | nicht erfasst ≠ 0 |
| RAM / CPU / API-p95 | – | – | – | NICHT ERFASST (Ticket T-005) |
