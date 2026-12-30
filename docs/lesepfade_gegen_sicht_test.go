package docs_test

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// Die zweite Hälfte von Raster-Frage 13: die Lesepfade gegen die Sicht `schueler`.
//
// `schueler` ist seit Migration 124 eine Sicht auf `leser` mit `WHERE art = 'schueler'`.
// schreibpfade_gegen_sicht_test.go führt die Schreibpfade. Ein Lesepfad, der die Sicht nimmt,
// wo er `leser` meint, scheitert nicht, er findet beim Kollegium nur nichts: Steht eine
// Vormerkung für einen Kollegen, fände die Abfrage, die bei der Rückgabe den Nächsten bedient,
// keinen Kandidaten.
//
// Zwei Listen, und der Unterschied ist die Aussage dieser Datei:
//
//   - lesepfadeGeprueft: Für diese Dateien ist belegt, dass die Filterung auf Schüler das
//     Gewollte ist. Die Begründung steht daneben.
//   - lesepfadeUngeprueft: Diese Dateien hat noch niemand daraufhin gelesen. Die Liste sagt
//     nicht „in Ordnung", sie sagt „offen", und sie darf nur schrumpfen. Wer eine Datei
//     prüft, trägt sie mit Begründung nach oben um oder stellt den Pfad auf `leser` um.
//
// Eine Datei, die in keiner Liste steht und gegen die Sicht liest, ist rot: Ein neuer
// Lesepfad ist eine Frage, und sie wird beim Schreiben beantwortet, nicht später.
//
// Blindheit: Gesucht wird das Textmuster `FROM|JOIN schueler` je Datei mit Zählstand. Nicht
// gesehen werden SQL, das aus Variablen zusammengesetzt wird, ein Komma-Join
// (`FROM a, schueler`), der Name in Anführungszeichen und Lesepfade über andere Sichten.
// Und die Ratsche zählt nur: Ob eine Begründung in lesepfadeGeprueft stimmt, liest ein
// Mensch, am besten an einem PG-Test, der den Pfad mit einer Lehrkraft nachstellt.
var lesepfadeGeprueft = map[string]struct {
	anzahl int
	grund  string
}{
	"internal/repository/lusd_import.go":        {2, "LUSD-Abgleich sucht über lusd_id — die LUSD kennt nur Schüler"},
	"internal/repository/schuljahreswechsel.go": {2, "Versetzung zum Schuljahresende und die Klassen, die sie nicht versetzt — betrifft ausschließlich Klassen, also Schüler"},
	"internal/repository/nachtlauf.go":          {3, "Nachtläufe: Fotos und Kennungen der anonymisierten Schüler, löschreife Abgänger; das Kollegium hat keine Abgangslogik und wird nicht anonymisiert"},
	// Theke, Mahnwesen und Bescheide.
	"internal/repository/ausleihe_schranken.go":      {1, "Abholfach-Prüfung vor einer Ausleihe liest Vormerkungen, und die gibt es nur für Schüler (Tür: VormerkungsAbfragen.LegeAn, TestVormerkungLegeAn_NurFuerSchueler)"},
	"internal/repository/vormerkung_theke.go":        {1, "Warteschlange bei der Rückgabe — Vormerkungen gibt es nur für Schüler (Tür: VormerkungsAbfragen.LegeAn)"},
	"internal/repository/vormerkung_im_regal.go":     {3, "Für wen ein Buch aus dem Regal zurückzulegen ist — Vormerkungen gibt es nur für Schüler (Tür: VormerkungsAbfragen.LegeAn)"},
	"internal/repository/vormerkung.go":              {2, "LegeAn prüft gegen die Sicht, DASS es ein Schüler ist; die Liste zeigt deshalb nur Schüler oder Vormerkungen ohne Person"},
	"internal/repository/leser_akte.go":              {1, "Wartet ein anderer Schüler auf das Buch? — Vormerkungen gibt es nur für Schüler (Tür: VormerkungsAbfragen.LegeAn)"},
	"internal/repository/schuelerkonto.go":           {2, "Das Schülerkonto im Katalog gibt es nur für Schüler; das Kollegium sieht seine Ausleihen in „Mein Portal“"},
	"internal/repository/vormerkung_nachruecken.go":  {3, "Nachrücken im Abholfach, die Frage, ob jemand wartet, und der Name des Nachrückers — Vormerkungen gibt es nur für Schüler (Tür: VormerkungsAbfragen.LegeAn)"},
	"internal/repository/ausleihe_frist.go":          {1, "Massen-Verlängerung der Lernmittel einer KLASSE; ein Kollege leiht auf Dauer (ist_handapparat) und soll keine Klassenfrist bekommen"},
	"internal/repository/mahnwesen_ueberfaellige.go": {1, "Gemahnt werden Schüler, nicht das Kollegium (Entscheidung zum Lehrer-Anliegen, Kommentar an der Abfrage)"},
	"internal/repository/mahnbriefe.go":              {2, "Das Blatt folgt der Auswahl der Mahnliste (Schüler, nicht das Kollegium), und ErhoeheMahnstufe zählt, was auf dem Blatt steht"},
	"internal/repository/bescheid.go":                {3, "Bescheide hängen an Forderungen, und ein Kollege bekommt keine (Tür: schaden_melden.go, ohneForderung)"},
	"internal/repository/bescheid_vorschlag.go":      {1, "Empfänger eines Bescheids — Bescheide hängen an Forderungen, und ein Kollege bekommt keine (Tür: schaden_melden.go, ohneForderung)"},
	"internal/repository/bescheid_ausstehend.go":     {1, "Offene Forderungen ohne Bescheid — ein Kollege bekommt keine Forderung (Tür: schaden_melden.go)"},
	// Leserakte und Druck.
	"internal/repository/leser_liste.go":   {1, "Liste der Klassen — Klassen haben nur Schüler"},
	"internal/repository/leser_anlegen.go": {1, "Dublette über Name UND Geburtsdatum gibt es nur bei Schülern; für alle Leser prüft direkt danach IstLeserNamensdubletteVorhanden gegen die Tabelle"},
	"internal/repository/schadensbrief.go": {1, "Anschrift der Ersatzforderung — ein Kollege bekommt keine Forderung (Tür: schaden_melden.go)"},
	// Die übrigen Stellen.
	"internal/repository/leser_pruefungen.go":        {1, "Vorprüfung der LUSD-ID: chk_leser_lusd_anonymisierung_nur_schueler erzwingt lusd_id IS NULL für jeden Nicht-Schüler — Sicht und Tabelle liefern hier dasselbe"},
	"internal/altsoftware/leere_datenbank.go":        {1, "Prüfung vor der Übernahme: Schüler halten sie an, weil sie doppelt entstünden; die Leserzeilen der Konten nicht, mit einem Konto beginnt jede Anlage"},
	"internal/altsoftware/schreiber.go":              {1, "Zielbestand-Probe zählt die altsoftware:-Herkunft, die nur schreibeSchueler setzt; Kollegen aus der bisherigen Bibliothekssoftware werden Konten (benutzer)"},
	"internal/repository/klassensaetze.go":           {2, "Klassengruppen der Inventur — Klassen haben nur Schüler"},
	"internal/repository/betriebszustand.go":         {3, "Demo-Zähler (scripts/seed_demo.sql legt nur Schüler an, Präfix DEMO-S-), Klassenliste und Wächter Ehemalige (Karenz und Anonymisierung gibt es nur bei Schülern; ein markierter Kollege bleibt, bis ihn jemand löscht)"},
	"internal/repository/lmf_plan.go":                {1, "Klassen im LMF-Plan — Klassen haben nur Schüler"},
	"internal/repository/lmf_termine.go":             {2, "Fristübernahme je KLASSE und für Schulbücher aus dem Büchertausch; ein Kollege leiht auf Dauer und läuft nie durch die Schulbuchfrist (ausleih_vorgang.go, istSchueler; wie internal/repository/ausleihe_frist.go)"},
	"internal/repository/lusd_bestand.go":            {1, "LUSD-Abgleich kennt nur Schüler; die Abfrage sagt es zusätzlich mit art = 'schueler'"},
	"internal/repository/titel_loeschen_wartende.go": {1, "Namen zu Vormerkungen — Vormerkungen gibt es nur für Schüler (Tür: VormerkungsAbfragen.LegeAn)"},
	"internal/repository/abgaenger_liste.go":         {2, "Abgänger-Liste und -Detail; das Kollegium hat keine Abgangslogik"},
	// Auflagen eines Buchs.
	"internal/repository/auflagen_klasse.go": {2, "Hinweis an der Theke zu gemischten Auflagen in einer KLASSE — Klassen haben nur Schüler; dieselbe Klassendefinition wie internal/repository/klassensaetze.go, und der Aufruf steht nur hinter istSchueler()"},
	"internal/repository/buch_in_klasse.go":  {2, "Hinweis an der Theke, wenn sonst niemand in der KLASSE das Buch hat — Klassen haben nur Schüler; dieselbe Klassendefinition wie internal/repository/klassensaetze.go, und der Aufruf steht nur hinter istSchueler()"},
	"internal/repository/bestellbedarf.go":   {1, "Bestellbedarf nach Jahrgängen — Schulbücher nach Jahrgang bekommen Kinder; eine Lehrkraft mit Schulbuch zählt nicht mit, belegt in internal/repository/bestellbedarf_schuelerzahl_pg_test.go"},
	// Prüfhilfe der Tests, kein Lesepfad des Programms.
	"internal/testdaten/leser.go": {1, "LadeSchuelerStatus lädt den Stand eines Schülers für die Tests zu LUSD-Abgleich und Versetzung — beide kennen nur Schüler"},
}

