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

### 22 – GitHub-Aufteilung
- `main` auf GitHub enthält jetzt den PC-Stand (AGENTS.md, LOCK_CONTRACT.md, kanal.md, readme, pck/).
- Der Handy-Stand (Lyrics, draft.md, sammlung-der-sammlungen.md) liegt auf dem Branch `termux` und ist identisch mit dem lokalen Stand bis Schritt 21.

### 23 – Aufräumen, ab jetzt lokal
- Ab jetzt wird erst einmal nur lokal gearbeitet, ohne GitHub.
- In `lyrics/` bleiben nur Zwei Seelen (alle drei Fassungen), Plan, Fluch und Kein Fake. Die anderen 11 Songtexte sind lokal gelöscht, auf dem GitHub-Branch `termux` aber noch vorhanden.
- Neuer Unterordner `docs/` für alle .md-Dateien: `draft.md` und `sammlung-der-sammlungen.md` liegen jetzt dort.
- Korrektur zu 23: Es wurden 10 Songtexte gelöscht, nicht 11.

### 24 – Überlegung: Ordner als Bereiche und ein LOCK_CONTRACT nur für die Aufteilung
- Ein einziger `LOCK_CONTRACT.md` in der Wurzel. Er regelt nur, welche Subwurzeln es gibt und welche Operationen dort erlaubt sind. Es gibt keine eigenen Verträge pro Ordner.
- Festes Operations-Vokabular: lesen, anlegen, anhängen, ändern, löschen, verschieben.
- Grundregel: Ein Ordner, der nicht im Vertrag steht, ist gesperrt, bis er eingetragen ist.
- Entwurf der Matrix:
  - Wurzel: nur Verträge und Einstieg. Lesen ist frei, alles andere nur nach Freigabe.
  - `docs/`: nur .md. `draft.md` darf nur ergänzt werden, die übrigen Dateien werden nach Freigabe angelegt oder geändert.
  - `lyrics/`: nur Songtexte (.txt). Lesen ist frei, ändern und löschen nur auf Auftrag.
- Status: Überlegung, noch nichts gebaut.

### 25 – Neue Aufteilung: Ablage und Aktiv (ersetzt den Matrix-Entwurf aus 24)
- Zwei Hauptbereiche, alles andere ordnet sich darunter:
  - **archiv/ablage:** Architekturregeln, Drafts, Ideen, einfache Sammlungen, die nicht direkt für die Arbeit relevant sind, sowie Material, das für eine aktive Sitzung geholt werden kann.
  - **aktiv/entwickeln:** Hier wird in der Sitzung tatsächlich gearbeitet.
- Mögliche verbindliche Übergänge zwischen den Bereichen:
  - **holen:** Material aus der Ablage wird für die Sitzung nach Aktiv kopiert. Die Ablage bleibt dabei unverändert.
  - **ablegen:** Ein fertiges Ergebnis wandert aus Aktiv zurück in die Ablage.
- Der LOCK_CONTRACT in der Wurzel regelt dann nur diese beiden Bereiche und die Übergänge.
- Status: Überlegung, noch nichts gebaut.

### 26 – Vorschlag Claude: Ablage / Aktiv
- Namen: `ablage/` und `aktiv/`.
- `ablage/` mit den Unterordnern `regeln/`, `drafts/`, `ideen/`, `material/`. Die Lyrics kämen nach `material/lyrics/`, `draft.md` nach `drafts/`.
- Operationen in der Ablage: lesen und holen sind frei. Neues kommt nur per ablegen hinein. Anhängen ist nur bei Protokolldateien wie `draft.md` erlaubt. Ändern und löschen nur auf ausdrücklichen Auftrag.
- Operationen in Aktiv: alles erlaubt, aber nur für die Dauer der Sitzung. Am Ende wird jedes Teil abgelegt oder verworfen.
- Regel: Ist `aktiv/` leer, ist nichts offen.
- Status: Vorschlag, wartet auf Entscheidung.

### 27 – Trennung nach Leserecht (ersetzt 25 und 26)
- Die Trennung läuft nicht über Ablage und Aktiv, sondern über das **Leserecht**:
  - **muss immer gelesen werden:** wird bei jedem Sitzungsstart vollständig geladen, zum Beispiel LOCK_CONTRACT und Regeln.
  - **darf nicht gelesen werden, außer auf ausdrückliche Anfrage des Users:** Archiv mit Drafts, Ideen, Sammlungen und Material wie Lyrics. Lesen, auflisten und durchsuchen nur auf Anfrage.
- Das entspricht dem PC-Stand auf `main`: Pflicht-Startladung (LOCK_CONTRACT, PCK-user.json, readme) und gesperrtes `grindoff-archiv/`.
- Offene Fragen: Wo liegt die laufende Arbeit einer Sitzung? Darf an `draft.md` im gesperrten Bereich angehängt werden, ohne die Datei zu lesen?
- Status: Überlegung.

