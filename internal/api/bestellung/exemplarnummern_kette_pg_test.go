package bestellung

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pdftest"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/smtptest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Die Exemplarnummern — eine Nummer über die ganze Kette.
//
// Die Frage aus dem Betrieb: "Gibt es die Nummern dann auch wirklich?" Sie entstehen beim
// Bestellen aus einer Sequenz, wandern in die Mail, auf den Aufkleber des Händlers, und
// müssen Wochen später am gelieferten Buch gescannt werden. Jedes Glied für sich ist
// geprüft; brechen kann die Kette an den Übergängen — eine Nummer im Anhang, die in der
// Datenbank fehlt, wäre ein Aufkleber auf einem Buch, das niemand kennt.
//
// Deshalb hier kein Einzelglied, sondern der Durchlauf: bestellen → Nummern aus dem
// CSV-Anhang der echten Mail → dieselben Nummern in der Datenbank → dieselben Nummern
// gedruckt auf dem Bogen hinter dem Bestätigungs-Link → Wareneingang → Scan findet das Buch.

var barcodeMuster = regexp.MustCompile(`B-\d{5,}`)

func barcodesAus(text string) []string {
	gefunden := barcodeMuster.FindAllString(text, -1)
	einmalig := map[string]bool{}
	var liste []string
	for _, b := range gefunden {
		if !einmalig[b] {
			einmalig[b] = true
			liste = append(liste, b)
		}
	}
	sort.Strings(liste)
	return liste
}

var linkMuster = regexp.MustCompile(`/bestellung/([A-Za-z0-9_-]{20,})`)

func TestExemplarnummern_VonDerBestellungBisZumScan(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	testdaten.SetzeOeffentlicheAdresse(t, pool, "https://bib.example.invalid")
	post, sitzungen := tuertest.FangeMailAb(t)

	srv := &Tueren{Basis: &tuer.Basis{Mail: post, DB: &db.Verbindung{Pool: pool}}}
	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch-Kette", true)
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Kette")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, titel)

	rec := bestelleUeberTuer(t, srv, lieferant, titel)
	if rec.Code != http.StatusOK {
		t.Fatalf("Bestellung: Status %d — %s", rec.Code, rec.Body.String())
	}
	nachricht := smtptest.WarteAufMail(t, sitzungen)

	// 1. Die Nummern, die der Händler bekommt.
	ausMail := barcodesAus(smtptest.DateiAusMail(t, nachricht, "barcode_mapping"))
	if len(ausMail) != 2 {
		t.Fatalf("Barcodes im CSV-Anhang = %v, erwartet 2 (Bestellmenge)", ausMail)
	}

	// 2. Dieselben Nummern müssen als Exemplare existieren — sonst klebt der Händler
	//    Aufkleber auf Bücher, die das System nicht kennt.
	ausDB := testdaten.LadeBarcodesDerBestellung(t, pool)
	if strings.Join(ausDB, ",") != strings.Join(ausMail, ",") {
		t.Fatalf("Datenbank hat %v, die Mail nennt %v — die Nummern laufen auseinander", ausDB, ausMail)
	}

	// 3. Und dieselben Nummern stehen gedruckt auf dem Bogen hinter dem Link. Der Bogen
	//    ist der zweite Weg zu denselben Daten (er liest neu aus der Datenbank); genau an
	//    solchen Nahtstellen sind hier schon zweimal Felder verlorengegangen.
	treffer := linkMuster.FindStringSubmatch(smtptest.TextAusMail(t, nachricht))
	if treffer == nil {
		t.Fatal("kein Bestätigungs-Link in der Mail")
	}
	req := httptest.NewRequest(http.MethodGet, "/api/public/bestellung/"+treffer[1]+"/etiketten/gross", nil)
	req.SetPathValue("token", treffer[1])
	req.SetPathValue("groesse", "gross")
	bogen := httptest.NewRecorder()
	srv.OeffentlicheEtiketten()(bogen, req)
	if bogen.Code != http.StatusOK {
		t.Fatalf("Etikettenbogen über den Link: Status %d", bogen.Code)
	}
	gedruckt := barcodesAus(strings.Join(pdftest.Texte(t, bogen.Body.Bytes()), "\n"))
	if strings.Join(gedruckt, ",") != strings.Join(ausMail, ",") {
		t.Fatalf("auf dem Bogen stehen %v, bestellt wurden %v", gedruckt, ausMail)
	}

	// 4. Bis zur Lieferung steht das Exemplar im Zulauf und ist nicht ausleihbar.
	zulauf, err := service.LadeZulauf(ctx, pool)
	if err != nil {
		t.Fatalf("Zulauf laden: %v", err)
	}
	ids := testdaten.LadeExemplarIDsDerBestellung(t, pool)
	if fehlend := nichtImZulauf(zulauf, ids); len(fehlend) > 0 {
		t.Fatalf("%d Exemplare fehlen im Wareneingang — sie wären nur noch über die Datenbank auffindbar", len(fehlend))
	}

	// 5. Wareneingang: dieselben Exemplare werden ausleihbar, die Nummer bleibt.
	if _, err := service.BucheWareneingang(ctx, pool, repository.NewProtokollAbfragen(pool), service.WareneingangAngaben{
		ExemplarIDs:  ids,
		BearbeiterID: "",
	}); err != nil {
		t.Fatalf("Wareneingang: %v", err)
	}

	// 6. Der Scan am Buch. Code39 druckt den Inhalt in Großbuchstaben — die Nummer muss
	//    also genau so gefunden werden, wie sie auf dem Aufkleber steht.
	bookRepo := repository.NewKatalogAbfragen(pool)
	for _, barcode := range ausMail {
		exemplar, err := bookRepo.FindeExemplar(ctx, strings.ToUpper(barcode))
		if err != nil {
			t.Fatalf("Scan von %q findet kein Exemplar: %v", barcode, err)
		}
		if !exemplar.IstAusleihbar {
			t.Errorf("%s ist nach dem Wareneingang nicht ausleihbar", barcode)
		}
	}
}

// nichtImZulauf meldet die Exemplare, die der Wareneingang nicht anbietet.
func nichtImZulauf(gruppen []*service.Zulaufgruppe, ids []string) []string {
	angeboten := map[string]bool{}
	for _, g := range gruppen {
		for _, item := range g.Posten {
			for _, id := range item.ExemplarIDs {
				angeboten[id] = true
			}
		}
	}
	var fehlend []string
	for _, id := range ids {
		if !angeboten[id] {
			fehlend = append(fehlend, id)
		}
	}
	return fehlend
}
