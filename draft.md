# Draft – Werkstatt

Append-only: Neue Schritte kommen nur unten dazu, nichts wird geändert oder gelöscht.

---

## 2026-11-28

### 01 – Ausgangsfrage
Ist KI eine Domäne, oder ist Software die Domäne und KI darin nur ein Pattern? Wie ist die Hierarchie?

### 02 – Offizielle Einordnung
- ACM Computing Classification System 2012: KI (`Computing methodologies > Artificial intelligence`) und Softwaretechnik (`Software and its engineering`) sind getrennte Zweige der Informatik.
- „Domäne“ hat zwei Bedeutungen: Wissensgebiet (Taxonomie) und Fachgebiet, für das Software gebaut wird (Domain-Driven Design, Evans).
- Pattern = bewährte Lösung für ein wiederkehrendes Problem (Alexander, Gang of Four).

### 03 – Reihenfolge Domäne → Pattern → Werkzeug
- Schichten nach TOGAF / ArchiMate: Business → Anwendung → Technik.
- Normen: ISO/IEC 26550 (Gemeinsames vs. Einzelfall, Variabilität), ISO/IEC/IEEE 42010 (es hängt von der Sicht ab).

### 04 – Beispiel Branding
Domäne = Branding. Rapper, Produkt und Firma sind Einzelfälle, jeder Fall nutzt andere Patterns.

### 05 – Idee „Sammlung der Sammlungen“
Ein Ort für alle Domänen, Themen, Funktionen, Operationen und Patterns.
- Erster Versuch als Markdown (`sammlung-der-sammlungen.md`) wurde verworfen, weil Markdown keine Verknüpfungen abbilden kann.
- Offizielle Standards für verknüpfte Begriffssammlungen: ISO 25964, W3C SKOS.

### 06 – Input / Output / Pattern
W3C PROV: Entity (Ding), Activity (Arbeitsschritt), Agent (wer).
- Input = `used`, Output = `wasGeneratedBy`, Pattern = `Plan`.
- Ein Songtext ist beim Schreiben Output und beim Mixen Input, aber nie das Pattern.

### 07 – Lyrics vom Handy
16 Songtexte nach `lyrics/` kopiert, ohne Duplikate.
- Auffällig: Auf dem Handy enthält `lyrics-SAG-NEIN.txt` denselben Text wie `lyrics-HYPNOSE.txt`. Der echte Text von „Sag nein“ fehlt.
- Nicht kopiert: Schreibanleitungen, `FLUCH_-_LYKOS.docx`, Audiodateien.

### 08 – Die eigentliche Idee
Immer dieselben Reime, Wörter und Methoden, deshalb eine Basis, in der alles festgehalten wird.
- Gilt gleich für Rap und für Software / Vibe Coding.
- Andere benutzen dieselben Bausteine.
- Auch das Zusammensetzen läuft in Blöcken (Wort → Line → 4 Bars → 16er → Song), mit wenigen Bauplänen pro Ebene (AABB, ABAB, ABBA, AAAA …).
- Offen bleibt nur, welche Wörter man einsetzt. Das sind die 1–2 Finger: Entscheiden.

### 09 – GitHub
`werkstatt` mit https://github.com/LYKOS68/werkstatt verbunden (öffentlich) und hochgeladen: Lyrics und `sammlung-der-sammlungen.md`.

### 10 – Terminologie ist die richtige Antwort
Feste Bedeutungen pro Fachbereich = Terminologie.
- Normen: ISO 704, ISO 1087, DIN 2330, DIN 2342.
- Format: TBX (TermBase eXchange, ISO 30042), Variante TBX-Basic.
- Grundregel: Begriff ≠ Bezeichnung. Ein Eintrag pro Sache, darunter die Namen pro System.
- Beispiel GET/POST: method (RFC 9110), verb (WinHTTP), `http.MethodGet` (Go), `Method::GET` (Rust), `method` (fetch).
- Beispiel „Insert“: Mixerspur in FL Studio, Effektplatz in Cubase. Dasselbe Wort steht für zwei Begriffe.

### 11 – Entscheidung: Dateien pro Fachbereich
Format ist TBX, nicht JSONL. Eine eigene Datenbank ist vorerst nicht nötig, die TBX-Datei im Git-Repo ist die Datenbank.
- Angelegt (Entwurf, noch nicht hochgeladen): `rap-term.tbx`, `software-term.tbx`, `mixing-term.tbx`.
- Erste Einträge: GET/POST/Anfragemethode, Mixerspur/Insert-Effektplatz, Bar, Part, Hook, AABB/ABAB/ABBA/AAAA.
- Prüfung: wohlgeformtes XML; die verwendeten Feldtypen passen zu den offiziellen TBX-Basic-Regeln (LTAC).
- Offen: vollständige Prüfung gegen das Schema.

