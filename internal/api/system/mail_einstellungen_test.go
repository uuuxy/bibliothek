package system

// Der Testversand ist der einzige Knopf, mit dem ein Admin die SMTP-Konfiguration prüfen
// kann. Sein Wert hängt vollständig daran, dass 200 wirklich "versendet" heißt und ein
// Fehlschlag sagt, was schiefgelaufen ist.
//
// Warum hier ein echter (falscher) SMTP-Server läuft und nicht in der E2E-Suite:
// Die lokale Stack-Konfiguration zeigt auf den Schulserver — ein E2E-Test, der den
// Versandweg wirklich durchläuft, würde echte Mails verschicken. internal/smtptest
// nimmt die Nachricht an, ohne sie irgendwohin zu liefern, und lässt sich danach
// befragen, was tatsächlich über die Leitung ging.

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/mailservice"
	"bibliothek/internal/repository"
	"bibliothek/internal/smtptest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/testweg"
	"bibliothek/internal/tuertest"

	"github.com/pashagolub/pgxmock/v6"
)

func mailTestTueren(t *testing.T) (*Tueren, pgxmock.PgxPoolIface) {
	t.Helper()
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}
	t.Cleanup(mock.Close)
	return &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}}, mock
}

// erwarteMailKonfig legt die gespeicherte SMTP-Konfiguration samt dem Namen der Schule für einen
// Aufruf fest.
func erwarteMailKonfig(mock pgxmock.PgxPoolIface, host, port, absender string) {
	erwarteMailKonfigMitPortal(mock, host, port, absender, "")
}

// erwarteMailKonfigMitPortal legt zusätzlich den Absender der Mails aus Mein Portal fest, ohne
// eigenen Zugang.
func erwarteMailKonfigMitPortal(mock pgxmock.PgxPoolIface, host, port, absender, portalAbsender string) {
	mock.ExpectQuery(`SELECT smtp_host`).
		WillReturnRows(pgxmock.NewRows([]string{"smtp_host", "smtp_port", "smtp_user", "smtp_password_encrypted", "sender_email",
			"portal_absender_email", "portal_smtp_benutzer", "portal_smtp_passwort_verschluesselt", "portal_absender_fuer",
			"webmail_adresse", "webmail_benutzer", "webmail_passwort_verschluesselt"}).
			AddRow(host, port, "", []byte{}, absender, portalAbsender, "", []byte{}, []string{"portal"}, "", "", []byte{}))
	mock.ExpectQuery(testweg.SQLEinstellungen).
		WillReturnRows(pgxmock.NewRows([]string{"schluessel", "wert"}).AddRow("schule_name", testdaten.ZeigerAuf("Musterschule")))
}

func sendeTestmail(t *testing.T, s *Tueren, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/admin/settings/mail/test", strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.TestmailSenden()(rec, req)
	return rec
}

