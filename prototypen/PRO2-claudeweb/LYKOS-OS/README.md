# LYKOS-OS · Werkstatt · OFFGRIDYT

Lokale Windows-Desktop-App. CORE „HAWKING“ in Go (reine Code-Logik, kein LLM), Cockpit als eingebettete HTML/CSS/JS-Oberfläche, Daten in SQLite.

## Voraussetzungen
- Go ≥ 1.24 (Build-Werkzeug) · Microsoft Edge (Laufzeit-Fenster, auf Windows 10/11 vorhanden)
- Internet nur einmalig für `go mod tidy` (modernc.org/sqlite, pure Go, kein CGO)

## Befehle
| Zweck | Befehl |
|---|---|
| Build + Tests | `powershell -ExecutionPolicy Bypass -File scripts\build.ps1` |
| Desktop-Verknüpfung | `powershell -ExecutionPolicy Bypass -File scripts\shortcut.ps1` |
| Dev ohne Fenster | `go run . -no-window -data .\lykos-data` → URL im Terminal öffnen |
| Nur CORE-Tests ohne Treiber | `go test -tags nosqlite ./...` |

## Struktur
```
Main.go            CORE §01–§10 (package main)
sqlite_driver.go   einzige externe Abhängigkeit (Build-Tag nosqlite)
main_test.go       CORE-/HTTP-Tests (In-Memory-Store)
sqlite_test.go     Persistenz-Tests (echtes SQLite)
web/               Cockpit (eingebettet via go:embed)
build/lykos.ico    Verknüpfungs-Icon
scripts/           build.ps1, shortcut.ps1
```
Dokumente: ARCHITEKTUR.md (Ereignisvertrag, Kennzahlen) · produktionsplan.md · Anleitung.md · UEBERGABE-CLI.md · TESTPROTOKOLL.md
