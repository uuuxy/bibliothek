package smtptest

import (
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"
)

// TextAusMail liefert den Text der Nachricht, wie ihn der Empfänger liest. Der Text geht in
// quoted-printable hinaus: Umlaute stehen dort als =C3=BC, und eine lange Zeile ist mit „=“
// umbrochen; ein Satz oder ein Link lässt sich im rohen Inhalt deshalb nicht finden.
func TextAusMail(t *testing.T, nachricht string) string {
	t.Helper()
	m, err := mail.ReadMessage(strings.NewReader(nachricht))
	if err != nil {
		t.Fatalf("Nachricht nicht lesbar: %v", err)
	}
	art, parameter, err := mime.ParseMediaType(m.Header.Get("Content-Type"))
	if err != nil {
		t.Fatalf("Content-Type nicht lesbar: %v", err)
	}
	if !strings.HasPrefix(art, "multipart/") {
		return leseText(t, m.Body, m.Header.Get("Content-Transfer-Encoding"))
	}
	return textAusTeilen(t, m.Body, parameter["boundary"])
}

// textAusTeilen sucht den Textteil, auch in einem verschachtelten Teil: Mit HTML steht der Text
// in multipart/alternative.
func textAusTeilen(t *testing.T, rumpf io.Reader, grenze string) string {
	t.Helper()
	teile := multipart.NewReader(rumpf, grenze)
	for {
		teil, err := teile.NextPart()
		if err != nil {
			t.Fatalf("kein Textteil in der Nachricht: %v", err)
		}
		art, parameter, err := mime.ParseMediaType(teil.Header.Get("Content-Type"))
		if err != nil {
			t.Fatalf("Teil ohne lesbaren Content-Type: %v", err)
		}
		switch {
		case art == "text/plain":
			// multipart.Reader entfernt quoted-printable selbst und löscht dabei die Kopfzeile.
			return leseText(t, teil, teil.Header.Get("Content-Transfer-Encoding"))
		case strings.HasPrefix(art, "multipart/"):
			return textAusTeilen(t, teil, parameter["boundary"])
		}
	}
}

func leseText(t *testing.T, rumpf io.Reader, kodierung string) string {
	t.Helper()
	if strings.EqualFold(kodierung, "quoted-printable") {
		rumpf = quotedprintable.NewReader(rumpf)
	}
	text, err := io.ReadAll(rumpf)
	if err != nil {
		t.Fatalf("Text nicht lesbar: %v", err)
	}
	return string(text)
}
