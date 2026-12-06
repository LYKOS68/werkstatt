# LYKOS-OS build: version check -> deps -> vet -> test -> build. Stops on first failure. Deletes nothing.
$ErrorActionPreference = "Stop"
Set-Location (Split-Path -Parent $PSScriptRoot)

$MinGo = [version]"1.24.0"
$goLine = (& go version) 2>$null
if (-not $goLine) { throw "Go nicht gefunden. Installieren: https://go.dev/dl/ (>= $MinGo)" }
$goVer = [version](($goLine -split " ")[2] -replace "^go", "" -replace "[^0-9.].*$", "")
if ($goVer -lt $MinGo) { throw "Go $goVer < $MinGo" }
Write-Host "[ok] $goLine"

go mod tidy;            if ($LASTEXITCODE) { throw "go mod tidy failed" }
go vet ./...;           if ($LASTEXITCODE) { throw "go vet failed" }
go test -count=1 ./...; if ($LASTEXITCODE) { throw "go test failed - kein Build" }

New-Item -ItemType Directory -Force -Path dist | Out-Null
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags "-H=windowsgui -s -w" -o dist\LYKOS-OS.exe .
if ($LASTEXITCODE -or -not (Test-Path dist\LYKOS-OS.exe)) { throw "build failed" }
Write-Host "[ok] dist\LYKOS-OS.exe gebaut"
