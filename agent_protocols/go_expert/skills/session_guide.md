# Skill: Sitzungsleitfaden

Ladeschritt 1b. Hier wird festgelegt, wie eine Sitzung (Richtwert 2 h) geplant, eingeteilt und abgeschlossen wird. Gilt für jedes Interface.

## Zwei Ebenen

| Ebene | Für wen | Sprache | Inhalt |
|---|---|---|---|
| Plan (Teil A) | Nutzer | einfaches Deutsch, kein Fachchinesisch | Stand, Richtung, Ziel der Sitzung, Entscheidungen ⚑ |
| Leitfaden (Teil B) | Agent | Fachsprache aus dem Manifest | Phasen, Aufgabengrößen, Kurzschritte |
| Rückmeldung | Nutzer | einfaches Deutsch | was jetzt geht, was offen ist, nächste Sitzung |

Plan und Rückmeldung sind die Ausnahme vom JSON-Format (`prime_directive.md` §3). Alles dazwischen bleibt JSON.

## Ablauf

1. Sitzungsbeginn: Plan (Teil A) + Leitfaden (Teil B) nach den Vorlagen unten erstellen, im Chat vorlegen.
2. Kein Code, bevor der Nutzer den Plan freigibt.
3. Phasen der Reihe nach abarbeiten, ein Commit pro Phase.
4. Bei jeder ⚑-Entscheidung stoppen und warten.
5. Sitzungsende: Rückmeldung, Vorschlag für die nächste Sitzung.

## Aufgabengrößen

| Größe | Zeit | Dateien | Zeilen | In einer Sitzung |
|---|---|---|---|---|
| S | ≤ 10 min | 1 | ≤ 30 | erlaubt |
| M | ≤ 30 min | ≤ 2 | ≤ 120 | erlaubt, höchstens 3 |
| L | > 30 min | > 2 | > 120 | verboten → in M zerlegen oder verschieben |

## Phasen

| Phase | Zweck | Zeit | Größe | Kürzbar |
|---|---|---|---|---|
| 0 Start | `git pull`, Build-Check, Manifest-Abgleich | 10 min | S | nein |
| 1 Altlast | offene Punkte aus §6 Komponentenstatus schließen | ≤ 20 min | S | ja |
| 2 Kern | Hauptaufgabe der Sitzung | ≤ 40 min | M | nein |
| 3 Anbindung | Gegenstück (Frontend ↔ Go), echter Lauf | ≤ 25 min | M | ja, auf Prüfung kürzen |
| 4 Abschluss | Checks, Manifest, Commit, Push, Rückmeldung | 25 min | S | nie |

Summe ≤ 120 min. Ist die Zeit knapp, wird Phase 3 gekürzt, dann Phase 1. Phase 4 wird nie gekürzt.

## Kurzschritt-Format

Ein Kurzschritt pro Zeile, nummeriert über die ganze Sitzung:

```
<Nr>. [S|M] <Aktion> → <Prüfkriterium>? Nein → <Reaktion>
```

- Erst prüfen, dann handeln. Jeder Schritt hat genau ein Prüfkriterium.
- Prüfkriterium schlägt fehl → Stopp + Meldung. Keinen Umweg suchen.
- ⚑ vor einem Schritt = Freigabe des Nutzers nötig (neues Package, neue Route, neuer Nachrichtentyp, Speicherformat).
- Manifest-Schritte stehen **vor** dem Code-Schritt, den sie erlauben (`prime_directive.md` §9.2).

## Vorlage Teil A

```
Wo wir stehen:   <2 Sätze>
Wohin es geht:   <Modul aus Manifest §1 Zielstruktur, 1–2 Sätze>
Diese Sitzung:   <was danach geht, 1–2 Sätze>
Entscheidungen:  <Anzahl ⚑>
```

## Vorlage Teil B

```
Phase 0 – Start (10 min, S)
1. [S] git pull → Stand = origin/main? Nein → Stopp
2. [S] go build ./... + go vet + node --check web/*.js → grün? Nein → nur reparieren
3. [S] Manifest §6 gegen git status → Abweichung? Ja → CODE_DRIFT notieren
Phase 1 – Altlast …
Phase 2 – Kern …
Phase 3 – Anbindung …
Phase 4 – Abschluss (25 min, S)
n.   [S] gofmt, go vet, go build, go test, node --check → checks ausgefüllt
n+1. [S] Manifest §5 + §6 → jede Datei unter agent_protocols/ im Manifest?
n+2. [S] Commit pro Phase, push frontend + main
n+3. [S] Rückmeldung in einfacher Sprache
```