### 12 – Arbeitsweise
Nicht mehr einfach drauflosbauen. Alle besprochenen Schritte kommen append-only in diese Datei (`draft.md`).

### 13 – TBX-Dateien wieder gelöscht
`rap-term.tbx`, `software-term.tbx` und `mixing-term.tbx` sind wieder entfernt. Die Entscheidung für TBX bleibt (siehe 11), gebaut wird erst auf ausdrücklichen Auftrag. Danach mit GitHub synchronisiert.

### 14 – Einschätzung des Ansatzes
- Der Ansatz stimmt: Wer immer wieder dieselben Bausteine benutzt, sollte sie einmal festhalten. Profis machen das auch (Übersetzer mit Begriffsdatenbanken, Producer mit Templates und Presets, Coder mit Snippet-Sammlungen, Rapper mit Reimbüchern).
- Zweck der Dateien: weniger wiederholen, die eigene Stimme sichtbar machen, die KI präzise steuern.
- Konkreter Nutzen: genaue Begriffe in Prompts, Übersetzen zwischen Tools (FL ↔ Cubase, Go ↔ C++), sehen, was „verbrannt“ ist.
- Risiko: Das Sammeln wird zur eigentlichen Arbeit, und „alles sammeln“ wird nie fertig.
- Grenze: Terminologie ist nur das Wörterbuch. Lines, Reime und Methoden brauchen eigene Teile, sonst entsteht keine Automatisierung.
- Empfehlung: von der Nutzung aus wachsen lassen. Nur festhalten, was bei einer echten Aufgabe gebraucht wurde.

### 15 – Eigentlicher Bedarf: Leichtigkeit bei Software
- Songwriting ist leicht, und Material ist genug da. Bei Software fehlt die Leichtigkeit und die einfache Ausführung.
- Idee: Das, was Rap leicht macht, auf Software übertragen. Kleine Blöcke (Funktion ≈ Line, Modul ≈ Part), wenige feste Baupläne, ein eigenes „Reimbuch“ aus funktionierenden Prompts und Code-Stücken, viele kleine fertige Sachen statt großer Systeme. „Klingt es?“ entspricht „Läuft es?“.

### 16 – Idee: eigene Rap-Terminologie aus den eigenen Lyrics
- Aus den eigenen Lyrics und Schreibanleitungen eine `term-rap.tbx` bauen. Hinweis: Der Name wurde als „.xtb“ genannt, das Format heißt TBX, also Endung `.tbx`.
- Zweck: Sie legt fest, was **meine** Begriffe bedeuten und welchen festen Operationen sie zugeordnet sind. Beispiel: Was genau passiert, wenn ich „4 Bars“ oder „Anker-Reime“ sage?
- Quelle für die Begriffe: `lyrics/` und die Schreibanleitung `so-schreib-ich-lyrics.txt` (Handy, Download).
- Begriffskandidaten aus der Schreibanleitung: Thema / Thematik, Kontext, Zweck, Kernaussage, 16 Silben pro Zeile (optimal 6–14), Zählzeit, Reimwort (immer letztes Wort, auf der Zählzeit), Klanggruppe, Hausmausreim (einsilbig), Mehrsilber (2–4 Silben), Reim 1 / Reim 2 (Vokal pro Silbe), Pause, 4 Bars (immer die ersten vier und die nächsten vier betrachten), Flow, Reimschema (vorerst unwichtig).
- „Anker-Reime“ kommt in der Schreibanleitung nicht vor. Die Bedeutung muss noch festgelegt werden.
- Status: Idee. Gebaut wird erst auf Auftrag.

### 17 – Definition „Reimanker“
- Bausteine wachsen blockweise: 2 Bars + 2 Bars = 4 Bars, und so weiter.
- Irgendwann merkt man: Es sind **immer dieselben Reime**. Diese immer wiederkehrenden Reimklänge sind die **Reimanker**.
- Vorgehen: Pro Song konkret die Reimanker herausarbeiten, die in den eigenen Lyrics (`lyrics/`) schon verwendet werden. Danach über alle Songs zusammenführen, um zu sehen, welche Anker immer wiederkommen.
- Diese Reimanker kommen später als Begriffe in `term-rap.tbx` (siehe 16).
- Status: geplant, Start Song für Song.

### 18 – Reihenfolge der Reimanker-Analyse
1. Zwei Seelen (`lyrics/ZWEI-SEELEN.txt`)
2. Plan (`lyrics/PLAN.txt`, im Text betitelt „Bla Bla Bla“)
3. Kein Fake (`lyrics/KEIN-FAKE.txt`)

