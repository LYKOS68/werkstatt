# Projekt-Umbau: RAP-LAB → LYKOS-OS

Start: 2026-12-05. Designgrundlage: Schwarz, Blutrot, rote Neon-Konturen, Scanlines, Pixel-Schrift, Wolf.

## Die fünf Schritte

### 1/5 – Bestehende RAP-LAB-Oberfläche als Ausgangsbasis sichern
> „Die aktuelle Oberfläche und den bestehenden Canvas als Grundlage beibehalten.“

Erfasse → prüfe → dokumentiere den aktuellen UI-Zustand → identifiziere Navigation, Canvas, RAP-Bereich und bestehende Funktionen → sichere den unveränderten Ausgangsstand → verbiete ungefragte Redesigns und Funktionsverluste.

Ziel: Bestehende Oberfläche erhalten und Erweiterungsgrundlage schaffen.

### 2/5 – HOME als zentralen Einstieg etablieren
> „Eine neue HOME- bzw. Gesamtansicht oberhalb des bisherigen RAP-Bereichs einrichten.“

Ergänze → integriere HOME in die obere Navigation → setze HOME als erste aufgerufene Startseite → verschiebe RAP in einen untergeordneten Bereich → erhalte dessen bestehende Funktionen → prüfe Navigation und Rückwege.

Ziel: HOME wird der zentrale Einstiegspunkt.

### 3/5 – KI-Chat als Entwicklungszentrale integrieren
> „Ein Chatfenster, über das ich direkt mit der KI kommunizieren kann.“

Integriere → stelle einen direkt erreichbaren Chat bereit → ermögliche natürliche Anweisungen → erfasse Projektkontext und aktuellen Systemzustand → verbinde die Kommunikation mit dem Entwicklungsbereich → trenne Vorschau, Anweisung und tatsächliche Ausführung.

Ziel: Eine zentrale KI-Schnittstelle zur Steuerung von RAP-LAB.

### 4/5 – Direkte Entwicklungssteuerung mit Rückkopplung
> „Die KI soll meine Anweisungen direkt umsetzen und den Aufbau darüber steuerbar machen.“

Interpretiere → gleiche jede Anweisung mit der ursprünglichen Zielsetzung ab → bestimme betroffene Funktionen und Dateien → führe ausschließlich freigegebene Änderungen aus → teste → messe → zeige Ergebnisse → wiederhole die Prüfschleife bis vollständige Parität mit der Anweisung erreicht ist.

Ziel: Nachweisbare Umsetzung statt bloßer Chat-Antworten.

### 5/5 – Radikal-reduktiver Abschluss
> „HOME ist Main. RAP bleibt Nebenbereich.“

Reduziere → entferne unnötige Navigation → bewahre bestehende Funktionen → priorisiere HOME und KI-Chat → vermeide Architektur auf Vorrat → prüfe den kleinsten funktionierenden Gesamtfluss.

Ziel: Eine zentrale Entwicklungszentrale mit minimalem Umbau.

## Verlauf

### 1/5 erledigt – Ausgangsstand gesichert
- Commit `ff0a8bc` mit Git-Marke `rap-lab-basis` (enthält schon den LYKOS-OS-Look). Zurück mit `git checkout rap-lab-basis`.
- Obere Leiste: Wolf + Name, Reiter Rap und Ökosystem, Reimsuche, Vokal-Sprünge, Wortart-Filter, Kanten-Steuerung, Zoom.
- Canvas: Vokal-Fenster, Verschieben, Zoomen, gemerkte Kanten (im Browser gespeichert), Linien für gemeinsame Wörter.
- Server: `GET /api/words`, `GET/PUT /api/eco`.
- Lücken: Die Reiter Rap und Ökosystem tun noch nichts. Die Ökosystem-Knöpfe (+ Agent, + Skill, + Plugin, Sichern) sind nicht angebunden.