### 28 – Reimanker-Notation am Beispiel Zwei Seelen Z1–4 (Analyse des Users)
```
Verdammt nochmal, ich habe [zwei Seeln] A                         → Line 1: A
tief in meiner [Brust] und sie sind am [Streitn] A                → Line 2: B A
Beide sind [bewusst] mich nur am [Verleitn]                       → Line 3: B A
Eine gibt mir [Kuss] und die andere [Leidn] [Scheißdreck!]        → Line 4: B A A
```
- Reimanker A = **EI + E** (zwei Seeln · Streitn · Verleitn · Leidn · Scheißdreck)
- Reimanker B = **US** (Brust · bewusst · Kuss), steht als Binnenreim in der Mitte der Line
- **Die Aussprache bestimmt den Anker:** „Seeln“ und „Streitn“ statt „Seelen“ und „Streiten“, sonst passt der Anker nicht.
- **Die Betrachtungsebene verändert das Bild:** Als 2er gesehen ist es nur A A. Als 4er gesehen kommt ein zweiter Anker dazu: A / B A / B A / B A A.
- Notation: Jede Line wird als Folge ihrer Anker geschrieben, Binnenreim plus Endreim, zum Beispiel „B A“.
- Korrektur zu 19: Dort war nur ei–e notiert. Der Binnenreim B = US und „zwei Seeln“ als A fehlten.

### 29 – Kernmodell (bestätigt durch den User)
Das Beispiel aus 28 zeigt das ganze Modell. Es gilt für jeden aufbauenden Text:
- **Reimanker:** Klangklasse nach Aussprache (A = EI+E, B = US)
- **Einheit:** die Line, notiert als Folge ihrer Anker (zum Beispiel B A A)
- **Baustein / Modul:** 2er, 4er, 6er, 8er
- **Kombination:** mehrere Anker in einem Modul (A / BA / BA / BAA)
- **Übergang:** eine Line, die noch A trägt und auf den nächsten Anker führt
- **Kette:** Module hintereinander ergeben Part und Song
- Vorgehen: Text zerlegen, dann 2er, 4er, 6er, 8er und Ketten erkennen.
- Diese Begriffe sind die ersten Kandidaten für `term-rap.tbx`.

### 30 – Raster: Felder und Zählzeiten
- Eine Bar/Line hat **4 Zählzeiten** (X X X X) und wird in **2 Felder** geteilt: Feld 1 = Zählzeit 1–2, Feld 2 = Zählzeit 3–4.
- Ein 2er besteht aus 2 Lines mit je 2 Feldern, also 2 × 2 = **4 Felder**. Ein 4er hat 8 Felder, und so weiter.
- Mit 16 Silben pro Line ergibt das höchstens 8 Silben pro Feld und 4 pro Zählzeit.
- Anwendung auf Zwei Seelen Z1–4 (Feldgrenze nach dem Binnenreim; die genaue Zählzeit ist noch am Audio zu prüfen):
```
            Feld 1 (ZZ 1–2)            | Feld 2 (ZZ 3–4)
Line 1      Verdammt nochmal,          | ich habe [zwei Seeln]        – | A
Line 2      tief in meiner [Brust]     | und sie sind am [Streitn]    B | A
Line 3      Beide sind [bewusst]       | mich nur am [Verleitn]       B | A
Line 4      Eine gibt mir [Kuss]       | und die andere [Leidn] [Scheißdreck!]  B | A A
```
- Erkenntnis: Der Binnenreim B liegt jeweils am Ende von Feld 1, der Endreim A am Ende von Feld 2.

### 31 – Pausen und Atmer liegen auf Zählzeiten
- Eine Zählzeit kann auch leer sein, also Pause oder Atmer. Notiert wird das als **X**.
- Beispiel Line 1: Die erste Zählzeit wird abgewartet (X), danach läuft die Line fließend durch. „Verdammt nochmal, ich habe zwei Seeln“ wird nicht am Komma geteilt, sonst entstünde dort eine Pause.
```
            ZZ1 | ZZ2           ZZ3          ZZ4
Line 1      X   | Verdammt nochmal, ich habe [zwei Seeln]   → A auf ZZ4
```
- Regel: Die Feldgrenze ergibt sich aus dem Takt, nicht aus Satzzeichen. Korrektur zu 30: Dort war Line 1 am Komma geteilt.
- Folge: Ein Feld kann teilweise leer sein. Silben und Pausen zusammen füllen die 4 Zählzeiten.

### 32 – Offiziell: Silben pro Zählzeit (Musiktheorie zum Rap-Flow)
- Standard in der Forschung (Ohriner; Wadsworth/Needle): Der 4/4-Takt wird als Raster mit **16 Positionen pro Bar** modelliert, das entspricht Sechzehntelnoten. Die Sechzehntel ist der häufigste Notenwert im Rap-Flow.
- Daraus folgt: **4 Positionen pro Zählzeit**, also höchstens 4 Silben pro Zählzeit und 16 pro Bar.
- Ausnahme ist der **Triplet-Flow**: 12 Silben pro Bar (3 pro Zählzeit) oder 24 Silben pro Bar (6 pro Zählzeit). Duinker unterscheidet dabei drei Typen: gemischt, phrasenweise und durchgehend.
- Adams: Die Zahl der Silben pro Zählzeit ist ein eigener Parameter. Sie bestimmt die Intensität des Vortrags, nicht den Rhythmus.
- Korrektur zur eigenen Schreibanleitung: 16 Silben pro Bar sind Sechzehntel, nicht Achtel. Mit Achteln wären es 8.
- Folge fürs Raster: Jede Zählzeit hat 4 Positionen. Eine leere Position ist Pause oder Atmer (X).

