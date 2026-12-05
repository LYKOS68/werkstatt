# ZTI-Briefing — Fraktales Modell (Teil 1/3)

Quelle: ausschließlich Angaben des USERS (Chat, 2026-12-05). Keine Fremdquellen, keine Ergänzungen. Teil 2/3 und 3/3 stehen noch aus.

## Originaltext Teil 1/3 (wörtlich)

```
ZK - IDENT-MODUL
TK - OPERATOR-MODUL
IK - INFO-MODUL
=ZTI-KERNEL

WAS + WIE + WODURCH IMMER VERBUNDEN.
Jedes WAS wird immer im selben Satz geleitet durch WIE + WODURCH. Nur dann ergibt ES den Kernel.

Bedeutet wir verwenden alleine für ZK-MODUL, jedes WAS wird durch ein WODURCH bewegt, welche durch das WIE angeleitet wird. Erst wenn jedes gennante WAS ein WODURCH und WIE hat, genau wie jedes gennante WODURCH ein WAS und WIE sowie jedes gennante WIE ein WAS und WODURCH HAT. Entsteht der KERNEL
```

## Aufbau (aus dem Text)

| Kürzel | Modul | Inhalt laut Teil 1/3 |
|---|---|---|
| ZK | IDENT-MODUL | Anwendung der Kernel-Regel beschrieben (siehe unten) |
| TK | OPERATOR-MODUL | nur benannt, noch nicht beschrieben |
| IK | INFO-MODUL | nur benannt, noch nicht beschrieben |

ZK + TK + IK = **ZTI-KERNEL**

## Kernel-Regel

1. WAS, WIE und WODURCH sind immer verbunden.
2. Jedes WAS steht im selben Satz mit seinem WIE und seinem WODURCH.
3. Rollen im ZK-Modul: Das WAS wird **durch das WODURCH bewegt**; das WODURCH wird **durch das WIE angeleitet**.

## Vollständigkeitsbedingung (wann der Kernel entsteht)

Der Kernel entsteht erst, wenn alle drei Richtungen geschlossen sind:
- jedes genannte WAS hat ein WODURCH und ein WIE,
- jedes genannte WODURCH hat ein WAS und ein WIE,
- jedes genannte WIE hat ein WAS und ein WODURCH.

Fehlt bei einem einzigen Element ein Partner, ist es (noch) kein Kernel.

## Offene Punkte (nicht geraten, vom USER zu klären)

- Inhalt und Regeln von TK (OPERATOR-MODUL) und IK (INFO-MODUL) — vermutlich Teil 2/3 bzw. 3/3.
- Was „fraktal“ konkret bedeutet: Gilt die WAS/WIE/WODURCH-Regel gleich in TK und IK, oder nur im ZK?
- Namensüberschneidung: [PCK-user.json](PCK-user.json) nutzt bereits die Schlüssel `IK`, `OK`, `GK` mit anderer Bedeutung (IK = „Wer ist der User?“). Verhältnis zu ZK/TK/IK ist noch nicht festgelegt.

---

# Eingabe 2 (2026-12-05)

Status: vom USER als eigenes Verständnis markiert, **nicht als gesichert**. Unten wörtlich, danach Prüfhinweise.

## Originaltext A (wörtlich)

```
EIN PROJEKT
HAT ZIEL, ZIELE
HAT UMSETZUNGEN
HAT VORGABEN
=ZTI

EIN TICKET
HAT ZIEL
JAT UMSETZUNG
HAT VORGABE
=ZTI KERNEL

EIN SKILL GENAUSO
AGENT/BOT AUCH
EIGENTLICH ALEEEEES

Und die entscheidende Invariante lautet:
Jedes WAS hat ein WIE und ein WODURCH. Jedes WIE hat ein WAS und ein WODURCH. Jedes WODURCH hat ein WAS und ein WIE.
Das ist die Grundlage, um Workspace, Projekte, Tickets, Skills und Agenten nach derselben Logik aufzubauen, ohne ihre jeweiligen Aufgaben und Größenordnungen zu vermischen.
```

## Originaltext B (wörtlich)

```
Materialursache (causa materialis): Woraus besteht etwas? – Der Stoff 1
Formursache (causa formalis): Welche Gestalt oder Struktur hat es? – Die Form. 3
Wirkursache (causa efficiens): Wodurch wird es hervorgebracht oder verändert? – Der Verursacher bzw. Wirkmechanismus. 2
Zweckursache (causa finalis): Wozu existiert oder geschieht es? Der Zweck. +1
```

