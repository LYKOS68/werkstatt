# LYKOS-GPT / HAWKING
Quellcode-Genesis für Windows 10/11. Wails v2.10.2, Go 1.24.13, SQLite über modernc (kein CGO für SQLite), statisches HTML/CSS/JS. Microsoft Edge als Browser nicht erforderlich; Microsoft Edge WebView2 Runtime muss installiert sein. Build benötigt Go-Modulzugriff, Laufzeit ist lokal/offline.

## Windows (PowerShell, im separaten Staging-Verzeichnis)
```powershell
go version
go mod tidy
go test ./...
go install github.com/wailsapp/wails/v2/cmd/wails@v2.10.2
wails doctor
wails build -platform windows/amd64
```
Falls Wails nicht im PATH liegt: `(go env GOPATH)\bin\wails.exe` verwenden. Kein npm/Node. Ziel: build/bin/LYKOS-GPT.exe. Abhängigkeiten und Toolchain sind angegeben, go.sum wird erst lokal durch erfolgreichen Modulabruf erzeugt und geprüft. WebView2 Runtime bei Bedarf über offiziellen Microsoft-Installer installieren, nicht den Edge-Browser.

Daten: `%AppData%\LYKOS-GPT\system.sqlite` (os.UserConfigDir). Keine Laufzeitdaten im ZIP. Bestehende Daten nie löschen. Der SQLite-Schreibzugriff wird pro Core serialisiert und SQLite busy_timeout gesetzt; exklusiver Prozessstart und vollständige Mehrfachstart-Abnahme sind PH-10. Beim DB-Startfehler beendet sich der Prozess mit Fehlerlog; sichtbarer nativer Fehlerdialog noch offen. Browser-Tab ist keine implementierte Alternative; ggf. separat und nur als explizite Notlösung planen.

Design: aus gelieferten Bildern abgeleitete lokale Wolf-/Regentropfenmasken; unveränderte Geometrie, Farbtoken ROT/BLAU/GRÜN. Keine externe Schrift. UI-Abnahme auf Windows offen.
