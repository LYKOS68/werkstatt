# ANLEITUNG · Regelwerk für lokale CLI (Claude/OpenCode)

GELTUNG: jede Sitzung im Repo `C:\Users\RPC\Documents\GitHub\LYKOS-OS`. Vor Arbeit lesen: dieses Dokument, produktionsplan.md, ARCHITEKTUR.md.

## R0 SITZUNG
R0.1 EINE kleine Einheit pro Sitzung · Ticket-ID nennen · kein Ticket → nachfragen.
R0.2 VOR Änderung: vorhandene Struktur prüfen (`git status`, betroffene Abschnitte in Main.go §01–§10 lesen). Wiederverwenden > neu bauen.
R0.3 KEIN unbeauftragtes Refactoring · KEIN Frameworkwechsel · KEINE Massenänderung · KEIN Löschen · KEIN Commit/Push ohne Auftrag.

## R1 BAUKETTE
R1.1 Neuer Code → neuer nummerierter Abschnitt in Main.go.
R1.2 Neue .go-Datei NUR bei Nachweis: eigenes Datenmodell + eigene Tests + eigene Verantwortung. Gehört zum Prozess-Lebenszyklus → bleibt `package main`. Sonst `internal/<name>`. Größe allein ≠ Grund.
R1.3 Auslagerung dokumentieren: produktionsplan.md BAUKETTE + Begründung.
R1.4 Monolith-Import: nie ganz übernehmen. Ablauf = 1 Funktion extrahieren → Schnittstelle (6 Punkte) → Test → integrieren → Ereignis anbinden.

## R2 CODE (Go, englisch; Deutsch nur in UI-Texten)
R2.1 Guard Clauses: Fehlerfälle zuerst, `return` früh, Hauptpfad flach. Max. 2 Einrückungsebenen im Hauptpfad.
R2.2 Keine Magic Numbers/Strings → benannte Konstanten (§02/§03).
R2.3 Reine Funktionen wo möglich: gleicher Input = gleicher Output. Zeit/IDs nur über injizierte `Clock`/`IDGen`.
R2.4 Keine globalen veränderlichen Zustände. Zustand gehört `Core`/`Server`.
R2.5 Einheit beschreiben (Kommentar/Ticket): AUFGABE (1 Verb) · EINGABE · ZUSTAND (liest/schreibt) · WIRKUNG · ABHÄNGIGKEITEN · PRÜFUNG.
R2.6 Fehler nie verschlucken. Schreibfehler → sichtbar (StorageHealth/HTTP-Fehler).
R2.7 Ereignisse NUR über `Core.record`. Kein eigenes Logformat. Kein Rohinhalt, keine Secrets in `detail`.

## R3 GRENZEN CORE/FRONTEND
R3.1 Fachlogik, Zählung, Regeln = Go. Frontend zeigt nur bestätigte Antworten.
R3.2 Frontend: `textContent`, nie `innerHTML` mit Daten. Keine externen Ressourcen (CSP).
R3.3 Kein freier Shell-Befehl aus dem Frontend. Externe Prozesse nur mit fester Allowlist.

## R4 DATEN
R4.1 Schemaänderung → `SchemaVersion`++ + Migration + Backup vorher + Migrationstest.
R4.2 Bestehende Daten nie überschreiben/löschen. Defekte DB → degradieren, melden.
R4.3 Nicht ins Git: `lykos-data/`, `*.db*`, `dist/`, `instance.json`, `.env*`, private Archive (siehe .gitignore).
R4.4 Unbekannt = `nil`/„nicht erfasst“, nie 0. Demo-Daten nur in eigenem, beschrifteten Modus.

## R5 PRÜFEN
R5.1 Nach jeder Änderung: `gofmt -l .` leer · `go vet ./...` · `go test -count=1 ./...`.
R5.2 Neue Funktion = neuer Test (Erfolgsfall + Fehlerfall). UI-Änderung = Sichtprüfung beschreiben.
R5.3 Nicht ausführbarer Test → als OFFEN melden, nie als bestanden.
R5.4 Ziel „geprüft“ nur mit Nachweis (Testname + Ergebnis + Datum).

## R6 RÜCKMELDUNG (Pflichtformat)
```
GEÄNDERT: <datei>:<zeile> – <was>
BEFUND:   <beobachtet>
TESTS:    <befehl> → <ergebnis>
RISIKEN:  <offen>
NÄCHSTER SCHRITT: <1 kleines Ticket>
```
