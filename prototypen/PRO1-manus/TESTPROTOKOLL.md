# Testprotokoll

`go test ./...` — PASS (3 Tests): gültiger Signalweg, ungültige Eingabe mit einmaliger Vorgangszählung, Theme über Neustart.

`go vet ./...` — PASS.

`go build` — in der Sandbox als Linux-Go-Build geprüft; Wails-Core kompiliert.

`wails build -platform windows/amd64` — OFFEN: Wails CLI und Windows/WebView2 stehen in der Linux-Sandbox nicht zur Verfügung.

`Windows-Build/-Start lokal noch zu prüfen.`

Nicht getestet: echte Windows-Desktopverknüpfung, Windows-WebView2-Start, erzwungener SQLite-Schreibfehler im UI. Diese Risiken sind im Übergabeauftrag ausdrücklich lokal zu prüfen.
