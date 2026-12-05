# OFFGRIDYT – Kanal-Konzept & Bauplan

Kanal: **OFFGRIDYT** (`https://www.youtube.com/@offgrid68-tv`)  
Status: Kanal existiert bereits, startet jetzt mit dem Aufbau der ersten Video-Reihen.

---

## 1. Worum es auf OFFGRIDYT geht

Auf OFFGRIDYT baue ich als Nicht-Entwickler mit ein paar Tools, KI und einer klaren Idee Schritt für Schritt eigene Projekte — live, nachvollziehbar und ehrlich. Ich tue nicht so, als könnte ich schon alles, und verspreche nicht, dass jeder mit 20 Prompts zum Softwareentwickler wird.

Stattdessen zeigt der Kanal realistisch, **was mit KI tatsächlich möglich ist, wo sie wirklich hilft und wo man selbst mitdenken, prüfen und steuern muss**. Dahinter stehen mein Hintergrund aus Deutsch-Rap (`LYKOS` / FL Studio 21) und strukturiertes Bauen per KI-Prompts (Vibe Coding).

---

## 2. Konkrete Zielgruppe

OFFGRIDYT richtet sich nicht pauschal an alle, die sich irgendwie für KI interessieren, sondern vor allem an **Menschen, die selbst etwas erschaffen wollen, aber glauben, ihnen fehlen dafür die Fähigkeiten, das Geld oder der technische Hintergrund**.

- Dazu gehören auch junge Macher, die über Vibe Coding eigene Ideen umsetzen wollen, aber einen ehrlichen Realitätscheck statt Hype suchen.
- Sie haben neben Schule, Ausbildung oder Alltag wenig Zeit und kein großes Budget.
- Sie brauchen den sichtbaren Beweis auf Augenhöhe, wie weit man mit eigenem Kopf, klaren Entscheidungen und einfachen oder kostenlosen KI-Tools wirklich kommt.

---

## 3. Wieso sich OFFGRIDYT von anderen abhebt

- **Keine Prompt-Märchen:** Kein „Mit 20 Prompts zum Entwickler“- oder „Schnell reich“-Versprechen.
- **Ehrliche Grenze zwischen KI und Mensch:** OFFGRIDYT zeigt offen, welche Arbeit KI abnimmt, wo sie Fehler macht und an welchen Stellen eigenes Mitdenken unverzichtbar bleibt.
- **Reale Rahmenbedingungen:** Gebaut wird im echten Alltag (ca. 12 Stunden pro Woche, überschaubares Budget von 100–200 € im Monat), inklusive echter Rückschläge und nachprüfbarer Ergebnisse.
- **Eigener Stil:** Kein steriler Tech-Tutorial-Ton, sondern die Mischung aus logischem Systembau, Rap-Ehrlichkeit und praktischem Machen ohne Entwickler-Getue.

---

## 4. Wie konkrete Videos aussehen

Statt jedes Mal bei null ein Einzelthema zu suchen, stehen **große Bau-Projekte** und **feste Praxis-Formate** direkt nebeneinander:

- **Großprojekt-Baufolgen:** Jede Folge begleitet einen realen Meilenstein (Ziel → Umsetzung mit KI & eigenem Mitdenken → echter Test und ehrliches Fazit, was geklappt hat und wo man selbst eingreifen musste).
- **Feste Praxis-Formate direkt daneben:**
  - **Texte schreiben mit KI:** Wie man mit KI schnell und sauber Texte, Konzepte oder Song-Ideen erarbeitet, ohne beliebig zu klingen.
  - **Pipelines bauen mit KI:** Wie man einfache, wiederholbare Abläufe aufbaut, die Tools und Arbeitsschritte sinnvoll verbinden.
  - **Thematiken finden mit KI:** Wie man mit KI echte Themen entdeckt, eingrenzt und auf Substanz prüft.
- **Aus dem Bau abgeleitet:** Einfache Methoden, kleine Mini-Tools für den Eigenbedarf sowie Shorts zu echten Aha-Momenten, Bugs und Fixes.

---

## 5. Die drei großen Bau-Projekte

1. **RAP-LAB bauen** — Eigenes System und Community-Grundlage rund um Rap-Produktion und Workflows *(geplant)*.
2. **REIMARCHIV und GENERATOR bauen** — Strukturiertes Archiv für Reime/Texte plus eigener Generator *(im Bau in [main.go](main.go), `web/`, `docs/`, `devagent/`, `scripts/`, `agent_protocols/` und [PROTOKOLL.md](PROTOKOLL.md))*.
3. **PROMPT ARCHIV und SESSIONPROTOKOLLE bauen** — Geordnetes Archiv für funktionierende Prompts sowie nachvollziehbare Protokolle zu jeder Bau-Session *(geplant; Agenten-Grundlagen in `agent_protocols/` und [PROTOKOLL.md](PROTOKOLL.md))*.

*(Neue verbindliche Projektordner für noch nicht gestartete Projekte werden gemäß [LOCK_CONTRACT.md](LOCK_CONTRACT.md) erst nach User-Freigabe angelegt.)*

---

## 6. Wie wir das per KIs bauen

Alle Entscheidungen und Abnahmen laufen über klare Vorgaben von mir; die KIs setzen schrittweise um und liefern nur echte, geprüfte Resultate:

- **ChatGPT (Web):** Kostenlose und tokenfreie Voranalyse, Ideen-Schärfung, Ziel-Klärung und Entscheidungsabgleich vor dem Bau.
- **CLI-Werkzeuge in VS Code (`Antigravity CLI`, `opencode-cli`, `Claude-CLI`):** Schrittweiser Bau direkt im Projektordner, Datei-Erstellung, Tests und nachvollziehbare Verifikation — passend zu Aufgabe und Budget eingesetzt.
- **Fester Bau-Takt je Einheit:**
  1. **Ziel festlegen:** Was soll am Ende sichtbar funktionieren und wo liegt das eigene Denkproblem?
  2. **Klein bauen & prüfen:** Umsetzung mit KI, direkt testen und sichtbar machen, was die KI gelöst hat und wo eigenes Korrigieren nötig war.
  3. **Für Content sichern:** Was wird daraus für Hauptfolge, Praxis-Format (Texte / Pipelines / Thematiken), Mini-Tool oder Short genutzt?