// lesepfadeUngeprueft ist leer und darf nur schrumpfen: Eine neue Datei gehört nach oben, mit
// Begründung, nicht hierher.
var lesepfadeUngeprueft = map[string]int{}

var musterLesepfad = regexp.MustCompile(`(?i)\b(FROM|JOIN)\s+schueler\b`)

func TestLesepfadeGegenDieSicht_NeueZeileIstEineFrage(t *testing.T) {
	gefunden := map[string]int{}
	wurzel := ".."
	err := filepath.Walk(wurzel, func(pfad string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if name := info.Name(); name == "node_modules" || name == ".git" || name == "frontend" || name == "tmp" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(pfad, ".go") || strings.HasSuffix(pfad, "_test.go") {
			return nil
		}
		roh, err := os.ReadFile(pfad) //nolint:gosec // Repo-eigene Quellen
		if err != nil {
			return err
		}
		// Kommentare zuerst entfernen: Ein Satz wie „liest FROM schueler" in einem Kommentar
		// zählte sonst mit. `schueler_fotos` ist eine eigene Tabelle — die Wortgrenze trennt.
		quelle := musterZeilenKomm.ReplaceAllString(string(roh), "")
		if n := len(musterLesepfad.FindAllString(quelle, -1)); n > 0 {
			rel := strings.TrimPrefix(filepath.ToSlash(strings.TrimPrefix(pfad, wurzel)), "/")
			gefunden[rel] = n
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Baum lesen: %v", err)
	}
	// Nicht-leer-Garantie: Greift das Muster ins Leere, wäre alles Folgende still grün.
	if len(gefunden) < 10 {
		t.Fatalf("nur %d Dateien mit Lesepfaden gegen die Sicht erkannt — das Muster greift vermutlich nicht mehr", len(gefunden))
	}

	var dateien []string
	for datei := range gefunden {
		dateien = append(dateien, datei)
	}
	sort.Strings(dateien)

	for _, datei := range dateien {
		ist := gefunden[datei]
		geprueft, istGeprueft := lesepfadeGeprueft[datei]
		offen, istOffen := lesepfadeUngeprueft[datei]
		switch {
		case istGeprueft && istOffen:
			t.Errorf("%s steht in BEIDEN Listen — geprüft oder ungeprüft, nicht beides.", datei)
		case istGeprueft && ist != geprueft.anzahl:
			t.Errorf("%s liest %d-mal gegen die Sicht `schueler`, geprüft sind %d (%s).\n"+
				"→ Gilt die Begründung auch für die neue Stelle? Dann die Zahl nachziehen — sonst gegen `leser` lesen.",
				datei, ist, geprueft.anzahl, geprueft.grund)
		case istOffen && ist > offen:
			t.Errorf("%s liest %d-mal gegen die Sicht `schueler`, im ungeprüften Bestand stehen %d — die Liste darf nur schrumpfen.\n"+
				"→ Die neue Stelle prüfen: Sollen Lehrkräfte hier wirklich unsichtbar sein? Sonst gegen `leser` lesen.",
				datei, ist, offen)
		case istOffen && ist < offen:
			t.Errorf("%s liest nur noch %d-mal gegen die Sicht, der Eintrag sagt %d — die Zahl nachziehen.", datei, ist, offen)
		case !istGeprueft && !istOffen:
			t.Errorf("%s liest %d-mal gegen die Sicht `schueler` und steht in keiner Liste.\n"+
				"→ `schueler` ist eine SICHT mit WHERE art = 'schueler': Lehrkräfte findet sie nicht. Ist das hier gewollt, "+
				"mit Begründung in lesepfadeGeprueft eintragen — sonst gegen `leser` lesen.", datei, ist)
		}
	}
	for datei := range lesepfadeGeprueft {
		if gefunden[datei] == 0 {
			t.Errorf("lesepfadeGeprueft führt %s, die Datei liest aber nicht mehr gegen die Sicht — austragen.", datei)
		}
	}
	for datei := range lesepfadeUngeprueft {
		if gefunden[datei] == 0 {
			t.Errorf("lesepfadeUngeprueft führt %s, die Datei liest aber nicht mehr gegen die Sicht — austragen.", datei)
		}
	}
}
