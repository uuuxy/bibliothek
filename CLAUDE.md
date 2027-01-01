# Arbeitsregeln für dieses Projekt

Zwei Regeln werden hier immer wieder verletzt und stehen deshalb zuerst: **Oberfläche wird
nachgelesen, nicht geraten** — und **erst nachsehen, was es schon gibt, statt neu zu bauen**.
Hooks in `.claude/settings.json` erinnern daran: bei jeder Änderung an `frontend/src/**.svelte`
und `**.css` an beide, bei jeder Nachricht des Nutzers an die zweite.

---

## 1. Oberfläche: Material 3, nachgelesen statt geraten

Das Designziel ist der echte Material-3-Look (Google). Oberste Anforderung ist Konsistenz,
nicht der Einzelfall.

**Maßstab ist ein einheitliches Programm; Google ist die Quelle für das Wie, auch für den
Bestand.** Was Google regelt (Material 3, sonst Googles eigene Apps), gilt für jede Stelle des
Programms, nicht nur für die gerade geänderte. Eine Abweichung braucht den Beleg, dass Google
schweigt, oder eine getroffene Entscheidung, die mit Grund in `docs/sweeps.md` steht
(„Abweichung mit Grund“); sie gilt vor Google. Eine Wahl beim Bauen ersetzt beides nicht.
Sichtbares, das funktioniert, ändert sich nur auf ausdrücklichen Auftrag, vorher mit Bildern.
Welche Google-Seite gegen den ganzen Code gehalten ist, steht in `docs/sweeps.md` (Abdeckung der
Google-Seiten); eine Seite, die dort fehlt oder offen steht, ist ungeprüft. Prüfrunden laufen
entlang dieser Liste, legen ihre Funde vor und bauen nichts ohne Auftrag.

**Vor jeder Oberflächen-Änderung die zuständige M3-Seite lesen** — auch vor einer einzelnen
Zeile Hinweistext. Nicht aus dem Gedächtnis entscheiden: Eine Einschätzung „aus dem Kopf" lag
hier schon nachweislich falsch.

- `m3.material.io` ist eine Angular-App; `WebFetch`/`curl` liefern nur den Titel.
  Lesbar über `https://r.jina.ai/https://m3.material.io/…` (Komponenten-Guidelines und -Specs).
- Ersatzquellen, wenn eine Seite leer bleibt: `material-web.dev`, Googles
  `material-components-android` → `docs/components/*.md`.
- M3 hat **keine** Data-Table-Komponente; dafür gelten die Listen-Regeln.
- Was aus der Quelle folgt, gehört mit Zitat in die Commit-Nachricht — nicht „wirkt M3-konform".

**Was in diesem Projekt bereits festgelegt ist:**

| Sache        | Regel                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   |
| ------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Farben       | Nur Rollen aus `frontend/src/styles/rollen.css`: `bg-surface`, `text-on-surface`, `text-on-surface-variant`, `border-outline-variant` … **Keine** Paletten-Klassen (`slate`, `blue`, `emerald` …), kein `white`/`black`. Gate: `frontend/src/lib/frontend-hygiene-farben.test.js`.                                                                                                                                                                                                      |
| Typo         | Skala in `frontend/src/styles/theme-mass.css`: `text-xs` = body-small, `text-sm` = body-medium, `text-base` = body-large, `text-lg` = title-large, `text-xl` = headline-small. Gewicht 500 nur über eine Rolle nach der Aufgabe: Überschrift `text-title-medium`/`text-title-small`, Knopf und Chip `text-label-large`/`-medium`/`-small`, betonter Inhalt `text-body-large-emphasized`/`-medium-`/`-small-`; kein `font-semibold` unter 22 px. Eine Rolle, die dort fehlt, wäre stumm. |
| Fließtext    | Body-Rollen. Label-Rollen nur für Text INNERHALB eines Bauteils und für Bildunterschriften.                                                                                                                                                                                                                                                                                                                                                                                             |
| Hinweiszeile | Ein Satz unter der Überschrift: `text-sm text-on-surface-variant`; der Rest steht in der Hilfe, der Text eines Dialogs zählt nicht.                                                                                                                                                                                                                                                                                                                                                     |
| Maße         | Bedienhöhe 36 px, Trefferfläche 48 px. Gates: `control-hoehen`, `icon-trefferflaechen`.                                                                                                                                                                                                                                                                                                                                                                                                 |
| Knöpfe       | Gefüllt höchstens einmal je Bereich: die abschließende Aktion (Speichern, Bestellung auslösen). Tonal die Hauptaktion einer Listenzeile und jede Hauptaktion eines Bereichs, die nicht abschließt; in einer Werkzeugzeile trägt nur eine Aktion Gewicht. Umrandet oder als Text bleiben Werkzeuge (Drucken, PDF, Aktualisieren, Mehr laden), Abbrechen und ein Knopf, der allein steht (M3 Buttons, Toolbars). Gate: `frontend-hygiene-zeilenknoepfe`.                                  |
| Dateigröße   | 200 Zeilen je Frontend-Datei (Ratsche `frontend-hygiene-dateigroesse.test.js`), 400 je Go-Datei ohne Tests (`pruefung/dateigroesse_ratsche_test.go`); geteilt wird nach Thema.                                                                                                                                                                                                                                                                                                          |

