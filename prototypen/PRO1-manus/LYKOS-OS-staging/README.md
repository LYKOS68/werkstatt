# LYKOS-OS LOCAL MVP

Kleines Windows-Desktop-Staging-Paket für **LYKOS-OS / HAWKING**. Der Core bleibt zunächst vollständig in `Main.go` (`package main`). Die Oberfläche ist offline eingebettet und spricht ausschließlich die gebundenen Go-Methoden an. Persistenz: lokale SQLite-Datei im Benutzer-Konfigurationspfad, nicht im Frontend.

## Voraussetzungen

Windows 10/11, Go 1.23+, Wails CLI v2.10.x, WebView2 Runtime. Die Sandbox hat Wails/Windows nicht ausgeführt. Deshalb gilt: **Windows-Build/-Start lokal noch zu prüfen**.

## Lokaler Build

```powershell
cd C:\Users\RPC\Documents\GitHub\LYKOS-OS
wails doctor
go mod download
wails build -clean -platform windows/amd64
```

Die EXE liegt danach unter `build\bin\LYKOS-OS.exe`. Laufzeitdaten liegen typischerweise unter `%AppData%\LYKOS-OS\lykos.sqlite`; der Cockpit-Kopf zeigt den tatsächlich verwendeten Pfad an.

## Tests

```powershell
go test ./...
go vet ./...
```

`Main.go` enthält Identität, Laufzeit, Ereignisse, SQLite-Schema, Core-Operation, Audit-/Metrikabfrage und Wails-Bindings. `main_test.go` ist ausschließlich der Testnachweis. Die Frontend-JavaScript-Datei ist keine Fachwahrheit.

## Enthalten

- Process-Start einmal pro Prozessstart und dauerhaftes Ereignisprotokoll.
- Signalweg: Eingang → Validierung → regelbasierte Wortzählung → Ergebnis/Fehler, gemeinsame Korrelations-ID.
- Fünf Cockpit-Zwecke: Signalfluss, Ereignisse, Änderungen/Checks, Nutzung, Soll↔Ist.
- Rot → Blau → Grün, lokal gespeichert.
- PH-01 bis PH-08 sichtbar und als nicht implementiert markiert.
- Keine Cloud, Telemetrie, LLM-Aufrufe, freien Shell-Befehle oder erfundene Live-Werte.
