package mailservice

// Diese Tests halten die eine Antwort auf die Frage fest, womit verschickt wird: Die gespeicherte
// Konfiguration gewinnt, die Umgebung trägt nur, solange nichts gespeichert ist.

import (
	"context"
	"errors"
	"testing"

	"bibliothek/internal/crypto"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/testweg"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v6"
)

const testSchluessel = "0123456789abcdef0123456789abcdef" // 32 Zeichen für AES-256

func attrappe(t *testing.T) pgxmock.PgxPoolIface {
	t.Helper()
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}
	t.Cleanup(mock.Close)
	return mock
}

// erwarteKonfig lässt die gespeicherte Zeile und danach den Namen der Schule lesen.
func erwarteKonfig(mock pgxmock.PgxPoolIface, zeile *pgxmock.Rows) {
	mock.ExpectQuery(`SELECT smtp_host`).WillReturnRows(zeile)
	erwarteSchule(mock)
}

func erwarteSchule(mock pgxmock.PgxPoolIface) {
	mock.ExpectQuery(testweg.SQLEinstellungen).
		WillReturnRows(pgxmock.NewRows([]string{"schluessel", "wert"}).AddRow("schule_name", testdaten.ZeigerAuf(" Musterschule ")))
}

func konfigZeile(host, port, benutzer string, passwort []byte, absender string) *pgxmock.Rows {
	return konfigZeileMitPortal(gespeicherteZeile{host: host, port: port, benutzer: benutzer, passwort: passwort, absender: absender})
}

// gespeicherteZeile sind die Werte der Konfigurationszeile, die ladeSMTPKonfig liest; was fehlt,
// bleibt leer.
type gespeicherteZeile struct {
	host, port, benutzer, absender string
	passwort                       []byte
	portalAbsender, portalBenutzer string
	portalPasswort                 []byte
}

// konfigZeileMitPortal ist die gespeicherte Zeile samt dem zweiten Absender, der ab Werk die Mails
// aus Mein Portal nimmt.
func konfigZeileMitPortal(z gespeicherteZeile) *pgxmock.Rows {
	return pgxmock.NewRows([]string{"smtp_host", "smtp_port", "smtp_user", "smtp_password_encrypted", "sender_email",
		"portal_absender_email", "portal_smtp_benutzer", "portal_smtp_passwort_verschluesselt", "portal_absender_fuer",
		"webmail_adresse", "webmail_benutzer", "webmail_passwort_verschluesselt"}).
		AddRow(z.host, z.port, z.benutzer, z.passwort, z.absender, z.portalAbsender, z.portalBenutzer, z.portalPasswort, []string{"portal"},
			"", "", []byte{})
}

// Der Kernfall: Was der Admin gespeichert hat, gilt, auch wenn in der Umgebung noch
// etwas anderes steht (auf dem Schulserver steht dort die alte Konfiguration).
func TestLadeSMTPKonfigGespeichertesGewinnt(t *testing.T) {
	t.Setenv("APP_ENCRYPTION_KEY", testSchluessel)
	t.Setenv("SMTP_HOST", "alt.example.de")
	t.Setenv("SMTP_PORT", "25")
	t.Setenv("SMTP_FROM", "alt@example.de")

	verschluesselt, err := crypto.Verschluessele([]byte("geheim123"))
	if err != nil {
		t.Fatalf("Verschlüsseln: %v", err)
	}

	mock := attrappe(t)
	erwarteKonfig(mock, konfigZeile("smtp.schule.de", "587", "bib", verschluesselt, "bib@schule.de"))

	konfig, err := ladeSMTPKonfig(context.Background(), mock)
	if err != nil {
		t.Fatalf("ladeSMTPKonfig: %v", err)
	}

	if konfig.adresse() != "smtp.schule.de:587" {
		t.Errorf("adresse() = %q, erwartet smtp.schule.de:587", konfig.adresse())
	}
	if konfig.Absender != "bib@schule.de" {
		t.Errorf("Absender = %q — die Umgebung hat gewonnen", konfig.Absender)
	}
	if konfig.AbsenderName != "Musterschule" {
		t.Errorf("AbsenderName = %q, erwartet den Namen der Schule", konfig.AbsenderName)
	}
	if konfig.Benutzer != "bib" {
		t.Errorf("Benutzer = %q, erwartet bib", konfig.Benutzer)
	}
	if konfig.Passwort != "geheim123" {
		t.Errorf("Passwort wurde nicht entschlüsselt: %q", konfig.Passwort)
	}
	if konfig.auth() == nil {
		t.Error("mit Benutzer und Passwort muss eine SMTP-Auth entstehen")
	}
}

