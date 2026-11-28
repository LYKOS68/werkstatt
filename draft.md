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