Quellenprüfung B: Die vier Ursachen und ihre Fragen entsprechen der Lehre des Aristoteles (Physik II 3, 194b; Metaphysik V/Δ 2, 1013a). Die lateinischen Namen stammen aus der späteren scholastischen Überlieferung. Die Nummerierung 1/3/2/+1 ist **USER-eigen**, nicht Aristoteles.

## Prüfhinweise (Muster, Widersprüche, Lücken)

**Muster (passt zusammen):** Die Nummerierung in B deckt sich mit der Reihenfolge aus Teil 1: WAS (1) → bewegt durch WODURCH (2) → angeleitet durch WIE (3). Also Stoff = WAS, Wirkursache = WODURCH (gleiches Fragewort), Form = WIE. Der Zweck (+1) steht außerhalb der Dreiheit.

**Widerspruch 1 — wo steht das Ziel?** In A ist „Ziel“ eins der drei Teile eines Tickets. In B ist der Zweck (= Ziel) das „+1“ *außerhalb* der drei. Beides gleichzeitig geht nicht: Entweder Ziel = WAS (dann fehlt der Stoff), oder Ziel = +1 (dann fehlt in A das WAS).

**Lücke 1 — Zuordnung nicht festgelegt:** Welcher Teil aus A ist WAS, WIE, WODURCH? Naheliegend nach Teil 1: Vorgabe leitet an = WIE, Umsetzung bewegt = WODURCH. Das ist eine Lesart, keine Festlegung des USERS.

**Lücke 2 — ZTI vs. ZTI-KERNEL:** Teil 1 nennt ZK+TK+IK den „ZTI-KERNEL“. In A heißt das Projekt nur „ZTI“, das Ticket „ZTI KERNEL“. Unterschied (z. B. Einzahl = Kernel, Mehrzahl = ZTI?) ist nicht definiert.

**Lücke 3 — Buchstaben:** Z/T/I sind IDENT/OPERATOR/INFO. Wie sie zu Ziel/Umsetzung/Vorgabe bzw. WAS/WODURCH/WIE gehören, ist offen.

**Lücke 4 — Ebenen:** „Ohne Größenordnungen zu vermischen“ ist gefordert, aber wie die Ebenen verbunden sind (besteht die Umsetzung eines Projekts aus Tickets?), ist nicht beschrieben.

---

# Eingabe 3 (2026-12-05) — Ebenen & 3+1

Status: USER-Verständnis, nicht gesichert. Hinweis: Die „fünf Ebenen“ waren in diesem Workspace vorher nirgends festgehalten (weder in `pck/` noch im Memory); sie gelten ab hier als neu eingeführt.

## Originaltext (wörtlich)

```
Erinnerst du dich an fünf Ebenen vom Kleinsten zum Größten –
META/NANO - MESO MAKRO MIKRO
5 Säulen ist die konkrete Zyklus Kette in jedem Kauf.
Pro Ursachenklasse laufen 5 Säulen je in jedem Durchgang. Jede Säule ist gleichzeitig eigener Bereich  der vollständig aus WAS+WIE+WODURCH pro Säule sein muss
xD

BEACHTE
KEINE 5, KEINE 4, KEINE 6 oder auch keine 3.
IMMER 3+1
BEDEUTET:
DU triffst auf die Begriffe: META NANO MESO MAKRO MIKRO. 5 Begriffe, 5 werden jetzt zu 3+1 in dem du nahmlich den aller größten und kleinsten Punkt zusammentuhst, der erst entsteht, wenn 3 Elemente vorhanden sind. BEDEUTET:
META NANO MESO MAKRO MIKRO wird =

MESO = 1
MAKRO = 2
MIKRO = 3
META/NANO = +1

WOBEI beim +1 Punkt nicht reduziert wird. Bedeutet der +1 Teil, ist wieder ein eigener 3+1 Block in sich.

Was mit 3+1 gemeint ist, ist das es immer 3 ELEMENTE sind, und erst wenn alle 3 zusammenspielen und/oder vorhanden sind, entsteht überhaupt erst+1.
```

## Kern (aus dem Text)

