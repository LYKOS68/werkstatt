# Referenz: Frontend-Standards (JavaScript, TypeScript)

Ladeschritt 5. Regeln für `web/`. Abgeleitet aus dem Bestand.

## Laufzeit

| Regel | Vorgabe |
|---|---|
| Sprache | ES2022+ als native ES-Module, kein Build-Schritt, kein Bundler, kein npm-Paket zur Laufzeit |
| TypeScript | Typen nur als JSDoc (`/** @param {string} w */`), prüfbar mit `tsc --checkJs --noEmit`. `.ts`-Dateien nur mit Build-Schritt laut Manifest |
| Abhängigkeiten | keine; kein CDN, keine Frameworks |
| Syntaxprüfung | `node --check web/<datei>.js` vor Abschluss, Ergebnis in `checks.node_check` |

## Modulgrenzen

| Datei | Zuständig | Verboten |
|---|---|---|
| `api.js` | HTTP + WebSocket (`getAll`, `getLayout`, `putLayout`, `connectAgent`); Fehler als `Error` mit `body.error` | DOM-Zugriff |
| `rhyme.js` | reine Reimlogik (`rhymeKey`, `families`, `match`) | DOM, I/O |
| `canvas.js` | View-Matrix, Zeichnen, Pointer-Routing, Kanten-Manager, Anker | Datenabruf, Fachlogik |
| `app.js` | Verdrahtung: Daten → Fenster, Filter, Statusanzeigen, Chat; Tabs (`setView`); Dashboard: `createStore` (Polling, eingefrorener Zustand), `flow` (kumulativer Fluss, Durchlaufzeit), `createDashboard` (eigener View-Zustand), `drawChart` (Canvas 2D: `stack`, `line` mit `smoothTo`, `flow`), `updateRows` | Zeichenlogik für `#map` und `#lines` (gehört in `canvas.js`) |
| `style.css` | Tokens in `:root`, Dark Mode per `prefers-color-scheme` | Farben außerhalb der Tokens |

Neue Funktion → bestehende Datei nach Zuständigkeit. Neues Modul nur mit Manifest-Eintrag (`prime_directive.md` §9).

## Performance

1. **Ein View-Zustand:** `view {x, y, k}` treibt `#map` und `#lines` (`setTransform`) und `#world` (CSS `matrix()`) im selben Frame.
2. **Frame-Bündelung:** Änderungen über `update()` → höchstens ein `requestAnimationFrame` pro Frame. Kein Zeichnen direkt im Event-Handler.
3. **Keine Layout-Lesungen im Hot Path:** Fenster-Rechtecke aus `wins`-Map, nie `getBoundingClientRect` in `pointermove`.
4. **Ein DOM-Write pro Fenster:** Inhalt als String, ein `innerHTML` pro Render.
5. **Event-Delegation:** ein Listener je Container (`#viewport`, `#world`, `#jump`, `#pos`, `#wins`), Routing über `closest()`.
6. **Animation in JS** (`animateTo`), keine CSS-Transitions auf transformierten Ebenen, sonst laufen Canvas und DOM auseinander.
7. **Strichstärken und Dashes durch `view.k` teilen**, damit sie bei jedem Zoom gleich dick bleiben.

8. **Dashboard zeichnet nur bei Änderung:** `drawChart` läuft, wenn sich das JSON der Diagrammdaten, die Kartengröße (`ResizeObserver`) oder das Farbschema ändert; Tabellen schreiben nur geänderte Zellen (`updateRows`).
9. **Polling nur sichtbar:** `createStore` fragt alle 5 s ab, nur auf dem Tab Status und bei sichtbarer Seite; nächste Abfrage erst nach Ende der letzten.

## Interaktion

1. **Nur Pointer Events**, keine Mouse- oder Touch-Events. `setPointerCapture` bei Drag.
2. **`touch-action: none`** auf Zieh-Flächen, `pan-y` in scrollbaren Listen.
3. **Bei Drag Textauswahl unterbinden** (`preventDefault` + `removeAllRanges`), sonst startet der Browser natives Drag-and-Drop → `pointercancel`.
4. **`pointercancel` wie Abbruch behandeln** und den vorherigen Zustand wiederherstellen.
5. **Trefferflächen ≥ 22 px**, sichtbarer Punkt kleiner.

## Zustand und Speicher

1. **`localStorage`/`sessionStorage` nur in `try/catch`.** Die Seite funktioniert ohne Speicher.
2. **Schlüssel `einsilber-<bereich>`:** `einsilber-edges`, `einsilber-chat`, `einsilber-chat-ui`, `einsilber-view`.
3. **Daten aus dem Speicher validieren** (Typen, erlaubte Werte), bevor sie genutzt werden.

## Konventionen

- **Benennung:** Handler `on<Ereignis>` (`onPointerDown`), Fabriken `create<Ding>` (`createCanvas`, `createWindow`).
- **Kommentare:** Englisch, nur das Warum, eine Zeile über der Funktion.
- **Konstanten:** in GROSSBUCHSTABEN am Dateianfang.
- **Keine globalen Variablen** außer Modul-Konstanten. Zustand gehört in Closures (`createCanvas`).
- **Wörter in HTML-Strings:** nur Buchstaben (siehe Generator). Freitext immer über `textContent`.
- **API-Felder 1:1 aus `json_serialization.md`:** keine Umbenennung im Client.
