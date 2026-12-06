# Legt Verknüpfung LYKOS-PERPLEX.lnk an, überschreibt nie.
$exe = Join-Path $PSScriptRoot "build\bin\LYKOS-PERPLEX.exe"
$lnk = Join-Path ([Environment]::GetFolderPath("Desktop")) "LYKOS-PERPLEX.lnk"
if (Test-Path $lnk) { Write-Host "Existiert bereits, nichts geändert."; exit 0 }
$s = (New-Object -ComObject WScript.Shell).CreateShortcut($lnk); $s.TargetPath = $exe; $s.Save()
