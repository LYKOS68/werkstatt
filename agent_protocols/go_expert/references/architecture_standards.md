# Referenz: Architekturstandards

Ladeschritt 3. Hier wird festgelegt, wie HTTP-Handler und Datenmodell sauber getrennt bleiben.

## Die drei Ebenen

| Ebene | Aufgabe | Gehört dazu (heute in `main.go`) | Darf nutzen |
|---|---|---|---|
| **HTTP** | Anfrage annehmen, Eingabe prüfen, Antwort senden | `serve`, `handle*`, `writeJSON`, `writeError` | Datenebene, `net/http`, `encoding/json` |
| **Daten** | Listen lesen, Vokale auflösen; Bestand verwalten | `loadVowel`, `loadAll`, `readClasses`, `groupClasses`, `vowelByID`, Typen `vowelInfo`, `vowelData`, `wordClasses`; in `store.go`: `table[T]`, `InventoryItem`, `LyricProject`, `KanbanTask` | `os`, `encoding/json`, `sync` |
| **Generator** | Wörterbuch und Lyrics einlesen, Listen sortiert schreiben | `loadDictionary`, `markClass`, `classify`, `loadLists`, `scanText`, `add`, `nucleus`, `main` | `os`, `bufio`, `unicode`, `capabilities.SortWords` |

| **Dev-Agent** | Chat-Befehle an CLIs weiterreichen | `devagent` (eigenes Package, eigener Prozess, Port 8001) | `os/exec`, `x/net/websocket`, `errlog`; keine Funktionen aus `main.go` |

Die Abhängigkeit geht nur in eine Richtung: **HTTP → Daten**. Der Generator ist getrennt und schreibt nur Dateien, die die Datenebene später liest.

## Harte Regeln

1. **Kein Dateizugriff im Handler.** `os.ReadFile`, `os.Open` und `json.Unmarshal` gibt es nur in der Datenebene.
2. **Kein `net/http` in der Datenebene.** Funktionen dort kennen weder `http.ResponseWriter` noch `*http.Request` noch Statuscodes.
3. **Die Datenebene gibt `error` zurück**, nie einen HTTP-Status. Welcher Status daraus wird, entscheidet der Handler.
4. **Handler bleiben kurz:** höchstens 20 Zeilen, die vier Schritte aus `skills/routing_handlers.md`.
5. **Die Datenebene arbeitet ohne Server.** Jede Funktion dort lässt sich in einem Test direkt aufrufen.
6. **Globale Variablen nur lesen.** `nuclei`, `files` und `order` werden nach dem Start nicht mehr verändert. `words` und `seen` gehören nur dem Generator.
7. **Aufteilen in Pakete** erst, wenn `main.go` über 500 Zeilen hat. Dann in dieser Form:

```
main.go          // nur main(): Generator oder serve
api.go           // HTTP-Ebene
store.go         // Datenebene
generator.go     // Generator
```

Alles bleibt dabei in `package main`. Ein eigenes Paket kommt erst, wenn ein zweites Programm denselben Code braucht.

## Prüfung

Ein Verstoß lässt sich mit `grep` finden:

```bash
# Regel 1: Dateizugriff in Handlern
grep -n 'os\.\|json\.Unmarshal' main.go   # Treffer nur in load*/Generator erlaubt
# Regel 2: HTTP in der Datenebene
grep -n 'http\.' main.go                  # Treffer nur in handle*/write*/serve erlaubt
```

Stand heute: `main.go` hält alle Regeln ein.
