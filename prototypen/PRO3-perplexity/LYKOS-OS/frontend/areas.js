// Quelle der Bereiche und PH-Tickets; identisch zu produktionsplan.md
window.AREAS = [
 {
  "id": "cockpit",
  "name": "Cockpit",
  "purpose": "Überblick über Core-Status, Nutzung und letzte Ereignisse.",
  "state": "done",
  "ph": [
   {
    "id": "PH-01",
    "title": "Änderungen & Checks",
    "purpose": "Zeigt Codezustand und Check-Ergebnisse als Kurzstatus.",
    "ticket": "produktionsplan.md#ph-01"
   }
  ]
 },
 {
  "id": "signalfluss",
  "name": "Signalfluss",
  "purpose": "Signal eingeben, validieren, verarbeiten, Ergebnis sehen.",
  "state": "done",
  "ph": [
   {
    "id": "PH-02",
    "title": "Signal-Verlauf je Korrelations-ID",
    "purpose": "Zeigt alle Schritte eines Signals als Kette.",
    "ticket": "produktionsplan.md#ph-02"
   }
  ]
 },
 {
  "id": "ereignisse",
  "name": "Ereignisse",
  "purpose": "Gespeicherte Ereignisse des Cores durchsuchen.",
  "state": "done",
  "ph": [
   {
    "id": "PH-03",
    "title": "Filter nach Status/Quelle",
    "purpose": "Grenzt die Ereignistabelle ein.",
    "ticket": "produktionsplan.md#ph-03"
   }
  ]
 },
 {
  "id": "codezustand",
  "name": "Codezustand / Diffs",
  "purpose": "Repo-Stand und Änderungen sichtbar machen.",
  "state": "plan",
  "ph": [
   {
    "id": "PH-04",
    "title": "Repo-Status",
    "purpose": "Zeigt Branch und geänderte Dateien des Repos.",
    "ticket": "produktionsplan.md#ph-04"
   },
   {
    "id": "PH-05",
    "title": "Diff-Ansicht",
    "purpose": "Zeigt Unterschiede zwischen zwei Ständen.",
    "ticket": "produktionsplan.md#ph-05"
   }
  ]
 },
 {
  "id": "checks",
  "name": "Checks",
  "purpose": "Tests und Prüfungen anstoßen und Ergebnisse protokollieren.",
  "state": "plan",
  "ph": [
   {
    "id": "PH-06",
    "title": "Check-Anbindung",
    "purpose": "Startet lokale Checks über den Core.",
    "ticket": "produktionsplan.md#ph-06"
   },
   {
    "id": "PH-07",
    "title": "Check-Ergebnisliste",
    "purpose": "Tabelle mit Check, Status, Dauer.",
    "ticket": "produktionsplan.md#ph-07"
   }
  ]
 },
 {
  "id": "raplab",
  "name": "Rap-Lab / Reimarchiv",
  "purpose": "Texte und Reime sammeln und durchsuchen.",
  "state": "plan",
  "ph": [
   {
    "id": "PH-08",
    "title": "Reimarchiv",
    "purpose": "Speichert Reime lokal und macht sie suchbar.",
    "ticket": "produktionsplan.md#ph-08"
   },
   {
    "id": "PH-09",
    "title": "Rap-Lab-Editor",
    "purpose": "Textfeld für Entwürfe mit Speicherung.",
    "ticket": "produktionsplan.md#ph-09"
   }
  ]
 },
 {
  "id": "bausteine",
  "name": "Bausteine / Generator",
  "purpose": "Wiederverwendbare Bausteine verwalten und kombinieren.",
  "state": "plan",
  "ph": [
   {
    "id": "PH-10",
    "title": "Baustein-Liste",
    "purpose": "Verwaltet Bausteine mit Name und Inhalt.",
    "ticket": "produktionsplan.md#ph-10"
   },
   {
    "id": "PH-11",
    "title": "Generator",
    "purpose": "Setzt Bausteine zu einem Ergebnis zusammen.",
    "ticket": "produktionsplan.md#ph-11"
   }
  ]
 },
 {
  "id": "grimoire",
  "name": "Prompt-Archiv / Grimoire",
  "purpose": "Prompts archivieren, taggen, wiederfinden.",
  "state": "plan",
  "ph": [
   {
    "id": "PH-12",
    "title": "Prompt-Liste",
    "purpose": "Tabelle gespeicherter Prompts.",
    "ticket": "produktionsplan.md#ph-12"
   },
   {
    "id": "PH-13",
    "title": "Prompt-Formular",
    "purpose": "Formular zum Anlegen mit Titel, Tags, Text.",
    "ticket": "produktionsplan.md#ph-13"
   }
  ]
 },
 {
  "id": "sessions",
  "name": "Sessionprotokolle",
  "purpose": "Vergangene Sessions und ihre Ereignisse nachlesen.",
  "state": "plan",
  "ph": [
   {
    "id": "PH-14",
    "title": "Session-Liste",
    "purpose": "Listet Sessions mit Start und Anzahl Ereignisse.",
    "ticket": "produktionsplan.md#ph-14"
   },
   {
    "id": "PH-15",
    "title": "Session-Detail",
    "purpose": "Zeigt Ereignisse einer gewählten Session.",
    "ticket": "produktionsplan.md#ph-15"
   }
  ]
 },
 {
  "id": "automationen",
  "name": "Automationen",
  "purpose": "Wiederkehrende Abläufe definieren.",
  "state": "plan",
  "ph": [
   {
    "id": "PH-16",
    "title": "Automations-Liste",
    "purpose": "Zeigt definierte Abläufe mit Status.",
    "ticket": "produktionsplan.md#ph-16"
   },
   {
    "id": "PH-17",
    "title": "Automations-Formular",
    "purpose": "Legt Auslöser und Aktion fest.",
    "ticket": "produktionsplan.md#ph-17"
   }
  ]
 },
 {
  "id": "ziele",
  "name": "Ziele / Produkte / Ressourcen",
  "purpose": "Ziele, Produkte und Ressourcen planen.",
  "state": "plan",
  "ph": [
   {
    "id": "PH-18",
    "title": "Zieltabelle",
    "purpose": "Ziele mit Status und Frist.",
    "ticket": "produktionsplan.md#ph-18"
   },
   {
    "id": "PH-19",
    "title": "Ressourcen-Tabelle",
    "purpose": "Ressourcen mit Art und Verfügbarkeit.",
    "ticket": "produktionsplan.md#ph-19"
   }
  ]
 },
 {
  "id": "einstellungen",
  "name": "Einstellungen",
  "purpose": "Core-Informationen und Konfiguration.",
  "state": "done",
  "ph": [
   {
    "id": "PH-20",
    "title": "Konfiguration ändern",
    "purpose": "Schreibbare Einstellungen über den Core.",
    "ticket": "produktionsplan.md#ph-20"
   }
  ]
 }
];
