# Übergabeauftrag für lokale CLI

Ziel: `C:\Users\RPC\Documents\GitHub\LYKOS-OS`.

```powershell
$staging = "C:\Pfad\zum\entpackten\LYKOS-OS-staging"
$target = "C:\Users\RPC\Documents\GitHub\LYKOS-OS"
cd $target
go version
wails doctor
git status --short
tree /f
```

`PRÜFE: bestehende Main.go, go.mod, frontend, build, Laufzeitdateien.`

`VERGLEICHE: Staging-Dateien einzeln; Konflikte nicht überschreiben; vorhandene Inhalte erhalten; insbesondere keine SQLite-Datei aus dem Staging kopieren.`

Nach manueller Integration:

```powershell
cd C:\Users\RPC\Documents\GitHub\LYKOS-OS
gofmt -w Main.go main_test.go
go mod tidy
go test ./...
go vet ./...
wails build -clean -platform windows/amd64
if (-not (Test-Path .\build\bin\LYKOS-OS.exe)) { throw "EXE fehlt" }
Start-Process .\build\bin\LYKOS-OS.exe
```

Erst nach erfolgreichem lokalen Start eine Desktopverknüpfung anlegen:

```powershell
$exe = (Resolve-Path .\build\bin\LYKOS-OS.exe).Path
$desktop = [Environment]::GetFolderPath('Desktop')
$ws = New-Object -ComObject WScript.Shell
$link = $ws.CreateShortcut((Join-Path $desktop 'LYKOS-OS.lnk'))
$link.TargetPath = $exe
$link.WorkingDirectory = (Split-Path $exe)
$link.Description = 'LYKOS-OS / HAWKING local cockpit'
$link.Save()
```

`ABNAHME: App startet aus Verknüpfung; Cockpit zeigt Datenpfad; gültiges Signal schreibt Ergebnis; leeres Signal zeigt Fehler; Theme bleibt nach Neustart; SQLite bleibt am Datenpfad.`

`OFFEN: Windows-Build/-Start lokal noch zu prüfen. Keine Git-Commits, keine Pushes, keine automatische Löschung.`