### 33 – Zwei Seelen Line 1–8 (Analyse des Users)
```
Line 1  A        Verdammt nochmal, ich habe [zwei Seeln]
Line 2  B A      tief in meiner [Brust] und sie sind am [Streitn]
Line 3  B A      Beide sind [bewusst] mich nur am [Verleitn]
Line 4  B A A    Eine gibt mir [Kuss] und die andere [Leidn] [Scheißdreck!]
Line 5  A B      Sieh den [meistns]… Will die eine [Sturm],
Line 6  B        währenddessen chillt die die ganz vergessen [rum].
Line 7  B C      Manchmal wird es [dumm] und auch [Schizophren],
Line 8  C        Weil wir mit dem Teufel und dem Engel [Disco geh'n]
```
- A = EI+E: zwei Seeln · Streitn · Verleitn · Leidn · Scheißdreck · meistns
- B = U: Brust · bewusst · Kuss · Sturm · dumm · rum
- C = E(H)N: Schizophren · Disco geh'n
- Beobachtungen:
  - **Staffelübergabe:** Ein Anker beginnt als Binnenreim und wird danach zum Endreim. B steht in Line 2–4 vorn und ab Line 5 hinten. In Line 7 kommt C dazu.
  - **Line 5 = Übergang** genau nach der Regel aus 21: Sie nimmt den alten Anker A noch auf (meistns) und endet auf B.
  - **Kette A → B → C:** Jeder 4er übergibt seinen Binnenanker an den nächsten 4er.
  - Im Anker B laufen US und UM zusammen (Brust/Kuss und Sturm/dumm). Der Anker ist also der Vokalklang, die Konsonanten dürfen wechseln.

### 34 – Zwei Seelen Line 9–12 (vom User bestätigt)
```
2er 1
Line 9    [Verdammt Man], [sag mal], was geht [ab Man]?          D D D
Line 10   Zwei Stimmen, die reden die ganze [Nacht lang]          D

2er 2
Line 11   [Fuck up Man], die eine sagt: „Chill dei'n [Arsch ab]!“  D D
Line 12   Die [anda] hingegen: „Verdammt, jetzt [mach was]!“       D D
```
- D = A+A: Verdammt Man · sag mal · ab Man · Nacht lang · Fuck up Man · Arsch ab · anda · mach was
- Aussprache entscheidet: Gesprochen wird „anda“ statt „andere“. Dadurch wird „anda“ zum Reim, „hingegen“ ist kein Reim.
- Ergebnis: eine **saubere Kette aus einem einzigen Reimanker** (D) über den ganzen 4er.
- Arbeitsweise: zuerst in 2er teilen und dann zusammensetzen. Das ist genauer als direkt den 4er zu analysieren.

### 35 – Zwei Seelen Line 13–16 (vom User bestätigt)
```
2er 1
Line 13   Die eine [sagt das]: „Dawaj, du [packst das]!“                              D D
Line 14   Die eine flüstert: „Du kleiner [Angsthas']!“                                D

2er 2
Line 15   [Verdammt Man], [was das]?                                                  D D
Line 16   Ich will doch nur Ruhe, verdammt nochmal, wann find' ich [Abstand]?        D
```
- Korrektur der Line-Grenze: „Ich will doch nur Ruhe“ gehört zu Line 16, nicht zu Line 15. Die Textdatei bricht die Zeilen anders um, als gerappt wird.
- „Dawaj“ zählt nicht als Anker.
- Ergebnis: Line 9–16 ist ein **sauberer 8er auf einem einzigen Anker D (A+A)**. Jede Line endet auf D.
- Lehre: Line-Grenzen kommen aus dem Takt, nicht aus der Textdatei (vergleiche 31).

### 36 – Zwei Baupläne in einem Song, und warum es eine Anker-Auswahl braucht
- Line 9–16: D kommt 14 Mal vor (3 + 1 + 2 + 2 + 2 + 1 + 2 + 1). Ein einziger Anker trägt einen halben Part.
- Zwei Baupläne direkt hintereinander:
  - **Staffel-Kette** (Line 1–8): A → B → C, der Binnenanker wird zum nächsten Endanker.
  - **Ein-Anker-Kette** (Line 9–16): nur D.
- Motivation des Users: Es sind immer dieselben Anker und dieselben Zusammensetzungen, auch bei Profis. Für dasselbe Wort hat man schon hundertmal Reime gesucht, also sollte man längst eine komplette Auswahl passender Reime haben, statt jedes Mal neu zu suchen.
- Folge: Pro Anker eine feste Auswahl, angefangen mit den Ankern, die schon in den eigenen Songs stecken.

### 37 – Abschluss
Neustart der Sitzung. Es geht weiter in `docs/draft2.md`, diese Datei bleibt als Verlauf bestehen.
