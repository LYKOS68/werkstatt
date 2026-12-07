[CmdletBinding()]
param([Parameter(Mandatory = $true)][string]$ExePath)

# Task: link; Input: tested native EXE; State: new Desktop shortcut only;
# Effect: LYKOS-OS.lnk; Dependencies: Windows WScript.Shell;
# Verification: File.Move without replacement refuses an existing destination atomically.
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT') { throw 'Desktop-Verknüpfung benötigt Windows.' }
$Exe = (Resolve-Path -LiteralPath $ExePath -ErrorAction Stop).Path
if ([IO.Path]::GetFileName($Exe) -ne 'LYKOS-OS.exe') { throw 'Falsche EXE-Kennung; erwartet wird LYKOS-OS.exe.' }
if (-not (Test-Path -LiteralPath $Exe -PathType Leaf)) { throw 'EXE fehlt.' }
$Desktop = [Environment]::GetFolderPath('Desktop')
$Link = Join-Path $Desktop 'LYKOS-OS.lnk'
if (Test-Path -LiteralPath $Link) { throw 'LYKOS-OS.lnk existiert bereits. Abbruch ohne Überschreiben.' }
$Temporary = Join-Path $Desktop ('LYKOS-OS-' + [Guid]::NewGuid().ToString('N') + '.lnk')
try {
    $Shell = New-Object -ComObject WScript.Shell
    $Shortcut = $Shell.CreateShortcut($Temporary)
    $Shortcut.TargetPath = $Exe
    $Shortcut.WorkingDirectory = Split-Path -Parent $Exe
    $Shortcut.IconLocation = $Exe + ',0'
    $Shortcut.Description = 'LYKOS-OS · lokaler HAWKING-CORE'
    $Shortcut.Save()
    if ((Get-Item -LiteralPath $Temporary).Length -eq 0) { throw 'Verknüpfung wurde nicht gespeichert.' }
    # Same-folder move is atomic and the two-argument overload NEVER replaces an existing file.
    [IO.File]::Move($Temporary, $Link)
    Write-Host "Neue Desktop-Verknüpfung erstellt: $Link"
}
finally {
    # Only this invocation's uniquely named temporary file may be cleaned up.
    if (Test-Path -LiteralPath $Temporary) { Remove-Item -LiteralPath $Temporary -ErrorAction SilentlyContinue }
}