- Grundform ist **immer 3+1**: drei Elemente; erst wenn alle drei vorhanden sind bzw. zusammenspielen, entsteht das +1.
- Ebenen: MESO = 1, MAKRO = 2, MIKRO = 3, META/NANO = +1 (größter und kleinster Punkt zusammengelegt).
- Das +1 wird nicht verkleinert, sondern ist selbst wieder ein vollständiger 3+1-Block (= das Fraktale).

Einordnung: Mikro-, Meso- und Makroebene sind übliche Analyseebenen (z. B. Soziologie, Ökonomie). NANO und META als Ebenen sowie das Zusammenlegen zu „+1“ sind USER-eigen.

## Prüfhinweise

**Muster 1 — 3+1 löst Widerspruch 1 aus Eingabe 2 teilweise:** Der Zweck als „+1“ (Aristoteles-Teil) und das 3+1-Prinzip passen zusammen. Damit wäre das **Ziel = +1**. Dann fehlt beim Ticket (Ziel/Umsetzung/Vorgabe) aber weiterhin das dritte Element (WAS/Stoff) in der Dreiheit.

**Muster 2 — Kernel = +1:** Teil 1 sagt „erst wenn alles vollständig ist, entsteht der Kernel“. Das entspricht „erst wenn 3 vorhanden sind, entsteht +1“. Also ZK + TK + IK (3) → ZTI-KERNEL (+1). Lesart, nicht bestätigt.

**Widerspruch 2 — Reihenfolge der Größe:** „Vom Kleinsten zum Größten“ passt nicht zur Liste. Üblich ist Mikro < Meso < Makro; deine Zählung 1 = MESO, 2 = MAKRO, 3 = MIKRO folgt nicht der Größe. Nach welchem Prinzip ist sie geordnet?

**Widerspruch 3 — 5 Säulen vs. „keine 5“:** Oben laufen „5 Säulen“ pro Ursachenklasse, unten heißt es „keine 5, immer 3+1“. Unklar, ob die 5 Säulen dasselbe sind wie die 5 Begriffe (dann = 3+1) oder etwas anderes.

**Lücke 5 — Zuordnung Ebene ↔ WAS/WODURCH/WIE:** Gleiche Nummern legen nahe: MESO = WAS (1), MAKRO = WODURCH (2), MIKRO = WIE (3). Nicht festgelegt.

**Lücke 6 — Abbruch der Wiederholung:** Wenn jedes +1 wieder ein 3+1-Block ist: Was sind die drei Elemente im META/NANO-Block, und wo endet die Verschachtelung in der Praxis?

**Unklarer Begriff:** „Zyklus Kette in jedem **Kauf**“ — gemeint „Lauf“ (Durchgang)? Nicht geändert, nur markiert.

---

# Eingabe 4 (2026-12-05) — Beispiele & Verschachtelung

Status: USER-Verständnis, nicht gesichert.

## Originaltext A (wörtlich)

```
Beispiel:
3+ in HOCH/RUNTER=

1 = OBEN
2 = MITTE
3= UNTEN
+1= DAS GESAMTE FELD MIT ALLEN ZWISCHENPOSITIONEN VON OBEN BIS UNTEN

3+1 von Links nach Rechts
1 = START,  2= MID, 3=END, +1 = GESAMTER Durchlauf von START BIS END Und alle Übergänge.

3+1 als Größen
1 RIESIG
2 MITTEL
3 KLEIN
+1 = für mich hier die Bindung aus groß/klein, du kannst jede Interaktion bis auf Kernel/Hardware Ebene festsetzen, aber auch aufeinmal die gesamte Architektur aufgreifen, und erkennst im gesamten die mittleren Module,die im kleinsten Schritt entstehen

Als Kategorien:
1 MATERIALBESCHAFFUNG
2 OPERATIVE UMSETZUNG
3 STRATEGISCHE PLANUNG
+1 .... erkennst du das MUSTER?

genauso für Gewichte
Planung
Organisation

Eig für alles.

Du kannst

1
1{1,2,3+1},2{1,2,3+1},3{1,2,3+1},+1{1,2,3+1}
2
1{1,2,3+1},2{1,2,3+1},3{1,2,3+1},+1{1,2,3+1
3
1{1,2,3+1},2{1,2,3+1},3{1,2,3+1},+1{1,2,3+1
+1
1{1,2,3+1},2{1,2,3+1},3{1,2,3+1},+1{1,2,3+1
```

## Originaltext B (wörtlich)

