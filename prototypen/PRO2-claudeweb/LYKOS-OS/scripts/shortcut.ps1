# Creates Desktop\LYKOS-OS.lnk -> dist\LYKOS-OS.exe with an explicit data path outside the repo.
param([string]$DataDir = (Join-Path ([Environment]::GetFolderPath("MyDocuments")) "LYKOS-OS-DATA"))
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$exe  = Join-Path $root "dist\LYKOS-OS.exe"
if (-not (Test-Path $exe)) { throw "Keine gebaute EXE: $exe - zuerst scripts\build.ps1" }

New-Item -ItemType Directory -Force -Path $DataDir | Out-Null
$lnkPath = Join-Path ([Environment]::GetFolderPath("Desktop")) "LYKOS-OS.lnk"
$lnk = (New-Object -ComObject WScript.Shell).CreateShortcut($lnkPath)
$lnk.TargetPath       = $exe
$lnk.Arguments        = "-data `"$DataDir`""
$lnk.WorkingDirectory = Split-Path -Parent $exe
$lnk.IconLocation     = (Join-Path $root "build\lykos.ico")
$lnk.Description      = "LYKOS-OS Cockpit (CORE HAWKING)"
$lnk.Save()
Write-Host "[ok] $lnkPath -> $exe"
Write-Host "[ok] Daten: $DataDir"