---

## 2. Erst nachsehen, was es schon gibt

Vor jedem neuen Bauteil, Helfer, Endpunkt oder Feld: **suchen, ob es das schon gibt.** Zwei
Wege zum selben Zustand sind die teuerste Bugklasse dieses Projekts — der zweite Weg kennt die
Regel des ersten nicht.

```bash
ls frontend/src/lib/components/ui/                 # die gemeinsamen Bauteile
grep -rn "<Stichwort>" frontend/src --include="*.svelte"
grep -rn "<Funktionsname>" --include="*.go" .      # Schreibpfade und Türen
./scripts/api_inventar.sh                          # alle Routen, beide Richtungen
```

**Die gemeinsamen Bauteile** (`frontend/src/lib/components/ui/`): AbholfachDialog · Abschnitt · AuswahlLeiste ·
BestaetigungsDialog · BuchCover · BuchZeile · Button · ChipAngebote · ChipFeld · CoverVorschau · Datumsfeld · Dialog · EingabeChip · EingabeDialog · Feld · FilterChips · Icon · Kaestchen ·
Kalender · KalenderKopf · KalenderListe · KlassenVersandDialog · LadeFehler · Ladekreis · Menue · MenueVorschau · NummerKopieren · Pflichthinweis · Radio · Reiter ·
Segmente · Seitenblatt · Select · SelectListe · StatusChip · SuchZustand · Suchfeld · Suchpille · Switch ·
Tabelle · TabelleSortierKopf · VorschlagFeld · Wasserzeichen · Zaehlerpille · ZeilenBild.

- Eine vorhandene Tür erweitern statt eine zweite anzulegen: Ein Zustand hat einen Schreibpfad.
- Wiederholtes Markup: `{#snippet}`/`{@render}` innerhalb einer Datei, ein Bauteil in `ui/` über
  Dateien hinweg (ARCHITEKTUR.md 5.3).
- Ein neues Bauteil braucht in der Commit-Nachricht die Begründung, warum keins der
  vorhandenen passt.
- Gilt genauso für Endpunkte: Erst `docs/api_inventar.md` lesen.
- Nur bauen, was die Aufgabe verlangt: keine zusätzlichen Funktionen, Abstraktionen oder Helfer.
- Was unklar ist: erst im Repository nachlesen, dann fragen — nicht annehmen.

---

## 3. Wie geprüft wird

- Nach jeder Änderung an `.svelte`/`.js`: `npx svelte-check` (0 Fehler, 0 Warnungen) und
  `npx vitest run` im Ordner `frontend`.
- Go: `go test ./...` mit `TEST_DATABASE_URL`; `libpq`-18 im PATH **voranstellen**
  (`export PATH="/opt/homebrew/opt/libpq/bin:$PATH"`).
- Ein neues Gate zählt erst, wenn es einmal **rot** gesehen wurde — am Rückbau der Sache,
  die es schützen soll.
