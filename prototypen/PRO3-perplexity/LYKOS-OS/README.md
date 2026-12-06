# LYKOS-GPT (MVP)
Build (Windows, Go 1.24.13, Wails v2): `go mod tidy && go test ./... && wails build -webview2 embed`
`-webview2 embed` bündelt den WebView2-Bootstrapper, damit kein installierter Edge nötig ist. Daten: %AppData%\LYKOS-GPT\lykos.sqlite.
Bereiche: frontend/areas.js; Tickets: produktionsplan.md. Nicht kompiliert getestet (siehe UEBERGABE.md).
