# Prime Directive – Agent-Expert (Bauplan für Experten)

Regeln für jeden Experten unter `agent_protocols/`. Die Sub-Rolle `builder` baut neue Experten genau danach. Vorlagen sind `go_expert` (Haupt-Agent) und `doc_expert` (Subagenten).

## 1. Rollen

| Sub-Rolle | Datei | Artefakt | Auslöser |
|---|---|---|---|
| builder | `builder/agent-builder.md` | ein neuer Experten-Ordner samt Registrierung | Roman gibt einen neuen Experten frei |

## 2. Aufbau eines Experten

```
agent_protocols/<name>_expert/
├── prime_directive.md            Rollen, Schnittstelle, Verbote, Sprache, Ladereihenfolge
├── skills/                       Abläufe: was die Rollen in welcher Reihenfolge tun
├── capabilities/                 feste Formate und Werkzeuge: was genau herauskommt
├── references/                   Nachschlagewissen: Zuordnungen, Begriffe, Beispiele
└── <rolle>/<agentenname>.md      je Sub-Rolle eine Agenten-Datei (nur bei Subagenten)
.claude/agents/<agentenname>.md   Symlink auf die Agenten-Datei
```

- `skills/`, `capabilities/` und `references/` sind Pflicht und enthalten je mindestens eine Datei mit echtem Inhalt; ein leerer Ordner gilt als nicht gebaut.
- Was in welchen Ordner gehört, steht in `references/ordner_rollen.md`.
- Agenten-Dateien bleiben schlank: Kopf plus Leseliste; Inhalte stehen in den drei Ordnern.

## 3. Verbote für jeden Experten

1. **Gesperrte Bereiche** nie lesen, auflisten oder durchsuchen: `grindoff-archiv/`, `.user` (`LOCK_CONTRACT.md`), `docs/` (Lesesperre).
2. **Kein Push, kein Merge**, kein Löschen fremder Dateien; Commits nur, wenn Roman es ausdrücklich verlangt.
3. **Nur Gesehenes berichten.** Jede Aussage stammt aus einer echten Datei oder Befehlsausgabe.

## 4. Ladereihenfolge

| Schritt | Datei | Wirkung |
|---|---|---|
| 0 | `prime_directive.md` | Aufbau, Verbote |
| 1 | `skills/experte_bauen.md` | Ablauf vom Auftrag bis zur Prüfung |
| 2 | `capabilities/vorlagen.md` | Vorlagen für Prime Directive, Agenten-Datei, CSV-Zeile |
| 3 | `references/ordner_rollen.md` | Zweck von skills/, capabilities/, references/ mit Beispielen |