- Die Suite nie in eine Pipe schicken (zsh liefert `PIPESTATUS` leer); Exit-Code positiv erfassen.
- Läufe, die länger als ein paar Sekunden dauern (Go-Tests, `vitest`, `svelte-check`, Builds),
  laufen im Hintergrund. Die Ausgabe geht per Umleitung (`> datei 2>&1`) in den Scratchpad;
  gelesen werden nur die Fehlerstellen.

---

## 4. Offene Arbeit und Sprache

- Alles Offene steht **nur** in `docs/OFFEN.md`: oben der Fahrplan mit Kästchen, darunter die
  Einzelheiten. Im Fahrplan wird abgehakt, in den Einzelheiten gelöscht — die Geschichte steht
  in der Commit-Nachricht. Dort steht nur Arbeit, die einer von uns beiden tun kann; Fragen an
  Dritte und das Warten auf ihre Antworten nicht.
- Was beim Arbeiten für die Pflege zählt — eine Entscheidung, eine Falle, ein Handgriff —,
  kommt mit dem Commit, der es hervorbringt, ins passende Dokument; welches, nennt
  `docs/PFLEGEKONZEPT.md` 7.2. Eine Notiz außerhalb des Repositorys ersetzt das nicht.
- Dokumente nennen die Sache, nicht den Absender: keine Personennamen, keine prüfende Stelle.
- Dokumente nennen, was gilt; die Vorgeschichte steht in der Commit-Nachricht. Ein Datum nur bei
  einer Entscheidung, einer Quelle, einer Frist oder einer Messung, deren Gültigkeit es begrenzt
  (`docs/vorgeschichte_ratsche_test.go` lässt die Zeilen mit Datum je Dokument nur sinken).
- Sachlich schreiben: Aussage, Beleg, nächster Schritt. Keine Werbesprache, keine Bewertungen.
- Commit-Nachrichten auf Deutsch, ohne Werkzeug-Hinweis.
- Kommentare im Code: ein bis zwei Sätze, warum der Code so ist. Kein Datum, keine
  Vorgeschichte („bis zum … war …"), keine Wörter in Großbuchstaben zur Betonung — die
  Geschichte steht in der Commit-Nachricht.
- Namen, Sichtbarkeit und Kommentare im Go-Code folgen `docs/STIL.md` (Googles Regelwerk für
  Go): Fachwörter deutsch und je Sache ein Wort, Verben aus der Liste dort, Kürzel durchgehend
  groß, öffentlich nur, was ein anderes Paket braucht. `stil_ratsche_test.go` meldet jeden neuen
  Fund, in Tests an Namen und Dateinamen. Tests prüfen mit dem Paket `testing`, Vergleiche mit
  `==` oder `cmp` (`docs/STIL.md` 10); testify und `reflect.DeepEqual` sperrt der Linter.

---

## 5. Sparsam arbeiten

- Große Dokumente (`docs/ARCHITEKTUR.md`, `FACHKONZEPT.md`, `HANDBUCH.md` …) nur abschnittsweise
  lesen: erst `grep -n '^#'`, dann den Abschnitt. M3-Seiten einmal in den Scratchpad laden und
  darin suchen.
- Massenabfragen über ein Skript statt vieler Einzelaufrufe; Zwischenergebnisse im Scratchpad.
- Ergebnisse von Subagenten mit Stichproben prüfen.
- Keine Ankündigung vor Tool-Aufrufen, keine Füllsätze, nicht wiederholen, was die Tool-Ausgabe
  schon zeigt.
- Änderungen mit Edit und dem kleinsten eindeutigen `old_string`; Write nur für neue Dateien;
  keine Skripte, die ganze Blöcke neu senden.
- Zwischenstand: ein Satz. Abschlussbericht als kurze Liste: Ergebnisse, Abweichungen und
  eigene Entscheidungen, nötige Handgriffe des Nutzers, Offenes.
- Ausführlich bleiben: Erklärungen, wenn nach Warum oder Wie gefragt wird; Befunde und Risiken.
