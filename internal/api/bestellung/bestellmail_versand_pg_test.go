package bestellung

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pdf"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/smtptest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Was kommt beim Händler wirklich an?
//
// Eine Bestellung kann an den Hauptlieferanten rausgehen, die Oberfläche meldet
// "erfolgreich gesendet", in der Mail liegen vier PDFs, aber kein Bestätigungs-Link, und kein
// Test ist rot: Link-Erzeugung, öffentliche Seite und Bestätigung sind je für sich in Ordnung.
// Fehlt eine Einstellung, fällt das auf dem Weg von der Einstellung bis in die Mail nirgends
// auf.
//
// Deshalb steht dieses Gate am Ende der Kette, an der fertigen Nachricht auf dem Draht:
// echte Tür, echte Transaktion, echter SMTP-Versand; nur der Mailserver ist ein Testserver,
// damit niemals eine Mail an den Schulserver rausgeht (siehe internal/smtptest).

// bestelleUeberTuer löst eine Bestellung über die echte Tür aus und liefert
// die Antwort.
func bestelleUeberTuer(t *testing.T, srv *Tueren, lieferantID, titelID string) *httptest.ResponseRecorder {
	t.Helper()
	return tuertest.Bestelle(t, srv.BestellungAnlegen(service.NewBestellDienst(srv.DB, repository.NewKatalogAbfragen(srv.DB.Pool))), lieferantID, titelID)
}

