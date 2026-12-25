// Package mailservice baut eine Mail mit ihren Anlagen und verschickt sie über den Mailserver
// der Schule, mit erzwungenem STARTTLS. Die Konfiguration kommt aus der Datenbank, ohne
// gespeicherte Zeile aus der Umgebung.
package mailservice

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/x509"
	"errors"
	"fmt"
	"mime"
	"net/mail"
	"strings"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/schulzeit"
)

// errUmbruchInKopfzeile meldet einen Zeilenumbruch in einem Kopfzeilen-Wert.
var errUmbruchInKopfzeile = errors.New("zeilenumbruch im E-Mail-Kopf")

// kopfzeilenWert stellt sicher, dass ein Wert gefahrlos in eine Kopfzeile geschrieben werden
// kann. Ein CR oder LF darin beendet die Kopfzeile vorzeitig, und alles danach liest der
// Mailserver als weitere Kopfzeile; so schmuggelt man ein "Bcc:" in eine Mail, die für einen
// einzigen Empfänger gedacht war.
//
// Für die Empfängeradresse prüft mail.ParseAddress das schon mit (mailservice_test.go: sieben
// Arten des Angriffs werden alle abgewiesen). Die Prüfung steht trotzdem hier an der Stelle, an
// der die Kopfzeile entsteht: Sie gilt auch für Betreff und Absender, und sie überlebt einen
// Umbau, bei dem jemand ParseAddress herausnimmt.
//
// Abgewiesen statt bereinigt: Eine Adresse mit Zeilenumbruch ist ein Angriff oder ein Fehler in
// den Daten, und beides soll auffallen, statt still zurechtgebogen zu werden.
func kopfzeilenWert(feld, wert string) (string, error) {
	if strings.ContainsAny(wert, "\r\n") {
		return "", fmt.Errorf("%w: Feld %q", errUmbruchInKopfzeile, feld)
	}
	return wert, nil
}

// pruefeKopfzeilen prüft die drei Kopfzeilen jeder ausgehenden Mail, der einfachen Testmail hier
// wie der Mail mit Anhängen in mail_sender.go. Ein Zeilenumbruch im Betreff einer Vorlage
// könnte sonst beliebige weitere Kopfzeilen anhängen (Reply-To, ein zweites From, ein
// vorzeitiges Ende des Kopfteils).
//
// Zwei Regeln: Ein Betreff kann aus einer Vorlage in der Datenbank stammen, wo beim Bearbeiten
// leicht ein Umbruch stehen bleibt; der wird geglättet, er ist ein Tippfehler. Eine Adresse mit
// Umbruch wird abgewiesen, sie ist keine Adresse, die man reparieren möchte.
func pruefeKopfzeilen(absender, an, betreff string) (string, string, string, error) {
	betreff = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(betreff)

	felder := []struct {
		name string
		wert *string
	}{{"From", &absender}, {"To", &an}, {"Subject", &betreff}}

	for _, f := range felder {
		geprueft, err := kopfzeilenWert(f.name, *f.wert)
		if err != nil {
			return "", "", "", err
		}
		*f.wert = geprueft
	}
	return absender, an, betreff, nil
}

// schreibeKopf schreibt die Kopfzeilen, die jede Mail trägt, mit den Werten aus
// pruefeKopfzeilen: Absender, Empfänger, Betreff, Datum, Kennung und MIME-Version. Datum und
// Kennung verlangt RFC 5322 (3.6.1, 3.6.4); nicht jeder Mailserver ergänzt sie, und Filter werten
// eine Mail ohne sie als verdächtig. Den Namen im Absender prüft niemand vorher: mail.Address
// kodiert ihn, auch einen Umbruch darin. Den Content-Type schreibt der Rufer.
func schreibeKopf(buf *bytes.Buffer, von mail.Address, an, betreff string) {
	fmt.Fprintf(buf, "From: %s\r\n", brichKopfzeileUm(von.String()))
	fmt.Fprintf(buf, "To: %s\r\n", an)
	fmt.Fprintf(buf, "Subject: %s\r\n", brichKopfzeileUm(mime.QEncoding.Encode("utf-8", betreff)))
	fmt.Fprintf(buf, "Date: %s\r\n", time.Now().In(schulzeit.Zone()).Format(time.RFC1123Z))
	fmt.Fprintf(buf, "Message-ID: <%s@%s>\r\n", rand.Text(), von.Address[strings.LastIndex(von.Address, "@")+1:])
	buf.WriteString("MIME-Version: 1.0\r\n")
}

// brichKopfzeileUm bricht zwischen kodierten Wörtern um. Als solche stehen Zeichen außerhalb von
// ASCII in Betreff und Namen (RFC 2047), denn eine Kopfzeile ist ASCII. Auch ein Betreff aus 255
// Umlauten hebt so keine Zeile über die 998 Zeichen aus RFC 5322.
func brichKopfzeileUm(kodiert string) string {
	return strings.ReplaceAll(kodiert, "?= =?", "?=\r\n =?")
}

