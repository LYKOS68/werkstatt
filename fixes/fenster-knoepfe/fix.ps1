<#
  LYKOS-FIX: fenster-knoepfe
  Fehler:  Fenster in der Web-Oberfläche haben kein − / + (einklappen) und kein × (schließen).
  Fix:     kopiert fenster-knoepfe.js in den Web-Ordner und bindet es in index.html ein.

  Aufruf (im Repo-Root):
    .\fixes\fenster-knoepfe\fix.ps1                          dieses Repo prüfen und fixen
    .\fixes\fenster-knoepfe\fix.ps1 -NurPruefen              nur melden (Exit 1 = Fehler gefunden)
    .\fixes\fenster-knoepfe\fix.ps1 -Projekt ..\anderes-repo anderes Projekt
  Standard-Projekt = Repo-Root (zwei Ordner über diesem Skript), egal von wo gestartet (auch Code Runner).

  Regeln: überschreibt nie still. index.html wird vorher als index.html.vor-fix-<Zeit> gesichert.
  Go-Projekte mit //go:embed: danach neu bauen, sonst steckt die alte Oberfläche in der exe.
#>
param(
  [string]$Projekt = (Join-Path $PSScriptRoot '..\..'),
  [switch]$NurPruefen
)
$ErrorActionPreference = 'Stop'
$FixName   = 'fenster-knoepfe'
$Datei     = 'fenster-knoepfe.js'
$Quelle    = Join-Path $PSScriptRoot $Datei
$Marker    = @('fenster-knoepfe.js', 'win-ctls')   # eins davon im Web-Ordner = Fix schon da
$WebOrdner = @('web', 'frontend', 'public', 'static')

function Find-WebDir([string]$root) {
  foreach ($go in Get-ChildItem -Path $root -Filter *.go -File -ErrorAction SilentlyContinue) {
    $m = Select-String -Path $go.FullName -Pattern '^//go:embed\s+(\S+)' | Select-Object -First 1
    if ($m) {
      $dir = Join-Path $root ($m.Matches[0].Groups[1].Value.TrimEnd('/'))
      if (Test-Path (Join-Path $dir 'index.html')) { return $dir }
    }
  }
  foreach ($name in $WebOrdner) {
    $dir = Join-Path $root $name
    if (Test-Path (Join-Path $dir 'index.html')) { return $dir }
  }
  return $null
}

function Test-HasFix([string]$web) {
  $files = Get-ChildItem -Path $web -Include *.js, *.html -Recurse -File
  foreach ($m in $Marker) {
    if ($files | Select-String -SimpleMatch $m -Quiet) { return $true }
  }
  return $false
}

function Test-HasWindows([string]$web) {
  $files = Get-ChildItem -Path $web -Include *.js, *.html, *.css -Recurse -File
  return [bool]($files | Select-String -Pattern 'class="win\b|className\s*=\s*["'']win\b|\.win\b|"win"' -Quiet)
}

function Invoke-Fix([string]$root) {
  Write-Host "`n[$FixName] $root"
  if (-not (Test-Path $root)) { Write-Host '  FEHLT: Ordner gibt es nicht'; return 0 }
  $web = Find-WebDir $root
  if (-not $web) { Write-Host '  ÜBERSPRUNGEN: kein Web-Ordner mit index.html gefunden'; return 0 }
  Write-Host "  Web-Ordner: $web"
  if (-not (Test-HasWindows $web)) { Write-Host '  OK: keine Fenster (.win) in der Oberfläche'; return 0 }
  if (Test-HasFix $web) { Write-Host '  OK: Fenster haben schon − / + / ×'; return 0 }
  Write-Host '  FEHLER GEFUNDEN: Fenster ohne − / + / ×'
  if ($NurPruefen) { return 1 }

  $ziel = Join-Path $web $Datei
  if (Test-Path $ziel) { throw "  $ziel gibt es schon, wird nicht überschrieben" }
  Copy-Item $Quelle $ziel

  $index = Join-Path $web 'index.html'
  $html = [IO.File]::ReadAllText($index)
  $pos = $html.LastIndexOf('</body>', [StringComparison]::OrdinalIgnoreCase)
  if ($pos -lt 0) { throw '  index.html hat kein </body>' }
  $sicherung = "$index.vor-fix-$(Get-Date -Format 'yyyyMMdd-HHmmss')"
  Copy-Item $index $sicherung
  $tag = "<script src=`"$Datei`" data-fenster=`".win`"></script>`n"
  [IO.File]::WriteAllText($index, $html.Insert($pos, $tag), (New-Object Text.UTF8Encoding($false)))
  Write-Host "  GEFIXT: $Datei eingebunden (Sicherung: $(Split-Path $sicherung -Leaf))"
  if (Get-ChildItem -Path $root -Filter *.go -File | Select-String -Pattern '^//go:embed' -Quiet) {
    Write-Host '  HINWEIS: Go-Projekt mit eingebetteter Oberfläche -> jetzt neu bauen'
  }
  return 1
}

$gefunden = Invoke-Fix (Resolve-Path $Projekt).Path
Write-Host "`n[$FixName] fertig: $gefunden Projekt(e) mit Fehler$(if ($NurPruefen) { '' } else { ' (gefixt)' })"
if ($NurPruefen -and $gefunden) { exit 1 }
