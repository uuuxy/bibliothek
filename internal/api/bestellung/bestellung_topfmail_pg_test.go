package bestellung_test

import (
	"encoding/json"
	"maps"
	"mime"
	"net/http"
	"net/mail"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pdftest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/smtptest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// betreffDer liest den Betreff einer abgefangenen Mail, wie das Postfach ihn zeigt.
func betreffDer(t *testing.T, nachricht string) string {
	t.Helper()
	m, err := mail.ReadMessage(strings.NewReader(nachricht))
	if err != nil {
		t.Fatalf("Nachricht nicht lesbar: %v", err)
	}
	betreff, err := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject"))
	if err != nil {
		t.Fatalf("Betreff nicht lesbar: %v", err)
	}
	return betreff
}

// detailKopf ist, was „Topf ändern“ aus dem Kopf der Bestellung liest: ob es den Händler
// informieren kann und welchen Satz die Bestellung je Topf bekäme.
type detailKopf struct {
	PerMailHinaus  bool           `json:"per_mail_hinaus"`
	NachlassJeTopf map[string]int `json:"nachlass_je_topf"`
}

// kopfDer liest den Kopf über die Detail-Route.
func (l *bestellmailLage) kopfDer(t *testing.T, bestellungID string) detailKopf {
	t.Helper()
	rec := l.rufe(t, http.MethodGet, "/api/bestellhistorie/"+bestellungID, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("Detail: Status %d: %s", rec.Code, rec.Body.String())
	}
	var kopf detailKopf
	if err := json.Unmarshal(rec.Body.Bytes(), &kopf); err != nil {
		t.Fatalf("Detail unlesbar: %v", err)
	}
	return kopf
}

// Über die echten Routen: Die Bestellmail trägt den Nachlass im Betreff und den Kasten über dem
// Text. „Topf ändern“ mit Haken schickt dem Händler eine kurze Mail mit neuem Topf, Nachlass und
// Kundennummer; ohne Haken geht keine. Ist die Bestellung nicht per Mail beim Händler, lehnt die
// Tür den Haken ab, und der Topf bleibt.
func TestTopfwechsel_MailAnDenHaendlerNurAufWunsch(t *testing.T) {
	l := bestellmailLageAnlegen(t, "topfmail")
	testdaten.SetzeBescheidAngaben(t, l.pool) // setzt auch Name und Anschrift der Schule
	post, sitzungen := tuertest.FangeMailAb(t)
	l.srv.Mail = post
	lieferant := testdaten.LegeLieferantAn(t, l.pool, "Buchhandlung-Topf", false)
	if _, err := l.pool.Exec(t.Context(), `UPDATE lieferanten SET kundennummer_schultraeger = 'BIB-Topf' WHERE id = $1`, lieferant); err != nil {
		t.Fatal(err)
	}
	bestellung, _ := l.bestelle(t, lieferant, testdaten.LegeTitelAn(t, l.pool, "LMF-Topfmail"))
	heute := schulzeit.Jetzt().Format("02.01.2006")

	bestellmail := smtptest.WarteAufMail(t, sitzungen)
	if got, want := betreffDer(t, bestellmail), "Buchbestellung Lernmittelfreiheit, 12 % Nachlass, vom "+heute+", Kundennummer K-Buchhandlung-Topf"; got != want {
		t.Errorf("Betreff der Bestellmail %q, erwartet %q", got, want)
	}
	kasten := "Lernmittelfreiheit · Landesmittel\n12 % Nachlass\n1 Titel · 2 Exemplare\n" +
		"Kundennummer K-Buchhandlung-Topf · Bitte die Rechnung mit diesem Vermerk ausstellen\n\nSehr geehrte"
	if text := strings.ReplaceAll(smtptest.TextAusMail(t, bestellmail), "\r\n", "\n"); !strings.HasPrefix(text, kasten) {
		t.Errorf("Text der Bestellmail beginnt nicht mit dem Kasten:\n%s", text)
	}
	kopf := l.kopfDer(t, bestellung)
	if !kopf.PerMailHinaus {
		t.Fatal("Detail: per_mail_hinaus fehlt, obwohl die Bestellmail hinausging")
	}
	// „Topf ändern“ zeigt je Topf den Satz, den die Bestellung bekäme; die Spende wie die Bücherei.
	if want := map[string]int{"land": 12, "schultraeger": 10, "spende": 10}; !maps.Equal(kopf.NachlassJeTopf, want) {
		t.Errorf("Detail: nachlass_je_topf %v, erwartet %v", kopf.NachlassJeTopf, want)
	}

	rec := l.rufe(t, http.MethodPut, "/api/bestellungen/"+bestellung+"/mittel",
		`{"mittel":"schultraeger","grund":"Bücherei","haendler_informieren":true}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"haendler_informiert":true`) {
		t.Fatalf("Topf ändern mit Mail: Status %d: %s", rec.Code, rec.Body.String())
	}
	info := smtptest.WarteAufMail(t, sitzungen)
	if got, want := betreffDer(t, info), "Änderung zur Buchbestellung vom "+heute+": Schülerbücherei, 10 % Nachlass, Kundennummer BIB-Topf"; got != want {
		t.Errorf("Betreff der Mail zum Topfwechsel %q, erwartet %q", got, want)
	}
	for _, soll := range []string{
		"Schülerbücherei · Mittel des Schulträgers\n10 % Nachlass\n1 Titel · 2 Exemplare\nKundennummer BIB-Topf",
		"gehört nicht zur Lernmittelfreiheit, sondern zur Schülerbücherei.",
		"Bitte stellen Sie die Rechnung mit diesem Vermerk aus: Kundennummer BIB-Topf, 10 % Nachlass.",
	} {
		if text := strings.ReplaceAll(smtptest.TextAusMail(t, info), "\r\n", "\n"); !strings.Contains(text, soll) {
			t.Errorf("Mail zum Topfwechsel ohne %q:\n%s", soll, text)
		}
	}
	// Mit dem Topf wechselt der Eigentumsvermerk auf den Aufklebern: Die neuen hängen an der Mail,
	// bei diesem Händler nur der kleine Bogen wie an der Bestellmail.
	if text := smtptest.TextAusMail(t, info); !strings.Contains(text, satzEtikettenImAnhang) {
		t.Errorf("Mail zum Topfwechsel ohne Satz zu den neuen Etiketten:\n%s", text)
	}
	vermerkVorher := bogenTraegt(t, bestellmail, repository.EigentumsvermerkVorgabe)
	if vermerkNachher := bogenTraegt(t, info, repository.EigentumsvermerkVorgabe); !vermerkVorher || vermerkNachher {
		t.Errorf("Vermerk des Landes im Bogen der Bestellung %v, im Bogen der Mail zum Topfwechsel %v; erwartet nur im ersten",
			vermerkVorher, vermerkNachher)
	}
	if strings.Contains(info, "etiketten_gross") {
		t.Error("Die Mail zum Topfwechsel trägt das große Etikett, das dieser Händler nie bekam")
	}
	// Den Kasten zeigt das Mailprogramm aus dem HTML-Teil; beide Mails tragen ihn und enden mit dem
	// Namen der Schule.
	for name, nachricht := range map[string]string{"Bestellmail": bestellmail, "Mail zum Topfwechsel": info} {
		if text := smtptest.TextAusMail(t, nachricht); !strings.HasSuffix(text, "\nDas Bibliotheksteam\r\nTestschule") {
			t.Errorf("%s endet nicht mit dem Namen der Schule:\n%q", name, text)
		}
		if !strings.Contains(nachricht, "Content-Type: text/html; charset=utf-8") {
			t.Errorf("%s ohne HTML-Teil:\n%s", name, smtptest.Kopf(nachricht))
		}
	}

	// Ohne Haken: geändert, keine Mail.
	rec = l.rufe(t, http.MethodPut, "/api/bestellungen/"+bestellung+"/mittel", `{"mittel":"spende","grund":"Förderverein"}`)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"haendler_informiert":false`) {
		t.Fatalf("Topf ändern ohne Mail: Status %d: %s", rec.Code, rec.Body.String())
	}
	select {
	case s := <-sitzungen:
		t.Errorf("Mail ohne Haken verschickt:\n%s", smtptest.Kopf(s.Nachricht))
	case <-time.After(500 * time.Millisecond):
	}

	// Nicht per Mail beim Händler: Der Haken wird abgelehnt, der Topf bleibt.
	if _, err := l.pool.Exec(t.Context(), `UPDATE bestellungen_verlauf SET mail_gescheitert_am = now() WHERE id = $1`, bestellung); err != nil {
		t.Fatal(err)
	}
	if l.kopfDer(t, bestellung).PerMailHinaus {
		t.Error("Detail: per_mail_hinaus trotz gescheitertem Versand")
	}
	rec = l.rufe(t, http.MethodPut, "/api/bestellungen/"+bestellung+"/mittel",
		`{"mittel":"land","grund":"doch Lernmittel","haendler_informieren":true}`)
	if rec.Code != http.StatusBadRequest || !strings.HasPrefix(tuertest.Fehlermeldung(t, rec), "Diese Bestellung ist nicht per Mail beim Händler") {
		t.Errorf("Haken ohne Mail an den Händler: Status %d: %s", rec.Code, rec.Body.String())
	}
	var topf string
	if err := l.pool.QueryRow(t.Context(), `SELECT mittel FROM bestellungen_verlauf WHERE id = $1`, bestellung).Scan(&topf); err != nil {
		t.Fatal(err)
	}
	if topf != "spende" {
		t.Errorf("Topf %q nach abgelehntem Haken, erwartet unverändert spende", topf)
	}

	// Eine Bestellung von vor dem Nachlass behält beim Topfwechsel Summe und Satz: kein Satz je Topf.
	if _, err := l.pool.Exec(t.Context(), `UPDATE bestellungen_verlauf SET nachlass = NULL WHERE id = $1`, bestellung); err != nil {
		t.Fatal(err)
	}
	if got := l.kopfDer(t, bestellung).NachlassJeTopf; got != nil {
		t.Errorf("Detail einer Bestellung ohne Nachlass: nachlass_je_topf %v, erwartet keins", got)
	}
}

// Die Sätze der Mail zum Topfwechsel, wenn sich die Aufkleber ändern.
const (
	satzEtikettenImAnhang   = "Bitte verwenden Sie die Etiketten im Anhang dieser Mail statt der Etiketten zu unserer Bestellung."
	satzEtikettenHinterLink = "Die neuen Etiketten rufen Sie über den Link zu dieser Bestellung ab, den Sie zuletzt von uns bekommen haben"
)

// bogenTraegt sagt, ob der kleine Etikettenbogen an der Mail den Text trägt.
func bogenTraegt(t *testing.T, nachricht, text string) bool {
	t.Helper()
	bogen := smtptest.DateiAusMail(t, nachricht, "etiketten_klein")
	return strings.Contains(strings.Join(pdftest.Texte(t, []byte(bogen)), " "), text)
}

// Beim Hauptlieferanten wartet die Bestellung auf die Bestätigung über ihren Link. Der Link zeigt
// die neuen Etiketten schon: Die Mail verweist dorthin und hängt keinen Bogen an, sonst druckte der
// Händler aus dem Postfach und bestätigte nie. Ändert der Wechsel keinen Aufkleber, sagt die Mail
// nichts zu Etiketten. Ist der Link abgelaufen, hängen beide Bögen an der Mail.
func TestTopfwechsel_EtikettenHinterDemLinkOderImAnhang(t *testing.T) {
	l := bestellmailLageAnlegen(t, "topfmail-link")
	behalteOeffentlicheAdresse(t, l.pool)
	testdaten.SetzeOeffentlicheAdresse(t, l.pool, "https://bib.example.invalid")
	post, sitzungen := tuertest.FangeMailAb(t)
	l.srv.Mail = post
	lieferant := testdaten.LegeLieferantAn(t, l.pool, "Buchhandlung-Link", true)
	if _, err := l.pool.Exec(t.Context(), `UPDATE lieferanten SET kundennummer_schultraeger = 'BIB-Link' WHERE id = $1`, lieferant); err != nil {
		t.Fatal(err)
	}
	bestellung, _ := l.bestelle(t, lieferant, testdaten.LegeTitelAn(t, l.pool, "LMF-Topfmail-Link"))
	if bestellmail := smtptest.WarteAufMail(t, sitzungen); strings.Contains(bestellmail, "etiketten_klein") {
		t.Fatal("Die Bestellmail trägt den Bogen; der Test braucht die Bestellung mit Link")
	}

	wechsle := func(mittel string) (nachricht, text string) {
		t.Helper()
		rec := l.rufe(t, http.MethodPut, "/api/bestellungen/"+bestellung+"/mittel",
			`{"mittel":"`+mittel+`","grund":"Probe","haendler_informieren":true}`)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"haendler_informiert":true`) {
			t.Fatalf("Topf %s: Status %d: %s", mittel, rec.Code, rec.Body.String())
		}
		nachricht = smtptest.WarteAufMail(t, sitzungen)
		return nachricht, smtptest.TextAusMail(t, nachricht)
	}

	nachricht, text := wechsle("schultraeger")
	if !strings.Contains(text, satzEtikettenHinterLink) || strings.Contains(text, satzEtikettenImAnhang) {
		t.Errorf("Link gilt: erwartet nur den Verweis auf den Link:\n%s", text)
	}
	if strings.Contains(nachricht, "etiketten_") {
		t.Error("Link gilt: Die Mail hängt einen Bogen an, obwohl die Bestätigung über den Link aussteht")
	}

	// Schülerbücherei und Spende tragen denselben Vermerk.
	nachricht, text = wechsle("spende")
	if strings.Contains(text, satzEtikettenHinterLink) || strings.Contains(text, satzEtikettenImAnhang) || strings.Contains(nachricht, "etiketten_") {
		t.Errorf("Kein Aufkleber ändert sich, die Mail spricht trotzdem von Etiketten:\n%s", text)
	}

	if _, err := l.pool.Exec(t.Context(),
		`UPDATE bestellungen_verlauf SET token_gueltig_bis = now() - interval '1 minute' WHERE id = $1`, bestellung); err != nil {
		t.Fatal(err)
	}
	nachricht, text = wechsle("land")
	if !strings.Contains(text, satzEtikettenImAnhang) || strings.Contains(text, satzEtikettenHinterLink) {
		t.Errorf("Link abgelaufen: erwartet nur den Satz zum Anhang:\n%s", text)
	}
	for _, bogen := range []string{"etiketten_klein", "etiketten_gross"} {
		if !strings.Contains(nachricht, bogen) {
			t.Errorf("Link abgelaufen: Der Bogen %s hängt nicht an der Mail", bogen)
		}
	}
	if !bogenTraegt(t, nachricht, repository.EigentumsvermerkVorgabe) {
		t.Error("Link abgelaufen: Der neue Bogen trägt den Vermerk des Landes nicht")
	}
}
