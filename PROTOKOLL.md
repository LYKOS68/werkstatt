# System-Architektur-Protokoll

Verbindliche Vorgabe für jede Code-Generierung in diesem Projekt, egal durch welche KI oder Person.
Code, Bezeichner und Kommentare sind Englisch. Deutsch nur in Wortdaten und sichtbaren UI-Texten.

## 1. Pflicht zur expliziten Benennung

Abstrakte Beschreibungen wie „ein Handler kümmert sich um die Daten“ sind verboten.
Jede Antwort, jeder Plan und jeder Code-Kommentar nennt explizit:

- **Funktionsnamen** mit Signatur, z. B. `handleVowelWords(w http.ResponseWriter, r *http.Request)`
- **Datenstrukturen** mit Feldern und Typen, z. B. `type vowelInfo struct { Vowel string; ID string; Count int }`
- **Event-Listener** mit Ziel-Element, Event-Typ und Handler, z. B. `viewport.addEventListener('pointerdown', onPanStart)`
- **Endpunkte** mit Methode, Pfad und Antwortformat, z. B. `GET /api/vowels → []vowelInfo`

## 2. Tech-Stack (fest)

| Schicht | Erlaubt | Verboten |
|---|---|---|
| Server | Go-Standardbibliothek (`net/http`, `encoding/json`) | Frameworks (gin, echo, fiber), externe Module |
| Frontend | HTML, CSS, JavaScript als ES-Module (`<script type="module">`, `import`/`export`) | Bundler, npm-Pakete, Frameworks (React, Vue), globale Skripte |
| Grafik | Canvas 2D (`getContext('2d')`) | WebGL, SVG-Bibliotheken, Canvas-Bibliotheken (Konva, Fabric) |

## 3. Go-Server: RESTful JSON-API

- Routing nur über `http.NewServeMux()` mit Methoden-Mustern (`"GET /api/..."`), Pfadparameter über `r.PathValue("id")`.
- Ressourcen sind Substantive im Plural, Aktionen ergeben sich aus der HTTP-Methode. Keine Verben im Pfad (`/api/getWords` ist verboten).
- Jede Antwort unter `/api/` ist JSON mit `Content-Type: application/json`, auch Fehler: `{"error": "<message>"}` mit passendem Statuscode (`404`, `400`, `500`).
- Statische Dateien nur aus `web/` über `http.FileServer(http.Dir("web"))`. Datenquellen (JSON-Listen, `main.go`) sind nicht direkt abrufbar.

Festgelegte Endpunkte:

| Methode | Pfad | Antwort |
|---|---|---|
| `GET` | `/api/words` | `[]vowelData` – alle Vokale mit Wörtern, `{vowel, id, count, words}`; Startdaten des Frontends |
| `GET` | `/api/vowels` | `[]vowelInfo` – alle Vokale mit Wortzahl, feste Reihenfolge `order` |
| `GET` | `/api/vowels/{id}` | `vowelInfo` – ein Vokal |
| `GET` | `/api/vowels/{id}/words` | `[]string` – einsilbige Wörter des Vokals |

`{id}` ist der Dateischlüssel aus `files`: `a e i o u ae oe ue`.
Unbekannte Pfade unter `/api/` liefern `404 {"error": "unknown endpoint"}`, andere Methoden als `GET` liefern `405 {"error": "only GET is supported"}` (Handler `handleAPIFallback`).
Antworten nur über `writeJSON(w, status, v)` und `writeError(w, status, msg)`.

## 4. Frontend: Ebenen und strikte Trennung

Die Darstellung besteht aus zwei übereinanderliegenden Ebenen. Diese Trennung ist zwingend.

**Ebene 1 – `<canvas id="map">`: interaktive Karte**
- Zeichnet ausschließlich Vektorgrafik über `const ctx = canvas.getContext('2d')`: Orientierungsnetz (Raster) und Verbindungslinien zwischen Vokalgruppen bzw. Reimen.
- Enthält keine Texte von Wortlisten und keine anklickbaren Objekte. Events werden **nie** auf gezeichnete Canvas-Objekte gemappt (kein eigenes Hit-Testing).
- Zeichnen pro Frame: `ctx.setTransform(1, 0, 0, 1, 0, 0)`, `ctx.clearRect(...)`, dann `ctx.setTransform(k * dpr, 0, 0, k * dpr, x * dpr, y * dpr)`, dann `drawGrid()` und `drawLinks()` (Closures in `createCanvas`, lesen `ctx`, `view`, `wins`, `links`).
- Schärfe: `canvas.width = innerWidth * devicePixelRatio`, Neuberechnung in `window.addEventListener('resize', onResize)`.

**Ebene 2 – `<div id="world">`: Vokalgruppen als DOM**
- Jede Vokalgruppe ist ein `<article class="win">`, absolut positioniert (`position: absolute; left; top`), mit `<div class="win-body">` und `overflow: auto` für flüssiges Scrollen und Textumbruch.
- Alle Interaktion (Klick auf Wort, Fenster ziehen, Scrollen) läuft über diese DOM-Elemente.

