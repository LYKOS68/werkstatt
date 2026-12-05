# HANDOVER – Persistenter Agent-Chat (Stand 2026-12-05)

Übergabe von Claude Code an OpenCode. Eigenständig lesbar, kein Gesprächskontext nötig.
Vorrang haben weiterhin: `LOCK_CONTRACT.md`, `pck/PCK-user.json`, `AGENTS.md`, `PROTOKOLL.md`, `agent_protocols/go_expert/prime_directive.md`, `agent_protocols/architecture_manifest.md`.

> **Hinweis:** `prime_directive.md` §9 verbietet Notizdateien im Repo. Diese Datei existiert nur auf ausdrückliche Anweisung des Users und wird nach Abschluss gelöscht (siehe §9).

## 0. Auftrag an OpenCode (abschließend)

1. Bestehende Implementierung **verifizieren** (Build, Prüfungen, Abnahmetest).
2. **Nur nachweisbare Fehler** beheben, jeweils mit Fehlermeldung oder Testergebnis als Beleg.
3. Abnahmetest (§7) vollständig durchführen und echte Ergebnisse dokumentieren.
4. Produktive lokale Bridge (`go run main.go agent`, Port 8001) auf den neuen Code umstellen.

**Verboten:** Neukonzeption, zweite oder redundante Implementierung, zusätzliche Features, eigene Memory-Infrastruktur, Änderungen außerhalb der in §3 genannten Dateien (Ausnahme: Doku-Nachtrag nach §8), Lesen von `grindoff-archiv/`, `.user` oder von Inhalten unter `docs/`. Commits nur auf ausdrückliche User-Anweisung; im Arbeitsbaum liegen fremde, nicht committete User-Änderungen (`AGENTS.md`, `LOCK_CONTRACT.md`, `PROTOKOLL.md`, `kanal.md`, `readme`), die nicht angefasst werden.

## 1. Ursprünglicher Auftrag

Der Agent-Chat der Website verlor zwischen Nachrichten den Kontext. Ziel: persistente, fortsetzbare Konversation wie eine Claude-Code-Sitzung, bevorzugt über die **native Session-/Resume-Funktion** der CLIs.

Muss-Kriterien:
- eindeutige, persistente Chat-ID pro Konversation
- Folgeeingaben setzen die bestehende Provider-Sitzung fort
- Chat-History serverseitig gespeichert
- Wiederherstellung nach Browser-Reload und Bridge-Neustart
- Button „Neuer Chat“, strikte Kontexttrennung zwischen Chats
- keine erneute Übertragung der History an den Provider
- keine Regression von Agent-Chat oder Canvas

