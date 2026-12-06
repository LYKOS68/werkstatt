# TESTPROTOKOLL · 2026-12-06 · Umgebung: Linux, Go 1.24.7, ohne Netz

| Prüfung | Befehl / Methode | Ergebnis |
|---|---|---|
| Format | `gofmt -l .` | leer ✔ |
| Statische Prüfung | `go vet -tags nosqlite .` | ✔ |
| CORE + HTTP (13 Tests) | `go test -tags nosqlite -count=1 -v .` | 13 PASS ✔ |
| Windows-Cross-Compile | `GOOS=windows go build -tags nosqlite -ldflags -H=windowsgui` | ✔ (ohne SQLite-Treiber) |
| SQL-Syntax | Schema + alle Queries gegen SQLite 3.53 (Python) | ✔ |
| Cockpit-Rendering | Headless Chrome, In-Memory-CORE, Signal + Theme-Wechsel | ✔ keine JS-Fehler |

## Testliste (PASS)
- --- PASS: TestValidateSignal (0.00s)
- --- PASS: TestAnalyzeSignalDeterministic (0.00s)
- --- PASS: TestSignalSuccessPath (0.00s)
- --- PASS: TestSignalInvalidPathCountsOnce (0.00s)
- --- PASS: TestStorageFailureIsVisible (0.00s)
- --- PASS: TestUsageMetrics (0.00s)
- --- PASS: TestGoalTransitions (0.00s)
- --- PASS: TestSeedKeepsUserStatus (0.00s)
- --- PASS: TestThemePersistsAndValidates (0.00s)
- --- PASS: TestSanitizeDetailAndDataDir (0.00s)
- --- PASS: TestHTTPSecurityGuards (0.00s)
- --- PASS: TestHTTPSignalAndNoStartOnRefresh (0.00s)
- --- PASS: TestHTTPDegradedMode (0.00s)

## Abdeckung Pflichtprüfungen
| Anforderung | Test | Status |
|---|---|---|
| Erfolgreicher Signalweg | TestSignalSuccessPath, TestHTTPSignalAndNoStartOnRefresh | ✔ |
| Ungültiger Signalweg | TestValidateSignal, TestSignalInvalidPathCountsOnce | ✔ |
| Ereigniszuordnung (Korrelations-ID) | TestSignalSuccessPath | ✔ |
| Keine doppelte Vorgangszählung | TestSignalInvalidPathCountsOnce, TestUsageMetrics | ✔ |
| Speicherfehler sichtbar | TestStorageFailureIsVisible, TestHTTPDegradedMode | ✔ |
| Zielverlauf + Theme persistiert | TestGoalTransitions, TestSeedKeepsUserStatus, TestThemePersistsAndValidates | ✔ (In-Memory) |
| Neustart mit echter DB | sqlite_test.go: TestSQLiteRestartKeepsData | OFFEN – lokal |
| Defekte DB nicht überschreiben | sqlite_test.go: TestSQLiteDoesNotOverwriteGarbage | OFFEN – lokal |
| Neueres Schema abgelehnt | sqlite_test.go: TestSQLiteRejectsNewerSchema | OFFEN – lokal |
| Windows-Build/-Start, Fenster, Verknüpfung | UEBERGABE-CLI.md S6 | OFFEN – lokal |

Windows-Build/-Start lokal noch zu prüfen. Quellcodeprüfung ist kein Windows-Abnahmetest.
