<#
  LYKOS-FIX: NAME          (Ordner kopieren, umbenennen, NAME/FEHLER/Prüfung/Fix ausfüllen)
  Fehler:  FEHLER in einem Satz.
  Aufruf:  .\fixes\NAME\fix.ps1 [-NurPruefen] [-Projekt ..\anderes-repo]   (im Repo-Root; Standard = Repo-Root)
  PFLICHT: Eintrag in fixes\KATALOG.md (Befehl + wann/wofür in 1–2 Sätzen).
#>
param([string]$Projekt = (Join-Path $PSScriptRoot '..\..'), [switch]$NurPruefen)
$ErrorActionPreference = 'Stop'
$FixName = Split-Path $PSScriptRoot -Leaf

function Test-Fehler([string]$root) {
  # TODO: $true zurückgeben, wenn der Fehler im Projekt steckt
  return $false
}

function Invoke-Reparatur([string]$root) {
  # TODO: Fehler beheben. Nie still überschreiben: vorher Sicherung *.vor-fix-<Zeit> anlegen.
}

function Invoke-Fix([string]$root) {
  Write-Host "`n[$FixName] $root"
  if (-not (Test-Path $root)) { Write-Host '  FEHLT: Ordner gibt es nicht'; return 0 }
  if (-not (Test-Fehler $root)) { Write-Host '  OK'; return 0 }
  Write-Host '  FEHLER GEFUNDEN'
  if ($NurPruefen) { return 1 }
  Invoke-Reparatur $root
  Write-Host '  GEFIXT'
  return 1
}

$gefunden = Invoke-Fix (Resolve-Path $Projekt).Path
Write-Host "`n[$FixName] fertig: $gefunden Projekt(e) mit Fehler"
if ($NurPruefen -and $gefunden) { exit 1 }
