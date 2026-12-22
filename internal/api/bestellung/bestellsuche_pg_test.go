package bestellung

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/katalogdienste"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/service"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// POST /api/bestellungen/suche sucht einen Titel zum Bestellen im eigenen Katalog und in der
// DNB. Die Suche dahinter prüft internal/service/bestellsuche_test.go mit nachgespielten
// Datenbank-Antworten.
//
// Hier mit echter Datenbank und nachgestellter DNB: was die Person im Bestellwesen an einem
// Treffer abliest, bevor sie bestellt — ob der Titel schon im Haus ist und wie viele
// Exemplare davon im Bestand stehen.

func dnbSatz(isbn, titel string, weitere ...string) string {
	return fmt.Sprintf(`<record><recordData><record xmlns="http://www.loc.gov/MARC21/slim">
		<datafield tag="020" ind1=" " ind2=" "><subfield code="a">%s</subfield></datafield>
		<datafield tag="245" ind1="1" ind2="0"><subfield code="a">%s</subfield></datafield>%s
	</record></recordData></record>`, isbn, titel, strings.Join(weitere, ""))
}

func TestBestellsuche_UeberDieTuer(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	// Der Katalog führt die ISBN dreizehnstellig; die zehnstellige Form desselben Buchs endet
	// auf ein anderes Prüfzeichen, ein Teilstring-Vergleich fände sie nicht.
	const isbn13, isbn10 = "9789991940021", "9-99194-002-2"
	var imHaus string
	if err := pool.QueryRow(t.Context(), `
		INSERT INTO buecher_titel (titel, autor, isbn, ist_lernmittel)
		VALUES ('Bestellsuche Probeband', 'Muster, Erika', $1, true) RETURNING id`, isbn13).Scan(&imHaus); err != nil {
		t.Fatal(err)
	}
	testdaten.LegeExemplarAn(t, pool, imHaus, "BSU-1", true, "")
	testdaten.LegeExemplarAn(t, pool, imHaus, "BSU-2", true, "")
	if _, err := pool.Exec(t.Context(), `
		UPDATE buecher_exemplare SET ist_ausgesondert = true, aussonderung_grund = 'AUSSORTIERT', ist_ausleihbar = false
		WHERE barcode_id = 'BSU-2'`); err != nil {
		t.Fatal(err)
	}

	dnbAntwort := `<searchRetrieveResponse xmlns="http://www.loc.gov/zing/srw/"><records>` +
		dnbSatz(isbn10, "Bestellsuche Probeband") + dnbSatz("9789991940045", "Ein anderes Buch") +
		`</records></searchRetrieveResponse>`

	// ausfall ist der Kopf der jüngsten Antwort, mit dem die Tür einen Ausfall der DNB nennt.
	var ausfall string
	suche := func(t *testing.T, dnb http.RoundTripper, rumpf string) (int, []service.BestellTreffer, string) {
		t.Helper()
		client := katalogdienste.NewMetadatenClient()
		client.SetzeHTTPClientFuerTest(&http.Client{Transport: dnb})
		rec := httptest.NewRecorder()
		srv.sucheBestellung(client)(rec, httptest.NewRequest(http.MethodPost, "/api/bestellungen/suche", strings.NewReader(rumpf)))
		ausfall = rec.Header().Get(dnbAusfallKopf)
		var treffer []service.BestellTreffer
		if rec.Code == http.StatusOK {
			if err := json.Unmarshal(rec.Body.Bytes(), &treffer); err != nil {
				t.Fatalf("Antwort unlesbar (%s): %v", rec.Body.String(), err)
			}
		}
		return rec.Code, treffer, rec.Body.String()
	}
	aus := func(treffer []service.BestellTreffer, quelle string) []service.BestellTreffer {
		var gefiltert []service.BestellTreffer
		for _, tr := range treffer {
			if tr.Quelle == quelle {
				gefiltert = append(gefiltert, tr)
			}
		}
		return gefiltert
	}

	t.Run("Treffer im Katalog: mit Bestand ohne Ausgesondertes und als Lernmittel", func(t *testing.T) {
		code, treffer, rumpf := suche(t, tuertest.DNBAttrappe{Satz: dnbAntwort}, `{"query":"Probeband"}`)
		if code != http.StatusOK {
			t.Fatalf("Status %d, erwartet 200: %s", code, rumpf)
		}
		lokal := aus(treffer, "local")
		if len(lokal) != 1 || lokal[0].ID != imHaus {
			t.Fatalf("Treffer aus dem Katalog: %+v — erwartet genau den Probeband", lokal)
		}
		if lokal[0].Bestand != 1 {
			t.Errorf("Bestand %d, erwartet 1 (zwei Exemplare, eines ausgesondert)", lokal[0].Bestand)
		}
		if !lokal[0].IstLernmittel {
			t.Error("der Treffer trägt das Merkmal Lernmittel nicht; daran hängt der Vorschlag für den Topf")
		}
		if ausfall != "" {
			t.Errorf("die DNB hat geantwortet, die Antwort nennt einen Ausfall (%s: %q)", dnbAusfallKopf, ausfall)
		}
	})

	// Die DNB nennt ältere Bücher zehnstellig und mit Bindestrichen. Fehlt die Markierung,
	// legt die Person einen Titel an, den es schon gibt.
	t.Run("Treffer der DNB zu einem Titel im Haus ist als vorhanden markiert", func(t *testing.T) {
		_, treffer, rumpf := suche(t, tuertest.DNBAttrappe{Satz: dnbAntwort}, `{"query":"Probeband"}`)
		dnb := aus(treffer, "dnb")
		if len(dnb) != 2 {
			t.Fatalf("%d Treffer der DNB, erwartet 2: %s", len(dnb), rumpf)
		}
		for _, tr := range dnb {
			// Die Suche gibt die ISBN der DNB ohne Bindestriche aus.
			if erwartet := tr.ISBN == strings.ReplaceAll(isbn10, "-", ""); tr.IstDublette != erwartet {
				t.Errorf("%q (ISBN %s): vorhanden = %v, erwartet %v", tr.Titel, tr.ISBN, tr.IstDublette, erwartet)
			}
		}
	})

	t.Run("die zehnstellige ISBN findet den Titel im Katalog", func(t *testing.T) {
		_, treffer, rumpf := suche(t, tuertest.DNBAttrappe{Satz: dnbAntwort}, `{"query":"`+isbn10+`"}`)
		if lokal := aus(treffer, "local"); len(lokal) != 1 || lokal[0].ID != imHaus {
			t.Errorf("Treffer aus dem Katalog: %+v — erwartet den Probeband: %s", lokal, rumpf)
		}
	})

	// Ein Ausfall der DNB nimmt der Suche nicht die Treffer aus dem eigenen Katalog, und die
	// Antwort nennt ihn: Ein Buch, das die DNB kennt, sähe sonst aus wie eines, das sie nicht
	// kennt.
	t.Run("DNB nicht erreichbar: die Treffer aus dem Katalog kommen trotzdem, die Antwort nennt den Ausfall", func(t *testing.T) {
		code, treffer, rumpf := suche(t, tuertest.DNBAttrappe{Status: http.StatusServiceUnavailable}, `{"query":"Probeband"}`)
		if code != http.StatusOK {
			t.Fatalf("Status %d, erwartet 200: %s", code, rumpf)
		}
		if lokal := aus(treffer, "local"); len(lokal) != 1 {
			t.Errorf("%d Treffer aus dem Katalog, erwartet 1: %s", len(lokal), rumpf)
		}
		if dnb := aus(treffer, "dnb"); len(dnb) != 0 {
			t.Errorf("%d Treffer der DNB bei einem Ausfall", len(dnb))
		}
		if ausfall != "1" {
			t.Errorf("%s = %q, erwartet 1", dnbAusfallKopf, ausfall)
		}
	})

	// Ohne Treffer im Katalog bliebe von einem Ausfall sonst nur eine leere Liste.
	t.Run("DNB nicht erreichbar, kein Treffer im Katalog: leere Liste mit dem Ausfall im Kopf", func(t *testing.T) {
		code, treffer, rumpf := suche(t, tuertest.DNBAttrappe{Status: http.StatusBadGateway}, `{"query":"gibtesnichtimkatalog"}`)
		if code != http.StatusOK || len(treffer) != 0 {
			t.Fatalf("Status %d mit %d Treffern, erwartet 200 und keinen: %s", code, len(treffer), rumpf)
		}
		if ausfall != "1" {
			t.Errorf("%s = %q, erwartet 1", dnbAusfallKopf, ausfall)
		}
	})

	t.Run("die DNB antwortet ohne Treffer: kein Ausfall", func(t *testing.T) {
		leer := `<searchRetrieveResponse xmlns="http://www.loc.gov/zing/srw/"><numberOfRecords>0</numberOfRecords></searchRetrieveResponse>`
		code, treffer, rumpf := suche(t, tuertest.DNBAttrappe{Satz: leer}, `{"query":"gibtesnichtimkatalog"}`)
		if code != http.StatusOK || len(treffer) != 0 {
			t.Fatalf("Status %d mit %d Treffern, erwartet 200 und keinen: %s", code, len(treffer), rumpf)
		}
		if ausfall != "" {
			t.Errorf("%s = %q bei einer Antwort ohne Treffer", dnbAusfallKopf, ausfall)
		}
	})

	t.Run("leere Suche: leere Liste, die DNB wird nicht gefragt", func(t *testing.T) {
		var anfragen atomic.Int32
		code, _, rumpf := suche(t, tuertest.ZaehlendeDNB{DNBAttrappe: tuertest.DNBAttrappe{Satz: dnbAntwort}, Anfragen: &anfragen}, `{"query":"   "}`)
		if code != http.StatusOK || strings.TrimSpace(rumpf) != "[]" {
			t.Errorf("Status %d, Antwort %s — erwartet 200 und []", code, rumpf)
		}
		if n := anfragen.Load(); n != 0 {
			t.Errorf("%d Anfragen an die DNB für eine leere Suche", n)
		}
		// Gegenprobe: Eine Suche mit Text fragt sie.
		suche(t, tuertest.ZaehlendeDNB{DNBAttrappe: tuertest.DNBAttrappe{Satz: dnbAntwort}, Anfragen: &anfragen}, `{"query":"Probeband"}`)
		if n := anfragen.Load(); n == 0 {
			t.Error("Gegenprobe: Auch die Suche mit Text hat die DNB nicht gefragt — die Zählung misst nichts")
		}
	})

	t.Run("kein JSON: 400", func(t *testing.T) {
		if code, _, rumpf := suche(t, tuertest.DNBAttrappe{Satz: dnbAntwort}, `{"query":`); code != http.StatusBadRequest {
			t.Errorf("Status %d, erwartet 400: %s", code, rumpf)
		}
	})
}

