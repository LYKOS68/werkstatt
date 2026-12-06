# PRODUKTIONSPLAN · LYKOS-OS

GRAMMATIK: `ID | ZWECK | IST | SOLL | DATEIEN/SCHNITTSTELLEN | ABHÄNGIGKEITEN | AUFGABEN | NICHT-ZIELE | ABNAHME/TEST | STATUS`
STATUS ∈ {IMPLEMENTIERT+GETESTET(L)=Linux-Unit-Test · IMPLEMENTIERT · GEPLANT · LOKAL-OFFEN}
REGEL: Funktion → Nachweis → Notwendigkeit → Verantwortlichkeit → Auslagerung.

## BAUKETTE (.go-Dateien, chronologisch)
```
C-01 Genesis           LYKOS-OS/ Main.go [package main]
C-02 Verdichtung       Main.go §01 Identität §02 Laufzeit §03 Ereignisse §04 Persistenz §05 CORE
                               §06 Audit §07 Metriken §08 SOLL-IST §09 Schnittstellen §10 Instanz/Fenster
C-02a Treiber (IST)    sqlite_driver.go [main] ← einzige externe Abhängigkeit; Build-Tag nosqlite
C-03 nur bei Nachweis  internal/<verantwortung>/ … (z. B. storage bei 2. Backend, scan bei PH-01)
```
AUSLAGERUNGSTEST: Block gehört zum Hauptprozess-Lebenszyklus → bleibt in main. Block hat eigenes Datenmodell + eigene Tests + ≥1 zweiten Nutzer → `internal/<name>`. Dateigröße allein = KEIN Grund.

## IMPLEMENTIERT
| ID | ZWECK | IST | SOLL | DATEIEN | ABH. | AUFGABEN | NICHT-ZIELE | ABNAHME | STATUS |
|---|---|---|---|---|---|---|---|---|---|
| CORE-01 | Start+Identität | System-ID, Profil Roman/LYKOS, Schema v1, 1× app.start/Prozess | = | Main.go §01 §10 | SQLite | – | Kernel-Behauptung | TestHTTPSignalAndNoStartOnRefresh | GETESTET(L) |
| CORE-02 | Persistenz | SQLite WAL, quick_check, Schema-Guard, keine Überschreibung | = | Main.go §04, sqlite_test.go | modernc | – | Event-Sourcing-Framework | sqlite_test.go (3 Tests) | LOKAL-OFFEN |
| CORE-03 | Signalweg | Eingang→Validierung→Verarbeitung→Ergebnis/Fehler, 1 Korrelations-ID | = | Main.go §05, POST /api/signal | CORE-02 | – | Rekursion, Autonomie | TestSignalSuccessPath, TestSignalInvalidPathCountsOnce | GETESTET(L) |
| CORE-04 | Speicherfehler sichtbar | lastWriteErr → Status → Banner, HTTP 500 | = | §05 §09, app.js | – | – | stilles Retry | TestStorageFailureIsVisible | GETESTET(L) |
| UI-01 | Signalfluss | Diagramm aus /api/flow, PH-01/02 gestrichelt | = | app.js loadFlow | CORE-03 | – | erfundene Karte | Sichtprüfung Screenshot | IMPLEMENTIERT |
| UI-02 | Ereignisse | Tabelle + Filter Zeitraum/Status, max 200 | Paging | /api/events | CORE-02 | T-006 | – | Sichtprüfung | IMPLEMENTIERT |
| UI-04 | Nutzung | KPIs + Tagesdiagramm, Zeitzone sichtbar | = | /api/metrics/usage | CORE-03 | – | künstliche Historie | TestUsageMetrics | GETESTET(L) |
| UI-05 | SOLL↔IST | 8 Ziele (Set v1), Wechsel manuell markiert, Nachweis-Pflicht, Verlauf | automatisch geprüft via PH-02 | /api/goals, /api/goals/transition | CORE-02 | T-202 | Reife-% | TestGoalTransitions, TestSeedKeepsUserStatus | GETESTET(L) |
| UI-06 | Theme | ROT→BLAU→GRÜN, in CORE gespeichert | = | PUT /api/settings/theme | CORE-02 | – | 3 Designs | TestThemePersistsAndValidates | GETESTET(L) |
| SEC-01 | Lokale Absicherung | Host-Check, Token-Cookie, CSP, JSON-only | = | §09 | – | – | Mehrbenutzer | TestHTTPSecurityGuards | GETESTET(L) |

