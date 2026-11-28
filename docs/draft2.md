# Draft 2 – Werkstatt

Append-only: Neue Schritte kommen nur unten dazu, nichts wird geändert oder gelöscht.
Der Verlauf davor steht in `docs/draft.md` (Schritte 01–36). Hier steht nur, was davon übrig bleibt.

---

## 2026-11-28 – Neustart

### 01 – Ziel
- Einen Bereich, den man wirklich durchgespielt hat, einmal vollständig festhalten: Bausteine, Kombis, Aufbau und Anwendung. Danach nie wieder bei null anfangen, und die Arbeit reduziert sich auf Auswählen und Entscheiden (1–2 Finger).
- **Rap:** durchgespielt. Material ist reichlich da (rund 15 Songtexte und eine Sammlung aus Random Lines).
- **Software:** noch nicht durchgespielt. Als Vorlage dient Ricks **MyOS**, Experten-Code mit freier Nutzung.
- Erst wenn man einen Bereich durchgespielt hat, erkennt man: Es sind immer dieselben Bausteine.

### 02 – Kernmodell Rap (am Beispiel Zwei Seelen bestätigt)
- **Reimanker:** Klangklasse nach **Aussprache** (Vokalfolge). Die Konsonanten dürfen wechseln. Beispiele: Seeln/Streitn statt Seelen/Streiten, anda statt andere.
- **Line:** die Einheit. Sie wird als Folge ihrer Anker notiert, Binnenreim plus Endreim, zum Beispiel `B A A`.
- **Raster:** 1 Bar hat 4 Zählzeiten mit je 4 Positionen (16tel), also höchstens 16 Silben. Eine leere Position oder Zählzeit ist Pause oder Atmer (X). Triplet-Flow hat 12 oder 24 Positionen pro Bar.
- **Felder:** Eine Line hat 2 Felder (Zählzeit 1–2 und 3–4). Ein 2er hat 4 Felder.
- **Line-Grenzen** ergeben sich aus dem Takt, nicht aus Satzzeichen und nicht aus dem Umbruch der Textdatei.
- **Module:** 2er, 4er, 6er, 8er. Analysiert wird immer zuerst in 2ern, dann wird zusammengesetzt.
- **Übergang:** eine Line, die noch den alten Anker trägt und auf den neuen endet.
- **Baupläne:**
  - Staffel-Kette: Der Binnenanker wird zum nächsten Endanker (Zwei Seelen Line 1–8: A → B → C).
  - Ein-Anker-Kette: ein Anker über viele Bars (Zwei Seelen Line 9–16: nur D, 14 Treffer in 8 Bars).

### 03 – Bestätigte Anker aus Zwei Seelen Line 1–16
```
A  EI+E   zwei Seeln · Streitn · Verleitn · Leidn · Scheißdreck · meistns
B  U      Brust · bewusst · Kuss · Sturm · dumm · rum
C  E(H)N  Schizophren · Disco geh'n
D  A+A    Verdammt Man · sag mal · ab Man · Nacht lang · Fuck up Man · Arsch ab · anda · mach was · sagt das · packst das · Angsthas' · was das · Abstand
```

### 04 – Zwei Schichten der Sammlung
- **Anker-Lexikon:** pro Anker alle Wörter und Wortgruppen.
- **Baustein-Archiv:** fertige 2er, 4er und 8er mit ihrer Ankerfolge.
- Die Random Lines enthalten beides schon, aber unsortiert. Die Anker-Zuordnung ist noch nicht bestätigt.

### 05 – Festgelegte Entscheidungen
- Begriffe mit fester Bedeutung pro Fachbereich = **Terminologie** (ISO 704), Format **TBX-Basic** (ISO 30042). Es wird erst gebaut, wenn der User es beauftragt.
- Ordner werden nach Leserecht getrennt: „muss immer gelesen werden“ und „darf nur auf Anfrage gelesen werden“. Die Details sind noch offen.
- Arbeitsweise: nicht drauflosbauen. Eigene Analysen zuerst im Chat zeigen und erst nach Bestätigung anhängen.
- Es wird lokal gearbeitet, nur auf dem Branch `termux`. GitHub nur auf das Wort „synchronisieren“.

### 06 – Offen / nächste Schritte
- Rap: Zwei Seelen ab Line 17 in 2ern, danach Plan, Fluch, Kein Fake. Claude analysiert einen ganzen Song vor, der User korrigiert nur Aussprache und Line-Grenzen.
- Software: Ein kleines Stück aus MyOS nach demselben Prinzip zerlegen. Die ZIPs werden in einen eigenen leeren Ordner entpackt, nichts wird ausgeführt.

### 07 – Pflicht-Bauteile jeder Line (unabhängig vom Inhalt)
**Muss:**
1. **Takt:** 1 Line = 1 Bar = 4 Zählzeiten × 4 Positionen = 16 (Triplet: 12 oder 24).
2. **Belegung:** Jede Position ist Silbe oder Pause (X), höchstens 16 Silben. Zur Belegung gehört auch, **auf welcher Position der Reim liegt** (Betonung). Ob der Anker auf eine feste Zählzeit fallen muss, ist noch nicht geprüft.
3. **Line-Grenze:** kommt aus dem Takt, nicht aus dem Satz.
4. **Endanker:** Die Line endet auf einem Reimanker (Vokalfolge nach Aussprache).
5. **Partner:** Ein Anker reimt erst ab zwei Treffern. Die kleinste funktionierende Einheit ist der **2er**.

**Kann:** Binnenanker, Übergang, Baupläne (Staffel-Kette, Ein-Anker-Kette), Module ab 4er.

### 08 – Raster offiziell bestätigt, Anker auf 2 und 4, Feld als kleinste Einheit
- **Recherche:** Die Rap-Forschung (Ohriner, Adams) arbeitet mit genau diesem Raster: 16 Positionen pro Bar (16tel im 4/4-Takt). Ohriner empfiehlt, Flow so weit wie möglich auf dem 16tel-Raster zu notieren. Triplet-Flow (12/24) gilt als eigener Fall. Bei Double-Time oder Chopper gibt es auch 32 Positionen. 16 ist also das Raster, keine feste Obergrenze.
- **Notation wie bei Noten:** Jede Position ist eine Zelle mit Silbe oder Pause (X). Zusätzlich braucht es ein Zeichen für Betonung und eins für Anker.
- **Regel (User):** Die Hauptanker liegen auf **2 und 4** (Snare/Backbeat). Binnenanker auf 2, Endanker auf 4.
- **Kleinste Einheit = Feld:** halbe Line = 2 Zählzeiten = 8 Positionen. Feld 1 endet auf 2, Feld 2 endet auf 4.
  `Position → Feld → Line → 2er → 4er …`
- Geprüft an Line 2: `tief in meiner [Brust] (B auf 2) | und sie sind am [Streitn] (A auf 4)`
- **Offen:** Anker auf 1 und 3 sind möglich, dann meistens als Binnenreim. Das ist noch nicht sicher und muss geprüft werden, zum Beispiel an Line 4 (`B A A`) und Line 9 (`D D D`).