### 2/5 umgesetzt – HOME als Startseite (noch nicht committet, Sichtprüfung offen)
- Obere Leiste: neuer erster Reiter **HOME**, danach Rap. Ein Klick auf Wolf oder Namen führt ebenfalls zu HOME.
- HOME ist die Startseite: großer Wolf, LYKOS-OS, Kachel **RAP-LAB**, die in den Rap-Bereich führt.
- RAP ist jetzt ein Bereich unter HOME. Er bleibt im Hintergrund geladen, daher bleiben Suche, Zoom und Kanten beim Hin- und Herwechseln erhalten.
- Rückwege: Die Adresse merkt den Bereich (`#home`, `#rap`). Neu laden und der Zurück-Knopf des Browsers funktionieren.
- Suche, Filter, Kanten- und Zoom-Knöpfe erscheinen nur im Rap-Bereich. Die toten Ökosystem-Knöpfe sind ausgeblendet, der Reiter Ökosystem bleibt ohne Wirkung bis Schritt 5.
- Geprüft: Server liefert Seite und Skript aus, `app.js` ohne Syntaxfehler. Im Browser angesehen: noch nicht.
- Nachtrag: vom User freigegeben und committet (`4677e05`).

## Runde 2: KI-Anbieter und Chat (zweiter 5-Schritte-Plan vom User)
Kurzfassung des Plans: Schritt 2 übernehmen → OpenCode und Antigravity für einfache Aufgaben → OpenCode mit freier Modellwahl (auch Hermes Nous, Claude) → Claude-CLI nur für Schweres → radikal reduzieren, jeden Aufruf echt testen.

### Stand der Anbieter (echt geprüft am 2026-12-05)
- **OpenCode** 1.19.0: läuft. Zwölf kostenlose Modelle (`opencode/…-free`, `big-pickle`). Testfrage nach der Server-Datei: Antwort „main.go“ in 23,5 s.
- **Claude-CLI**: läuft. Gleiche Testfrage: „main.go“ in 13,5 s. Kostet Tokens aus dem Abo.
- **Antigravity** (`agy`): Der Aufruf funktioniert, aber das Google-Konto ist noch nicht freigeschaltet („account is not eligible … verify your account“). Muss der User einmal im Browser bestätigen.
- **Hermes Nous / Claude über OpenCode**: In OpenCode ist dafür noch kein Anbieter eingerichtet. Braucht einen Zugang (z. B. API-Schlüssel), offen.

### Chat umgesetzt (noch nicht committet)
- HOME hat jetzt das Fenster **KI-ZENTRALE** unter der RAP-LAB-Kachel. Auswahl: Auto (kostenlos über OpenCode), jedes OpenCode-Modell, Antigravity, Claude (als teuer markiert).
- Kostenregel: Auto geht immer an das kostenlose OpenCode. Claude läuft nur, wenn man es ausdrücklich auswählt.
- Nur Beratung: Jede KI läuft in ihrem Planungsmodus und bekommt den Hinweis, nichts zu ändern. Ausführen kommt erst mit der Freigabe-Schleife.
- Sicherheit: Der Chat antwortet nur auf demselben Gerät (localhost). Andere Geräte im WLAN bekommen eine Absage, weil der Chat Programme auf diesem Rechner startet.
- Neue Dateien: `chat.go` (Server), `web/chat.js` (Fenster). Geändert: `main.go` (zwei neue Adressen), `web/index.html`, `web/style.css`.
- Geprüft mit einem kurzen Test direkt am Server-Code: Fremdes Gerät → abgelehnt, leere Nachricht → abgelehnt, Modellliste → 12 Modelle, Auto und Claude → richtige Antwort. Im Browser angesehen: noch nicht, weil auf Port 8000 der alte Server des Users lief.

### Hermes geklärt (2026-12-05)
- Das alte Agent-Fenster (`devagent/`, entfernt in `f26a285`) rief OpenCode nur mit OpenCode-eigenen Modellen auf (`big-pickle`, `deepseek-…-free`). Hermes war dort nicht über OpenCode angebunden, in `opencode.json` stand kein Schlüssel.
- Hermes ist ein eigenes Programm auf dem Gerät: **Hermes Agent** v0.20.1, Anbieter Nous Portal, Modell `deepseek/deepseek-v4-pro-0813`. Es meldet sich per Login an, nicht mit einem festen Schlüssel.
- Echter Test `hermes chat -Q -q …`: „No access token found for Nous Portal login“. Der Login ist abgelaufen, der User muss `hermes model` einmal neu ausführen.
- Vorschlag: Hermes als eigene vierte Auswahl in die KI-ZENTRALE, statt einen Schlüssel in OpenCode zu kopieren.

