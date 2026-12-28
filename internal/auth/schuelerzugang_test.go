package auth

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/apierrors"
	"bibliothek/internal/ldaptest"

	"github.com/golang-jwt/jwt/v5"
)

const (
	testSchuelerDN       = "cn=Muster,ou=schueler,dc=schule,dc=test"
	testSchuelerPasswort = "kind-geheim"
)

// verzeichnisMitSchueler führt genau ein Kind unter dem Benutzernamen mia.muster.
func verzeichnisMitSchueler() *ldaptest.Verzeichnis {
	return &ldaptest.Verzeichnis{
		Treffer: func(_, filter string) []string {
			if strings.EqualFold(filter, "(sAMAccountName=mia.muster)") {
				return []string{testSchuelerDN}
			}
			return nil
		},
		Passwoerter: map[string]string{testSchuelerDN: testSchuelerPasswort},
		Felder: map[string]map[string]string{testSchuelerDN: {
			"givenname": "Mia Sophie", "sn": "Muster", "streetAddress": "07A", "postOfficeBox": "2014-02-03",
		}},
	}
}

// schuelerAnmeldung liefert eine Anmeldung, die eine Absage nicht zurückhält.
func schuelerAnmeldung(t *testing.T) *Anmeldung {
	t.Helper()
	a, _ := newTestAnmeldung(t, 12*time.Hour)
	a.absageFrist = 0
	return a
}

// pruefeStatus verlangt eine Fehlerantwort mit dem Status.
func pruefeStatus(t *testing.T, err error, status int) {
	t.Helper()
	var fehler *apierrors.Fehler
	if !errors.As(err, &fehler) || fehler.Status != status {
		t.Fatalf("PruefeSchuelerZugang(…) = %v, erwartet Status %d", err, status)
	}
}

func TestPruefeSchuelerZugang_LiefertNameUndKlasse(t *testing.T) {
	want := VerzeichnisPerson{Vorname: "Mia Sophie", Nachname: "Muster", Klasse: "07A"}
	t.Run("das Dienstkonto liest die Angaben", func(t *testing.T) {
		ldaptest.Starte(t, verzeichnisMitSchueler())
		got, err := schuelerAnmeldung(t).PruefeSchuelerZugang(context.Background(), " mia.muster ", testSchuelerPasswort)
		if err != nil || got != want {
			t.Errorf("PruefeSchuelerZugang(…) = %+v, %v, erwartet %+v", got, err, want)
		}
	})
	t.Run("nur das Kind selbst darf sie lesen", func(t *testing.T) {
		v := verzeichnisMitSchueler()
		v.NurSelbstLesbar = true
		ldaptest.Starte(t, v)
		got, err := schuelerAnmeldung(t).PruefeSchuelerZugang(context.Background(), "mia.muster", testSchuelerPasswort)
		if err != nil || got != want {
			t.Errorf("PruefeSchuelerZugang(…) = %+v, %v, erwartet %+v", got, err, want)
		}
	})
	// Eine Lehrkraft hat dort keine Klasse; angemeldet ist sie trotzdem, wen sie meint, entscheidet
	// die Zuordnung.
	t.Run("ohne Klasse", func(t *testing.T) {
		v := verzeichnisMitSchueler()
		delete(v.Felder[testSchuelerDN], "streetAddress")
		ldaptest.Starte(t, v)
		got, err := schuelerAnmeldung(t).PruefeSchuelerZugang(context.Background(), "mia.muster", testSchuelerPasswort)
		if err != nil || got.Klasse != "" || got.Nachname != "Muster" {
			t.Errorf("PruefeSchuelerZugang(…) = %+v, %v, erwartet den Namen ohne Klasse", got, err)
		}
	})
}

func TestPruefeSchuelerZugang_Absage(t *testing.T) {
	faelle := []struct {
		name, kennung, passwort string
	}{
		{"falsches Passwort", "mia.muster", "falsch"},
		{"leeres Passwort", "mia.muster", ""},
		{"unbekannter Benutzername", "max.muster", testSchuelerPasswort},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			ldaptest.Starte(t, verzeichnisMitSchueler())
			_, err := schuelerAnmeldung(t).PruefeSchuelerZugang(context.Background(), f.kennung, f.passwort)
			pruefeStatus(t, err, http.StatusUnauthorized)
		})
	}
	t.Run("Ausfall", func(t *testing.T) {
		ldaptest.Starte(t, verzeichnisMitSchueler())
		t.Setenv("LDAP_BIND_PASSWORT", "veraltet")
		_, err := schuelerAnmeldung(t).PruefeSchuelerZugang(context.Background(), "mia.muster", testSchuelerPasswort)
		pruefeStatus(t, err, http.StatusServiceUnavailable)
	})
}