Zusätzliche verbindliche Anforderungen des Users (Freigabe „1A, 2A, 3 Ja“):
- **1A:** Ein Chat ist an das Backend seiner **ersten** Nachricht gebunden; `auto` entscheidet nur dort. Kein stiller Backend-Wechsel.
- **2A:** Chat-Dateien liegen **außerhalb des Repos** unter `<UserConfigDir>/werkstatt/chats/<chat-id>.json` (Windows: `%APPDATA%\werkstatt\chats\`).
- Chat-ID ↔ native Provider-Sitzungs-ID dauerhaft eindeutig, kein unbemerkter Sitzungs-Neustart.
- Atomares Speichern, abgesichert gegen konkurrierende Schreibzugriffe.
- Fehlgeschlagenes Resume wird sichtbar gemeldet.
- Parallele Läufe innerhalb eines Chats werden verhindert.

## 2. Ursachenanalyse (vor der Änderung)

| Ursache | Ort (alter Code) |
|---|---|
| opencode startete bei jeder Nachricht neu: `opencode run <prompt>` ohne `-s` | `argsFor` in `devagent/devagent.go` |
| Claude-Sitzung nur im RAM (`claudeSession`), eine global für alle Tabs, nach Bridge-Neustart neu | `devagent/devagent.go` |
| `auto` routete jede Nachricht neu: Kurze Antworten wie „1B, 2B, 3A“ gingen an opencode | `route` / `run` |
| agy ohne Sitzungsfortsetzung | `argsFor` |
| Verlauf nur in `sessionStorage` des Browsers | `web/app.js` |
| **Windows:** `exec.LookPath` findet `opencode.cmd` und `claude.cmd` (npm-Wrapper); `cmd.exe` schneidet Argumente am ersten Zeilenumbruch und bei 8191 Zeichen ab, dadurch fallen `--format json`, `--resume` und das Protokoll-Bündel weg | `Serve` (erst im Abnahmetest entdeckt, siehe §5) |

## 3. Geänderte Dateien

| Datei | Änderung | Status |
|---|---|---|
| `devagent/devagent.go` | siehe §3.1 | implementiert, `go build`/`go vet`/`gofmt` grün **vor** der `resolveCLI`-Ergänzung |
| `devagent/proc_windows.go` | `npmTarget` (Regex) + `resolveCLI(path string) string`: liefert die `.exe` hinter einem npm-`.cmd`-Wrapper | **implementiert, nicht gebaut, nicht getestet** |
| `devagent/proc_unix.go` | `resolveCLI(path string) string { return path }` | **implementiert, nicht gebaut** |
| `web/app.js` | siehe §3.2 | implementiert, `node --check` grün |
| `web/index.html` | Button `<button id="chat-new" class="chat-ctl" title="Neuer Chat">✎</button>` im `.chat-head` | implementiert |
| `agent_protocols/go_expert/capabilities/json_serialization.md` | Protokolltabelle: `prompt.chat`, `chat`, `new`, `history`, `user`, `status.chat` | implementiert |
| `agent_protocols/architecture_manifest.md` | Baum (`devagent.go`, `app.js`), §3 Chat-Ablage, §4 Begriffe `Chat`, `Chat-Datensatz`, `Provider-Sitzung`, Auto-Routing, §5 Änderungseintrag, §6 Sitzungsfortsetzung | implementiert; **§6 behauptet „fertig … siehe Abnahmetest“ verfrüht** und muss nach §8 korrigiert werden |

### 3.1 `devagent/devagent.go`

Entfernt: `claudeSession`.

Neu oder geändert:

| Symbol | Funktion |
|---|---|
| `inMsg.Chat string` | Chat-ID bei `prompt` und `chat` |
| `outMsg.Chat string`, `outMsg.Entries []outMsg` | Chat-Zuordnung jeder Lauf-Nachricht; Verlauf in `history` |
| `type chatRecord struct { ID, Backend, Session string; Entries []outMsg; mu sync.Mutex }` | Chat-Datensatz; `Session` = native Provider-Sitzungs-ID |
| `(r *chatRecord) add(m outMsg)` | hängt eine Nachricht an; aufeinanderfolgende `output` desselben Streams werden zusammengeführt |
| `chatIDPattern` | nur UUID v4-Form erlaubt (Schutz vor Pfad-Tricks) |
| `chatFiles sync.Mutex` | serialisiert alle Lese- und Schreibzugriffe auf Chat-Dateien |
| `busyChats` + `lockChat(id) bool`, `unlockChat(id)`, `chatBusy(id) bool` | höchstens ein Lauf pro Chat, auch über mehrere Tabs |
| `chatPath(id) (string, error)` | `<UserConfigDir>/werkstatt/chats/<id>.json` |
| `loadChat(id) (*chatRecord, error)` | liest; fehlende Datei → `fs.ErrNotExist` |
| `saveChat(r) error` | atomar: `os.CreateTemp` im selben Ordner → `Write` → `Sync` → `Close` → `os.Rename` |
| `newChat() (*chatRecord, error)` | neue UUID, sofort gespeichert |
| `(c *conn) emit(r, m)` | sendet und protokolliert im Chat |
| `(c *conn) openChat(id string, fresh bool)` | sendet `history`; leere oder unbekannte ID → neuer Chat; unbekannte ID wird per `error` gemeldet |
| `session`: neue Fälle `chat`, `new` | – |
| `argsFor(name, prompt, system, session string) []string` | claude: `--output-format stream-json --verbose` [+ `--resume <id>`]; opencode: `run <prompt> --format json` [+ `-s <id>`]; agy: `--output-format stream-json` [+ `--conversation <id>`] |
| `(c *conn) run(ctx, m)` | lädt Chat → `lockChat` → Backend-Bindung (erste Nachricht: `auto` → `route`; danach anderes Backend → Fehler „Chat ist an X gebunden …“) → speichert `user`-Eintrag → startet CLI → wertet die Sitzungs-ID aus → `status` → `report` → `saveChat` (per `defer`) |
| Sitzungsregeln in `run` | neue Sitzung + ID erhalten → speichern; Resume ohne Bestätigung → `failed` „Resume fehlgeschlagen: …“; andere ID als angefragt → Meldung, Zuordnung bleibt; neue Sitzung ohne ID → `failed` „keine Sitzung angelegt …“ |
| `(c *conn) pipe(wg, r, stream, rd)`, `(c *conn) line(r, stream, text)` | stderr zeilenweise, ANSI entfernt |
| `type cliEvent struct` | gemeinsame Felder der drei JSON-Eventformate |
| `(c *conn) events(r, name, rd) string` | stdout-Events → Chat-Zeilen; gibt die **bestätigte** Sitzungs-ID zurück: claude `type=system, subtype=init` → `session_id`, Text aus `type=result`; opencode erstes `sessionID`, Text aus `type=text`, Fehler aus `type=error`; agy `event=init` → `conversation_id`, Text aus `step_update.text_delta` (zeilenweise gepuffert), Fehler aus `event=result` |
| `(c *conn) report(r, before)` | `changes` und `build` laufen jetzt über `emit` |
| `Serve` | `backends[i].cmd = resolveCLI(path)` + Startlog `agent: <name> → <pfad>` (**nicht gebaut**) |

### 3.2 `web/app.js`

- `sessionStorage`-Log entfällt; `CHAT_ID = 'einsilber-chat-id'` in `localStorage`, Variable `chatId`.
- `hello` → `agent.send({ type: 'chat', chat: chatId ?? '' })`.
- `history` → `chatId` speichern, Log leeren, `bindBackend(m.backend)`, Einträge über `onAgentMessage` erneut abspielen (gleicher Darstellungsweg inkl. `showResult`).
- `bindBackend(name)`: setzt `#chat-backend` auf das gebundene Backend und sperrt die Auswahl.
- Nachrichten mit fremder `m.chat` werden ignoriert (laufender Auftrag im alten Chat nach „Neuer Chat“).
- `sendChat`: `prompt` enthält `chat: chatId`.
- `onNewChat` → `{ type: 'new' }`; Listener `$('#chat-new').addEventListener('click', onNewChat)`.
- Canvas-Code (`canvas.js`, Kanten, Panel-Zustand `einsilber-chat-ui`) ist **unverändert**.

## 4. Bereits durchgeführte Tests (verifiziert)

| Test | Ergebnis |
|---|---|
| `go build ./...`, `go vet ./...`, `gofmt -l` nach §3.1 (ohne `resolveCLI`) | pass |
| `node --check web/app.js` | pass |
| opencode direkt: `opencode run --format json "…"` | JSON-Events mit `sessionID` (z. B. `ses_…`) |
| opencode Resume: `-s <id>` | Modell kannte die vorige Antwort → **Resume funktioniert** |
| opencode ungültige ID | `Error: Session not found`, Exit 1 |
| agy `--output-format json` / `stream-json` | `conversation_id` im `init`-Event; `text_delta`-Stream |
| agy Resume: `--conversation <id>` | Modell kannte die vorige Antwort |
| agy ungültige ID | `event=result`, `status=ERROR`, `error: conversation "…" not found`, Exit 1 |
| claude `-p … --output-format stream-json --verbose` | `session_id` im `system/init`-Event, Text im `result`-Event |
| claude `--resume <id>` | gleiche `session_id` bleibt erhalten, Kontext vorhanden |
| claude ungültige ID | stderr `No conversation found with session ID: …`, kein `init`-Event, Exit 1 |
| Browser (Headless-Chromium) gegen Test-Bridge (alter Build ohne `resolveCLI`) | Seite lädt, Bridge legt Chat `4813a40c-296e-44ff-b831-e27a9f3f71f0` an, `localStorage` hält die ID, `auto` → opencode, Backend-Auswahl gesperrt, Plan mit 3 Fragen (A/B) wird angezeigt |
| Gleicher Lauf | Bridge meldete **sichtbar** `opencode: Fehler · keine Sitzung angelegt …` → Transparenzregel greift |
| Gleicher Lauf, Diagnose | stderr zeigte das Default-Format (`> build · claude-sonnet-4-6`, `→ Read …`) statt JSON → `--format json` kam nicht an; `opencode.cmd` enthält `"%dp0%\node_modules\opencode-ai\bin\opencode.exe" %*` → Ursache: `cmd.exe` (§2, letzte Zeile) |
| Alte Bridge auf 8001 + neues Frontend | Alte Bridge antwortet auf `chat` mit `unknown message type` (erwartet, zeigt den alten Code) |

**Nur implementiert, nicht verifiziert:** `resolveCLI`, Resume über die Bridge, Wiederherstellung nach Reload und Bridge-Neustart, Kontextisolation „Neuer Chat“, Ablehnung eines Backend-Wechsels, Sperre paralleler Läufe, Resume-Fehlermeldung über die Bridge, agy- und claude-Läufe über die Bridge, atomares Speichern unter Last.

## 5. Offener Windows-Fix (`resolveCLI`)

- Code steht in `devagent/proc_windows.go` und `devagent/proc_unix.go`, Aufruf in `Serve`.
- Erwartung beim Bridge-Start (stderr):
  ```
  agent: claude → C:\Users\RPC\AppData\Roaming\npm\node_modules\@anthropic-ai\claude-code\bin\claude.exe
  agent: opencode → C:\Users\RPC\AppData\Roaming\npm\node_modules\opencode-ai\bin\opencode.exe
  agent: agy → C:\Users\RPC\AppData\Local\agy\bin\agy.exe
  ```
- **Fehlerkriterium:** Endet ein Pfad auf `.cmd`, greift der Fix nicht → `npmTarget` gegen den Wrapper-Inhalt prüfen (`type %APPDATA%\npm\opencode.cmd`).
- Nach erfolgreicher Verifikation: Eintrag in `PROTOKOLL.md` §9 (Fehlerprotokoll) und Manifest-Baum (`proc_*.go`: `resolveCLI`) ergänzen.

## 6. Prozesse, Ports, Bereinigung

Stand bei Übergabe (PIDs können sich geändert haben, immer neu ermitteln):

| Port | Prozess | Herkunft | Maßnahme |
|---|---|---|---|
| 8000 | `werkstatt-serve.exe serve` (PID 18512) | User | **laufen lassen**; liefert `web/` direkt von der Platte, `main.go` ist unverändert |
| 8001 | `main.exe agent` via `go run` (PID 25344) | User, **alter Code** | beenden und neu starten (§6.3); Beenden nur mit Zustimmung des Users |
| 8011 | `bridge-test.exe` (Test-Bridge, alter Build ohne `resolveCLI`) | Claude-Test | nach Übergabe beendet (Port frei, geprüft); nur bei Bedarf mit 6.1 nachprüfen |
| 9222 | Playwright-`chrome.exe --headless --remote-debugging-port=9222` | Claude-Test | nach Übergabe beendet (Port frei, geprüft); nur bei Bedarf mit 6.1 nachprüfen |

Testdateien (außerhalb des Repos, Scratchpad):
`C:\Users\RPC\AppData\Local\Temp\claude\d07197c723c66345\eeda92a0-98fb-4139-9999-8ada26ed207b\scratchpad\`
mit `bridge-test.exe`, `harness\` (Starter auf Port 8011), `cdp.mjs` (CDP-Treiber für Headless-Tests), `chrome-profile\`, `cli\` (CLI-Testläufe). Sie gehören nicht ins Repo und dürfen gelöscht werden.

Test-Chat ohne Sitzung: `%APPDATA%\werkstatt\chats\4813a40c-296e-44ff-b831-e27a9f3f71f0.json` (an opencode gebunden, `session` leer) – darf gelöscht werden.

### 6.1 Prozesse ermitteln (PowerShell)

```powershell
Get-NetTCPConnection -State Listen -LocalPort 8000,8001,8011,9222 -ErrorAction SilentlyContinue |
  ForEach-Object { $p = Get-CimInstance Win32_Process -Filter "ProcessId=$($_.OwningProcess)"; "$($_.LocalPort)  $($_.OwningProcess)  $($p.CommandLine)" }
```

### 6.2 Testprozesse beenden

```powershell
Get-Process bridge-test -ErrorAction SilentlyContinue | Stop-Process
Get-CimInstance Win32_Process -Filter "Name='chrome.exe'" | Where-Object { $_.CommandLine -like '*remote-debugging-port=9222*' } | ForEach-Object { Stop-Process -Id $_.ProcessId }
```

### 6.3 Produktive Bridge (8001) umstellen

```powershell
# alte Bridge: PID aus 6.1 (Port 8001)
Stop-Process -Id <PID-8001>
# im Repo-Root, eigenes Terminal:
go run main.go agent
```

## 7. Build- und Prüfbefehle (Repo-Root)

```bash
gofmt -l devagent main.go agent_protocols        # Ausgabe muss leer sein
go vet ./...
go build ./...
GOOS=linux go vet ./devagent                      # Unix-Zweig von resolveCLI/setProcessGroup
GOOS=darwin go build ./...
node --check web/app.js && node --check web/api.js && node --check web/canvas.js && node --check web/rhyme.js
```

Bekannte, nicht blockierende Linter-Hinweise: `pipe` prüft `sc.Err()` nicht (Altbestand), `strings.Split` statt `SplitSeq` in `line`.

## 8. Abnahmetest

Ablauf im Browser `http://localhost:8000` (oder Browser-Sync `:3000`), Chat-Panel öffnen, Backend **Auto**. Chat-Dateien prüfen mit:

```powershell
Get-Content "$env:APPDATA\werkstatt\chats\<chat-id>.json"
```

Die aktuelle Chat-ID steht im Browser unter `localStorage['einsilber-chat-id']` (DevTools-Konsole: `localStorage.getItem('einsilber-chat-id')`).

| Nr. | Aktion | Erfolgskriterium (alle Punkte nötig) |
|---|---|---|
| 0 | Bridge starten (§6.3), Seite laden | Startlog wie in §5 ohne `.cmd`; Chat-Status „bereit“; neue Chat-ID in `localStorage`; Datei existiert mit `"entries": []` |
| 1 | Senden: „Erstelle einen kurzen Plan für eine Farbmarkierung der Kanten im Canvas mit genau drei nummerierten Entscheidungsfragen, jede mit Option A und Option B. Nur planen, nichts umsetzen, keine Dateien ändern.“ | Status `opencode: läuft · neue Sitzung` → `fertig` (nicht `Fehler`); Plan mit 3 Fragen A/B sichtbar; Backend-Auswahl auf opencode gesperrt; Chat-Datei: `"backend": "opencode"`, `"session": "ses_…"` nicht leer; `opencode session list` enthält diese ID; keine Dateiänderungen im Repo |
| 2 | Senden: „1B, 2B, 3A“ | Status `läuft · Sitzung ses_…` (gleiche ID wie in Schritt 1) → `fertig` |
| 3 | Antwort prüfen | Agent ordnet 1B, 2B, 3A **inhaltlich korrekt** den drei Fragen aus Schritt 1 zu (Fragetexte bzw. Optionen benannt); `session` in der Datei unverändert |
| 4 | Seite neu laden (F5) | Vollständiger Verlauf (Schritte 1–3) wieder sichtbar, gleiche Chat-ID, Backend weiterhin gesperrt |
| 5 | Senden: „Welche Option hatte ich bei Frage 2 gewählt?“ | Antwort „B“ mit korrektem Inhalt; gleiche Sitzungs-ID im Status |
| 6 | Bridge beenden (Strg+C) und neu starten (`go run main.go agent`), Seite verbindet neu | Verlauf vollständig wieder da; gleiche Chat-ID |
| 7 | Senden: „Fasse meine drei Entscheidungen in einem Satz zusammen.“ | Antwort nennt 1B, 2B, 3A korrekt; gleiche Sitzungs-ID; **kein** „neue Sitzung“, **kein** „Resume fehlgeschlagen“ |
| 8 | „Neuer Chat“ (✎) klicken, dann senden: „Welche Entscheidungen habe ich eben getroffen?“ | Neue Chat-ID; Log leer vor dem Senden; Backend-Auswahl wieder frei; Status `neue Sitzung` mit **anderer** Sitzungs-ID; Agent kennt **keine** Entscheidungen; alter Chat unverändert und nach Rückwechsel (`localStorage` auf alte ID setzen, Reload) vollständig |

Zusatzprüfungen der verbindlichen Anforderungen:

| Nr. | Aktion | Erfolgskriterium |
|---|---|---|
| Z1 | In einem gebundenen Chat das Backend per DevTools auf ein anderes setzen (`#chat-backend` freigeben, Wert ändern) und senden | Fehler „Chat ist an opencode gebunden; für … einen neuen Chat starten“; kein CLI-Lauf |
| Z2 | Zwei Tabs mit demselben Chat; in beiden kurz nacheinander senden | Zweiter erhält „in diesem Chat läuft bereits ein Auftrag“ |
| Z3 | Bridge stoppen, in einer Chat-Datei `session` auf `ses_ungueltig` setzen, Bridge starten, im Chat senden | Status `Fehler · Resume fehlgeschlagen: opencode hat Sitzung ses_ungueltig nicht fortgesetzt …`; `session` in der Datei bleibt `ses_ungueltig` (keine stille Neuanlage) |
| Z4 | `localStorage` auf eine nicht existierende UUID setzen, Reload | Meldung „Chat … nicht gefunden, neuer Chat angelegt“ |
| Z5 | Je ein Zwei-Nachrichten-Test mit Backend **Claude Code** und **Antigravity** in neuen Chats („Merke dir die Zahl 7. Nur JSON.“ → „Welche Zahl?“) | Zweite Antwort nennt 7; `session` gesetzt und bei der zweiten Nachricht gleich |
| Z6 | Canvas: Fenster ziehen, zoomen, Kante verbinden/lösen, Reload | Verhalten wie vorher, keine Konsolenfehler |
| Z7 | Im Chat-Ordner nach den Tests | keine `*.tmp`-Reste |

## 9. Abschlussbedingungen

Erledigt ist die Aufgabe erst, wenn **alle** Punkte gelten:

1. §7 komplett grün (Ergebnisse als `pass`/`fail` dokumentiert).
2. Abnahmetest 0–8 und Z1–Z7 bestanden, mit echten Beobachtungen (Sitzungs-IDs, Statuszeilen, Antwortauszüge). Kein Schritt als bestanden gemeldet, der nicht ausgeführt wurde.
3. Nur nachweisbare Fehler behoben; jede Korrektur mit Ursache in `PROTOKOLL.md` §9 eingetragen (inkl. `cmd.exe`/`resolveCLI`).
4. `architecture_manifest.md`: §6 „Sitzungsfortsetzung“ mit dem tatsächlichen Prüfergebnis, Baum um `resolveCLI` ergänzt, §5 Änderungseintrag.
5. Testprozesse (8011, 9222) beendet, Test-Chat `4813a40c-…` gelöscht, keine Scratch-Dateien im Repo (`git status --short` zeigt nur die Dateien aus §3 und die vorbestehenden User-Änderungen).
6. Produktive Bridge auf 8001 läuft mit neuem Code (Startlog aus §5 sichtbar).
7. `HANDOVER.md` gelöscht, nachdem der User das Ergebnis abgenommen hat.

## 10. Bekannte Einschränkungen (bewusst, keine Fehler im Sinne von §0)

- Live-Ausgabe erscheint nur in dem Tab, der den Lauf gestartet hat; andere Tabs sehen sie nach einem Reload (Status „läuft in anderem Tab“).
- Reload **während** eines Laufs schließt den Socket und bricht den Lauf ab (Verhalten wie vorher).
- „Neuer Chat“ während eines eigenen Laufs: Der Lauf endet im alten Chat; neue Prompts in derselben Verbindung werden bis dahin mit „es läuft bereits ein Auftrag“ abgelehnt.
- `/lies`-Ausgaben werden nicht im Chat-Verlauf gespeichert.
- Server-Verlauf ist unbegrenzt, die Anzeige zeigt die letzten 300 Einträge (`CHAT_MAX`).
- opencode zeigt im JSON-Modus nur Text- und Fehler-Events; die früheren Tool-Zeilen (`→ Read …`) entfallen. Claude zeigt wie vorher nur das Endergebnis.
- Schlägt der **erste** Lauf eines Chats ohne Sitzung fehl, bleibt der Chat an das Backend gebunden; die nächste Nachricht startet sichtbar eine „neue Sitzung“.
- Umfang der Änderung liegt über Aufgabengröße M (`session_guide.md`); `devagent/devagent.go` hat jetzt ca. 730 Zeilen.