## NÄCHSTE TICKETS (Reihenfolge = Nutzen × Abhängigkeit)
| ID | ZWECK | IST | SOLL | DATEIEN | ABH. | AUFGABEN | NICHT-ZIELE | ABNAHME | STATUS |
|---|---|---|---|---|---|---|---|---|---|
| T-001 | Windows-Abnahme | nur Cross-Compile | EXE startet, Fenster, Verknüpfung | scripts/*.ps1 | – | build.ps1, shortcut.ps1, G-04 prüfen | Installer | Klick Desktop → Cockpit, Datenpfad sichtbar | LOKAL-OFFEN |
| T-002 | SQLite-Tests lokal | nie ausgeführt | grün | sqlite_test.go | T-001 | `go test ./...` | – | 3× PASS | LOKAL-OFFEN |
| T-003 | Wails-Hülle (optional) | Edge-App | WebView2 eingebettet | neu, nach Nachweis | T-001 | Version fixieren, Assets wiederverwenden | React/Node | gleiche Tests grün | GEPLANT |
| T-004 | Migrationen | v1 only | v1→v2 mit Backup | §04 | T-002 | Backup-Datei vor Migration, `schema_version`++ | Datenverlust | Migrationstest alt→neu | GEPLANT |
| T-005 | Ressourcenmessung | RAM/CPU/API-p95 nicht erfasst | Baseline | §07 | T-001 | runtime.MemStats, Request-Dauer pro Route | Schätzungen | Werte in Cockpit + Definition | GEPLANT |
| T-006 | Event-Paging + Aufbewahrung | Limit 200 | Paging, Archiv | §04 §09 | – | Cursor nach id | Löschung ohne Auftrag | Test >200 Events | GEPLANT |

## PLATZHALTER-STATIONEN (UI sichtbar, NICHT implementiert)
| ID | ZWECK | IST | SOLL | DATEIEN | ABH. | AUFGABEN | NICHT-ZIELE | ABNAHME | STATUS |
|---|---|---|---|---|---|---|---|---|---|
| PH-01 | Codezustand/Diffs | Platzhalter | Snapshot A/B eines gewählten Ordners, hinzugefügt/geändert/entfernt | neu: §11 oder internal/scan | T-002 | T-101 Snapshot (SHA-256, Größe, mtime) · T-102 Ausschlüsse .git/dist/node_modules/lykos-data/.env*, Symlinks nicht folgen · T-103 Diff + Ereignis `code.snapshot` | Zeilen-Diff, Schreibzeit-Messung, Schreibzugriff | Test-Ordner mit 1 add/1 mod/1 del → exakt 3 | GEPLANT |
| PH-02 | Check-Anbindung | Platzhalter | Test-/Buildlauf mit Zeit, Snapshot-ID, Exitcode, Kurzbefund | neu | PH-01 | T-201 feste Allowlist (`go test ./...`, `go vet ./...`), kein freier Befehl · T-202 Ergebnis als Prüfnachweis für SOLL↔IST | freie Shell, CLI-Beobachtung | Exitcode≠0 → CRITICAL-Ereignis | GEPLANT |
| PH-03 | Rap-Lab/Reimarchiv | Platzhalter | eigene Reime/Lyrics/Notizen; getrennt: universelle Sammlung mit Quelle+Rechte | neu Tabellen rhymes, sources | T-004 | T-301 Import Textdateien · T-302 Reimschlüssel (Endsilbe) · T-303 Tabelle eigen vs. universell | Scraping ohne Rechte | Suche „Brust“ → alle eigenen Treffer | GEPLANT |
| PH-04 | Bausteine/Generator | Platzhalter | Fragmente unabhängig speichern, regelbasiert kombinieren | neu | PH-03 | T-401 Line → Fragmente (manuelle Schnitte) · T-402 Kombination nach Reimschlüssel/Silben | LLM | gleiche Eingabe = gleiche Kombination (Seed) | GEPLANT |
| PH-05 | Prompt-Archiv/Grimoire | Platzhalter | Prompts, Vorlagen, Skills, Tags, Beziehungen | neu | T-004 | T-501 CRUD + Tags | KI-Kern | Export/Import verlustfrei | GEPLANT |
| PH-06 | Sessionprotokolle | Platzhalter | Sitzung, Entscheidungen, Befunde, nächste Schritte | neu | – | T-601 Formular + Liste, getrennt von events | Vermischung mit Laufzeitereignissen | Eintrag nach Neustart lesbar | GEPLANT |
| PH-07 | Automationen | Platzhalter | deterministische Abläufe (z. B. Hash→Diff→Bericht) | neu | PH-01, PH-02 | T-701 Ablauf = Liste fester Schritte · T-702 Trockenlauf-Pflicht | Löschen, Install, Publish, Git-Push | Trockenlauf = echter Lauf (Plan) | GEPLANT |
| PH-08 | Ziele/Produkte/Ressourcen | Platzhalter | Aufwand, Budget, Experimente, erhobene Einnahmen | neu | T-004 | T-801 Datenmodell + Erfassung | Einkommensversprechen | nur erhobene Werte angezeigt | GEPLANT |