// Eine Absage kommt nicht vor der Mindestdauer, sonst verriete die Zeit, welchen Benutzernamen es
// gibt.
func TestPruefeSchuelerZugang_AbsageWartet(t *testing.T) {
	ldaptest.Starte(t, verzeichnisMitSchueler())
	a := schuelerAnmeldung(t)
	a.absageFrist = 300 * time.Millisecond
	beginn := time.Now()
	_, err := a.PruefeSchuelerZugang(context.Background(), "max.muster", testSchuelerPasswort)
	pruefeStatus(t, err, http.StatusUnauthorized)
	if dauer := time.Since(beginn); dauer < a.absageFrist {
		t.Errorf("Absage nach %v, erwartet frühestens nach %v", dauer, a.absageFrist)
	}
}

// Nach fünf Fehlversuchen kommt kein Bind mehr beim Verzeichnisdienst an, gleich wie der
// Benutzername geschrieben ist: Ein sechster könnte das Kind überall an der Schule aussperren. Die
// Anmeldung des Personals zählt für sich.
func TestPruefeSchuelerZugang_BremseJeBenutzername(t *testing.T) {
	v := verzeichnisMitSchueler()
	ldaptest.Starte(t, v)
	a := schuelerAnmeldung(t)
	for _, kennung := range []string{"mia.muster", "Mia.Muster", "MIA.MUSTER", " mia.muster", "mia.muster "} {
		_, err := a.PruefeSchuelerZugang(context.Background(), kennung, "falsch")
		pruefeStatus(t, err, http.StatusUnauthorized)
	}
	binds, _, _ := v.Gesehen()
	versuche := len(slices.DeleteFunc(binds, func(dn string) bool { return dn != testSchuelerDN }))
	if versuche != 5 {
		t.Fatalf("%d Binds als das Kind, erwartet 5", versuche)
	}

	_, err := a.PruefeSchuelerZugang(context.Background(), "mia.muster", testSchuelerPasswort)
	pruefeStatus(t, err, http.StatusTooManyRequests)
	if danach, _, _ := v.Gesehen(); len(danach) != 10 {
		t.Errorf("Binds = %q, erwartet keinen nach dem fünften Fehlversuch", danach)
	}
	if !a.bremse.belege("mia.muster") {
		t.Error("die Bremse des Personals zählt die Fehlversuche der Schüler mit")
	}
}

func TestSchuelerToken(t *testing.T) {
	a := schuelerAnmeldung(t)
	token, err := a.ErzeugeSchuelerToken("leser-1")
	if err != nil {
		t.Fatalf("ErzeugeSchuelerToken: %v", err)
	}
	if got, ok := a.PruefeSchuelerToken(token); !ok || got != "leser-1" {
		t.Errorf("PruefeSchuelerToken(…) = %q, %v, erwartet leser-1", got, ok)
	}

	// Kein Token des einen Zugangs öffnet den anderen.
	if _, err := a.PruefeToken(context.Background(), token); err == nil {
		t.Error("ein Token des Schülerkontos gilt als Sitzung des Personals")
	}
	if a.SignierteSitzung(token) != "" {
		t.Error("die Bremse je Sitzung liest ein Token des Schülerkontos")
	}
	personal, err := a.ErzeugeToken("konto-1", RolleAdmin, "sitzung-1")
	if err != nil {
		t.Fatalf("ErzeugeToken: %v", err)
	}
	unterschreibe := func(angaben jwt.RegisteredClaims, verfahren jwt.SigningMethod, schluessel any) string {
		t.Helper()
		text, err := jwt.NewWithClaims(verfahren, angaben).SignedString(schluessel)
		if err != nil {
			t.Fatalf("Token unterschreiben: %v", err)
		}
		return text
	}
	eigener := schuelerTokenSchluessel(a.geheimnis)
	inEinerStunde := jwt.NewNumericDate(time.Now().Add(time.Hour))
	faelle := []struct{ name, token string }{
		{"Sitzung des Personals", personal},
		{"leer", ""},
		{"abgelaufen", unterschreibe(jwt.RegisteredClaims{Subject: "leser-1", ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute))}, jwt.SigningMethodHS256, eigener)},
		{"ohne Ablauf", unterschreibe(jwt.RegisteredClaims{Subject: "leser-1"}, jwt.SigningMethodHS256, eigener)},
		{"ohne Leser", unterschreibe(jwt.RegisteredClaims{ExpiresAt: inEinerStunde}, jwt.SigningMethodHS256, eigener)},
		{"Schlüssel der Sitzungen", unterschreibe(jwt.RegisteredClaims{Subject: "leser-1", ExpiresAt: inEinerStunde}, jwt.SigningMethodHS256, a.geheimnis)},
		{"fremder Schlüssel", unterschreibe(jwt.RegisteredClaims{Subject: "leser-1", ExpiresAt: inEinerStunde}, jwt.SigningMethodHS256, []byte("fremd"))},
		{"ohne Unterschrift", unterschreibe(jwt.RegisteredClaims{Subject: "leser-1", ExpiresAt: inEinerStunde}, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType)},
	}
	for _, f := range faelle {
		if got, ok := a.PruefeSchuelerToken(f.token); ok || got != "" {
			t.Errorf("%s: PruefeSchuelerToken(…) = %q, %v, erwartet keinen Leser", f.name, got, ok)
		}
	}
}
