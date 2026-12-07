$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

$ExeName      = 'LYKOS-OS.exe'
$LinkName     = 'LYKOS-OS.lnk'
$IconPath     = Join-Path $PSScriptRoot 'web\wolf.ico'
$GitIgnore    = Join-Path $PSScriptRoot '.gitignore'
$DataIgnore   = 'data/'
$SqliteModule = 'modernc.org/sqlite@latest'
$WebviewModule = 'github.com/jchv/go-webview2@latest'

if (-not (Get-Command go -ErrorAction SilentlyContinue)) { throw 'Go fehlt: https://go.dev/dl/ installieren, Terminal neu starten.' }

go get $SqliteModule
if ($LASTEXITCODE -ne 0) { throw 'go get sqlite fehlgeschlagen (Internet?)' }
go get $WebviewModule
if ($LASTEXITCODE -ne 0) { throw 'go get webview2 fehlgeschlagen (Internet?)' }
go mod tidy
if ($LASTEXITCODE -ne 0) { throw 'go mod tidy fehlgeschlagen' }
go vet ./...
if ($LASTEXITCODE -ne 0) { throw 'go vet meldet Fehler' }
go test .
if ($LASTEXITCODE -ne 0) { throw 'Kernel-Tests fehlgeschlagen: nicht bauen' }
go build -ldflags '-H=windowsgui -s -w' -o $ExeName .
if ($LASTEXITCODE -ne 0) { throw 'go build fehlgeschlagen' }

$hasIgnore = (Test-Path $GitIgnore) -and (Select-String -Path $GitIgnore -Pattern "^$DataIgnore$" -Quiet)
if (-not $hasIgnore) { Add-Content -Path $GitIgnore -Value $DataIgnore; Write-Host ".gitignore: $DataIgnore ergaenzt" }

$desktop  = [Environment]::GetFolderPath('Desktop')
$shell    = New-Object -ComObject WScript.Shell
$shortcut = $shell.CreateShortcut((Join-Path $desktop $LinkName))
$shortcut.TargetPath       = Join-Path $PSScriptRoot $ExeName
$shortcut.WorkingDirectory = $PSScriptRoot
$shortcut.IconLocation     = "$IconPath,0"
$shortcut.Save()

Write-Host "Fertig: $ExeName gebaut, Desktop-Icon $LinkName angelegt."
