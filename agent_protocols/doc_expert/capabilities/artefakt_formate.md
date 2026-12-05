# Capability: Artefakt-Formate

Feste Ausgabeformen aller Sub-Rollen von `doc_expert`. Jede Rolle gibt genau ihr Format zurück, als reinen Text ohne Codeblock.

## Commit-Message (writer)

```
<Bereich>: <was sich ändert, ein Satz, höchstens 100 Zeichen>

<optional 1–3 Zeilen: warum oder was zu beachten ist>
```

- `<Bereich>` aus `references/bereiche.md`.
- Leersatz: `Keine Änderungen zum Committen.`

## Sitzungsprotokoll (protokoll)

```
Sitzung <Datum> · Branch <Name>

Gebaut
- <Ergebnis in einfacher Sprache> (<Commit-Hash>)

Geprüft
- <welche Prüfungen laut Commit oder Auftrag gelaufen sind>

Offen
- <nicht committete Änderungen, ausstehende Pushes, bekannte Lücken>

Nächster Schritt
- <ein Vorschlag, eine Zeile>
```

- Höchstens 6 Punkte unter „Gebaut“; zusammengehörige Commits werden ein Punkt.
- Leersatz: `Keine Sitzungsdaten gefunden.`