// Der eigentliche Beweis: 200 bedeutet, dass eine Nachricht wirklich über SMTP
// hinausgegangen ist — mit genau einem Empfänger und ohne geschmuggelte Kopfzeile.
func TestTestmailSenden_VersendetUeberSMTPUndMeldetDann200(t *testing.T) {
	// Testserver ohne STARTTLS — siehe mailservice.sichereVerbindung.
	t.Setenv("SMTP_ALLOW_PLAINTEXT", "true")
	host, port, sitzungen := smtptest.Starte(t, smtptest.Normal)
	s, mock := mailTestTueren(t)
	erwarteMailKonfig(mock, host, port, "bibliothek@schule.de")

	rec := sendeTestmail(t, s, `{"to":"admin@schule.de"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("rec.Code = %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Konfiguration wurde nicht gelesen: %v", err)
	}

	sitzung := <-sitzungen
	if len(sitzung.Empfaenger) != 1 || sitzung.Empfaenger[0] != "admin@schule.de" {
		t.Fatalf("Empfänger am Server = %v, erwartet genau [admin@schule.de]", sitzung.Empfaenger)
	}
	for _, want := range []string{`From: "Musterschule" <bibliothek@schule.de>`, "To: admin@schule.de", "Subject: Test-E-Mail"} {
		if !strings.Contains(sitzung.Nachricht, want) {
			t.Errorf("Nachricht enthält %q nicht:\n%s", want, sitzung.Nachricht)
		}
	}
}

// Ein unerreichbarer Server ist der häufigste Fall (falscher Port, Tippfehler im
// Host) — und der, an dem sich zeigt, ob die Diagnose beim Admin ankommt: Als 500
// dampft apierrors sie auf "Ein interner Serverfehler ist aufgetreten" ein.
func TestTestmailSenden_SMTPFehlerKommtLesbarBeimAdminAn(t *testing.T) {
	host, port := smtptest.GeschlossenerPort(t)
	s, mock := mailTestTueren(t)
	erwarteMailKonfig(mock, host, port, "bibliothek@schule.de")

	rec := sendeTestmail(t, s, `{"to":"admin@schule.de"}`)

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("rec.Code = %d, erwartet 502 (Zielserver versagt): %s", rec.Code, rec.Body.String())
	}
	meldung := tuertest.Fehlermeldung(t, rec)
	if !strings.Contains(meldung, host+":"+port) {
		t.Errorf("Meldung nennt den Server nicht: %q", meldung)
	}
	if strings.Contains(meldung, "Datenbankfehler") {
		t.Errorf("SMTP-Fehler als Datenbankfehler ausgeliefert: %q", meldung)
	}
}

// Der echte Versand (Mahnungen, Abgänger, Bestellungen) benutzt die in der Oberfläche
// gespeicherte Konfiguration, nicht die Umgebungsvariablen des Containers. Sonst änderte, wer
// den SMTP-Server im Admin-Bereich umstellt, am Versand nichts, und der Test-Knopf bestätigte
// eine Konfiguration, die kein Mahnlauf benutzt. Deshalb steht hier die Umgebung absichtlich
// auf einem falschen Server: Landet die Mail trotzdem beim Test-SMTP aus der Datenbank, ist die
// Frage beantwortet.
func TestSende_BenutztDieGespeicherteKonfiguration(t *testing.T) {
	// Testserver ohne STARTTLS — siehe mailservice.sichereVerbindung.
	t.Setenv("SMTP_ALLOW_PLAINTEXT", "true")
	host, port, sitzungen := smtptest.Starte(t, smtptest.Normal)

	t.Setenv("SMTP_HOST", "sollte-nicht-benutzt-werden.invalid")
	t.Setenv("SMTP_PORT", "2525")
	t.Setenv("SMTP_FROM", "umgebung@schule.de")

	_, mock := mailTestTueren(t)
	erwarteMailKonfig(mock, host, port, "gespeichert@schule.de")
	post := mailservice.NewPostausgang(mailservice.KonfigAusDatenbank(mock))

	err := post.Sende(t.Context(), mailservice.Nachricht{An: "lehrerin@schule.de", Betreff: "Mahnliste 5b", Text: "Anbei die Liste."})
	if err != nil {
		t.Fatalf("Versand fehlgeschlagen: %v", err)
	}

	sitzung := <-sitzungen
	if len(sitzung.Empfaenger) != 1 || sitzung.Empfaenger[0] != "lehrerin@schule.de" {
		t.Fatalf("Empfänger am Server = %v, erwartet [lehrerin@schule.de]", sitzung.Empfaenger)
	}
	if !strings.Contains(sitzung.Nachricht, `From: "Musterschule" <gespeichert@schule.de>`) {
		t.Errorf("Absender kommt nicht aus der gespeicherten Konfiguration:\n%s", sitzung.Nachricht)
	}
	if strings.Contains(sitzung.Nachricht, "umgebung@schule.de") {
		t.Errorf("Absender aus der Umgebung hat gewonnen:\n%s", sitzung.Nachricht)
	}
}

// Ohne hinterlegten Server ist der Versand keine Störung, sondern eine offene
// Einstellung: 503 mit Klartext, nicht 500 mit "Datenbankfehler".
func TestSende_OhneKonfigurationMeldetOffeneEinstellung(t *testing.T) {
	t.Setenv("SMTP_HOST", "")
	t.Setenv("SMTP_PORT", "")
	t.Setenv("SMTP_FROM", "")
	t.Setenv("SMTP_USER", "")

	ausUmgebung := func(context.Context) (mailservice.SMTPKonfig, error) { return mailservice.KonfigAusUmgebung(), nil }
	err := mailservice.NewPostausgang(ausUmgebung).Sende(t.Context(), mailservice.Nachricht{An: "lehrerin@schule.de", Betreff: "x", Text: "y"})
	if !errors.Is(err, mailservice.ErrMailNichtKonfiguriert) {
		t.Fatalf("Fehler = %v, erwartet ErrMailNichtKonfiguriert", err)
	}
	if mailFehlerStatus(err) != http.StatusServiceUnavailable {
		t.Errorf("Status = %d, erwartet 503", mailFehlerStatus(err))
	}
}

// Beim Speichern gilt für den Absender dasselbe wie für den Empfänger: Eine Adresse
// mit Tippfehler kam bisher in die Datenbank und fiel erst im Testversand auf — als
// 500, die der Admin als Datenbankfehler zu lesen bekam, obwohl sein eigenes Feld
// die Ursache war. Leer bleibt erlaubt (der Versand setzt seinen Standardabsender).
func TestMailEinstellungenSchreiben_UnbrauchbarerAbsenderKommtNichtInDieDatenbank(t *testing.T) {
	s, mock := mailTestTueren(t)
	repo := repository.NewMailEinstellungsAbfragen(mock)

	req := httptest.NewRequest(http.MethodPut, "/api/admin/settings/mail",
		strings.NewReader(`{"smtp_host":"smtp.schule.de","smtp_port":"587","sender_email":"bibliothek(at)schule.de"}`))
	rec := httptest.NewRecorder()
	s.MailEinstellungenSchreiben(repo)(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("rec.Code = %d, erwartet 400: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(tuertest.Fehlermeldung(t, rec), "Absender") {
		t.Errorf("Meldung benennt das Feld nicht: %q", tuertest.Fehlermeldung(t, rec))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unbrauchbarer Absender wurde trotzdem geschrieben: %v", err)
	}
}

// Kein Empfänger, keine Verbindung: Der Fehler steht vor der SMTP-Sitzung, nicht
// erst darin — sonst hinge die Meldung von der Laune des Zielservers ab.
func TestTestmailSenden_OhneEmpfaengerKeinVerbindungsversuch(t *testing.T) {
	for name, body := range map[string]string{
		"leer":            `{"to":""}`,
		"nur Leerzeichen": `{"to":"   "}`,
		"Feld fehlt":      `{}`,
	} {
		t.Run(name, func(t *testing.T) {
			s, mock := mailTestTueren(t)

			rec := sendeTestmail(t, s, body)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("rec.Code = %d, erwartet 400: %s", rec.Code, rec.Body.String())
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("DB darf ohne Empfänger nicht berührt werden: %v", err)
			}
		})
	}
}

// Eine unbrauchbare Adresse ist ein Eingabefehler des Admins (400) und keine
// Serverstörung (500) — nur so unterscheidet das Formular sie von einem SMTP-Ausfall.
// Die letzte Variante ist der Kopfzeilen-Schmuggel aus dem CodeQL-Fund.
func TestTestmailSenden_UnbrauchbareAdresseIstEinEingabefehler(t *testing.T) {
	for name, adresse := range map[string]string{
		"ohne @":              `kein-empfaenger`,
		"nur Name":            `Admin`,
		"zwei Adressen":       `a@schule.de, b@schule.de`,
		"Bcc eingeschmuggelt": `admin@schule.de>\r\nBcc: mitleser@example.com`,
	} {
		t.Run(name, func(t *testing.T) {
			s, mock := mailTestTueren(t)

			rec := sendeTestmail(t, s, `{"to":"`+adresse+`"}`)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("rec.Code = %d, erwartet 400: %s", rec.Code, rec.Body.String())
			}
			if !strings.Contains(tuertest.Fehlermeldung(t, rec), "Empfänger") {
				t.Errorf("Meldung benennt das Feld nicht: %q", tuertest.Fehlermeldung(t, rec))
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("DB darf für eine unbrauchbare Adresse nicht berührt werden: %v", err)
			}
		})
	}
}

// mailFehlerStatus ist die Weiche, an der die SMTP-Diagnose überlebt oder stirbt:
// apierrors ersetzt bei 500 jede Meldung durch „Ein interner Serverfehler ist aufgetreten" und
// reicht sie bei jedem anderen Status durch.
func TestMailFehlerStatus(t *testing.T) {
	smtpFehler := mailservice.BeschreibeSMTPFehler("smtp.schule.de:587", errors.New("535 5.7.8 Zugangsdaten abgelehnt"))
	if got := mailFehlerStatus(smtpFehler); got != http.StatusBadGateway {
		t.Errorf("mailFehlerStatus(smtpFehler) = %v, erwartet %v: Zielserver versagt → 502, damit die Meldung beim Admin ankommt", got, http.StatusBadGateway)
	}

	if got := mailFehlerStatus(errors.New("vorlage nicht gefunden")); got != http.StatusInternalServerError {
		t.Errorf("mailFehlerStatus(errors.New(\"vorlage nicht gefunden\")) = %v, erwartet %v: eigene Störung bleibt 500 und wird bewusst neutralisiert", got, http.StatusInternalServerError)
	}
}
