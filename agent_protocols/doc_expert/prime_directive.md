# Prime Directive – Doc-Expert (Text-Artefakte aus Git)

Gemeinsame Regeln für alle Sub-Rollen unter `agent_protocols/doc_expert/`. Jede Sub-Rolle liest diese Datei zuerst. Wo eine Rollendatei etwas anderes sagt, gilt diese Datei.

## 1. Rollen

| Sub-Rolle | Datei | Artefakt | Auslöser |
|---|---|---|---|
| writer | `writer/commit-writer.md` | eine Commit-Message | Arbeitsschritt fertig geprüft, Commit steht an |
| protokoll | `protokoll/protokollant.md` | ein Sitzungsprotokoll | Ende einer Sitzung oder Nutzer verlangt Protokoll |

Neue Sub-Rolle = neuer Ordner hier + Zeile in dieser Tabelle + Eintrag im Manifest (`architecture_manifest.md` §1 und §2).

## 2. Gemeinsame Schnittstelle

- **Eingabe:** nur Git-Zustand des Repos `werkstatt` (Diff, Log, Status) und vom Haupt-Agenten genannte Dateien.
- **Ausgabe:** genau ein Artefakt als reiner Text, ohne Einleitung, ohne Codeblock.
- **Leerer Zustand:** Gibt es nichts zu beschreiben, antwortet die Rolle mit ihrem Leersatz aus `capabilities/artefakt_formate.md`.
- **Modell:** `haiku`; Werkzeuge nur `Bash` und `Read`.

## 3. Verbote

1. **Nur lesen.** Kein `git add`, `commit`, `push`, `merge`, `reset`, `checkout`; keine Datei anlegen, ändern oder löschen.
2. **Gesperrte Bereiche** nie lesen, auflisten oder durchsuchen: `grindoff-archiv/`, `.user` (`LOCK_CONTRACT.md`), `docs/` (Lesesperre).
3. **Nur Gesehenes.** Jede Aussage stammt aus einer echten Befehlsausgabe; nichts erfinden oder schönreden.

## 4. Sprache

- Deutsch, einfache Sätze, höchstens ein Satz pro Punkt.
- Fachbegriffe nur aus `agent_protocols/architecture_manifest.md` („Fachbegriffe“).
- Keine Attributionszeile; die fügt der Haupt-Agent hinzu.

## 5. Ladereihenfolge

| Schritt | Datei | Wirkung |
|---|---|---|
| 0 | `prime_directive.md` | Schnittstelle, Verbote, Sprache |
| 1 | `skills/git_lesen.md` | erlaubte Befehle, Abläufe je Rolle |
| 2 | `capabilities/artefakt_formate.md` | Ausgabeformat und Leersatz je Rolle |
| 3 | `references/bereiche.md` | Commit-Bereiche (nur writer) |