### KI-Zentrale ändert Dateien direkt (2026-12-05, noch nicht committet)
- Neuer Schalter **Beraten / Ändern** im Chatfenster. Bei „Ändern“ laufen die CLIs in ihrem Bearbeitungsmodus: OpenCode `--agent build`, Antigravity `--mode accept-edits`, Claude `--permission-mode acceptEdits`. Zeitlimit 10 Minuten.
- Nach jedem Änderungs-Auftrag zeigt der Chat **„# geänderte Dateien“**: alle Dateien, die sich in diesem Lauf neu geändert haben (aus `git status`). Rückgängig machen geht mit Git.
- Die KI bekommt im Änderungs-Modus feste Grenzen: nur Datei-Werkzeuge, keine Terminal-Befehle, kein `grindoff-archiv/`, kein `.user`, kein `pck/`, kein Commit oder Push, kein Python.
- Fehler behoben: OpenCode und Claude laufen unter Windows über `.cmd`-Hüllen, die alles nach dem ersten Zeilenumbruch abschneiden. Die Anweisung kam deshalb nie an. Der Auftrag wird jetzt einzeilig übergeben (Zeilenumbrüche werden zu „ / “).
- **Hermes (Nous)**: war in OpenCode schon eingerichtet (Anbieter `hermes` in `~/.config/opencode/opencode.jsonc`, Schlüssel in OpenCodes `auth.json`). Die sieben Hermes-Modelle stehen jetzt als eigene Gruppe „kostet Guthaben“ in der Auswahl.
- **Antigravity**: Konto ist inzwischen freigeschaltet, `agy -p` antwortet.
- Echt geprüft über den Server-Code: kostenloses OpenCode, Hermes `deepseek-v4.1-flash` und Antigravity haben je eine Testdatei in `docs/` angelegt, die Liste der geänderten Dateien war jedes Mal richtig. Testdateien danach gelöscht. Claude im Änderungs-Modus nicht getestet (kostet Tokens). Im Browser angesehen: noch nicht, auf Port 8000 lief der alte Server.

### Big Pickle als Standard (2026-12-05, noch nicht committet)
- „Auto“ in der KI-Zentrale nutzt jetzt **Big Pickle** (`opencode/big-pickle`, kostenlos), ebenso jede Anfrage ohne gültiges Modell (`defaultModel` in `chat.go`).
- Kostenpflichtig (Hermes-Modelle, Claude) läuft nur, wenn man es ausdrücklich in der Auswahl wählt: für aufwendige oder schwere Aufgaben.
- Auch OpenCode selbst startet jetzt mit Big Pickle statt mit `hermes/claude-sonnet-4-6`: `model` und `small_model` in `~/.config/opencode/opencode.jsonc` umgestellt, Sicherung daneben als `opencode.jsonc.bak-2026-12-05`.

### Antigravity und Claude mit Modellwahl (2026-12-05)
- Die Auswahl hat jetzt je eine Gruppe für **Antigravity** (Modelle aus `agy models`: Gemini 4 Hydrogen low/medium/high/xhigh, kostenlos) und **Claude** (haiku, sonnet, opus, fable, kosten Tokens). „Standardmodell“ lässt die CLI bei ihrem eigenen Standard.
- Der Server gibt das Modell mit `--model` weiter und nimmt nur einfache Modellnamen an, damit kein Schalter eingeschleust werden kann.
- Echt geprüft: Antigravity mit `gemini-4-hydrogen-low` und Claude mit `haiku` haben im Änderungs-Modus je eine Testdatei angelegt, die Liste der geänderten Dateien war richtig. Testdateien danach gelöscht.

## Runde 3: Projekte und Tickets in der KI-Zentrale (2026-12-05, noch nicht committet)
Modell vom User: **Ticket** = eine User-Eingabe mit Budget aus Kontext, Aufgabengröße und Tokenkosten. **Projekt** = eine ganze Chat-Session = mindestens 30 Tickets zu einem großen Zielbereich. **Workspace** = rund 100 Projekte, gibt Ziele und Regeln vor. **Galerie** = Wissen, Vorlagen, Logs und Ergebnisse für alle Projekte.