### 19 – Reimanker: Zwei Seelen und Plan (Entwurf, noch zu bestätigen)
Notation: Vokalklang der letzten betonten Silben, zum Beispiel **a–a** = zwei Silben mit a-Klang.

**Zwei Seelen**
| Anker | Beispiele (Zeilenende) | Wo |
|---|---|---|
| **a–a** | ab Man · Nacht lang · Arsch ab · mach was · packst das · Angsthas' · was das · Abstand | Z9–16, also 8 Bars am Stück |
| **ei–e** | Streiten · Verleiten · Leiden · zerreißen · entscheiden · eins hin · fighten wir | Z1–4, Refrain, Z29–32 |
| **e–i / e–e** | Hektiks · Test ist · schlecht ist · Dreck frisst · Ende · Wände · connected · menschlich · Schlechtes · vergiss nicht · check des · weg bist | Z33–44, 12 Bars |
| **i–e** | finden · versinken · sinken · singen | Z65–68 |
| **a–i / a–e** | Gedanken · Verstand drin · Namen · da sind | Z69–72 |
| kleine | u: Sturm · rum · dumm; e:n: Schizophren · geh'n; o: Schoß · los · control | Z5–8, Bridge |

**Plan**
| Anker | Beispiele (Zeilenende) | Wo |
|---|---|---|
| **a(n)** | Plan · an · Mann · kann · Masterplan · man | Refrain, Pre-Chorus, Outro |
| **ei–a** | kein Plan · Zeit man · kleinmacht · sein kann · reicht dann · zeigt dann · bleibt dann · einfach · leicht hat · zweimal | Strophe 2, 16 Bars am Stück |
| **a–a** | plant hat · Schwanzjagd · was das · Masters | Strophe 1 |
| **ei–e** | leider · verscheißern · Seiten | Strophe 1, Pre-Chorus |
| **i(n)** | stimmt · blind · Sinn · hin · drin · will · Film | Strophe 1 |

**Erste Erkenntnis aus beiden Songs zusammen**
- In beiden Songs: **a–a**, **ei–e** und der **i(n)**-Klang (Plan: Sinn/drin; Zwei Seelen: Verstand drin/da sind).
- Muster: Ein Anker trägt oft 8 bis 16 Bars am Stück (a–a in Zwei Seelen, ei–a in Plan).
- Nächster Schritt: Kein Fake.

### 20 – Erkenntnis: Reimanker sind endlich und gehören allen
- Beispiel ei–a: kein Plan = einsam = Kleinkram = Eisbahn. Das ist derselbe Anker.
- Auf „einsam“ hat jeder Rapper (Kianush, Kontra K und so weiter) schon hundertmal gereimt. Früher oder später passiert das mit jedem Reimwort.
- Folge: Ein Reimanker ist eine **Klangklasse** (Vokalfolge ab der betonten Silbe), kein einzelnes Wort. Die Zahl der Klassen ist endlich. Grob gerechnet mit rund 11 Vokalklängen im Rap (a, e, i, o, u, ä, ö, ü, ei, au, eu): Zweisilber etwa 11 × 11 = 121 Anker, Dreisilber etwa 1.331.
- Konsequenz: Pro Anker einmal **alle** passenden Wörter und Wortgruppen sammeln, dann nie wieder suchen. Der Unterschied zwischen Rappern liegt nicht im Reim, sondern darin, was man damit sagt und wie man es setzt.
- Status: Idee. Anker-Lexikon noch nicht gebaut.

### 21 – Reimanker als Baustein: Kombis und Schemata
- Ein Reimanker (zum Beispiel ei–a „kein Plan“) wird als Baustein in festen Kombis gesetzt.
- Kombi-Größen sind immer **2er, 4er, 6er oder 8er**:
  - 2er: Line 1 A, Line 2 A
  - 4er: Line 1–4 alle A
  - Übergang: Line 5 nimmt noch A auf und endet auf B. Das ist die Brücke zum nächsten Anker.
- Schemata innerhalb der Bars: ABBA, ABAB und so weiter, je Bar wählbar.
- Abgleich mit den eigenen Songs (aus 19):
  - 4er: Zwei Seelen Z1–4 (ei–e), Z65–68 (i–e)
  - 8er: Zwei Seelen Z9–16 (a–a)
  - 12 Bars mit Wechsel e–e / e–i: Zwei Seelen Z33–44
  - 16 Bars = 2 × 8er: Plan Strophe 2 (ei–a)
- Damit gilt: Song = Folge von Anker-Kombis (2/4/6/8) plus Übergangs-Lines.
