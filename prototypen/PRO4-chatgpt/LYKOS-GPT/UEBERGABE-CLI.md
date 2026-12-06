# Lokaler CLI-Auftrag
Zielrepo: C:\Users\RPC\Documents\GitHub\LYKOS-OS. Entpacke ZIP in einen neuen, separat benannten Staging-Ordner außerhalb des Repos. Prüfe README, API.md, Anleitung.md, produktionsplan.md und TESTPROTOKOLL.md. Prüfe vorhandenes Repo nur lesend (tree /f, git status). KEINE bestehende Datei oder Verknüpfung überschreiben. KEINE Löschungen, Commits, Pushes.

Baue zuerst ausschließlich im Staging-Ordner: Go 1.24.13, WebView2 Runtime, Wails v2.10.2 prüfen; go mod tidy; go test ./...; wails doctor; wails build -platform windows/amd64. Fehler gezielt beheben, keine Frameworks einführen. Starte EXE mit isoliertem Test-AppData (vorher vorhandene produktive Daten sichern bzw. nicht berühren). Prüfe Signal erfolgreich/ungültig, Neustart, Theme, Ziele, Fehler, alle 14 Ansichten, Mehrfachstart, DPI. Dokumentiere echte Resultate. Erst nach bestandener Abnahme Konflikt-/Merge-Liste erstellen; keine automatische Übernahme ins Repo. Nach Freigabe EXE an eindeutigen, neuen stabilen Ort kopieren und Desktop-Link nur erstellen, wenn Name frei ist.

```powershell
$exe = (Resolve-Path '.\build\bin\LYKOS-GPT.exe').Path
$desktop = [Environment]::GetFolderPath('DesktopDirectory')
$link = Join-Path $desktop 'LYKOS-GPT.lnk'
if (Test-Path -LiteralPath $link) { throw 'Verknüpfung existiert; nicht überschreiben' }
if (!(Test-Path -LiteralPath $exe -PathType Leaf)) { throw 'EXE fehlt' }
# Nur nach erfolgreicher Abnahme und Ablage am endgültigen Pfad ausführen.
$shell = New-Object -ComObject WScript.Shell
$s = $shell.CreateShortcut($link)
$s.TargetPath = $exe
$s.WorkingDirectory = Split-Path $exe
$s.Description = 'LYKOS-GPT | Daten: %AppData%\LYKOS-GPT'
$s.Save()
```