### Umgesetzt
- Leiste **Projekt** in der KI-Zentrale: Auswahl, „+ Projekt“ (Name und Ziel), Zähler „Ticket x/30“. „Ohne Projekt“ bleibt möglich, wird aber nicht gezählt und nicht gespeichert.
- Jedes Projekt ist eine Datei `docs/projekte/<Datum-Uhrzeit>.json` mit Ziel, einer Sitzung pro KI und allen Tickets. Beim Öffnen eines Projekts erscheint sein ganzer Verlauf wieder im Chat.
- **Die KI erinnert sich:** Innerhalb eines Projekts setzt jede CLI ihre eigene Sitzung fort (OpenCode `--session`, Claude `--resume`, Antigravity `--conversation`).
- **Messung pro Ticket**, unter jeder Antwort sichtbar: Kontext-Tokens (alles, was die KI gelesen hat), Ausgabe-Tokens, Kosten in Dollar, Dauer, geänderte Dateien. Dafür laufen alle CLIs jetzt mit JSON-Ausgabe.
- Fehler behoben: Der Claude-Kurzname `haiku` lief in Wahrheit mit Sonnet (7 Cent statt 0,3 Cent für ein „OK“). Die Auswahl nutzt jetzt volle Namen (`claude-haiku-5-5` usw.).
- Neue Datei `project.go`, geändert `chat.go`, `main.go` (drei Adressen `/api/projects`), `web/chat.js`, `web/index.html`, `web/style.css`.
- Repariert im Zwischenumbau der KI-Zentrale: kaputtes „ß“ in „Vergrößern“ und ein überzähliges `</section>` in `index.html`.

### Echt geprüft (Server-Code, danach Testprojekt gelöscht)
| Ticket | KI | Antwort | Kontext | Ausgabe | Kosten |
|---|---|---|---|---|---|
| 1–2 | Big Pickle | OK → 41 | 22.859 / 23.120 | 165 / 3 | 0 |
| 3–4 | Claude Haiku | OK → 41 | 31.002 / 31.546 | 358 / 3 | 0,0033 $ / 0,0038 $ |
| 5–6 | Antigravity low | OK → 41 | 12.689 / 15.095 | 68 / 91 | 0 |
| 7 | Big Pickle, Ändern | Datei angelegt | 46.331 | – | 0 |

Auffällig: Schon ein „OK“ kostet über 20.000 Kontext-Tokens, weil jede KI zuerst `LOCK_CONTRACT.md`, `PCK-user.json` und `readme` liest. Im Browser angesehen: noch nicht.

## Übergabe an die nächste Sitzung (2026-12-05)
- **Stand:** KI-Zentrale mit Beraten/Ändern, Big Pickle als Standard, Modellwahl für OpenCode, Hermes, Antigravity und Claude, Projekte mit Tickets, Sitzungen und Messung pro Ticket. Alles echt geprüft, im Browser noch nicht angesehen.
- **Nächste Sitzung: Briefing.** Der User erklärt sein Konzept in eigenen Worten (ZTI, PCK-Modell mit Project/User/CLI, Schichten IK/OK/GK, Ticket → Projekt → Workspace → Galerie). Die KI schreibt mit als Datei in `pck/` und fragt bei Lücken nach. Startsatz: „Briefing für mein Konzept, schreib mit in `pck/`“.
- **Danach:** Audit des alten KI-Codes nach vier Gruppen (Es läuft wirklich, Fester Kern, Bewährt im Einsatz, Verständlich und übergebbar), je Kriterium 0/1/2 Punkte. Liegt der Code in `grindoff-archiv/`, nur mit ausdrücklicher Freigabe und genauer Ordnerangabe.
- **Offen:** atomares Speichern der Projektdateien (Zwischendatei + Umbenennen), Ablage-Regel für `.md`-Dateien (Workspace / Projekte / Galerie), leerer Ordner `branches/`, klickbare Links im Chat, Tippfehler „ÖKÖSYSTEM“ und „BUISSNESS“ im HOME-Untertitel (Text des Users), über 20.000 Kontext-Tokens pro Ticket durch die Pflicht-Startdateien.
