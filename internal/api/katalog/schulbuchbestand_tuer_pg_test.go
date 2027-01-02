package katalog_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/pdftest"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/routertest"
	"bibliothek/internal/testdaten"
)

// GET /api/bestand/schulbuecher und /pdf über den Router: Im Bestand stehen nur Schulbücher, die da sind,
// unter den Aussonderungen nur Schulbücher seit dem Beginn des Halbjahres, auch die gelöschten. Bildschirm
// und Blatt nennen dieselben Zahlen.
func TestSchulbuchbestand_BestandUndAussonderungenUeberDieTueren(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	_, rufe := routertest.MitAufruf(t, pool)
	ctx := t.Context()
	fuehreAus := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
	fuehreAus(`INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES ('SBTEST-MA', 'Mathematik') ON CONFLICT DO NOTHING`)

	mathe := testdaten.LegeLernmittelAn(t, pool, "Mathebuch 7")
	fuehreAus(`UPDATE buecher_titel SET subject = 'Mathematik', isbn = '9783060000028', jahrgang_von = 7, jahrgang_bis = 7 WHERE id = $1`, mathe)
	bestellt := testdaten.LegeLernmittelAn(t, pool, "Nur bestellt")
	testdaten.LegeExemplarImZulaufAn(t, pool, bestellt, "SB-ZULAUF")
	buecherei := testdaten.LegeTitelMitSignaturAn(t, pool, "Gregs Tagebuch", "Jug Gre")
	testdaten.LegeExemplarAn(t, pool, buecherei, "SB-GREG", true, "")

	verliehen := testdaten.LegeExemplarAn(t, pool, mathe, "SB-VERLIEHEN", true, "")
	testdaten.LegeAusleiheVorZweiTagenAn(t, pool, verliehen, testdaten.LegeSchuelerAn(t, pool, "SB-S1", "Mia", "07A"))
	testdaten.LegeExemplarAn(t, pool, mathe, "SB-FREI", true, "")
	testdaten.LegeExemplarAn(t, pool, mathe, "SB-GESPERRT", false, "")

	jetzt := schulzeit.Jetzt()
	seit := schulzeit.NachweisBeginn(jetzt)
	abgang := func(titelID, barcode string, wann time.Time) {
		t.Helper()
		id := testdaten.LegeExemplarAn(t, pool, titelID, barcode, true, "")
		fuehreAus(`UPDATE buecher_exemplare SET ist_ausgesondert = true, ist_ausleihbar = false, aussonderung_grund = 'VERLUST' WHERE id = $1`, id)
		// Der Auslöser setzt den Zeitpunkt des Aussonderns; der Test braucht ein festes Datum.
		fuehreAus(`UPDATE buecher_exemplare SET ausgesondert_am = $2 WHERE id = $1`, id, wann)
	}
	abgang(mathe, "SB-WEG", jetzt)
	abgang(mathe, "SB-ERSTER-TAG", seit)
	abgang(mathe, "SB-DAVOR", seit.Add(-time.Hour))
	abgang(buecherei, "SB-GREG-WEG", jetzt)
	geloescht := func(barcode, topf string, istLernmittel *bool) {
		t.Helper()
		fuehreAus(`INSERT INTO geloeschte_exemplare (exemplar_id, barcode, titel, signatur, zugang_am, topf, abgang_am, grund, ist_lernmittel)
			VALUES (gen_random_uuid(), $1, 'Gelöschtes Buch ' || $1, '', CURRENT_DATE, $2, $3, 'AUSSORTIERT', $4)`, barcode, topf, jetzt, istLernmittel)
	}
	ja, nein := true, false
	geloescht("SB-GEL-JA", "schultraeger", &ja)
	geloescht("SB-GEL-NEIN", "land", &nein)
	// Ohne Art des Titels gilt der Topf der Zeile.
	geloescht("SB-GEL-LAND", "land", nil)
	geloescht("SB-GEL-TRAEGER", "schultraeger", nil)

	rec := rufe(t, http.MethodGet, "/api/bestand/schulbuecher", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("Status %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
	var antwort struct {
		AnzahlTitel, Exemplare, Verliehen, Verfuegbar, Uebrige int
		Faecher                                                []struct {
			Titel  string
			Zeilen []struct{ Title, ISBN string }
		}
		Aussonderungen struct {
			Titel     string
			Exemplare int
			Zeilen    []struct{ Titel, Barcodes string }
		}
	}
	roh := strings.ReplaceAll(rec.Body.String(), `"anzahl_titel"`, `"anzahltitel"`)
	if err := json.Unmarshal([]byte(roh), &antwort); err != nil {
		t.Fatalf("Antwort lesen: %v", err)
	}
	ist := [5]int{antwort.AnzahlTitel, antwort.Exemplare, antwort.Verliehen, antwort.Verfuegbar, antwort.Uebrige}
	if will := [5]int{1, 3, 1, 1, 1}; ist != will {
		t.Errorf("Titel, Exemplare, verliehen, verfügbar, übrige = %v, erwartet %v", ist, will)
	}
	if len(antwort.Faecher) != 1 || antwort.Faecher[0].Titel != "Mathematik" || len(antwort.Faecher[0].Zeilen) != 1 || antwort.Faecher[0].Zeilen[0].Title != "Mathebuch 7" {
		t.Errorf("Fächer = %+v, erwartet nur das Mathebuch", antwort.Faecher)
	}
	var barcodes []string
	for _, z := range antwort.Aussonderungen.Zeilen {
		barcodes = append(barcodes, z.Barcodes)
	}
	if len(barcodes) != 4 || antwort.Aussonderungen.Exemplare != 4 || barcodes[0] != "SB-ERSTER-TAG" {
		t.Errorf("Aussonderungen = %d %q, erwartet 4, der erste Tag des Halbjahres zuerst", antwort.Aussonderungen.Exemplare, barcodes)
	}
	alle := strings.Join(barcodes, " ")
	for _, will := range []string{"SB-WEG", "SB-GEL-JA", "SB-GEL-LAND"} {
		if !strings.Contains(alle, will) {
			t.Errorf("unter den Aussonderungen fehlt %s: %s", will, alle)
		}
	}

	rec = rufe(t, http.MethodGet, "/api/bestand/schulbuecher/pdf", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("Blatt: Status %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
	if name, ablage := "Schulbuch-Bestand_"+jetzt.Format(tuer.DatumsformatISO)+".pdf", rec.Header().Get("Content-Disposition"); !strings.Contains(ablage, name) {
		t.Errorf("Content-Disposition %q nennt %q nicht", ablage, name)
	}
	text := strings.Join(pdftest.TexteInReihenfolge(t, rec.Body.Bytes()), " ")
	for _, will := range []string{
		"Bestand am " + jetzt.Format("02.01.2006"), "Titel 1 Exemplare 3 Verliehen 1 Verfügbar 1",
		"Mathematik · 3 Exemplare Mathebuch 7 9783060000028 7 3 1 1",
		"1 weiteres Exemplar ist gesperrt, reserviert oder liegt im Abholfach.",
		"Aussonderungen seit dem " + seit.Format("02.01.2006"), "SB-WEG", "SB-GEL-JA", "4 Exemplare",
	} {
		if !strings.Contains(text, will) {
			t.Errorf("auf dem Blatt fehlt %q:\n%s", will, text)
		}
	}
	for _, nicht := range []string{"Gregs Tagebuch", "Nur bestellt", "SB-DAVOR", "SB-GEL-NEIN", "SB-GEL-TRAEGER"} {
		if strings.Contains(text, nicht) || strings.Contains(roh, nicht) {
			t.Errorf("%q steht im Nachweis und gehört dort nicht hin", nicht)
		}
	}
}