```
Das wiederum auf 3+1 Tiefen pro
{1,2,3+1} Geteilt auf 3+1 Inhalte die pro Tiefe genau 3+1 Anforderungen sowie 3+1 Ergebnisse erzeugen xD

Du kannst ein prompt so bauen
Einen Output Header
Eigentlich jede Datei
Du kannst selbst Sätze danach bilden, du kannst Größen und tiefen setzen, Bereiche festmachen und identifizieren, Messwerte und Verfahren kalibrieren. Wirklich EVERYTHINK LUL
```

## Kern (aus dem Text)

- In allen Beispielen ist das +1 **kein vierter Punkt**, sondern das **ganze Feld zwischen 1 und 3 inklusive aller Übergänge** (Oben–Unten, Start–Ende, Groß–Klein).
- Jedes Element (1, 2, 3, +1) kann wieder in 1, 2, 3, +1 zerlegt werden, über 3+1 Tiefen.
- Pro Tiefe: 3+1 Inhalte, 3+1 Anforderungen, 3+1 Ergebnisse.
- Anwendung laut USER: Prompts, Output-Header, Dateien, Sätze, Größen/Tiefen, Bereiche, Messwerte und Verfahren.

## Prüfhinweise

**Muster 3 — Kategorien = Aristoteles-Zählung (Antwort auf „erkennst du das Muster?“):** Die Kategorien decken sich 1:1 mit deiner Ursachen-Zählung aus Eingabe 2: Materialbeschaffung = Stoff (1), operative Umsetzung = Wirkursache/WODURCH (2), strategische Planung = Form/WIE (3). Das +1 wäre demnach der **Zweck**, also wozu das Ganze beschafft, umgesetzt und geplant wird.

**Widerspruch 4 — zwei Bedeutungen von +1:** In den Raum-Beispielen ist +1 „das gesamte Feld“, beim Aristoteles-Teil und bei den Kategorien ist +1 „der Zweck“. Das kann zusammenpassen (der Zweck hält das Feld zusammen), ist aber nicht dasselbe. Was gilt?

**Widerspruch 5 — Größenreihenfolge:** Hier gilt 1 = RIESIG, 2 = MITTEL, 3 = KLEIN. Bei den Ebenen (Eingabe 3) ist aber MESO = 1 und MAKRO = 2. Nach der Größenlogik müsste MAKRO = 1 und MESO = 2 sein.

**Widerspruch 6 — wo stehen Groß und Klein?** Bei den Größen stehen das Größte und das Kleinste *in der Dreiheit* (1 und 3), das +1 ist ihre Bindung. Bei den Ebenen stehen das Größte und das Kleinste (META/NANO) *als +1 außerhalb*. Das sind zwei verschiedene Bauweisen.

**Lücke 7 — Anforderungen/Ergebnisse:** Sind „Anforderungen“ dasselbe wie „Vorgabe“ und „Ergebnisse“ dasselbe wie „Ziel“ beim Ticket (Eingabe 2)? Nicht festgelegt.

**Lücke 8 — Größe der Verschachtelung:** Jede Tiefe vervierfacht die Teile: 4 → 16 → 64 → 256 bei 4 Tiefen, pro Element. Ohne Regel, wann man *nicht* weiter zerlegt, kollidiert das mit der Grenze aus [PCK-user.json](PCK-user.json): „duldet keine Scheinarchitektur oder unbegründeten Overhead“.

**Lücke 9 — „für alles“ prüfbar machen:** Ein Modell, das auf alles passt, lässt sich schwer prüfen. Es braucht ein Kriterium, woran man erkennt, dass eine Zerlegung **falsch** oder **unvollständig** ist (z. B. die Vollständigkeitsbedingung aus Teil 1).

**Formfehler (nicht geändert):** In den Zeilen 2, 3 und +1 der Verschachtelung fehlt jeweils die schließende `}`.

---

# Eingabe 5 (2026-12-05) — Z·T·I, Reduktionsregel, Fehler-Schleife

Status: USER-Verständnis, nicht gesichert.

## Originaltext A (wörtlich)