// Führt die DNB ein Buch als Schulbuch, schlägt die Suche „Lernmittel“ vor: am Treffer der DNB und
// am Titel, den eine abgebrochene Bestellung im Katalog hinterlassen hat. Ein Titel mit Exemplar ist
// entschieden, und eine Lernhilfe ist kein Schulbuch.
func TestBestellsuche_SchlaegtLernmittelVor(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	const neu, abgebrochen, imHaus, hilfe = "9789991941011", "9789991941028", "9789991941035", "9789991941042"
	titel := map[string]string{}
	for name, isbn := range map[string]any{"abgebrochen": abgebrochen, "im Haus": imHaus, "Abiturhilfe": hilfe, "ohne ISBN": nil} {
		var id string
		if err := pool.QueryRow(t.Context(), `INSERT INTO buecher_titel (titel, isbn) VALUES ($1, $2) RETURNING id`,
			"Vorschlagprobe "+name, isbn).Scan(&id); err != nil {
			t.Fatal(err)
		}
		titel[name] = id
	}
	testdaten.LegeExemplarAn(t, pool, titel["im Haus"], "VSL-1", true, "")

	feld := func(tag, wert string) string {
		return `<datafield tag="` + tag + `" ind1=" " ind2=" "><subfield code="a">` + wert + `</subfield></datafield>`
	}
	schulbuch := []string{feld("082", "S"), feld("653", "(VLB-WN)1810: Schulbücher Allgemeinbildende Schulen")}
	satz := `<searchRetrieveResponse xmlns="http://www.loc.gov/zing/srw/"><records>` +
		dnbSatz(neu, "Vorschlagprobe neu", schulbuch...) + dnbSatz(abgebrochen, "Vorschlagprobe abgebrochen", schulbuch...) +
		dnbSatz(imHaus, "Vorschlagprobe im Haus", schulbuch...) + dnbSatz("", "Vorschlagprobe ohne ISBN", schulbuch...) +
		dnbSatz(hilfe, "Vorschlagprobe Abiturhilfe", feld("082", "S"), feld("653", "(VLB-WN)1844: Lernhilfen")) +
		`</records></searchRetrieveResponse>`

	client := katalogdienste.NewMetadatenClient()
	client.SetzeHTTPClientFuerTest(&http.Client{Transport: tuertest.DNBAttrappe{Satz: satz}})
	rec := httptest.NewRecorder()
	srv.sucheBestellung(client)(rec, httptest.NewRequest(http.MethodPost, "/api/bestellungen/suche", strings.NewReader(`{"query":"Vorschlagprobe"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("Status %d: %s", rec.Code, rec.Body.String())
	}
	var treffer []service.BestellTreffer
	if err := json.Unmarshal(rec.Body.Bytes(), &treffer); err != nil {
		t.Fatal(err)
	}
	ist := map[string]bool{}
	for _, tr := range treffer {
		ist[tr.Quelle+": "+strings.TrimPrefix(tr.Titel, "Vorschlagprobe ")] = tr.LernmittelVorschlag
		if tr.IstLernmittel {
			t.Errorf("%s: der Vorschlag steht schon als Kennzeichen am Treffer", tr.Titel)
		}
	}
	for name, want := range map[string]bool{
		"dnb: neu": true, "dnb: Abiturhilfe": false,
		"local: abgebrochen": true, "local: im Haus": false, "local: Abiturhilfe": false, "local: ohne ISBN": false,
	} {
		if got, da := ist[name]; !da || got != want {
			t.Errorf("%s: Vorschlag = %v (in der Liste: %v), erwartet %v", name, got, da, want)
		}
	}
}