func TestBestellversand_MitAdresseGehtDerLinkRausUndKeineEtikettenboegen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	testdaten.SetzeOeffentlicheAdresse(t, pool, "https://bib.example.invalid")
	post, sitzungen := tuertest.FangeMailAb(t)

	srv := &Tueren{Basis: &tuer.Basis{Mail: post, DB: &db.Verbindung{Pool: pool}}}
	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch-Link", true)
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Mathe-Link")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, titel)

	rec := bestelleUeberTuer(t, srv, lieferant, titel)
	if rec.Code != http.StatusOK {
		t.Fatalf("Status = %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
	if antwort := rec.Body.String(); !strings.Contains(antwort, `"success"`) {
		t.Errorf("Antwort meldet keinen Erfolg, obwohl der Link mitging: %s", antwort)
	}

	nachricht := smtptest.WarteAufMail(t, sitzungen)

	// Der Link ist der Ablauf selbst: Ohne ihn kann der Händler nicht bestätigen, und genau das
	// war der gemeldete Fehler.
	text := smtptest.TextAusMail(t, nachricht)
	link, gruss := strings.Index(text, "https://bib.example.invalid/bestellung/"), strings.Index(text, "Mit freundlichen Grüßen")
	if link < 0 {
		t.Errorf("kein Bestätigungs-Link in der Mail:\n%s", smtptest.Kopf(nachricht))
	}
	if gruss < link {
		t.Errorf("der Bestätigungs-Link steht nicht vor dem Gruß:\n%s", text)
	}
	if !strings.Contains(text, "Etiketten wählen, drucken und Bestellung bestätigen:") || strings.Contains(text, "Bogen") {
		t.Errorf("die Mail nennt nicht die Etiketten hinter dem Link oder kündigt einen Bogen an, der nicht beiliegt:\n%s", text)
	}
	// Und die Etiketten liegen nicht daneben im Postfach: Wer sie von dort druckt,
	// klickt den Link nie — die Schule wartete dann auf eine Bestätigung, die nie kommt.
	for _, name := range []string{"etiketten_klein", "etiketten_gross"} {
		if strings.Contains(nachricht, name) {
			t.Errorf("%s hängt an der Mail, obwohl die Etiketten hinter dem Link liegen", name)
		}
	}
	for _, name := range []string{"bestellanschreiben", "barcode_mapping"} {
		if !strings.Contains(nachricht, name) {
			t.Errorf("%s fehlt in der Mail", name)
		}
	}
}

// Die Gegenrichtung — und der eigentliche Vorfall: keine öffentliche Adresse hinterlegt.
// Die Mail geht raus (die Bestellung ist ja gebucht), aber sie sagt es, statt "erfolgreich"
// zu melden. Und der Etikettenbogen muss dann beiliegen: Der Händler beklebt trotzdem
// selbst, seine Exemplare gelten bereits als etikettiert.
func TestBestellversand_OhneAdresseWarntUndLegtDieBoegenBei(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	testdaten.SetzeOeffentlicheAdresse(t, pool, "")
	post, sitzungen := tuertest.FangeMailAb(t)

	srv := &Tueren{Basis: &tuer.Basis{Mail: post, DB: &db.Verbindung{Pool: pool}}}
	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch-OhneAdresse", true)
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Mathe-OhneAdresse")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, titel)

	rec := bestelleUeberTuer(t, srv, lieferant, titel)
	if rec.Code != http.StatusOK {
		t.Fatalf("Status = %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
	antwort := rec.Body.String()
	if !strings.Contains(antwort, `"warning"`) || !strings.Contains(antwort, "öffentliche Adresse") {
		t.Errorf("die Antwort verschweigt den fehlenden Link:\n%s", antwort)
	}

	nachricht := smtptest.WarteAufMail(t, sitzungen)
	text := smtptest.TextAusMail(t, nachricht)
	if strings.Contains(text, "/bestellung/") {
		t.Error("Link in der Mail, obwohl keine öffentliche Adresse hinterlegt ist")
	}
	if !strings.Contains(text, pdf.BarcodebogenSatz) {
		t.Errorf("die Mail sagt nicht, dass der Bogen beiliegt:\n%s", text)
	}
	for _, name := range []string{"etiketten_klein", "etiketten_gross"} {
		if !strings.Contains(nachricht, name) {
			t.Errorf("%s fehlt — der Händler hätte nichts zum Bekleben", name)
		}
	}

	// An der Bestellung steht, dass kein Link unterwegs ist. Der Bestätigungsschritt bleibt: Dort
	// entsteht der Link, sobald die Adresse eingetragen ist.
	var bestellung string
	if err := pool.QueryRow(context.Background(),
		`SELECT id FROM bestellungen_verlauf WHERE lieferant_id = $1`, lieferant).Scan(&bestellung); err != nil {
		t.Fatalf("Bestellung lesen: %v", err)
	}
	detail := holeDetail(t, srv, pool, bestellung)
	if detail.LinkAktiv {
		t.Error("die Bestellung nennt einen Link, den niemand bekommen hat")
	}
	if !detail.MitBestaetigung {
		t.Error("der Bestätigungsschritt fehlt, an dem sich der Link nachträglich erzeugen lässt")
	}
}

// Die Mail nennt die Kundennummer und zählt Titel und Exemplare: Ein Titel in zwei Exemplaren
// kommt beim Händler nicht als zwei Titel in einem Exemplar an.
func TestBestellversand_MailNenntKundennummerTitelUndExemplare(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	testdaten.SetzeOeffentlicheAdresse(t, pool, "")
	post, sitzungen := tuertest.FangeMailAb(t)

	srv := &Tueren{Basis: &tuer.Basis{Mail: post, DB: &db.Verbindung{Pool: pool}}}
	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch-Zahlen", false)
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Mathe-Zahlen")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, titel)

	if rec := bestelleUeberTuer(t, srv, lieferant, titel); rec.Code != http.StatusOK {
		t.Fatalf("Status = %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}

	nachricht := smtptest.WarteAufMail(t, sitzungen)
	text := smtptest.TextAusMail(t, nachricht)
	for _, zeile := range []string{"zur Kundennummer K-Musterbuch-Zahlen", "Bestellte Titel: 1", "Gesamtanzahl Exemplare: 2"} {
		if !strings.Contains(text, zeile) {
			t.Errorf("%q fehlt in der Mail:\n%s", zeile, smtptest.Kopf(nachricht))
		}
	}
}

// Die Mail nennt den Topf der Bestellung, im Betreff mit dem Nachlass und im Text, und den Ablauf des Links als
// Kalendertag der Schule. Beides reicht die Tür an den Mailtext; fehlt eines, sieht die Mail
// trotzdem vollständig aus.
func TestBestellversand_MailNenntTopfUndAblaufDesLinks(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	testdaten.SetzeOeffentlicheAdresse(t, pool, "https://bib.example.invalid")
	post, sitzungen := tuertest.FangeMailAb(t)

	srv := &Tueren{Basis: &tuer.Basis{Mail: post, DB: &db.Verbindung{Pool: pool}}}
	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch-Topf", true)
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Mathe-Topf")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, titel)

	if rec := bestelleUeberTuer(t, srv, lieferant, titel); rec.Code != http.StatusOK {
		t.Fatalf("Status = %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
	var gueltigBis time.Time
	if err := pool.QueryRow(context.Background(),
		`SELECT token_gueltig_bis FROM bestellungen_verlauf WHERE lieferant_id = $1`, lieferant).Scan(&gueltigBis); err != nil {
		t.Fatalf("Ablauf des Links lesen: %v", err)
	}

	nachricht := smtptest.WarteAufMail(t, sitzungen)
	if !strings.Contains(nachricht, "Subject: Buchbestellung Lernmittelfreiheit, 12 % Nachlass, vom ") {
		t.Errorf("Betreff fehlt in der Mail:\n%s", smtptest.Kopf(nachricht))
	}
	text := smtptest.TextAusMail(t, nachricht)
	for _, zeile := range []string{
		"Diese Bestellung: Lernmittelfreiheit",
		"bis zum " + gueltigBis.In(schulzeit.Zone()).Format(tuer.DatumsformatDE),
	} {
		if !strings.Contains(text, zeile) {
			t.Errorf("%q fehlt in der Mail:\n%s", zeile, smtptest.Kopf(nachricht))
		}
	}
}

// Bestellt ohne Vorab-Barcode zählt die Mail die Exemplare trotzdem: Die Zahl kam aus den
// Etiketten des Barcodebogens, und eine Position ohne Vorab-Barcode hat keine.
func TestBestellversand_MailZaehltExemplareOhneVorabBarcode(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	testdaten.SetzeOeffentlicheAdresse(t, pool, "")
	post, sitzungen := tuertest.FangeMailAb(t)

	srv := &Tueren{Basis: &tuer.Basis{Mail: post, DB: &db.Verbindung{Pool: pool}}}
	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch-OhneBarcode", false)
	mitBarcode := testdaten.LegeTitelAn(t, pool, "LMF-Mathe-MitBarcode")
	ohneBarcode := testdaten.LegeTitelAn(t, pool, "LMF-Mathe-OhneBarcode")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, mitBarcode)
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 3, ohneBarcode)

	rumpf := fmt.Sprintf(`{"supplier_id":%q,"mittel":"land","items":[
		{"titel_id":%q,"menge":2,"preis":9.5,"generate_barcodes":true},
		{"titel_id":%q,"menge":3,"preis":9.5,"generate_barcodes":false}]}`, lieferant, mitBarcode, ohneBarcode)
	req := httptest.NewRequest(http.MethodPost, "/api/bestellungen", strings.NewReader(rumpf))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.BestellungAnlegen(service.NewBestellDienst(srv.DB, repository.NewKatalogAbfragen(srv.DB.Pool)))(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Status = %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}

	nachricht := smtptest.WarteAufMail(t, sitzungen)
	text := smtptest.TextAusMail(t, nachricht)
	for _, zeile := range []string{"Bestellte Titel: 2", "Gesamtanzahl Exemplare: 5"} {
		if !strings.Contains(text, zeile) {
			t.Errorf("%q fehlt in der Mail:\n%s", zeile, smtptest.Kopf(nachricht))
		}
	}
}

// bestelleMitSchluessel löst eine Bestellung über die echte Tür mit Idempotenz-
// Schlüssel aus.
func bestelleMitSchluessel(t *testing.T, srv *Tueren, lieferantID, titelID, key string) *httptest.ResponseRecorder {
	t.Helper()
	rumpf := fmt.Sprintf(
		`{"supplier_id":%q,"idempotency_key":%q,"mittel":"land","items":[{"titel_id":%q,"menge":2,"preis":9.5,"generate_barcodes":true}]}`,
		lieferantID, key, titelID)
	req := httptest.NewRequest(http.MethodPost, "/api/bestellungen", strings.NewReader(rumpf))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler := srv.BestellungAnlegen(service.NewBestellDienst(srv.DB, repository.NewKatalogAbfragen(srv.DB.Pool)))
	handler(rec, req)
	return rec
}

// TestBestellungIdempotenz belegt den Doppelklick-Schutz (Migration 077): Zwei
// Bestellungen mit demselben Idempotenz-Schlüssel erzeugen nur eine Bestellung und
// genau eine Lieferanten-Mail; die zweite meldet „bereits erfasst".
func TestBestellungIdempotenz(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	testdaten.SetzeOeffentlicheAdresse(t, pool, "")
	post, sitzungen := tuertest.FangeMailAb(t)

	srv := &Tueren{Basis: &tuer.Basis{Mail: post, DB: &db.Verbindung{Pool: pool}}}
	lieferant := testdaten.LegeLieferantAn(t, pool, "IdemLieferant", false)
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Idem")
	testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, titel)
	key := "33333333-3333-3333-3333-333333333333"

	rec1 := bestelleMitSchluessel(t, srv, lieferant, titel, key)
	if rec1.Code != http.StatusOK {
		t.Fatalf("erste Bestellung Status %d: %s", rec1.Code, rec1.Body.String())
	}
	// Erste Bestellung löst genau eine Mail aus.
	_ = smtptest.WarteAufMail(t, sitzungen)

	// Doppelklick: gleicher Schlüssel → keine zweite Bestellung, keine zweite Mail.
	rec2 := bestelleMitSchluessel(t, srv, lieferant, titel, key)
	if rec2.Code != http.StatusOK {
		t.Fatalf("zweite Bestellung Status %d: %s", rec2.Code, rec2.Body.String())
	}
	if !strings.Contains(rec2.Body.String(), "bereits erfasst") {
		t.Errorf("zweiter Klick muss „bereits erfasst\" melden: %s", rec2.Body.String())
	}

	// Genau eine Bestellung in der DB.
	var anzahl int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM bestellungen_verlauf WHERE idempotenz_schluessel = $1`, key).Scan(&anzahl); err != nil {
		t.Fatal(err)
	}
	if anzahl != 1 {
		t.Fatalf("anzahl = %d, erwartet genau 1 Bestellung", anzahl)
	}

	// Keine zweite Mail: Der Kanal darf jetzt leer sein.
	select {
	case s := <-sitzungen:
		t.Fatalf("es ging eine ZWEITE Mail raus (Doppelklick nicht abgefangen): %s", smtptest.Kopf(s.Nachricht))
	case <-time.After(1 * time.Second):
		// gut — keine zweite Mail
	}
}
