# Prototypen-Archiv (2026-12-06)

Vier KI-generierte LYKOS-OS-MVPs, lokal gebaut und getestet. Keiner wurde übernommen.
Archiviert als vollständiger Quellstand (ohne gebaute .exe und ohne Testdatenbanken).

| Ordner | Herkunft | Technik | Befund |
|---|---|---|---|
| PRO1-manus | Manus | Wails | lag uncommitted im Repo-Root von main |
| PRO2-claudeweb | Claude Web | Go-HTTP + Browser | stärkster Core (DB-Schutz, Kennzahlen); Bug: instance.json-Race beim Neustart |
| PRO3-perplexity | Perplexity | Wails, 12 Bereiche | Kennung auf PERPLEX umbenannt, Fix in app.js |
| PRO4-chatgpt | ChatGPT | Wails, 14 Ansichten | Theme, Ziele+Verlauf, lief ohne Fix |

Gemeinsamer Mangel: Herzstück "Messen über Zeit" (Mess-Cockpit, SOLL/IST-Verlauf) fehlt in allen vier.
`Bauauftrag-LYKOS-OS-MVP.md` ist der Auftrag, den die Web-KIs bekommen haben.