// Solange nichts gespeichert ist, trägt die Umgebung weiter, sonst stünde eine
// frische Datenbank ohne Mailversand da.
func TestLadeSMTPKonfigFaelltAufUmgebungZurueck(t *testing.T) {
	t.Setenv("SMTP_HOST", "smtp.umgebung.de")
	t.Setenv("SMTP_PORT", "")
	t.Setenv("SMTP_USER", "bib@umgebung.de")
	t.Setenv("SMTP_PASSWORD", "")
	t.Setenv("SMTP_FROM", "")

	mock := attrappe(t)
	erwarteKonfig(mock, konfigZeile("", "", "", nil, ""))

	konfig, err := ladeSMTPKonfig(context.Background(), mock)
	if err != nil {
		t.Fatalf("ladeSMTPKonfig: %v", err)
	}

	if konfig.adresse() != "smtp.umgebung.de:587" {
		t.Errorf("adresse() = %q, erwartet smtp.umgebung.de:587 (Port-Vorgabe)", konfig.adresse())
	}
	// Ohne SMTP_FROM ist der Benutzer die beste verfügbare Absenderadresse.
	if konfig.Absender != "bib@umgebung.de" {
		t.Errorf("Absender = %q, erwartet bib@umgebung.de", konfig.Absender)
	}
}

// Gibt es die gespeicherte Zeile nicht oder lässt sie sich nicht lesen, trägt die Umgebung, und
// das Laden ist kein Fehler: Ein Mahnlauf scheitert nicht an einer frischen Datenbank.
func TestLadeSMTPKonfigOhneZeileTraegtDieUmgebung(t *testing.T) {
	t.Setenv("SMTP_HOST", "smtp.umgebung.de")
	t.Setenv("SMTP_PORT", "2525")
	t.Setenv("SMTP_FROM", "bib@umgebung.de")

	mock := attrappe(t)
	mock.ExpectQuery(`SELECT smtp_host`).WillReturnError(pgx.ErrNoRows)
	erwarteSchule(mock)

	konfig, err := ladeSMTPKonfig(context.Background(), mock)
	if err != nil {
		t.Fatalf("ladeSMTPKonfig: %v", err)
	}
	if konfig.adresse() != "smtp.umgebung.de:2525" || konfig.Absender != "bib@umgebung.de" || konfig.AbsenderName != "Musterschule" {
		t.Errorf("Konfiguration %+v, erwartet die der Umgebung mit dem Namen der Schule", konfig)
	}
}

// Ein gespeicherter Server ohne Port und ohne Absender bekommt die Vorgaben: Port 587 und die
// Absenderadresse des Programms. Ohne Benutzer und Passwort entsteht keine Anmeldung.
func TestLadeSMTPKonfigErgaenztPortUndAbsender(t *testing.T) {
	t.Setenv("SMTP_HOST", "smtp.umgebung.de")
	t.Setenv("SMTP_FROM", "bib@umgebung.de")

	mock := attrappe(t)
	erwarteKonfig(mock, konfigZeile(" smtp.schule.de ", " ", "", nil, " "))

	konfig, err := ladeSMTPKonfig(context.Background(), mock)
	if err != nil {
		t.Fatalf("ladeSMTPKonfig: %v", err)
	}
	if konfig.adresse() != "smtp.schule.de:587" {
		t.Errorf("adresse() = %q, erwartet smtp.schule.de:587", konfig.adresse())
	}
	if konfig.Absender != absenderVorgabe {
		t.Errorf("Absender = %q, erwartet die Vorgabe %q", konfig.Absender, absenderVorgabe)
	}
	if konfig.auth() != nil {
		t.Error("ohne Benutzer und Passwort darf keine SMTP-Auth entstehen")
	}
}

