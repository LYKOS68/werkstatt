# Capability: JSON-Serialisierung

Ladeschritt 2. Hier wird festgelegt, wie Antworten der API als JSON aussehen. `web/api.js` verlässt sich auf genau diese Form. Jede Abweichung ist ein `CONTRACT_BREAK`.

## Erfolgs-Payloads

Eine Erfolgsantwort hat **keine Hülle**: Der Body ist direkt die Liste oder das Objekt.

### `vowelInfo`

```go
type vowelInfo struct {
	Vowel string `json:"vowel"` // "ä"
	ID    string `json:"id"`    // "ae"
	Count int    `json:"count"` // 312
}
```

```json
{ "vowel": "ä", "id": "ae", "count": 312 }
```

### `vowelData`

`vowelInfo` ist eingebettet, die Felder liegen also flach auf einer Ebene.

```go
type vowelData struct {
	vowelInfo
	Words   []string    `json:"words"`
	Classes wordClasses `json:"classes"` // nur in GET /api/words
}

type wordClasses struct {
	Noun  []string `json:"noun"`
	Verb  []string `json:"verb"`
	Adj   []string `json:"adj"`
	Other []string `json:"other"`
}
```

```json
{ "vowel": "a", "id": "a", "count": 3, "words": ["Bach", "alt", "lauf"],
  "classes": { "noun": ["Bach"], "verb": ["lauf"], "adj": ["alt"], "other": [] } }
```

- `classes` partitioniert `words` vollständig: jedes Wort in genau einer Klasse, Reihenfolge wie `words`.
- Alle vier Klassen immer vorhanden, leer als `[]`.

### `agentToken`

```go
type agentToken struct {
	Token string `json:"token"`
}
```

```json
{ "token": "d0…9ff" }
```

Kein CORS-Header: nur die Seite von `localhost:8000` kann die Antwort lesen.

### Bestand (`store.go`)

Felder wie in den Structs; `address` ist eine Zahl 0–63 (`Addr`), `status` ist `backlog` | `in_progress` | `done`.

```json
{ "id": 1, "word": "Licht", "syllable_count": 1, "category": "noun", "address": 42 }
{ "id": 1, "title": "Fluch", "content": "…", "inventory_item_ids": [1], "address": 0 }
{ "id": 1, "title": "Hook", "status": "done", "lyric_project_id": 1,
  "created_at": "2026-11-28T10:00:00Z", "started_at": "2026-11-28T12:00:00Z", "done_at": "2026-11-28T14:00:00Z" }
```

- Request-Body (POST, PUT) = derselbe Datensatz; `id` im Body wird ignoriert, unbekannte Felder → 400.
- `inventory_item_ids` ist nie `null`.
- `created_at`, `started_at`, `done_at` (RFC 3339, `""` = nicht erreicht) setzt nur der Server (`stampTask`) beim Statuswechsel; Werte im Request werden ignoriert. Zurück nach `backlog` leert `started_at` und `done_at`, zurück nach `in_progress` leert `done_at`.
- Datei in `data/`: `{ "next_id": 2, "records": [ … ] }`.
- 204 hat keinen Body und ist die einzige Erfolgsantwort ohne JSON.

### `health` (`GET /api/health`)

```json
{ "runtime": { "uptime_s": 47, "goroutines": 5, "heap_bytes": 1572864, "recent": [ { "time": "…", "what": "GET /api/words", "result": "200", "ms": 25 } ] },
  "errors": { "total": 2, "web": 1, "agent": 1, "last": "…" },
  "coverage": { "time": "…", "packages": [ { "name": "github.com/LYKOS68/werkstatt", "has_tests": true, "ok": true, "passed": 13, "failed": 0, "coverage": 46.8 } ] } }
```

- `coverage.time` ist `""` und `packages` ist `[]`, solange `go run . coverage` nie lief.

### `Layout` (`GET|PUT /api/layout`)

```json
{ "pos": { "a": [0, 0], "e": [100.5, 0] }, "groups": [["a", "e"]] }
```

- Request-Body (PUT) = dieselbe Form; unbekannte Felder → 400.
- `pos` ist nie `null`, `groups` ist nie `null`; jede Gruppe hat ≥ 2 Fenster mit Eintrag in `pos`, jedes Fenster steht in höchstens einer Gruppe, sonst 400.
- Gruppen kommen sortiert zurück (in sich und nach erstem Fenster). Datei: `data/layout.json`, gleiche Form.

### Wortarten-Datei `docs/word_classes.json`

Objekt Wort → Klasse (`noun` | `verb` | `adj` | `other`), Schlüssel sortiert (Go `map`-Marshalling).

### Wortliste

```json
["Bach", "Dach"]
```

## WebSocket-Protokoll (`/agent`)

Eine JSON-Nachricht pro Frame.

| Richtung | `type` | Felder |
|---|---|---|
| Client → Bridge | `prompt` | `backend` (`auto`, `claude`, `opencode`, `agy`), `text` |
| Client → Bridge | `cancel` | – |
| Client → Bridge | `read` | `path` (relativ, nicht `docs/`, nicht `.git`, ≤ 200 KB) |
| Bridge → Client | `hello` | `backends[]`: `name`, `label`, `use`, `available` |
| Bridge → Client | `status` | `backend`, `state` (`running`, `done`, `failed`, `cancelled`), `text?` |
| Bridge → Client | `output` | `stream` (`stdout`, `stderr`), `text` (eine Zeile, ANSI entfernt) |
| Bridge → Client | `changes` | `files[]` (fehlt bei leerer Liste) |
| Bridge → Client | `build` | `state` (`ok`, `fail`), `text` |
| Bridge → Client | `file` | `path`, `text` |
| Bridge → Client | `error` | `text` |

## Fehler-Payload

Für jeden Status ab 400 gibt es genau diese Form, ohne Ausnahme:

```go
type apiError struct {
	Error string `json:"error"`
}
```

```json
{ "error": "unknown vowel id" }
```

- `error` ist eine kurze Meldung auf Englisch, klein geschrieben und ohne Punkt am Ende.
- Keine Stacktraces, Dateipfade oder Go-Fehlertexte nach außen. Die gehören ins Log.

## Pflichtregeln

1. **Jedes Feld hat ein `json`-Tag** in `snake_case` oder als einzelnes Wort. Ohne Tag wird nicht serialisiert.
2. **Listen sind nie `null`.** Eine leere Liste wird als `[]string{}` angelegt, nicht als `nil`. Sonst kommt `null` beim Frontend an.
3. **Keine `map[string]any` als Antwort.** Jede Antwort hat einen festen Struct-Typ oder eine Liste davon.
4. **Header** ist immer `Content-Type: application/json`, gesetzt in `writeJSON`.
5. **Nur zwei Ausgänge:** `writeJSON` für Erfolg und `writeError` für Fehler. Kein `w.Write` und kein `fmt.Fprint` in Handlern.
6. **Marshalling vor dem Header.** Damit ein Fehler beim Marshalling noch zu einer 500 führen kann, wird erst in einen Puffer kodiert und dann der Status gesetzt:

```go
func writeJSON(w http.ResponseWriter, status int, v any) {
	body, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		status, body = http.StatusInternalServerError, []byte(`{"error":"response not serializable"}`)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(body, '\n'))
}
```

7. **Pretty-Print.** Jede Antwort ist mit 2 Leerzeichen eingerückt und endet mit `\n`; Clients dürfen sich nicht auf Leerraum verlassen.

