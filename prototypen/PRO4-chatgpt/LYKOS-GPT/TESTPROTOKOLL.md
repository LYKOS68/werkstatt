# Abnahmeprotokoll
- gofmt Main.go / Main_test.go: erfolgreich (Syntaxformatierung, keine Typprüfung).
- node --check frontend/app.js: erfolgreich (nur Syntaxprüfung, Node kein Produkt-/Buildbestandteil).
- go test ./... (GOTOOLCHAIN=local): blockiert; lokale Go-Version 1.23.2, Modul fordert 1.24.0 und Toolchain 1.24.13. Netzwerk/DNS zu proxy.golang.org nicht verfügbar. Kein Go-Test als bestanden gewertet.
- Vorhandene Tests: Wortzählung/CRLF/Grenze, erfolgreicher/ungültiger Signalweg, Korrelation, persistierte ID/Theme/Zielverlauf, Neustart, Zähler, Schreibfehler.
- Windows-Build/-Start lokal noch zu prüfen. Wails-Bindings, WebView2, CSP, Assetdarstellung, Fenster, Shortcut und SQLite-Integration nicht laufzeitgeprüft.
- Offen: native Fehlermeldung beim Start, Mehrfachstart-Ausschluss, vollständige Zeitreihen/Pagination, REST/SSE (PH-09), Leistungsnachweise (PH-10). Navigation/Theme/Signal/Zielaktionen protokolliert; reine Anzeige-/Filteraktionen lokal, keine Fachmutation.
