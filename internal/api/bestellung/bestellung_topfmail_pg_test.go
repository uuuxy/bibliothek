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

	"bibliothek/internal/pkg/schulzeit"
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
	// Den Kasten zeigt das Mailprogramm aus dem HTML-Teil; beide Mails tragen ihn.
	for name, nachricht := range map[string]string{"Bestellmail": bestellmail, "Mail zum Topfwechsel": info} {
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