// baueTextNachricht setzt eine einfache Textmail zusammen und prüft dabei jede Kopfzeile.
func baueTextNachricht(von mail.Address, an, betreff, text string) ([]byte, error) {
	adresse, an, betreff, err := pruefeKopfzeilen(von.Address, an, betreff)
	if err != nil {
		return nil, err
	}
	von.Address = adresse

	var buf bytes.Buffer
	schreibeKopf(&buf, von, an, betreff)
	buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
	if err := schreibeQuotedPrintable(&buf, text); err != nil {
		return nil, err
	}
	buf.WriteString("\r\n")
	return buf.Bytes(), nil
}

// ErrSMTPVersand markiert jeden Fehler aus dem Gespräch mit dem SMTP-Server, im Unterschied zu
// einer Störung im Programm selbst.
//
// apierrors.AntworteFehler macht aus jedem 500 eine neutrale Meldung („Ein interner
// Serverfehler ist aufgetreten"). Ein Testversand, der den Fehler als 500 zurückgäbe,
// verlöre die Diagnose von BeschreibeSMTPFehler. Am Marker erkennt der Aufrufer den Fehler und
// antwortet mit 502 und der Meldung.
var ErrSMTPVersand = errors.New("SMTP-Versand fehlgeschlagen")

// ErrSMTPAbgelehnt markiert unter den Fehlern mit ErrSMTPVersand die Antwort, mit der der Server
// eine einzelne Nachricht abweist: Empfänger unbekannt, Postfach voll, Nachricht zu groß. Der
// Server arbeitet, die nächste Nachricht kann ankommen; ein Sammelversand bricht deshalb nur ab,
// wenn dieser Marker fehlt.
var ErrSMTPAbgelehnt = errors.New("vom SMTP-Server abgelehnt")

// BeschreibeSMTPFehler übersetzt die Fehler von net/smtp in eine Meldung, die sagt, was zu tun
// ist. Vor allem beim Zertifikat lohnt sich das: Go prüft bei STARTTLS den Hostnamen streng, und
// viele Schulserver liefern ein Zertifikat, das nur auf ihren echten Namen ausgestellt ist (etwa
// srv1.<domain>) und nicht auf den gewohnten Namen smtp.<domain>.
//
// Exportiert für den Test der Tür, die aus dem Marker den Status der Antwort macht
// (internal/api/system/mail_einstellungen_test.go).
func BeschreibeSMTPFehler(adresse string, err error) error {
	var hostFehler x509.HostnameError
	if errors.As(err, &hostFehler) {
		namen := hostFehler.Certificate.DNSNames
		if len(namen) == 0 {
			namen = []string{hostFehler.Certificate.Subject.CommonName}
		}
		return fmt.Errorf(
			"%w (Server %s): Das Zertifikat des Servers gilt für %s, nicht für %q. "+
				"Bitte den SMTP-Host auf einen dieser Namen ändern",
			ErrSMTPVersand, adresse, strings.Join(namen, ", "), hostFehler.Host)
	}
	return fmt.Errorf("%w (Server %s): %w", ErrSMTPVersand, adresse, err)
}

// SendeTestmail verschickt eine einfache Testmail, um die SMTP-Konfiguration zu prüfen. Die
// Konfiguration kommt aus ladeSMTPKonfig, derselben Quelle, aus der jeder echte Versand liest;
// sonst sagte der Knopf etwas über eine Konfiguration, die niemand benutzt. postfach wählt den
// Absender, den der Versuch prüft.
func SendeTestmail(ctx context.Context, pool db.Pool, an string, postfach Postfach) error {
	konfig, err := ladeSMTPKonfig(ctx, pool)
	if err != nil {
		return err
	}
	if !konfig.istKonfiguriert() {
		return fmt.Errorf("%w: kein SMTP-Server hinterlegt", ErrMailNichtKonfiguriert)
	}
	konfig, err = konfig.fuer(postfach)
	if err != nil {
		return err
	}

	von, err := konfig.von()
	if err != nil {
		return err
	}

	gelesenerEmpfaenger, err := mail.ParseAddress(an)
	if err != nil {
		return fmt.Errorf("ungültige Empfänger-E-Mail-Adresse: %w", err)
	}
	an = gelesenerEmpfaenger.Address

	betreff := "Test-E-Mail der Schulbibliothek"
	text := "Dies ist eine automatisch generierte Test-E-Mail zur Überprüfung der SMTP-Konfiguration."
	if postfach == PostfachPortal {
		betreff = "Test-E-Mail der Schulbibliothek vom zweiten Absender"
	}

	rohtext, err := baueTextNachricht(von, an, betreff, text)
	if err != nil {
		return err
	}

	// Derselbe Weg wie jede echte Mail, sonst sagte der Knopf etwas über Code, den der Mahnlauf
	// gar nicht ausführt.
	return versendeUeberSMTP(konfig, von.Address, []string{an}, rohtext)
}
