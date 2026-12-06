# Bauauftrag: LYKOS-OS — lokales Go-Desktop-MVP
ZUERST: BEACHTE DIE KOSTENINTENSIVE TOKEN NUTZUNG: DER OUTPUT MUSS ENTSTEHEN, BEVOR DIE TOKENS LEER, und der BAU MITTEN DRIN ABBRICHT.

LYKOS-OS LOCAL – Verbindlicher Designvertrag für den MVP

Die gesamte Anwendung erhält die Ästhetik eines minimalistischen, monochromatischen Retro-Computers hinter einer regennassen Glasscheibe. Der Hintergrund ist nahezu schwarz (#050505), mit einer bildschirmfüllenden, realistisch wirkenden transparenten Regentropfen-Textur: unterschiedlich große Wassertropfen, vereinzelte vertikale Wasserspuren, dezente Lichtbrechung und dunkle Randbereiche. Hinter dieser Glasschicht befindet sich eine schwache, zentral konzentrierte Beleuchtung in der aktiven Systemfarbe. Horizontale CRT-Scanlines mit 3 % Deckkraft und dezentes Bildschirmrauschen ergänzen die Darstellung. Das LYKOS-Logo besteht aus einem symmetrischen, geometrischen Pixel-Wolfskopf mit zwei spitzen Ohren, zwei schmalen leuchtenden Augen und einer nach unten zulaufenden Schnauze. Darunter steht mittig „LYKOS-OS“ in einer kantigen Pixel-Schrift, gefolgt von „Werkstatt · OFFGRIDYT“ in kleiner, gedämpfter Monospace-Schrift. Alle Bedienelemente, Tabellen und Diagramme besitzen transparente oder nahezu schwarze Hintergründe, dünne 1-px-Rahmen, maximal 2 px Eckenradius und zurückhaltende Leuchteffekte. Keine modernen abgerundeten Dashboard-Karten, keine bunten Illustrationen, keine unnötigen Animationen. Die Regentropfen bleiben statisch und dürfen die Lesbarkeit nicht beeinträchtigen.

Farbsteuerung und Design-Token: Es existiert ausschließlich ein Design mit drei Farbzuständen: ROT (#FF3030), BLAU (#00C8FF), GRÜN (#00FF41). Ein kleiner quadratischer Button (28 × 28 px) oben rechts schaltet zyklisch zwischen diesen Zuständen. Standardfarbe ist ROT. Der Farbwechsel verändert ausschließlich die Akzentfarbe des gesamten Systems einschließlich Wolfskopf, Schrift, Rahmen, Diagrammen, Hintergrundbeleuchtung, Reflexionen der Regentropfen und Glüheffekten. Positionen, Größen, Texturen und Komponenten bleiben vollkommen identisch. Zentrale CSS-Token: --background: #050505, --accent, --surface (5 % Akzentfarbe), --border (35 %), --text-primary (100 %), --text-secondary (65 %), --glow (25 %), --ambient-light (12 %), --scanline-opacity: 0.03. Zustände wie OK, WARNING, CRITICAL und UNKNOWN werden durch Beschriftungen, Symbole und Linienmuster unterschieden, nicht durch zusätzliche Farben. Die Farbauswahl wird lokal gespeichert. Die Regentropfen-Textur wird einmalig als farbneutrale, lokal eingebettete Ressource erzeugt und dynamisch eingefärbt. Keine drei separaten Designs, keine drei Hintergrundbilder, keine externen Ressourcen oder Frameworks. Das gesamte Design muss offline funktionieren.
## 1. Auftrag und Ausführungsrahmen

ERSTELLE mit dem aktivierten Modus „Desktop-Apps entwickeln“ ein kleines, exportierbares MVP für Windows 10/11. Liefere Quellcode, lokale Assets und einen präzisen Produktionsplan. Ziel: echte lokale Desktop-App mit Go-CORE und eingebetteter Oberfläche; kein bloßer Website-Prototyp.

BEGINNE mit einer kurzen Architektur- und Umfangserklärung. Prüfe die Fähigkeiten des gewählten Modus. Falls dieser keinen exportierbaren Go-Desktop-Aufbau unterstützt: STOPPE vor der Implementierung; benenne die Einschränkung und frage nach einer Alternative. Ersetze Go oder die Desktop-App nicht stillschweigend durch einen anderen Stack.

VERWENDE eine möglichst kleine, geeignete Desktop-Hülle, beispielsweise Wails, nach Prüfung und Fixierung einer passenden Version. Kein zusätzliches React-/Node-Backend, wenn einfache lokale HTML/CSS/JS-Assets ausreichen. Build-Werkzeuge sind von Laufzeitabhängigkeiten zu unterscheiden. Keine Cloud-Dienste, Konten, Telemetrie, LLM-Aufrufe oder kostenpflichtigen APIs im Produkt. Die fertige App muss nach Installation notwendiger lokaler Laufzeitkomponenten offline funktionieren.

Das Guthaben liegt laut Screenshot ungefähr bei 5.400 Credits; dies ist KEIN verifizierter Live-Kontostand und keine Aufforderung, es aufzubrauchen. Arbeite sparsam. Keine aufwendige Recherche, neuen Bildgenerierungen oder Vollimplementierung der Zukunftsmodule. Sichere abgeschlossene Dateien fortlaufend. Versprich weder einen exakten Creditverbrauch noch einen unterbrechungsfreien Build. Wenn der Umfang nicht sicher abgeschlossen werden kann: liefere den kleineren, kohärenten Stand mit eindeutigen Resttickets statt überall halbfertigem Code.

## 2. Identität und Systemgrenze

SYSTEMNAME = LYKOS-OS.
CORENAME = HAWKING.
BENUTZER = Roman; Künstler-/Projektanker = LYKOS.

HAWKING ist rein codebasierte Anwendungslogik für Programme und Software. Kein KI-/LLM-Kern. Langfristig sollen eigene Go- und C-Komponenten sitzungsweise integriert werden können. Diese Erweiterbarkeit vorbereiten; keine spekulative Intelligenz-, Bewusstseins- oder Betriebssystem-Kernel-Funktion behaupten oder jetzt implementieren.

SYSTEM = ausführbare lokale Anwendung + versioniertes Datenverzeichnis. Quellcode ist der Bauplan, kein Ersatz für Nutzerdaten. EXE austauschbar halten; Inhalte und Historie bei Updates bewahren. Laufzeitdaten nicht in eingebettete Frontend-Assets schreiben. Datenpfad eindeutig konfigurieren und im Cockpit anzeigen; keine Abhängigkeit vom aktuellen Terminal-Arbeitsverzeichnis. Eine portable Ablage bevorzugen; Betriebssystem-Caches und erforderliche Laufzeitkomponenten transparent dokumentieren.

CORE = einzige Autorität für fachliche Zustände, Messwerte und persistente Änderungen.
FRONTEND = Befehle an CORE senden; bestätigte Zustände darstellen; keine eigene parallele Fachwahrheit erzeugen. Rein visuelle Zustände dürfen lokal sein.

## 3. Wichtigstes Ergebnis

PRIORITÄT = ein echtes CORE- und Architektur-Cockpit.

Es beantwortet: Was kam hinein? Welche Einheit verarbeitete es? Was kam heraus? Was schlug fehl? Was änderte sich? Was ist geplant, was nachweislich vorhanden? Wie entwickelt sich diese Differenz über die Zeit?

Kein dekoratives Dashboard. Keine erfundenen Live-Signale, Erfolgsquoten, Codeaktivitäten oder Reifegrade. Unbekannt = „nicht erfasst“; nicht automatisch 0. Beispieldaten allenfalls in einem getrennten, ausdrücklich beschrifteten Demo-Modus; standardmäßig aus.

## 4. Geschlossener Umfang: Das muss im MVP funktionieren

A. APP-START UND PERSISTENZ
- Lokaler Start; einmaliges Start-Ereignis pro Prozessstart, nicht pro Frontend-Refresh.
- Stabile lokale System-ID, Roman/LYKOS-Profil und Schema-Version.
- Dauerhaftes Ereignisprotokoll; nach Neustart wieder lesbar.
- Schreibfehler sichtbar melden; keinen Erfolg vortäuschen. Defekte Daten nicht still überschreiben. Gleichzeitige Schreibzugriffe bzw. Mehrfachstarts kontrollieren.

B. ECHTER SIGNALWEG
- Kleines Eingabefeld „Signal testen“.
- CORE validiert Text, verarbeitet ihn regelbasiert und erzeugt ein klar bezeichnetes Ergebnis, z. B. Wortanzahl.
- Erfasse Eingang → Validierung → Verarbeitung → Ergebnis oder Fehler mit gemeinsamer Korrelations-ID.
- Bounded execution: keine rekursiven Trigger, autonomen Schleifen oder Selbstmodifikation.
- Fehlerpfad durch ungültige Eingabe testbar. Fehler als Beobachtungsdaten speichern, nicht als automatische Verbesserung deklarieren.

C. COCKPIT MIT FÜNF ZWECKGEBUNDENEN BEREICHEN
1. SIGNALFLUSS: kleines Diagramm der tatsächlich vorhandenen Einheiten und erfassten Verarbeitung; geplante Einheiten eindeutig anders kennzeichnen. Keine frei erfundene Architekturkarte.
2. EREIGNISSE: Tabelle mit Zeitpunkt, Quelle/Einheit, Vorgang, Ergebnis und Korrelations-ID; Filter für Zeitraum und Ergebnisstatus.
3. ÄNDERUNGEN & CHECKS: sichtbarer Bereich mit ehrlichem Anbindungsstatus. Ohne implementierte Messung ausdrücklich „noch nicht erfasst / Platzhalter PH-01 bzw. PH-02“. Keine vorgetäuschte Überwachung.
4. NUTZUNG: echte App-Starts, abgeschlossene Testvorgänge, fehlgeschlagene Testvorgänge und aktuelle Prozesslaufzeit. Kleines Zeitdiagramm aus gespeicherten Ereignissen; keine künstliche Historie. Zeitzone und ausgewählten Zeitraum erkennbar machen. Fehler pro Vorgang zählen, nicht jede Logzeile als neuen Fehler.
5. SOLL ↔ IST: lokale, versionierte Ziele/Abnahmekriterien mit Status „offen / umgesetzt / geprüft“. Mindestens Statuswechsel und Zeitpunkte dauerhaft speichern; Verlauf grafisch oder tabellarisch zeigen. „Geprüft“ verlangt einen dokumentierten Prüfnachweis; manuelle Angaben als solche markieren. Keine pauschale Intelligenz- oder Produktreife-Prozentzahl.

D. MINIMALER EREIGNISVERTRAG
- Mindestens: ID, Zeitstempel, Session-ID, Korrelations-ID, Quelle/Einheit, Ereignistyp, Status; Dauer bei messbaren Verarbeitungsvorgängen.
- Fehlermeldungen begrenzen und bereinigen; keine Secrets oder kompletten privaten Inhalte automatisch protokollieren.
- Eine zentrale Schreibschnittstelle; keine eigenständigen Logformate pro Station.
- Dokumentiere Definition, Quelle, Zeitraum und Grenzen jeder Kennzahl.
- Speicherstrategie klein und begründet wählen. Keine vorschnelle Plugin-Plattform, verteilte Infrastruktur oder vollständiges Event-Sourcing-Framework.

## 5. Sichtbare Ausbau-Stationen, ausdrücklich nicht implementieren

PLATZHALTER = benannter UI-Bereich + stabile ID + verbindlicher Zweck + Status „nicht implementiert“ + zugehörige Tickets. Kein leerer Button ohne Erklärung; kein Dummy-Erfolg. Platzhalter dürfen den bestehenden Build nicht brechen. Fachfunktionen nicht als leere, angeblich produktive Implementierungen anlegen.

PH-01 CODEZUSTAND / DIFFS: später ausgewählten Projektordner lesend erfassen; Dateien hinzugefügt/geändert/entfernt über zwei gespeicherte Snapshots vergleichen. Hash-Diff ist kein Zeilen-Diff und keine Messung der Schreibzeit. `.git`, Laufzeitdaten, Builds, Abhängigkeiten und Secrets ausschließen; Symlinks nicht unkontrolliert verfolgen.

PH-02 CHECK-ANBINDUNG: später echte Test-/Buildläufe mit Zeitpunkt, geprüftem Codezustand, Exitcode und komprimiertem Ergebnis übernehmen. Keine freien Shell-Befehle aus dem Frontend. Zunächst keine Behauptung, lokale CLI-Aktivität beobachten zu können.

PH-03 RAP-LAB / REIMARCHIV: eigene Reime, Lyrics und Notizen; später getrennte universelle Sammlung mit belegten Quellen und Nutzungsrechten.

PH-04 BAUSTEINE / GENERATOR: Phrasen und Line-Fragmente unabhängig speichern und regelbasiert kombinieren; keine LLM-Abhängigkeit.

PH-05 PROMPT-ARCHIV / GRIMOIRE: Prompts, Vorlagen, Skills, Tags und Beziehungen archivieren; nicht als KI-Kern behandeln.

PH-06 SESSIONPROTOKOLLE: Entwicklungssitzungen, Entscheidungen, Befunde und nächste Schritte; von technischen Laufzeitereignissen unterscheiden.
PH-07 AUTOMATIONEN: spätere wiederverwendbare, deterministische Arbeitsabläufe. Im MVP keine automatische Löschung, Codeänderung, Installation, Veröffentlichung oder Git-Pushes.
PH-08 ZIELE / PRODUKTE / RESSOURCEN: spätere Lebens- und Produktziele, Aufwand, Budget, mögliche Einnahmen und Experimente. Keine Einkommensversprechen; nur erhobene Daten auswerten.
## 6. Gestaltung
STIL = Retro-Dark-Pixelwolf, primär Rot auf nahezu Schwarz. Verwende die beigefügten LYKOS-Wolfbilder als bestehende Assets; nicht neu erfinden. Falls sie im neuen Chat fehlen: fordere ausschließlich diese Bilder an.
Kleiner einzelner Schalter: ROT → BLAU → GRÜN → ROT. Auswahl speichern. Dezente Scanlines und Glow zulässig; Tabellen müssen gut lesbar bleiben. Lokale Schrift-/Systemschrift-Fallbacks, keine externen Font-CDNs. Keine künstliche Terminal-Lawine, kein Splashscreen als Ersatz für das Cockpit, keine unnötigen Widgets. Klare Leer-, Lade-, Fehler- und deaktivierte Zustände. Jeder Bereich hat einen erklärbaren Zweck.
## 7. Pflichtdateien und CLI-Regelwerk
LIEFERE `produktionsplan.md` in semantisch verdichteter Befehlsgrammatik, nicht in Prosa. Pro Station/Ticket:
`ID | ZWECK | IST | SOLL | DATEIEN/SCHNITTSTELLEN | ABHÄNGIGKEITEN | AUFGABEN | NICHT-ZIELE | ABNAHME/TEST | STATUS`.
Dokumentiere alle PH-IDs. Trenne tatsächlich implementiert, getestet und nur geplant. Ordne nächste Tickets nach Nutzen und Abhängigkeiten; keine automatische Abarbeitung aller Tickets.
LIEFERE `Anleitung.md` als dauerhaftes Regelwerk für meine lokale Claude-/OpenCode-CLI:
- Vor Änderungen vorhandene Architektur gezielt prüfen; wiederverwenden statt neu aufbauen.
- Keine kompletten Monolithen blind übernehmen. Pro Sitzung eine kleine Einheit extrahieren, Schnittstelle definieren, testen, integrieren.
- Fachlogik nicht ins Frontend verschieben. Datenformatänderungen versionieren; vorhandene Daten bewahren.
- Keine Laufzeitdaten, privaten Archive oder Secrets ins Git übernehmen.
- Keine unbeauftragten Refactorings, Frameworkwechsel oder Massenänderungen.
- Rückmeldung = geänderte Dateien mit Datei:Zeile, Befund, ausgeführte Tests, verbleibende Risiken, nächster kleiner Schritt.
LIEFERE zusätzlich: README mit Start-/Buildvoraussetzungen und Befehlen; Architektur-/Ereignisvertrag; passende `.gitignore`; kompaktes Testprotokoll; `UEBERGABE-CLI.md` mit konkreter lokaler Integrations-, Build- und Desktopverknüpfungsanweisung. Dokumentation nicht redundant aufblasen.
## 8. Sichere Übergabe und überprüfbarer Abschluss
ZIELROOT = `C:\Users\RPC\Documents\GitHub\LYKOS-OS`.
Dieser Ordner existiert bereits. Du kennst seinen aktuellen Quellcode nicht. Exportiere deshalb ein separat entpackbares Staging-Paket. NICHT zum blinden Überschreiben auffordern. Lokale CLI muss zuerst vorhandene Struktur und Konflikte gezielt prüfen, Änderungen abgleichen und Bestehendes erhalten. Keine automatische Löschung und keine Git-Commits/-Pushes.
SCHRITTWEISE ARBEITEN:
1. Kleines CORE-Gerüst mit Persistenz und Tests fertigstellen.
2. Echte Cockpit-Oberfläche anbinden; Rot/Blau/Grün umsetzen.
3. Markierte Stationen und kompakte Tickets ergänzen.
4. Verfügbare Tests ausführen, Ergebnis dokumentieren, vollständiges Quellcodepaket exportieren.
Mindestens prüfen: erfolgreicher und ungültiger Signalweg; korrekte Ereigniszuordnung; Neustart mit erhaltenen Daten; Metrikberechnung ohne doppelte Vorgangszählung; persistierter Zielverlauf und Theme; sichtbares Verhalten bei Speicherfehlern. Nicht ausführbare Tests als offen deklarieren.
Windows-EXE und Desktop-Verknüpfung erstellt meine lokale CLI nach dem Merge. Gib dafür reproduzierbare Befehle oder kleine nachvollziehbare Skripte mit Versions-/Voraussetzungsprüfung an. Desktop-Verknüpfung darf nur auf eine erfolgreich gebaute EXE mit eindeutigem Datenpfad zeigen. Ist hier kein Windows-Laufzeittest möglich, sage ausdrücklich „Windows-Build/-Start lokal noch zu prüfen“; Quellcodeprüfung ist kein Windows-Abnahmetest.
ABSCHLUSS = Downloadlink zum ZIP, kurze Liste „funktioniert / Platzhalter / lokal offen“ und ein kopierbarer Startauftrag für meine lokale CLI. Kein vollständiger Code-Dump im Chat. Keine behauptete Fertigstellung ungetesteter Funktionen. Ziel ist ein kleiner, nachvollziehbarer Samen mit echter Selbstauskunft, nicht eine riesige simulierte Plattform.
Ich denke ich lass dich einfach mal machen, du kannst das gut Genug Manus. Achte aber darauf IMMER den golang Code in englisch zu halten, DEUTSCH NUR WENN NOTWENDIG.

## **CORE-COCKPIT – Audit und Implementierungsregel**

LYKOS-OS LOCAL entsteht zunächst ausschließlich innerhalb einer `Main.go` (`package main`). Keine präventive Modularisierung, keine leeren Packages, keine spekulative Infrastruktur. Jede Erweiterung erfolgt aufgrund nachgewiesener funktionaler Notwendigkeit.

Die Main.go implementiert chronologisch Systemidentität, Laufzeitzustände, Ereignisprotokollierung, SQLite-Persistenz, CORE-Operationen, Prüfnachweise, Metrikberechnung, SOLL-IST-Abgleich sowie REST- und SSE-Schnittstellen. Das Frontend visualisiert ausschließlich tatsächlich erhobene Daten.

Verbindliche Initialziele: Operationserfolg ≥99 %, Determinismus 100 %, Pflichtprüfungen 100 %, Invariantenverletzungen und Datenverluste 0, Startzeit ≤2 s, API-Latenz p95 ≤100 ms, Leerlauf-RAM ≤100 MiB, CPU ≤1 %. Ressourcenlimits bleiben vorläufige Engineering-Zielwerte bis zur Baseline-Messung.

Historische Ereignisse, Zielwerte, Diffs, Fehler, Nutzungsdaten und Reifegrade werden persistent und versioniert erfasst. Unbekannte Messwerte bleiben UNKNOWN.



Erst bei nachgewiesener Auslagerungsnotwendigkeit wird entschieden: Gehört der Funktionsblock unmittelbar zum Hauptprozess, verbleibt er im `package main`. Besitzt er eine eigenständige, kapselbare Verantwortlichkeit, entsteht ein internes Package. Dateigröße allein rechtfertigt keine Auslagerung.
**Auditkorrektur:** Die vorherige Spezifikation definierte zu früh eine umfangreiche Zielarchitektur. Maßgeblich ist stattdessen die chronologische, bedarfsgesteuerte Systementwicklung.
## **Chronologische Aufbaukette (**`tree /f`**)**
**Phase 01 – Genesis**
LYKOS-OS
└── Main.go                 [package main]
**Phase 02 – Inhaltliche Verdichtung**
LYKOS-OS/
└── Main.go                 [package main]
    ├── 01 Systemidentität
    ├── 02 Laufzeit
    ├── 03 Ereignisse
    ├── 04 Persistenz
    ├── 05 CORE
    ├── 06 Audit
    ├── 07 Metriken
    ├── 08 SOLL-IST
    └── 09 Schnittstellen
**Phase 03 – Bedarfsabhängige Differenzierung**
LYKOS-OS/
├── Main.go                 [package main]
├── cockpit.go              [package main]
└── internal/
    ├── core/
    │   └── core.go         [package core]
    ├── storage/
    │   └── storage.go      [package storage]
    └── audit/
        └── audit.go        [package audit
Phase 03 ist ausschließlich eine mögliche Entwicklung, keine vorab anzulegende Dateistruktur.
**Funktion → Nachweis → Notwendigkeit → Verantwortlichkeit → Auslagerung.**
Ein Audit deines Lezten Output: Dein gesamter Letzer Beitrag nochmal in 150 Wörtern und einem kleinem tree / f ausgeben (stelle dabei die trees so da, das du zeigst -> Wir schreiben EINE Main.go solange inhaltlich voll, bis wirklich notwendig ist, eine weitere .go datei zu generieren. Dabei packst du die Main.go selbst in ein main Package und sobald die Main.go so gros ist, das erweitert werden muss identifiziert man ob dieses Modul dieser Block zu eigentlich Main prozess gehört, oder getrennt ungesehen in internal laufen muss.
damit kannst du immer differenzieren ob etwas von Main.go weg sollte, ob es dazugehört, und das wichtigste : DAMIT -> Welche Chronologische Aufbaukette der einzelnen .go dateien entsteht. okey, wichtig ist, der CORE soll nicht für ein LLM oder KI sein, es soll vollständig als code für programme und Software gehalten werden. Der wirkliche Kern soll dann die lokale App und das gesamte Datenverzeichnis sein, das das gesamte SYSTEM ergibt
Beachte: Du sagst:  Das ist weder ein Betriebssystem-Kernel noch bereits ein Nachweis eigenständiger Intelligenz 
Ich sage: BAU die MVP so, dass du es so aufbaust, das die Grundlage und Plattform da ist diesen  Betriebssystem-Kernel eigenständiger Intelligenz  zu implementieren. 
Ich habe nähmlich ein sehr starkes Konzept, und monolithen aus go und c Dateien die ich Sessionweise verwerten werde, um den Kernel nach und nach aufzubauen. Wichtig ist nur, das in der MVP so gearbeitet wird:
Wenn der Output von dir nach dem generieren entsteht, exporiere ich den inhalt in den bereits existierenden VS CODE ordner C:\Users\RPC\Documents\GitHub\LYKOS-OS
Dort öffne ich über terminal cd C:\Users\RPC\Documents\GitHub\LYKOS-OS dann claude und gebe ihr den Auftrag, deine MVP zu verkabeln, kompillieren, und eine Destop Icon erstellen, wo ich draufklicke das die App sich öffnet.
Nach ihrem durchlauf klicke ich auf dem DEstop auf LYKOS-OS und die App öffnet sich.
Du sollst es bitte konkret einfach in diesem Retro-Red-Dark Pixel Wolf Stil halten. Und einen kleinen Button einfügen, der beim Anklicken die 3 Farben ROT BLAU GRÜN switcht.
Ich möchte so eine App die nicht vollgepackt mit irgendeinem Bullshit ist. Jeder Platz im Frontend, hat eine genaue Zweckursache. Bedeutet: Bau speziell Platzhalter ein, die du MAKIERST, und so im frontend aufbaust, das man sie STATIONEN WEISE aufbauen und entwickeln muss.
Dabei teilst du alles in eigene bereiche, und jeder bereich hat einen genauen verbindlichen Zweck den du bitte in einem produktionsplan.md Deklarierst, dabei hälst du jeden Platzhalter darin fest und erklärst, warum/wofür dieser Bereich ist, welche konkreten Aufgaben tickets dafür notwendig sind. diese Bereiche sauber auszubauen und die APP sauber aufzubauen.
Beachte diese Datei nicht in unnötiger Prosa und möglichen Beschreibungen zu formulieren, sondern nutze semantisch verdichtete Befehlsgrammatik, die speziell für LLM Modelle sind, die in deiner MVP auf MEINE ANWEISUNG deinen Code auf meinen COMPUTER anlegen, fixxen, etc pp.
Dabei deklarIierst du, nach welcher Logik, du die MVP gebaut hast, wie der Code behandelt werden muss, auch auf fortlaufende Zeit gesehen, damit erfolgreiche Entwicklung als Privatazubi mithilfe von Programmierskills und KI-CLI möglich wird in einer Anleitung.md bitte wieder als Regelwerk in der selben Befehlsgrammatik wie Produktionsplan.md
Beachte: Ich bin überzeugt davon das ich das nötige Material habe, einen vollständigen Betriebssystem Kernel für eigene Intelligenz zu erschaffen, nur ist es unmöglich, diese innerhalb 1-2 Sitzungen zu integrieren. Das geschieht Sitzungsweise, in dem ich NACH und NACH meine MONOLITHEN nehme, und diese Modulweise in die Codebasis übertrage, validiere, und integriere.
Dabei achte ich konkret darauf LYKOS (mein Rappername) als ANKER zu setzen und ROMAN also meine Person als "Wirtszelle" zu integrieren damit jede generische Funktion und Interaktion anschließend auf mein Benutzerprofil läuft und abgestimmt wird. Konkret will ich langfristig dort alles mögliche kreeieren:
Reimsammlung digitalisieren
Ich habe so viele Jahre voller Rap ich habe jeden Reim schon 100 mal durchgereimt. Es sind immer die selben Begriffe. Irgendwann denkt man sich : Dikka zum 100 tausendsten mal Reime ich auf X
Wieso speicher ich nicht mal diese Reime anstatt jedes mal zeit zu verschwenden einen reim zu finden, den ich eigentlich schon 10 mal irgendwo notiert habe.
Bedeutet ich brauche einen Bereich für eine Reimsammlung und visualisierung in schöne Tabelle. Dabei denke ich auch: Eine universelle Reimsamllung parallel: AUS internet offizielle Quellen alle Reime sammeln lassen
Und auch:
Meine LYRICS und tausend chaos notizen von songwriting: Daraus die haupt reimsammlung. Diese gegenüber der universellen.
Einen bereich wo ich genauso einzelne Phrasen und Bausteine halten kann. Unabhängig voneinander.
Bsp:
Verdammt nochmal ich habe zwei Seeln
tief in meiner Brust und sie sind am Streiten
Beide sind bewusst mich nur am verleiten
Eine gibt mir Kuss und die andere Leiden
WIRD GEBROCHEN;
Verdammt nochmal ] EIGENER BAUSTEIN
 ich habe zwei Seeln] EIGENER BAUSTEIN
tief in meiner Brust  ] EIGENER BAUSTEIN 
sie sind am Streiten ] EIGENER BAUSTEIN
um das zu verdeutlichen:
sie sind am Streiten ] EIGENER BAUSTEIN
tief in meiner Brust  ] EIGENER BAUSTEIN 
 ich habe zwei Seeln] EIGENER BAUSTEIN