**Synchronisation über eine einzige Transformationsmatrix**
- Einzige Quelle der Wahrheit: `const view = { x, y, k }` (Verschiebung und Zoom) in `canvas.js`.
- Canvas nutzt sie über `ctx.setTransform(k, 0, 0, k, x, y)`, das DOM über `world.style.transform = \`matrix(${k}, 0, 0, ${k}, ${x}, ${y})\``.
- Beide werden im selben `requestAnimationFrame`-Callback `applyView()` geschrieben, nie getrennt.
- Umrechnung Bildschirm → Welt nur über `toWorld(clientX, clientY) → { x: (clientX - view.x) / view.k, y: (clientY - view.y) / view.k }`.

## 5. Events: Delegation und Pointer Events

- Nur Pointer Events (`pointerdown`, `pointermove`, `pointerup`, `pointercancel`) für Maus und Touch, keine getrennten `mouse*`/`touch*`-Listener.
- Ziehen mit `element.setPointerCapture(e.pointerId)` im `pointerdown`-Handler.
- **Event-Delegation**: ein Listener pro Container, nicht pro Wort oder Fenster.
  - `viewport.addEventListener('pointerdown', onPointerDown)` verteilt nach Ziel: `.win-head` → Fenster ziehen, `.win` → nur nach vorne holen, sonst → Fläche verschieben bzw. Pinch-Zoom
  - `viewport.addEventListener('pointermove', onPointerMove)`, `'pointerup'` und `'pointercancel'` → `onPointerUp`
  - `viewport.addEventListener('wheel', onWheelZoom, { passive: false })`
  - `world.addEventListener('click', onWordClick)` mit Prüfung `e.target.matches('.w')`
- Animierte Kamerafahrten (`fit`, `focus`) nur über `animateTo(target)` per `requestAnimationFrame`, nie über CSS-`transition`, da diese nur das DOM bewegt und den Canvas abhängt.
- Fensterpositionen liegen in `wins: Map<HTMLElement, { x, y, w, h }>` (Weltkoordinaten). Beim Ziehen: Bildschirm-Delta geteilt durch `view.k` auf `x, y` addieren, dann `style.left/top` schreiben. Nie Positionen aus dem Layout (`offsetLeft`) zurücklesen.

## 6. Module und Zuständigkeiten

| Datei | Exporte | Darf DOM anfassen |
|---|---|---|
| `web/api.js` | `getAll()`, `getVowels()`, `getVowel(id)`, `getWords(id)`; wirft `Error` mit dem `error`-Feld der API | nein |
| `web/rhyme.js` | `rhymeKey(word)`, `families(words)`, `match(groups, query)` | nein |
| `web/canvas.js` | `createCanvas(viewport, world, map)` → `{ add(el, x, y), setLinks(links), fit(), focus(el), zoomBy(f) }`, intern `applyView`, `drawGrid`, `drawLinks`, `toWorld`, `animateTo` | nur `#map`, `#world`, `#viewport` |
| `web/app.js` | keine (Einstieg) | ja, über `createWindow(data)`, `renderWindows(wins)`, `sharedLinks(wins)` |

Verbindungslinien: `sharedLinks(wins)` liefert `[]{ a: HTMLElement, b: HTMLElement, n: number }`, `n` = gemeinsame Wörter zweier Vokale (z. B. „Haus“ in a und u). `drawLinks` zeichnet sie mit `lineWidth = (1 + log2(n)) / view.k`.

## 7. Performance-Regeln

- Höchstens ein DOM-Schreibvorgang pro Fenster und Render: Inhalt als String bauen, einmal `body.innerHTML = ...`.
- Mehrere neue Elemente gesammelt über `DocumentFragment` einfügen.
- Eingaben (`input`, `pointermove`) nur über `requestAnimationFrame` rendern, nie direkt im Listener zeichnen.
- Kein Layout-Lesen (`offsetWidth`, `getBoundingClientRect`) in Schleifen nach Schreibvorgängen.

## 8. Abweichungen im aktuellen Code (Stand 2026-11-28)

Keine. Bekannte Ausnahme: `mux.Handle("/", ...)` für statische Dateien ist ohne Methode registriert, weil `"GET /"` mit dem methodenlosen Fallback `"/api/"` kollidiert (Go-`ServeMux` bricht beim Start ab).

## 9. Fehlerprotokoll

| Datum | Fehler | Ursache | Lösung |
|---|---|---|---|
| 2026-12-05 | `go build ./...` und `go run . serve` brechen auf Windows ab, die Website startet nicht | `devagent/devagent.go` nutzte `syscall.SysProcAttr{Setpgid: true}` und `syscall.Kill` (nur Linux/macOS) | Plattform-Split: `devagent/proc_unix.go` (Prozessgruppe) und `devagent/proc_windows.go` (`Cancel` = `Process.Kill`), Aufruf über `setProcessGroup(cmd)` |