// Sind die Einstellungen nicht lesbar, geht die Mail ohne den Namen der Schule hinaus: Gerade ein
// Alarm muss dann noch ankommen.
func TestLadeSMTPKonfigOhneLesbareEinstellungenBleibtDieAdresse(t *testing.T) {
	mock := attrappe(t)
	mock.ExpectQuery(`SELECT smtp_host`).WillReturnRows(konfigZeile("smtp.schule.de", "587", "", nil, "bib@schule.de"))
	mock.ExpectQuery(testweg.SQLEinstellungen).WillReturnError(errors.New("verbindung abgerissen"))

	konfig, err := ladeSMTPKonfig(context.Background(), mock)
	if err != nil {
		t.Fatalf("ladeSMTPKonfig: %v, erwartet die Konfiguration ohne Namen", err)
	}
	von, err := konfig.von()
	if err != nil {
		t.Fatalf("von: %v", err)
	}
	if got := von.String(); got != "<bib@schule.de>" {
		t.Errorf("Absender = %s, erwartet nur die Adresse", got)
	}
}

// Ein unlesbares Passwort heißt: Der APP_ENCRYPTION_KEY ist nicht mehr derselbe. Das
// muss auffallen und darf nicht still auf die Umgebung ausweichen, sonst verschickt das
// Programm über einen anderen Server als den, der im Formular steht.
func TestLadeSMTPKonfigMeldetUnlesbaresPasswort(t *testing.T) {
	t.Setenv("APP_ENCRYPTION_KEY", testSchluessel)
	t.Setenv("SMTP_HOST", "smtp.umgebung.de")

	mock := attrappe(t)
	mock.ExpectQuery(`SELECT smtp_host`).
		WillReturnRows(konfigZeile("smtp.schule.de", "587", "bib", []byte("kein-gueltiger-geheimtext"), "bib@schule.de"))

	if _, err := ladeSMTPKonfig(context.Background(), mock); err == nil {
		t.Fatal("ladeSMTPKonfig(…) bei unlesbarem Passwort = nil, erwartet einen Fehler")
	}
}

// istKonfiguriert entscheidet, ob ein Versand versucht oder übersprungen wird. Die
// Platzhalter stammen aus der Beispielkonfiguration; ein Versuch, einen Host namens "Ihr
// SMTP-Host" zu erreichen, hilft niemandem.
func TestIstKonfiguriert(t *testing.T) {
	faelle := map[string]struct {
		konfig SMTPKonfig
		want   bool
	}{
		"vollständig":       {SMTPKonfig{Host: "smtp.schule.de", Port: "587"}, true},
		"ohne Host":         {SMTPKonfig{Port: "587"}, false},
		"ohne Port":         {SMTPKonfig{Host: "smtp.schule.de"}, false},
		"Platzhalter-Host":  {SMTPKonfig{Host: "Ihr SMTP-Host", Port: "587"}, false},
		"Platzhalter-Pass":  {SMTPKonfig{Host: "smtp.schule.de", Port: "587", Passwort: "IhrPasswort"}, false},
		"Beispiel-Passwort": {SMTPKonfig{Host: "smtp.schule.de", Port: "587", Passwort: "secret"}, false},
		// Ein echtes Passwort darf das Wort enthalten; nur der ganze Beispielwert gilt als Platzhalter.
		"Passwort mit dem Wort": {SMTPKonfig{Host: "smtp.schule.de", Port: "587", Passwort: "MeinPasswort2026!"}, true},
		"Passwort mit secret":   {SMTPKonfig{Host: "smtp.schule.de", Port: "587", Passwort: "secret-7Kq"}, true},
	}

	for name, f := range faelle {
		t.Run(name, func(t *testing.T) {
			if got := f.konfig.istKonfiguriert(); got != f.want {
				t.Errorf("istKonfiguriert() = %v, erwartet %v", got, f.want)
			}
		})
	}
}
