# ÜBERGABE · lokale CLI

ZIEL: Staging-Paket → bestehendes Repo `C:\Users\RPC\Documents\GitHub\LYKOS-OS` abgleichen → bauen → Desktop-Verknüpfung.
VERBOTEN: blind überschreiben · löschen · git commit/push · Dateien außerhalb Repo + Datenordner ändern.

## S1 STAGING
ZIP entpacken nach `C:\Users\RPC\Documents\GitHub\_staging\LYKOS-OS-mvp` (NICHT ins Repo).

## S2 ABGLEICH
```
cd C:\Users\RPC\Documents\GitHub\LYKOS-OS
git status
```
PRO DATEI im Staging: existiert im Repo? → NEIN: kopieren. JA: Diff zeigen, Konflikt melden, Roman entscheidet. Bestehender Go-Code mit `package main` / anderes `go.mod`-Modul = KONFLIKT, nicht zusammenführen ohne Freigabe.

## S3 VORAUSSETZUNGEN
Go ≥ 1.24 (`go version`) · Microsoft Edge (Windows 10/11 Standard) · Internet NUR für `go mod tidy` (lädt modernc.org/sqlite). Kein CGO, kein Node, kein Wails.

## S4 BUILD + TEST
```
powershell -ExecutionPolicy Bypass -File scripts\build.ps1
```
ERWARTET: go vet ok · alle Tests PASS inkl. sqlite_test.go · `dist\LYKOS-OS.exe`.
FEHLER bei `go mod tidy` (Version v1.34.1 nicht ladbar) → `go get modernc.org/sqlite@latest`, Version in Rückmeldung nennen.

## S5 VERKNÜPFUNG (nur nach erfolgreichem S4)
```
powershell -ExecutionPolicy Bypass -File scripts\shortcut.ps1
```
ERGEBNIS: `Desktop\LYKOS-OS.lnk` → `dist\LYKOS-OS.exe -data "%USERPROFILE%\Documents\LYKOS-OS-DATA"`

## S6 ABNAHME (Roman klickt)
1. Desktop-Icon → Fenster mit Cockpit, Statusleiste zeigt Datenpfad.
2. Signal „Tief in meiner Brust“ → ● OK · Wörter 4. Leeres Signal → ▲ ABGELEHNT EMPTY.
3. Farbe-Button 3× → ROT→BLAU→GRÜN→ROT. Fenster schließen, neu öffnen → Farbe + Ereignisse erhalten.
4. Zweiter Klick auf Icon bei offenem Fenster → zweites Fenster, KEIN zweiter app.start.
5. G-04 in SOLL↔IST auf „geprüft“ mit Nachweis setzen.
MELDEN nach Anleitung.md R6.

## STARTAUFTRAG (kopieren)
```
Lies Anleitung.md, UEBERGABE-CLI.md, produktionsplan.md im Ordner C:\Users\RPC\Documents\GitHub\_staging\LYKOS-OS-mvp.
Führe UEBERGABE-CLI.md S2–S5 aus. Gleiche das Staging mit dem Repo C:\Users\RPC\Documents\GitHub\LYKOS-OS ab:
neue Dateien kopieren, bei vorhandenen Dateien Diff zeigen und mich fragen. Nichts löschen, kein Commit, kein Push.
Baue mit scripts\build.ps1; erstelle die Verknüpfung nur bei grünem Build mit scripts\shortcut.ps1.
Melde im Format R6 inkl. Testausgabe von sqlite_test.go und offener Punkte.
```
