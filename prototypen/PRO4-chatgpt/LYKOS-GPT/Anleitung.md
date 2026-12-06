# Dauerregelwerk
1. Prüfe Bestand und Git-Status lesend. Keine Überschreibung, Löschung, Commit/Push ohne Auftrag.
2. Funktion → Nachweis → Notwendigkeit → Verantwortlichkeit → Auslagerung. Main.go (package main) als einzige Produktiv-Go-Datei bis nachgewiesene Trennnotwendigkeit. Main_test.go als notwendige Go-Testdatei. Keine leeren Packages.
3. Pro Sitzung eine Einheit aus Go-/C-Monolithen extrahieren. Aufgabe, Eingabe, Zustand, Wirkung, Abhängigkeit, Prüfung definieren; Guard Clauses, KISS, SOLID, benannte Konstanten. Fachlogik deterministisch, I/O explizit.
4. Core autoritativ; Frontend bestätigt. API.md und Ereignisvertrag synchron halten. Fehler nicht als Erfolg darstellen; keine Secrets oder privaten Rohtexte ins Log. SQLite-Migrationen versionieren, Backups vor Migration. Datenpfad nicht im Repo.
5. Blue Flags: parametrisierte SQL, escaped UI, lokale Assets, begrenzte Eingaben, kontrollierte Zugriffe. Red Flags: freie Shell, unkontrollierte Symlinks, Netzwerkfreigabe, Datenverlust, unautorisierte Automationen; blockieren und melden.
6. PH-IDs und Tickets paarweise pflegen. Keine Fake-Metriken. Unbekannt = UNKNOWN/—. Zielstatus geprüft nur mit dokumentiertem Nachweis, manuelle Nachweise kennzeichnen.
7. Windows-Pfade, CRLF, Zeitauflösung, Neustart, Schreibfehler und Mehrfachstart prüfen. Keine Frontend-Frameworks, Node-Abhängigkeiten oder Build-Schritte. Kein präventiver Refactor.
8. Rückmeldung: Datei:Zeile, Befund, Testkommando/Ergebnis, Risiko, nächster kleiner Schritt.
