# Fix: fenster-knoepfe

**Fehler:** Fenster in der Oberfläche haben kein − / + (einklappen) und kein × (schließen).
**Befehl (Repo-Root):** `.\fixes\fenster-knoepfe\fix.ps1` · nur prüfen: `-NurPruefen` · anderes Projekt: `-Projekt ..\anderes-repo`

**Was passiert:** Web-Ordner finden (`//go:embed`, sonst web/frontend/public/static) → gibt es Fenster (`.win`)
und fehlen die Knöpfe? → `fenster-knoepfe.js` hineinkopieren, in `index.html` vor `</body>` einbinden
(Sicherung `index.html.vor-fix-<Zeit>`). Bei Go: danach neu bauen.

**Selbsttest:** `selbsttest.html` im Browser öffnen → 10 Zeilen OK = Baustein funktioniert.
Andere Fenster-Klassen: im Script-Tag `data-fenster=".win, .panel"`.
