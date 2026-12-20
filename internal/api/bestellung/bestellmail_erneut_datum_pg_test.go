package bestellung

import (
	"mime"
	"net/http"
	"net/mail"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/smtptest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Geht die Mail einer Bestellung an einem späteren Tag noch einmal, nennen Betreff und Anlagen
// weiter den Tag der Bestellung: Der Händler ordnet die Mail danach seiner Bestellung zu.
func TestBestellmailErneut_NenntDenTagDerBestellung(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	bestellung, _ := bestellungMitPosition(t, srv, pool, "Datum-Haendler")
	if _, err := pool.Exec(t.Context(), `UPDATE bestellungen_verlauf
		SET bestelldatum = '2026-03-02 09:00:00 Europe/Berlin', mail_gescheitert_am = now() WHERE id = $1`, bestellung); err != nil {
		t.Fatalf("Bestellung zurückdatieren: %v", err)
	}

	postausgang, sitzungen := tuertest.FangeMailAb(t)
	srv.Mail = postausgang
	if rec := rufeBestellTuer(srv.BestellmailErneutSenden(), bestellung); rec.Code != http.StatusOK {
		t.Fatalf("erneut senden: %d %s", rec.Code, rec.Body.String())
	}
	nachricht := smtptest.WarteAufMail(t, sitzungen)

	m, err := mail.ReadMessage(strings.NewReader(nachricht))
	if err != nil {
		t.Fatalf("Nachricht nicht lesbar: %v", err)
	}
	betreff, err := new(mime.WordDecoder).DecodeHeader(m.Header.Get("Subject"))
	if err != nil {
		t.Fatalf("Betreff nicht lesbar: %v", err)
	}
	if !strings.Contains(betreff, "vom 02.03.2026") {
		t.Errorf("der Betreff nennt nicht den Tag der Bestellung: %q", betreff)
	}
	if !strings.Contains(nachricht, "bestellanschreiben_2026-03-02.pdf") {
		t.Error("das Anschreiben heißt nicht nach dem Tag der Bestellung")
	}
	if heute := schulzeit.Jetzt().Format(tuer.DatumsformatISO); strings.Contains(nachricht, "_"+heute+".") {
		t.Errorf("eine Anlage heißt nach dem Tag des Versands (%s)", heute)
	}
}
