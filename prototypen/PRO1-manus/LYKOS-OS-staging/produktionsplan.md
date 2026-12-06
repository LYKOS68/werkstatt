# Produktionsplan LYKOS-OS MVP

Format: `ID | ZWECK | IST | SOLL | DATEIEN/SCHNITTSTELLEN | ABHÄNGIGKEITEN | AUFGABEN | NICHT-ZIELE | ABNAHME/TEST | STATUS`

`CORE-01 | Systemstart persistieren | process_start pro Prozessstart | Neustart lesbar | Main.go:newApp,record,events | SQLite | Schema initialisieren; Start-Ereignis schreiben | kein künstlicher Refresh-Start | go test; SQLite-Datei nach Neustart prüfen | umgesetzt/getestet`

`CORE-02 | Signal verarbeiten | Text validieren; Wortzahl; Korrelation | Eingang/Fehler/Ergebnis gemeinsam nachweisen | Main.go:Signal | SQLite, Wails binding | Guard Clauses; bounded execution; Meldung bereinigen | kein LLM; keine Rekursion; keine Selbstmodifikation | leerer Text muss Fehler liefern; gültiger Text word_count liefern | umgesetzt/getestet`

`CORE-03 | Ereignisvertrag | ID, Zeit, Session, Korrelation, Quelle, Typ, Status, Dauer | zentraler Schreibweg | Main.go:Event,record | SQLite | ein Format; begrenzte Meldung | keine Secrets/private Volltexte | Snapshot zeigt Zuordnung | umgesetzt/getestet`

`COCKPIT-01 | Signalfluss | reale Einheiten und Verarbeitung | keine erfundene Karte | frontend/index.html,app.js | Wails binding | nur vorhandene Einheiten zeigen | keine Reifegradgrafik | Sichtprüfung + Signal testen | umgesetzt`

`COCKPIT-02 | Ereignisse | letzte 200 Events | Zeit/Quelle/Vorgang/Status/Korrelation | frontend/app.js | GetSnapshot | tabellarisch darstellen | keine Log-Lawine | erfolgreicher/fehlerhafter Test sichtbar | umgesetzt`

`COCKPIT-03 | Änderungen/Checks | PH-01/PH-02 UNKNOWN | ehrlicher Anbindungsstatus | frontend/index.html | keine | Platzhalter markieren | keine vorgetäuschte Überwachung | UNKNOWN sichtbar | umgesetzt`

`COCKPIT-04 | Nutzung | Starts, Signal ok/Fehler, Laufzeit | gespeicherte Ereignisse; keine Doppelzählung | Main.go:GetSnapshot | SQLite | DISTINCT correlation_id zählen | keine Erfolgsquote/Reifegrad | Fehlersignal zählt einmal | umgesetzt/getestet`

`COCKPIT-05 | Soll↔Ist | drei versionierte Ziele mit Status | Status + Nachweis + Zeitpunkt | Main.go:goals,SetGoalStatus | SQLite | Statuswerte begrenzen; Nachweis speichern | kein pauschaler Prozentwert | persistierter Status nach Neustart | umgesetzt/teilgetestet`

`THEME-01 | Farbzustand | rot/blau/grün | ein Token-System; Auswahl lokal | Main.go:SetTheme,frontend/style.css/app.js | SQLite + localStorage | gültige Werte begrenzen | keine drei Designs/Bilder | Theme nach Neustart behalten | umgesetzt/getestet`

`PH-01 | CODEZUSTAND / DIFFS | nicht implementiert | gespeicherte Snapshots; Hash-Diff | später getrenntes Modul | Projektordnerzugriff | Ticket erstellen; Ausschlüsse definieren | kein Zeilen-Diff behaupten | eigene Abnahme nach Implementierung | geplant`

`PH-02 | CHECK-ANBINDUNG | nicht implementiert | Test/Build mit Exitcode/Zeitpunkt | später kontrollierte Schnittstelle | lokales CLI | keine freien Shell-Befehle | keine CLI-Aktivität behaupten | echter Testlauf nachreichen | geplant`

`PH-03 | RAP-LAB / REIMARCHIV | nicht implementiert | getrennte Quelle/Rechte | späteres Modul | Datenmodell | Quellen/Nutzungsrechte klären | keine Internet-Sammlung im MVP | eigene Abnahme | geplant`

`PH-04 | BAUSTEINE / GENERATOR | nicht implementiert | regelbasierte Fragmente | späteres Modul | SQLite | Kombinationen definieren | kein LLM | eigene Abnahme | geplant`

`PH-05 | PROMPT-ARCHIV / GRIMOIRE | nicht implementiert | Archiv mit Tags/Beziehungen | späteres Modul | SQLite | Schema definieren | kein KI-Kern | eigene Abnahme | geplant`

`PH-06 | SESSIONPROTOKOLLE | nicht implementiert | Entwicklungsbefunde getrennt von Runtime | späteres Modul | SQLite | Vertrag definieren | keine Vermischung | eigene Abnahme | geplant`

`PH-07 | AUTOMATIONEN | nicht implementiert | deterministische Workflows | späteres Modul | kontrollierte Runner | erlaubte Aktionen definieren | kein Löschen/Push im MVP | Sicherheitsreview | geplant`

`PH-08 | ZIELE / PRODUKTE / RESSOURCEN | nicht implementiert | versionierte Planungsdaten | späteres Modul | SQLite | Messdefinitionen festlegen | keine Einkommensversprechen | Daten-/Grenzentest | geplant`

## Reihenfolge

`NÄCHSTER: Windows-Build/-Start lokal prüfen → Datenfehler-UI testen → PH-02 nur mit Sicherheitsvertrag → PH-01 Snapshot-Vertrag → erst danach fachliche Archive.`
