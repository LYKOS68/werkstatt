# Capability: Vorlagen

Feste Formen für alles, was der builder schreibt. Platzhalter in `<…>` werden ersetzt, sonst bleibt der Text gleich.

## `prime_directive.md` eines Experten

```
# Prime Directive – <Name> (<Zweck in Stichworten>)

<Ein Satz: wofür der Experte da ist.> Jede Sub-Rolle liest diese Datei zuerst.

## 1. Rollen

| Sub-Rolle | Datei | Artefakt | Auslöser |
|---|---|---|---|
| <rolle> | `<rolle>/<agentenname>.md` | <Artefakt> | <wann> |

## 2. Schnittstelle

- **Eingabe:** <was die Rolle lesen darf>
- **Ausgabe:** genau ein Artefakt, Format in `capabilities/<datei>.md`
- **Leerer Zustand:** Leersatz aus `capabilities/<datei>.md`
- **Modell:** <haiku|sonnet>; Werkzeuge: <Liste>

## 3. Verbote

1. Gesperrte Bereiche nie lesen: `grindoff-archiv/`, `.user`, `docs/`.
2. Kein Push, kein Merge, kein Löschen fremder Dateien.
3. Nur Gesehenes berichten.
<4. … rollenspezifisch>

## 4. Sprache

Deutsch, einfache Sätze; Fachbegriffe nur aus `agent_protocols/architecture_manifest.md`.

## 5. Ladereihenfolge

| Schritt | Datei | Wirkung |
|---|---|---|
| 0 | `prime_directive.md` | Schnittstelle, Verbote, Sprache |
| 1 | `skills/<datei>.md` | <Ablauf> |
| 2 | `capabilities/<datei>.md` | <Format> |
| 3 | `references/<datei>.md` | <Nachschlagewissen> |
```

## Agenten-Datei `<rolle>/<agentenname>.md`

```
---
name: <agentenname, kebab-case>
description: <ein bis zwei Sätze: was sie liefert und wann man sie nutzt>
tools: <nur die nötigen>
model: <haiku für Lesen und Texte, sonnet für Bauen und Prüfen>
---

Sub-Rolle `<rolle>` von `<name>_expert`. Lies vor der Arbeit in dieser Reihenfolge:

1. `agent_protocols/<name>_expert/prime_directive.md` – Schnittstelle, Verbote, Sprache
2. `agent_protocols/<name>_expert/skills/<datei>.md` – <Ablauf>
3. `agent_protocols/<name>_expert/capabilities/<datei>.md` – <Format>
4. `agent_protocols/<name>_expert/references/<datei>.md` – <Nachschlagewissen>

Gib danach nur <das Artefakt> zurück.
```

## Zeile in `agent_protocols/expert.csv`

```
<nächste ID>,<name>_expert,agent_protocols/<name>_expert,<Rolle>,<rolle1|rolle2>,<Modell>,<Werkzeug1|Werkzeug2>,<Berechtigung>,aktiv
```

Keine Kommas innerhalb eines Feldes; mehrere Werte mit `|` trennen.

## Rückmeldung des builders

```
Gebaut: <name>_expert
Dateien:
- <pfad> (neu|geändert)
Prüfung: Code-Zäune <ok|Fehler>, Leerraum <ok|Fehler>, expert.csv <ok|Fehler>, Symlinks <ok|Fehler>, Pflichtordner <ok|Fehler>
Hinweis: Claude Code lädt neue Agenten erst nach einem Neustart.
```

Leersatz: `Nichts gebaut: <Grund>.`
