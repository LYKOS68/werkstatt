# Ereignisvertrag

Jedes Event besitzt `id`, `timestamp` (UTC RFC3339Nano), `session_id`, `correlation_id`, `source`, `event_type`, `status`, optional `duration_ms` und eine begrenzte bereinigte `message`.

`signal_received` markiert den akzeptierten Eingang. `signal_validation` mit `error` markiert einen ungültigen Vorgang. `signal_processed` mit `ok` markiert die regelbasierte Wortzählung. `process_start` wird einmal in `newApp` geschrieben. Fehler werden als Beobachtungsdaten gespeichert; sie sind keine automatische Verbesserung.

Metrikdefinitionen: Starts = Anzahl `process_start`; erfolgreiche Testvorgänge = distinct `correlation_id` aus `signal_processed/ok`; fehlgeschlagene Testvorgänge = distinct `correlation_id` aus `signal_validation/error`; Laufzeit = Prozesszeit seit Start. Quelle = SQLite-Ereignisse; Zeitraum = gespeicherter Verlauf bis maximal 200 Cockpit-Zeilen; Grenzen = keine historische Datenquelle außerhalb dieser App.