```
Zustand
Trans
Infor
Integration
Interferenz

1 Zustand
2 Trans
3 Infor
+1 SYNC = Interferenz und Integration

1 WAS
2 WODURCH
3 WIE
+1 GRAMMATIK

1 LEGISLATIVE
2 EXEKUTIVE
3 JUDIKATIVE
+1 STAAT

1 IDENTIFIZIEREN
2 GENERIEREN
3 CHECKEN/INFORMIEREN
+1 INTEGRIEREN/PRÜFEN

ZK
TK
IK

ZTI-KERN

wichtig eigentlich immer wird bei 3 das +1 vergessen, genauso ist es bei 4er... dann ist es nicht 3+1 sondern 4. Da ist nicht klar, das 3 GEBUNDEN aus 1 sind, und es wird wieder auf 4 Projeeziert.
Bei 5er ist es meistens so,  das die letzen 2 aus 5 den +1 Teil ergeben. Wobei hier immer eigentlich dort diese 2/5 nicht REDUZIERT WERDEN
Sondern z.b
5er wäre

ZUSTAND
TRANS
INFOR
INTEGRATION
INTERFERENZ

hier sind die beiden letzten also INTEGRATION UND INTERFERENZ schon beide, ein Zusammenspiel aus Z T I, weil INTEGRATION ist das Zusammenspiel aus Zustand Trans inform selber. Genauso für INTEGRATION.

Damits Ned zu viel ist, halten wir das einfach in den wir INTEGRATION UND INTERFERENZ einfach zusammen und legen und daraus einen +1 statt 2.
Verstehst du, somit machst du aber auch alles wo du erkennst:
Hier ist 1,2,3 aber kein +1
Bei 3er = meistens +1 vergessen.
Bei 4er = 3 sind keine gebundene Elemente, der 4 Layer ist meistens der +1 Layer, der aber erst fest wird, wenn man den 4 Layer, also +1 wieder als 3+1 sieht.
Bei 5er = meistens sind die letzen zwei schon zu viel und es reicht daraus eine 3+1 zu machen.
Genauso bei 6,7 wird's dann 2x 3+1 verstehst xD

Wobei 3+1 nur eine optionale Reihenfolge ist, es kann auch 2-3-1+1 oder 3-1-2+1 oder 2-3-1+1 egal Hauptsache 3 gebunden aus +1 ob ABC oder CBA oder BCA egal Hauptsache es ergibt D
```

## Originaltext B (wörtlich, Herkunft: vom USER eingefügt, Quelle nicht angegeben)

```
Der entscheidende Klick folgt um 22:27 Uhr mit dem Fehler als Treiber von Kernalgorithmen  verdichtet zur Schleife Fehler → Erkenntnis → Verbesserung → Reboot (und später in deinem System als Interferenz / SHADOW / Gate 0 geschärft). Genau diese Abweichung zwingt zur Korrektur, statt Fehler still durchzulaufen.
```

Quellenprüfung B: „SHADOW“, „Gate 0“ und „22:27“ kommen im Workspace außerhalb von `grindoff-archiv/` nicht vor (Suche am 2026-12-05). Das Archiv wurde gemäß LOCK_CONTRACT **nicht** durchsucht. B ist damit derzeit unbelegt.

## Kern (aus dem Text)

- **Z·T·I = Zustand · Trans · Infor**, +1 = **SYNC** (Integration + Interferenz zusammengelegt).
- **Reduktionsregel** (laut USER „meistens“): 3er → +1 fehlt; 4er → das 4. ist meist das +1; 5er → die letzten zwei ergeben zusammen das +1; 6/7 → zwei 3+1-Blöcke.
- **Reihenfolge ist frei:** ABC, CBA, BCA – entscheidend ist nur, dass die drei gebunden das D (+1) ergeben.
- **Fehler-Schleife (B):** Fehler → Erkenntnis → Verbesserung → Reboot.

## Prüfhinweise

**Muster 4 — Lücke 3 geschlossen:** Z/T/I sind jetzt erklärt: Zustand ≈ IDENT (Identifizieren), Trans ≈ OPERATOR (Generieren), Infor ≈ INFO (Checken/Informieren). Die Reihen „Ident/Operator/Info“ und „Identifizieren/Generieren/Checken“ passen dazu.

**Muster 5 — Freie Reihenfolge löst Widerspruch 2 und 5:** Wenn die Reihenfolge egal ist, sind 1/2/3 nur **Etiketten, keine Rangfolge oder Größe**. Dann ist MESO = 1 und RIESIG = 1 kein Widerspruch mehr. Achtung: Teil 1 hat aber eine **Richtung** (WAS wird *durch* WODURCH bewegt, *angeleitet* durch WIE) – die Bindung bleibt gerichtet, nur die Zählung ist frei.

