# Anleitung für Claude-/OpenCode-CLI

`VOR ÄNDERUNG: tree /f; git status; go.mod; Main.go relevante Bereiche lesen.`

`ERHALTEN: bestehende Daten, bestehende App, bestehende Git-Historie; NICHT blind überschreiben; NICHT löschen; NICHT committen/pushen.`

`EINHEIT WÄHLEN: genau ein kleines Ticket aus produktionsplan.md; Aufgabe, Eingabe, Zustand, Wirkung, Abhängigkeiten, Prüfung explizit machen.`

`FACHLOGIK: in Main.go halten, solange sie Core-Prozess ist; bei eigenständiger Verantwortlichkeit erst Nachweis dokumentieren, dann internes Package auslagern; Dateigröße allein ist kein Grund.`

`FEHLER: Guard Clauses; frühe Rückgabe; keine Pyramid of Doom; keine stillen Fallback-Erfolge.`

`PERSISTENZ: Schema-Version erhöhen; Migration schreiben; vorhandene Daten bewahren; keine Runtime-Dateien in Git.`

`FRONTEND: nur Core-Bindings aufrufen; keine parallele Wahrheit; UNKNOWN statt 0; Platzhalter mit PH-ID, Zweck und Status anzeigen.`

`SICHERHEIT: keine Secrets loggen; Meldungen begrenzen; keine freien Shell-Befehle; keine autonomen Schleifen; keine Selbstmodifikation; keine automatischen Git-Pushes.`

`PRÜFEN: gofmt -w Main.go main_test.go; go test ./...; go vet ./...; wails doctor; wails build -clean -platform windows/amd64.`

`RÜCKMELDUNG: Datei:Zeile; Befund; Tests; verbleibende Risiken; nächster kleiner Schritt.`
