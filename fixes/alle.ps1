<#
  Prüft alle Fixes (nur prüfen, ändert nichts) und ob jeder Fix im KATALOG.md steht.
  Aufruf: .\fixes\alle.ps1
#>
$ErrorActionPreference = 'Stop'
$katalog = Get-Content (Join-Path $PSScriptRoot 'KATALOG.md') -Raw
$fehler = 0
foreach ($ordner in Get-ChildItem $PSScriptRoot -Directory | Where-Object { -not $_.Name.StartsWith('_') }) {
  $fix = Join-Path $ordner.FullName 'fix.ps1'
  if (-not (Test-Path $fix)) { Write-Host "[$($ordner.Name)] fix.ps1 fehlt"; $fehler++; continue }
  if ($katalog -notmatch "(?m)^## $([regex]::Escape($ordner.Name))\s*$") {
    Write-Host "[$($ordner.Name)] FEHLT IM KATALOG.md: Befehl + wann/wofür (1-2 Sätze) eintragen"; $fehler++
  }
  Push-Location $ordner.FullName
  try { & powershell -NoProfile -ExecutionPolicy Bypass -File $fix -NurPruefen; if ($LASTEXITCODE) { $fehler++ } } finally { Pop-Location }
}
Write-Host "`nGESAMT: $(if ($fehler) { "$fehler Problem(e)" } else { 'alles OK' })"
if ($fehler) { exit 1 }

