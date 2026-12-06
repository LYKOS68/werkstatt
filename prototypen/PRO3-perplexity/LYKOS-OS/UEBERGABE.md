# Übergabeauftrag an lokale CLI
1. Baue in einem eigenen Ordner (z. B. C:\Temp\lykos-build), NICHT in C:\Users\RPC\Documents\GitHub\LYKOS-OS.
2. ZIP entpacken, `go mod tidy`, `go vet ./...`, `go test ./...` (Windows). Fehler minimal beheben; Main_test.go nicht abschwächen.
3. `wails build -webview2 embed`; EXE LYKOS-GPT.exe auf Rechner ohne Edge prüfen.
4. Prüfen: 12 Bereiche in der Navigation; jede PH-ID in frontend/areas.js hat Ticket in produktionsplan.md und umgekehrt.
5. Erst bei Grün: nach C:\Users\RPC\Documents\GitHub\LYKOS-OS kopieren, keine vorhandenen Dateien/Verknüpfungen überschreiben (install.ps1 tut das auch nicht).
## Stand / Risiken
- Code wurde nicht kompiliert (kein Netz in der Erstellungsumgebung); Versionen in go.mod ggf. anpassen.
- pasted_content.txt lag nicht vor; Bereichsliste = Beispiel aus dem Auftrag.
- Funktionierend: Cockpit, Signalfluss, Ereignisse, Einstellungen (nur lesend). Rest: PH-Gerüst.
- Bekannte Lücke: Main.go bündelt Core+Wails; bei Wachstum Core nach internal/core trennen.