Egal wie rum, egal ob miteinander oder OHNE. Es sind alles grundlegende BAUSTÜCKE von Lines (Phrasen)
Dabei kannst du wieder diese Baustücke mit anderen kombinieren, gleichzeitig kannst du diese verwenden, um einzelne Baustücke zu generieren, ohne ganze sätze, falsche Grammatik und logik oder schlechten inhalt, weil alle heftigen und krassesten lines die du jemals geschrieben hast werden dort digitalisiert und gehalten.
Dabei kann man auch z.b allein für einen Reim:
Brust: 100te von varianten bilden die entweder einen ganzen Satz, eine Phrase, oder ein einzelnen Baustück ergeben. In der Brust
Tief in meiner Brust
Liegt auf meiner Brust
Schiesst mir auf die Brust
Du hasst viel zu lange Hass in der Brust
Ich kehre ihnen den Rücken, doch sie schießen in die Brust.
genauso kann mann auch immer wenn man auf ein Wort wie Brust in Lyric oder Satzbau begenet speziell dieses Fragment umstellen:
Es kommt eine Sitzution: In einem Song von deinem großen Künstler hörst du:
"Du hasst viel zu lange Hass in der Brust"
Du nimmst die Line und machst : "viel zu lange schon, Hass in der BRUST"
oder "viel zu lange Junge, Hass in der Brust"
Das geht für alle Reime die Existieren.
So dass ist aber unmöglich alles aufeinmal reinzuhauen deswegen das wichtigste der MVP ist : DAS DER BEREICH existiert, wo in Diagrammen und Tabellen Metriken schön visualisiert und digitalisiert wird, was genau mit dem CORE passiert. Ein-Ausgaben/Diffs/Checks/Nutzung/Reifegrad/ wie öft wird die App geöffnet, wie oft wird am Code geschrieben, wie viele Fehler, vorallem ist ganz wichtig die Differenz zwischen SOLL und IST auf langzeit zu messen den gerade erst in der differenz und Spannung das system wächst.
Ich werde auf dieser Plattform meine langfristige Entwicklung aller möglichen Prozesse ermöglichen, basierend auf meinen Ressourcen, Budget, und realistischen Zielgrößen, Zahlen, Daten, realistische Wege realisieren, ein passives einkommen zu entwickeln, oder mögliche Produkte zu entwickeln, Vertriebs/produktions wege finden, USP ausarbeiten, dabei sammel ich alle skills, vorgefertige Nachrichten, Wörterbücher, und vorallem komplette Automatisierungen werden dort gesammelt. Das ist das selbe wie mit meinem RAP: Irgendwann, so viele Lines/Reims/lyrics du hast jede Funktion/Methode/Lücke/Mechanik schon 1000 mal wiederkehrend gebaut/bauen lassen, gefixxt ... irgendwann gilt es: DIKKA: nix mehr 1000 mal mit CLI und LLM jede noch so kleine Interaktion machen, egal ob datei oder ordner anlegen, ALLES.
Bis klar wurde: Experten machen 6 Klicks und haben ganze Arbeits und Pipelines ausgelöst, dich mich 3 Monate arbeit kosten. 
bsp: anstatt ein programm: identifiziert zustand; rechnet hash jeder Datei; vergleicht mit zustand; protokolliert in datei; identifiziert duppletten, leere inhalte: löscht und cleant; prüft nochmal auf sauberkeit und gitignore;sync und git push. WAS IN EINEM KLICK kostenlos btw^^ MÖGLICH ist(weil du einfach nur das programm oder skript auslöst), wenn du das sauber baust. Oder du machst es in 20 Minuten mit einer CLI, verbrauchst usage und nächste Woche wieder das selbe. 
Und das gilt für jede ARBEIT. Alles was nicht automatisiert ist, wird automatisiert.
und eine automation die den prozess wie oben abbildet ist damit universell, egal ob ein google go dev, windows c expert, oder typescript designer, egal ob in mannheim oder berlin, ob im team oder nicht  identifiziert zustand; rechnet hash jeder Datei; vergleicht mit zustand; protokolliert in datei; identifiziert duppletten, leere inhalte: löscht und cleant; prüft nochmal auf sauberkeit und gitignore;sync und git push EXISTIERT ÜBERALL. Bedeutet hast du eine sammlung dieser Automationen, hast du irgendwann jeden nochsomöglichen Prozess in monoliten, und kannst diese wie die RAP BAUSTEINE brechen, kombinieren xD