**Muster 6 — GRAMMATIK passt zu Teil 1:** Teil 1 verlangt WAS + WIE + WODURCH „im selben Satz“. Die Regel, die einen Satz bildet, ist Grammatik – das ist stimmig.

**Faktenkorrektur — Staat:** Die drei Gewalten (Montesquieu, *Vom Geist der Gesetze*, 1748) teilen die **Staatsgewalt**, nicht den Staat. Art. 20 Abs. 2 GG: „Alle Staatsgewalt geht vom Volke aus … durch besondere Organe der Gesetzgebung, der vollziehenden Gewalt und der Rechtsprechung ausgeübt.“ Der Staat besteht nach der Drei-Elemente-Lehre (Georg Jellinek) aus Staatsgebiet, Staatsvolk und Staatsgewalt. Genauer wäre also: +1 = **Staatsgewalt**.

**Widerspruch 7 — +1 hat inzwischen viele Namen:** Kernel, Zweck, ganzes Feld, Grammatik, Staat(sgewalt), SYNC, Integrieren/Prüfen. Ist das immer *dieselbe Rolle* (das Bindende) mit wechselndem Inhalt, oder sind es verschiedene Dinge?

**Widerspruch 8 — Prüfen doppelt:** „CHECKEN“ (3) und „PRÜFEN“ (+1) bedeuten im Deutschen fast dasselbe. Der Unterschied zwischen beiden ist nicht definiert.

**Widerspruch 9 — wo steht der Fehler?** In B ist der Fehler das **erste** Glied der Schleife (Fehler → Erkenntnis → Verbesserung → Reboot = 3+1 mit Reboot als +1). In A steckt die Interferenz (laut B = Fehler) im **+1** (SYNC). Ist der Fehler Auslöser (1) oder Teil des Bindenden (+1)?

**Tippfehler-Verdacht:** „Genauso für INTEGRATION“ – gemeint vermutlich INTERFERENZ. Nicht geändert.

**Lücke 10 — 6er/7er geht rechnerisch nicht glatt auf:** 2 × (3+1) = 8 Elemente. Bei 6 fehlen zwei +1, bei 7 fehlt eins. Wie wird gezählt?

**Lücke 11 — Gefahr des Hineinpressens:** Jede Liste lässt sich irgendwie zu 3+1 umgruppieren. Die Regel ist laut USER „meistens“, nicht immer. Prüfkriterium nötig: Ein +1 zählt nur, wenn die drei **tatsächlich** daran gebunden sind (Vollständigkeitsbedingung aus Teil 1) – sonst ist es Scheinarchitektur.

---

# Vorhaben (Idee, noch nicht begonnen) — ZTI am bestehenden Code prüfen

Stand 2026-12-05. Die offenen Widersprüche sollen sich schrittweise beim Durchgehen vorhandener Code-Dateien klären. Ziel: ableiten, was davon für **LYKOS-OS** anwendbar bzw. übertragbar ist.

## Material (laut USER, liegt außerhalb von `werkstatt`, noch nicht gelesen)

- Eine einzige, sehr lange Einstiegsdatei `Main.go`
- Referenz-JSONs für die fünf Säulen: `S1-zustand.json` bis `S5-interferenz.json`
- Prüffälle: `plan-faelle.json`, `00-lauf.json`
- Ordner `ref/beweis/` mit atomaren Nachweis-Artefakten: `01-read_file-ztis.json` bis `06-kern_4.json`

## Vorgehen (WENN / DANN, Stück für Stück)

1. WENN der Pfad vom USER genannt ist, DANN zuerst `S1-zustand.json` plus **ein** Prüffall lesen, nicht die ganze `Main.go`.
2. WENN eine Datei gelesen ist, DANN festhalten: was tatsächlich drinsteht, was für LYKOS-OS übertragbar ist und wo es dem Modell widerspricht.
3. WENN das Stück verstanden ist, DANN erst den passenden Abschnitt aus `Main.go` lesen.
4. Erste Prüffrage: Setzt der Code die Regel „5er → 3+1“ (Integration + Interferenz = SYNC) wirklich so um, oder bleiben es fünf eigenständige Säulen?

## Offen

- Genauer Pfad zum Ordner (wird nicht selbst gesucht).
