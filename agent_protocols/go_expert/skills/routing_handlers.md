# Skill: Routing und Handler

Ladeschritt 1. Hier wird festgelegt, welche REST-Routen es gibt und wie ein Handler aufgebaut ist.

## Routentabelle

Diese Tabelle ist verbindlich. Eine Route, die hier nicht steht, gibt es nicht.

| Methode | Pfad | Handler | Erfolg | Antwort |
|---|---|---|---|---|
| GET | `/api/words` | `handleWords` | 200 | Liste aller Vokale samt Wörtern und Wortarten (`[]vowelData`) |
| GET | `/api/vowels` | `handleVowels` | 200 | Übersicht ohne Wörter (`[]vowelInfo`) |
| GET | `/api/vowels/{id}` | `handleVowel(false)` | 200 | ein Vokal (`vowelInfo`) |
| GET | `/api/vowels/{id}/words` | `handleVowel(true)` | 200 | Wörter eines Vokals (`[]string`) |
| GET | `/api/agent-token` | `handleAgentToken` | 200 | Agent-Token (`agentToken`), `Cache-Control: no-store`; fehlt → 404 |
| GET | `/api/health` | `handleHealth` | 200 | Dashboard (`health`): Laufzeit + Ringpuffer, Fehlerzahlen aus `data/errors.jsonl`, `data/coverage.json`; nicht im Ringpuffer |
| GET | `/api/inventory`, `/api/lyrics`, `/api/tasks` | `handleList(<table>)` | 200 | alle Datensätze (`[]InventoryItem`, `[]LyricProject`, `[]KanbanTask`) |
| GET | `/api/<table>/{id}` | `handleGet(<table>)` | 200 | ein Datensatz; `{id}` keine Zahl > 0 → 400, unbekannt → 404 |
| POST | `/api/<table>` | `handleCreate(<table>, base)` | 201 | neuer Datensatz mit vergebener ID, Header `Location`; ungültig → 400 |
| PUT | `/api/<table>/{id}` | `handleUpdate(<table>)` | 200 | ersetzter Datensatz, ID aus dem Pfad; 400 / 404 |
| DELETE | `/api/<table>/{id}` | `handleDelete(<table>)` | 204 | kein Body; unbekannt → 404 |
| GET | `/api/layout` | `handleLayoutGet` | 200 | Canvas-Layout (`Layout`); ohne Datei leer, nie 404 |
| PUT | `/api/layout` | `handleLayoutPut` | 200 | ersetzt das ganze Layout, Antwort = normalisierter gespeicherter Stand; ungültig → 400 |
| alle | `/api/` (Rest) | `handleAPIFallback` | – | 404 oder 405 als JSON-Fehler |
| alle | `/` | `http.FileServer("web")` | 200 | Dateien aus `web/` |
| GET | `/agent?token=…` (Port 8001, `main.go agent`) | `websocket.Server{Handshake: handshake(token), Handler: session}` | 101 | WebSocket, Protokoll in `json_serialization.md`; fremder Origin oder falsches Agent-Token → 403 |

`<table>` ist `inventory`, `lyrics` oder `tasks` (Tabellen in `store.go`, Handler in `api.go`). Bei `/api/vowels/{id}` ist `{id}` eine Vokal-ID aus `aeiouäöü` in Dateinamen-Form: `a`, `e`, `i`, `o`, `u`, `ae`, `oe`, `ue`.

## Regeln für Routen

1. **Registrierung nur in `newMux()`** (von `serve()` aufgerufen), über `http.NewServeMux` mit Methode im Muster: `mux.HandleFunc("GET /api/...", ...)`.
2. **Nur Substantive im Pfad**, keine Verben. Also `/api/vowels/{id}/words`, nicht `/api/getWords`.
3. **Plural für Sammlungen** (`vowels`), die ID als Pfadteil, nicht als Query-Parameter.
4. **Schreiben nur für den Bestand.** POST, PUT und DELETE gibt es nur unter `/api/inventory`, `/api/lyrics`, `/api/tasks` (Zustimmung 2026-11-28) und `PUT /api/layout` (Zustimmung 2026-11-28). Weitere schreibende Routen nur mit Zustimmung.
5. **Der Fallback `/api/` bleibt als letzte Route bestehen.** Er sorgt dafür, dass auch unbekannte Pfade JSON zurückgeben und kein Text-404.
6. **`/` ohne Methode registrieren.** `GET /` würde mit dem Fallback `/api/` kollidieren (Panic beim Start).
7. **Eine neue Route** braucht drei Dinge zugleich: einen Eintrag in dieser Tabelle, eine Funktion in `web/api.js` und einen Test mit `curl`.

## Aufbau eines Handlers

Jeder Handler hat dieselben vier Schritte, in dieser Reihenfolge:

1. **Eingabe prüfen:** z. B. `r.PathValue("id")` mit `vowelByID` auflösen. Ist die Eingabe ungültig, folgt sofort `writeError` mit 4xx und `return`.
2. **Daten holen:** nur über Funktionen der Datenebene (`loadVowel`, `loadAll`). Bei einem Fehler folgt `writeError` mit 500 und `return`.
3. **Antwort formen:** auf den Typ zuschneiden, der in der Tabelle steht.
4. **Senden:** nur über `writeJSON`.

```go
func handleExample(w http.ResponseWriter, r *http.Request) {
	v, ok := vowelByID(r.PathValue("id")) // 1
	if !ok {
		writeError(w, http.StatusNotFound, "unknown vowel id")
		return
	}
	d, err := loadVowel(v) // 2
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list not readable, run the generator first")
		return
	}
	writeJSON(w, http.StatusOK, d.vowelInfo) // 3 + 4
}
```

## Statuscodes

| Code | Wann |
|---|---|
| 200 | Erfolg |
| 201 | Datensatz angelegt (POST), Body = Datensatz |
| 204 | Datensatz gelöscht (DELETE), kein Body |
| 400 | Eingabe hat ein falsches Format: `{id}` keine Zahl, Body kein gültiges JSON, unbekanntes Feld, Body > 1 MiB, Prüfung in `store.go` schlägt fehl |
| 404 | Unbekannte Vokal-ID, unbekannte Datensatz-ID oder unbekannter Pfad |
| 405 | Falsche Methode |
| 500 | Liste nicht lesbar, JSON kaputt, Marshalling fehlgeschlagen |

Weitere Codes kommen nur mit Zustimmung dazu.
