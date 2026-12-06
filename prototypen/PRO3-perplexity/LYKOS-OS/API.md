# API.md (Wails-Bindings, `window.go.main.API.*`)

| Name | Eingabe | Ausgabe |
|---|---|---|
| GetInfo | — | {app_name, session_id, data_path, online} |
| GetUsage | — | {app_starts, signals_ok, signal_errors} |
| ListEvents | limit:int (1-1000, sonst 200) | Event[] (neueste zuerst) |
| SubmitSignal | text:string (1-500 Zeichen) | {correlation_id, accepted, word_count, message}; Fehler als Ereignis status=error |
| RecordNavigation | area:string | — (speichert Ereignis `navigate`) |

## Ereignis (JSON, identisch in Go und Frontend)
`id, timestamp (RFC3339Nano UTC), session_id, correlation_id, source, event_type, status (ok|error), duration_ms (optional), message`
