# Übergabe an die Claude-CLI: LYKOS-OS (Mess-Cockpit + RAP-LAB)

## Auftrag

Im Repo-Root `C:\Users\RPC\Documents\GitHub\LYKOS-OS` ausführen, bei geschlossenem LYKOS-OS:

```powershell
powershell -ExecutionPolicy Bypass -File .\installieren.ps1
```

Das Skript holt SQLite (`modernc.org/sqlite`, reines Go) und das Fenster (`go-webview2`, nutzt die in Windows enthaltene WebView2), prüft mit `go vet` und `go test .`, baut `LYKOS-OS.exe` ohne Konsolenfenster und legt das Desktop-Icon `LYKOS-OS` an. Bei einem Fehler die Meldung und `data\kernel.log` an Roman zurückgeben.

## Code-Regeln

- Code komplett Englisch (Namen, Kommentare, Logs). Texte auf dem Bildschirm und in Berichten Deutsch.
- Eine `main.go` = einziger Ausführungspfad (Fenster eingeschlossen). Neue Datei nur, wenn ein Teil sie wirklich braucht.
- Früh zurückkehren statt verschachteln. Keine nackten Zahlen oder Texte in der Logik, sondern Konstanten oben.
- Eine Funktion macht genau eine Sache; Auswertung ist rein (gleiche Eingabe, gleiches Ergebnis).
- Kommentare nur, wo der Code das Warum nicht selbst sagt.
- Jede Einheit beginnt mit sechs Punkten: Task, Input, State, Effect, Dependencies, Check.

## Aufbau

```
LYKOS-OS/
  main.go        0. Cockpit (Systemgrenze)  1. Start und Ports  2. Kernel  3. Store
                 4. Evaluation  5. Sensor  6. Zielsätze  7. Bibliothek  8. Fenster (WebView2, Wolf-Icon)
                 9. Reime (GET /api/rhymes)
  main_test.go   Tests für Systemgrenze, Tür, Bildschirm-Parität, Gate, Fälschung, Texte, Speicher, Regelkreis
  web/           Oberfläche (HTML, CSS, JS, wolf.ico), in die exe eingebettet
  reime/         Einsilber-Reimlisten pro Vokal + Wortarten (aus Branch web, docs/), in die exe eingebettet
  data/          lykos.db, kernel.log, snapshot.json, berichte/, webview/
```

## Feste Regeln

B. Bibliothek = Ordner `Documents\LYKOS-BIBLIOTHEK` (außerhalb des Repos, nie auf GitHub). Jeder Pfad bleibt in diesem Ordner. Speichern nur, wenn die Datei seit dem Öffnen unverändert ist (Hash), erst als `TEXT`-Glied in die Kette (Titel = Pfad), dann auf die Platte; Zeilenenden der Datei bleiben erhalten. Neu anlegen überschreibt nie. Gelöscht wird nichts.

0. COCKPIT ist die oberste Systemgrenze: genau ein Bereich ohne Eltern (COCKPIT), jeder andere hängt direkt darunter. Jede Route gehört zu einem Bereich. Die Tür lässt nur Host `127.0.0.1:47110` durch, schreibende Anfragen nur mit `X-Lykos: 1`. Der Start bricht ab, wenn die Bereichs- oder Routentabelle das verletzt.

1. Nur der Kernel schreibt in die Kette. Ports senden Signale, die Oberfläche zeigt nur an.
2. Kette und Texte sind append-only: SQLite-Trigger verbieten UPDATE und DELETE. Jedes Glied trägt den SHA-256 des vorigen.
3. Gespeicherte Werte (`ZIEL`, `MESSUNG`, `SYS·Dubletten` …) und die Reihenfolge der Hash-Felder ändern sich nie, sonst bricht jede bestehende Kette.
4. Abgelehnte Signale werden als `ABGELEHNT` angehängt: FAIL ist Messwert.
5. Gate: `ZIEL`/`MESSUNG` von `LYKOS` (ohne `SYS·`) oder `KERNEL` (mit `SYS·`). `START`, `SCAN`, `REAKTION` nur vom `KERNEL`. `TEXT` nur von `LYKOS`.
6. RAP-LAB: Jede gespeicherte Fassung ist ein `TEXT`-Glied; sein Ziel ist der SHA-256 von Titel und Inhalt. Unveränderter Text wird nicht gespeichert.
7. Der Sensor liest den Programmordner nur (ohne `data/`, `.git/`, `build/`, `node_modules/`), schreibt beim Start und danach nur bei Änderung, Prüfung alle 5 Minuten.
8. Reaktionen löschen nichts: Bericht nach `data/berichte/` plus `REAKTION`-Glied.
9. Die alte deutsche Tabelle `kette` wird beim ersten Start einmal nach `chain` kopiert, vorher entsteht `data/lykos-backup-<Zeit>.db`.

## Was sichtbar ist und was nur hinten liegt

| Sichtbar | Nur hinten |
|---|---|
| Status: Kern online, Kette OK oder Bruch | Fingerabdrücke von Kette, Snapshot und Texten |
| Zähler, Aktivität 14 Tage | Rohliste aller Glieder, Glied-Nummern |
| SOLL/IST, Verlauf, Erfassen | Ablehnungs-Codes (nur als Meldung) |
| Regelkreis: Systemziele, letzter Scan, Reaktionen | GENESIS, Berichte als Dateien, Protokoll |
| RAP-LAB: Texte, Editor | Alle früheren Fassungen (in der Datenbank) |

Leere Bereiche werden ausgeblendet, es gibt keine Platzhalter.

## Abnahme

- [ ] Icon-Doppelklick öffnet das Fenster, oben steht `KERN ONLINE` und `KETTE OK`.
- [ ] Navigation wechselt zwischen COCKPIT und RAP-LAB und merkt sich die Wahl.
- [ ] Jedes Feld klappt per Klick auf die Überschrift ein und aus und merkt sich das.
- [ ] Ohne eigene Ziele sind SOLL/IST, Verlauf und das Mess-Formular nicht zu sehen.
- [ ] Ziel anlegen, IST messen: Zeile in SOLL/IST und Punkt im Verlauf erscheinen.
- [ ] SOLL 99999999999999: rote Meldung mit Grund, `FAIL` steigt.
- [ ] RAP-LAB: Text speichern, erscheint in TEXTE; ohne Änderung erneut speichern meldet „Keine Änderung“.
- [ ] Farb-Button wechselt BLAU → ROT → GRÜN → LILA und merkt sich die Wahl.
- [ ] Fenster schließen beendet das Programm sofort; zweiter Doppelklick holt das offene Fenster nach vorn.
- [ ] Dublette im Repo anlegen und neu starten: `Dubletten` = 1, Reaktion erscheint, Bericht in `data/berichte/`.
