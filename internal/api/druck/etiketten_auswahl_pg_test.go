package druck

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"bibliothek/internal/altsoftware"
	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// TestEtikettenAuswahl_FachUndNummernbereich prüft die Auswahl für den Druck: ein Fach in der
// Reihenfolge des Regals, ein Bereich nach der Zahl der Nummer, beide nur mit Exemplaren im Bestand.
func TestEtikettenAuswahl_FachUndNummernbereich(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `INSERT INTO systematik_kategorien (kuerzel, bezeichnung)
		VALUES ('Bio', 'Biologie'), ('Deu', 'Deutsch'), ('Ma', 'Mathematik')`); err != nil {
		t.Fatalf("Fächer anlegen: %v", err)
	}
	titel := func(name, signatur, fach string) string {
		t.Helper()
		id := testdaten.LegeTitelMitSignaturAn(t, pool, name, signatur)
		if _, err := pool.Exec(ctx, `UPDATE buecher_titel SET subject = $2 WHERE id = $1`, id, fach); err != nil {
			t.Fatalf("Fach an %s: %v", name, err)
		}
		return id
	}
	biene := titel("Die Biene", "Na / Bie", "Biologie")
	ameisen := titel("Ameisen", "Na / Ame", "Biologie")
	tintenherz := titel("Tintenherz", "Sk / Fun", "Deutsch")
	// Übernommene Exemplare tragen den Strichcode ihres alten Etiketts, wie die Übernahme ihn
	// schreibt; aufgedruckt ist die Mediennummer.
	etikett := func(mediennummer string) string {
		t.Helper()
		strichcode, ok := altsoftware.EtikettBarcode(mediennummer, "123")
		if !ok {
			t.Fatalf("kein Etikett zu %s", mediennummer)
		}
		return strichcode
	}
	// Dreizehn Ziffern, aber eine falsche Prüfziffer: kein Etikett, auch wenn vorn 76883 steht.
	gueltig := etikett("76883")
	keinEtikett := gueltig[:12] + string('0'+(gueltig[12]-'0'+1)%10)
	for _, ex := range []struct{ titel, barcode string }{
		{biene, "B-00012"}, {biene, "B-00100"}, {biene, "B-00101"},
		{ameisen, "B-00099"}, {ameisen, etikett("76887")}, {ameisen, etikett("76880")},
		{tintenherz, "B-00150"}, {tintenherz, etikett("76900")}, {tintenherz, "76884"},
		{tintenherz, keinEtikett},
	} {
		testdaten.LegeExemplarAn(t, pool, ex.titel, ex.barcode, true, "")
	}
	// Ausgesondert und noch im Zulauf: Beide stehen nicht im Regal.
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET ist_ausgesondert = true, ist_ausleihbar = false,
		aussonderung_grund = 'AUSSORTIERT' WHERE barcode_id = 'B-00101'`); err != nil {
		t.Fatalf("aussondern: %v", err)
	}
	testdaten.LegeExemplarImZulaufAn(t, pool, biene, "B-00102")

	frage := func(abfrage url.Values) (int, []string, string) {
		t.Helper()
		rec := httptest.NewRecorder()
		srv.EtikettenAuswahl()(rec, httptest.NewRequest(http.MethodGet, "/api/exemplare/etiketten-auswahl?"+abfrage.Encode(), nil))
		if rec.Code != http.StatusOK {
			return rec.Code, nil, rec.Body.String()
		}
		var zeilen []struct {
			BarcodeID string `json:"barcode_id"`
			Titel     string `json:"titel"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &zeilen); err != nil {
			t.Fatalf("Antwort %q: %v", rec.Body.String(), err)
		}
		nummern := make([]string, 0, len(zeilen))
		for _, z := range zeilen {
			if z.Titel == "" {
				t.Errorf("%s ohne Titel", z.BarcodeID)
			}
			nummern = append(nummern, z.BarcodeID)
		}
		return rec.Code, nummern, ""
	}
	erwarte := func(abfrage url.Values, gewollt ...string) {
		t.Helper()
		code, nummern, text := frage(abfrage)
		if code != http.StatusOK || !slices.Equal(nummern, gewollt) {
			t.Errorf("%s: %d %v %s, erwartet %v", abfrage.Encode(), code, nummern, text, gewollt)
		}
	}
	abgelehnt := func(abfrage url.Values, meldung string) {
		t.Helper()
		code, _, text := frage(abfrage)
		if code != http.StatusBadRequest || !strings.Contains(text, meldung) {
			t.Errorf("%s: %d %s, erwartet 400 mit %q", abfrage.Encode(), code, text, meldung)
		}
	}

	// Das Fach im Regal: Na / Ame vor Na / Bie, im Titel nach Nummer; B-00101 und B-00102 fehlen.
	erwarte(url.Values{"fach": {"Biologie"}}, etikett("76880"), etikett("76887"), "B-00099", "B-00012", "B-00100")
	erwarte(url.Values{"fach": {"Mathematik"}})

	// Der Bereich vergleicht die Zahl: „b-100“ trifft B-00100, die vertauschten Grenzen denselben.
	erwarte(url.Values{"von": {"b-100"}, "bis": {"B-00150"}}, "B-00100", "B-00150")
	erwarte(url.Values{"von": {"B-00150"}, "bis": {"B-100"}}, "B-00100", "B-00150")
	// Mediennummern aus der bisherigen Bibliothekssoftware, getippt oder vom Etikett gescannt: Es
	// zählt die aufgedruckte Nummer, eine Nummer aus Ziffern ohne Vorsatz zählt als Zahl dazwischen.
	erwarte(url.Values{"von": {"76880"}, "bis": {etikett("76887")}}, etikett("76880"), "76884", etikett("76887"))
	erwarte(url.Values{"von": {etikett("76887")}, "bis": {etikett("76880")}}, etikett("76880"), "76884", etikett("76887"))
	erwarte(url.Values{"von": {"76900"}, "bis": {"76900"}}, etikett("76900"))

	abgelehnt(url.Values{"von": {"B-00100"}, "bis": {"76887"}}, "verschiedener Art")
	abgelehnt(url.Values{"von": {"B-00100"}}, "die erste und die letzte Nummer")
	abgelehnt(url.Values{}, "die erste und die letzte Nummer")
	abgelehnt(url.Values{"von": {"Biene"}, "bis": {"B-00100"}}, "„Biene“ ist keine Exemplarnummer")

	// Ein älteres Etikett trägt das Prüfzeichen von Code 39 in den Daten (code39): Gescannt wird
	// „B-001005“ für B-00100 und „B-00150A“ für B-00150. Es zählt die Nummer des Exemplars wie an
	// der Theke, nicht die längere Zahl, nach der „B-001005“ aussieht.
	erwarte(url.Values{"von": {"B-001005"}, "bis": {"B-00150A"}}, "B-00100", "B-00150")
	// Eine ISBN, deren letzte Ziffer zufällig das Prüfzeichen der ersten zwölf ist, trägt kein
	// Exemplar; sie ist keine zwölfstellige Nummer.
	abgelehnt(url.Values{"von": {"9783999999937"}, "bis": {"76887"}}, "„9783999999937“ ist keine Exemplarnummer")
	// Ebenso eine ISBN mit einer 8 an vorletzter Stelle: Sie liest sich wie das Etikett der
	// bisherigen Bibliothekssoftware für eine achtstellige Nummer, trägt aber kein Exemplar.
	abgelehnt(url.Values{"von": {"9783999999982"}, "bis": {"76887"}}, "„9783999999982“ ist keine Exemplarnummer")

	// Mehr, als ein Druckauftrag fasst, lehnt die Tür ab, statt still zu kürzen.
	if _, err := pool.Exec(ctx, `INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
		SELECT (SELECT id FROM buecher_titel WHERE titel = 'Tintenherz'), 'M-' || n, true
		FROM generate_series(1, $1::int) n`, MaxBuchEtiketten+1); err != nil {
		t.Fatalf("viele Exemplare: %v", err)
	}
	abgelehnt(url.Values{"fach": {"Deutsch"}}, "Mehr als 5.000 Exemplare")
	abgelehnt(url.Values{"von": {"M-1"}, "bis": {"M-6000"}}, "Mehr als 5.000 Exemplare")
	erwarte(url.Values{"von": {"M-4999"}, "bis": {"M-5001"}}, "M-4999", "M-5000", "M-5001")
}
