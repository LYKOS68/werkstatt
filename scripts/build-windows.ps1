[CmdletBinding()]
param(
    [string]$SourceRoot = (Split-Path -Parent $PSScriptRoot),
    [string]$StageParent = (Join-Path $env:LOCALAPPDATA 'LYKOS-Builds')
)

# Task: stage/build; Input: extracted source package; State: new isolated directory only;
# Effect: tested native EXE + build log; Dependencies: Windows x64, Go, WebView2;
# Verification: tests/build exit zero, native manual acceptance remains mandatory.
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
$AppName = 'LYKOS-OS'
$Repository = 'C:\Users\RPC\Documents\GitHub\LYKOS-OS'

function Assert-OutsideRepository([string]$Path) {
    $Full = [IO.Path]::GetFullPath($Path).TrimEnd('\', '/')
    $Repo = [IO.Path]::GetFullPath($Repository).TrimEnd('\', '/')
    if ($Full.Equals($Repo, [StringComparison]::OrdinalIgnoreCase) -or
        $Full.StartsWith($Repo + '\', [StringComparison]::OrdinalIgnoreCase)) {
        throw 'Der Bauordner muss außerhalb des Repositorys liegen (Quelle darf im Repo sein).'
    }
}

function Test-WebView2Runtime {
    $RuntimeID = '{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}'
    $Keys = @(
        "HKLM:\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\$RuntimeID",
        "HKLM:\SOFTWARE\Microsoft\EdgeUpdate\Clients\$RuntimeID",
        "HKCU:\Software\Microsoft\EdgeUpdate\Clients\$RuntimeID"
    )
    foreach ($Key in $Keys) {
        $Property = Get-ItemProperty -LiteralPath $Key -Name pv -ErrorAction SilentlyContinue
        if ($null -eq $Property) { continue }
        $Version = $null
        if ([Version]::TryParse([string]$Property.pv, [ref]$Version) -and $Version -gt [Version]'0.0.0.0') {
            return $true
        }
    }
    return $false
}

function Invoke-Go([string[]]$GoArguments) {
    & go @GoArguments
    if ($LASTEXITCODE -ne 0) { throw "Go-Schritt fehlgeschlagen (Exit $LASTEXITCODE): $($GoArguments -join ' ')" }
}

if ($env:OS -ne 'Windows_NT') { throw 'Dieses Skript benötigt Windows 11 x64.' }
if ($env:PROCESSOR_ARCHITECTURE -ne 'AMD64') { throw 'Bitte eine native 64-Bit-PowerShell auf Windows x64 verwenden.' }
if ($null -eq (Get-Command go -ErrorAction SilentlyContinue)) { throw 'Go fehlt. Go installieren; Node ist nicht erforderlich.' }
$SourceRoot = [IO.Path]::GetFullPath($SourceRoot)
$StageParent = [IO.Path]::GetFullPath($StageParent)
Assert-OutsideRepository $StageParent
foreach ($Required in @('Main.go', 'Main_test.go', 'explorer.go', 'internal', 'go.mod', 'go.sum', 'wails.json', 'frontend', 'scripts')) {
    if (-not (Test-Path -LiteralPath (Join-Path $SourceRoot $Required))) { throw "Quelldatei fehlt: $Required" }
}
if (-not (Test-WebView2Runtime)) {
    throw 'Die separate WebView2-Laufzeit fehlt. Kein Edge-Browser nötig. Offiziellen x64-Standalone-Installer manuell beziehen: https://developer.microsoft.com/microsoft-edge/webview2/ ; danach erneut bauen. Das Skript installiert nichts automatisch.'
}

$Unique = (Get-Date -Format 'yyyyMMdd-HHmmss') + '-' + ([Guid]::NewGuid().ToString('N').Substring(0, 8))
$Stage = Join-Path $StageParent ($AppName + '-' + $Unique)
Assert-OutsideRepository $Stage
if (Test-Path -LiteralPath $Stage) { throw 'Bauordner existiert bereits; Abbruch ohne Überschreiben.' }
New-Item -ItemType Directory -Path $Stage -ErrorAction Stop | Out-Null
# Copy an explicit package allowlist. Never copy an existing repository or build output.
$Items = @('Main.go', 'Main_test.go', 'explorer.go', 'explorer_test.go', 'internal', 'go.mod', 'go.sum', 'wails.json', '.gitignore',
    'frontend', 'scripts', 'API.md', 'Anleitung.md', 'produktionsplan.md', 'CLI-UEBERGABE.md',
    'LIESMICH.txt', 'TESTBERICHT.txt')
foreach ($Item in $Items) {
    $Source = Join-Path $SourceRoot $Item
    if (-not (Test-Path -LiteralPath $Source)) { continue }
    Copy-Item -LiteralPath $Source -Destination $Stage -Recurse -ErrorAction Stop
}
New-Item -ItemType Directory -Path (Join-Path $Stage 'build') -ErrorAction Stop | Out-Null
Copy-Item -LiteralPath (Join-Path $Stage 'frontend\assets\appicon.png') -Destination (Join-Path $Stage 'build\appicon.png')

$Saved = @{}
foreach ($Name in @('GOTOOLCHAIN', 'GOOS', 'GOARCH', 'CGO_ENABLED', 'APPDATA', 'GOBIN')) {
    $Saved[$Name] = [Environment]::GetEnvironmentVariable($Name, 'Process')
}
$TranscriptStarted = $false
Push-Location $Stage
try {
    Start-Transcript -LiteralPath (Join-Path $Stage 'windows-build.log') -NoClobber | Out-Null
    $TranscriptStarted = $true
    $env:GOTOOLCHAIN = 'go1.24.13'
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    # Wails binding generation executes main(); isolate BEFORE install/tests/build/first launch.
    $env:APPDATA = Join-Path $Stage 'TestAppData'
    $env:GOBIN = Join-Path $Stage 'tools'
    New-Item -ItemType Directory -Path $env:APPDATA, $env:GOBIN -ErrorAction Stop | Out-Null
    Write-Host "TESTDATEN ausschließlich unter: $env:APPDATA\LYKOS-OS"
    Write-Host 'Prüfe gepinnte Go-Toolchain und unveränderte Modulprüfsummen.'
    Invoke-Go -GoArguments @('version')
    Invoke-Go -GoArguments @('mod', 'verify')
    Write-Host 'Führe echte CORE-Tests auf Windows aus.'
    Invoke-Go -GoArguments @('test', '-count=1', './...')
    Invoke-Go -GoArguments @('vet', './...')
    Write-Host 'Baue natives Desktopfenster ohne Node und ohne Frontend-Build.'
    Invoke-Go -GoArguments @('install', 'github.com/wailsapp/wails/v2/cmd/wails@v2.12.0')
    $Wails = Join-Path $env:GOBIN 'wails.exe'
    & $Wails build -s -platform windows/amd64 -o ($AppName + '.exe')
    if ($LASTEXITCODE -ne 0) { throw "Wails-Build fehlgeschlagen (Exit $LASTEXITCODE)." }
    $Exe = Join-Path $Stage ('build\bin\' + $AppName + '.exe')
    if (-not (Test-Path -LiteralPath $Exe -PathType Leaf)) { throw 'Build meldete Erfolg, aber die EXE fehlt.' }
    Write-Host "EXE erstellt: $Exe"
    Write-Host 'Erster TESTSTART mit unverändert umgeleitetem APPDATA. Fenster nach der Prüfung schließen.'
    Write-Host 'Prüfen: einziges Cockpit, PLATZHALTER-Liste, Signal/Fehler, vier Farben, Codevergleich, SOLL/IST, Kette und Kopf-Export.'
    $FirstRun = Start-Process -FilePath $Exe -WorkingDirectory (Split-Path -Parent $Exe) -PassThru -Wait
    if ($FirstRun.ExitCode -ne 0) { throw "Erster Teststart meldet Exit $($FirstRun.ExitCode)." }
    Write-Host 'Produktive AppData wurden nicht verwendet. Testbefunde vor produktivem Start prüfen.'
    Write-Host 'Noch keine Desktop-Verknüpfung und keine Repository-Integration ausgeführt.'
    Write-Output $Exe
}
finally {
    if ($TranscriptStarted) { Stop-Transcript | Out-Null }
    Pop-Location
    foreach ($Name in $Saved.Keys) { [Environment]::SetEnvironmentVariable($Name, $Saved[$Name], 'Process') }
}
