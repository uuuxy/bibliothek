package auth

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/ldaptest"
)

// Die Tests sprechen mit dem Verzeichnisdienst aus internal/ldaptest.

const (
	testKontoDN       = "cn=Muster,ou=lehrkraefte,dc=schule,dc=test"
	testKontoPasswort = "richtig"
)

// einEintrag trifft in jedem Suchordner genau den Eintrag testKontoDN, wenn der Filter die
// Kennung mmueller nennt.
func einEintrag(_, filter string) []string {
	if filter == "(sAMAccountName=mmueller)" {
		return []string{testKontoDN}
	}
	return nil
}

func TestPruefeLDAPAnmeldung_RichtigesPasswort(t *testing.T) {
	v := &ldaptest.Verzeichnis{Treffer: einEintrag, Passwoerter: map[string]string{testKontoDN: testKontoPasswort}}
	ldaptest.Starte(t, v)

	if err := pruefeLDAPAnmeldung(context.Background(), "konto-1", "mmueller", testKontoPasswort); err != nil {
		t.Fatalf("pruefeLDAPAnmeldung(…) = %v, erwartet nil", err)
	}
	binds, filter, klartext := v.Gesehen()
	if want := []string{ldaptest.DienstDN, testKontoDN}; strings.Join(binds, "|") != strings.Join(want, "|") {
		t.Errorf("Binds = %q, erwartet erst das Dienstkonto, dann den Eintrag %q", binds, want)
	}
	if len(filter) != 1 || filter[0] != "(sAMAccountName=mmueller)" {
		t.Errorf("Filter = %q, erwartet [(sAMAccountName=mmueller)]", filter)
	}
	if klartext {
		t.Error("ein Bind kam ohne TLS an")
	}
}

// Nur Code 49 und eine Kennung ohne Eintrag heißen falsches Passwort; mehrere Einträge sind ein
// Fehler der Einrichtung und melden niemanden an.
func TestPruefeLDAPAnmeldung_Abgelehnt(t *testing.T) {
	faelle := []struct {
		name, kennung, passwort string
		treffer                 func(string, string) []string
	}{
		{name: "falsches Passwort", kennung: "mmueller", passwort: "falsch", treffer: einEintrag},
		{name: "Kennung ohne Eintrag", kennung: "unbekannt", passwort: testKontoPasswort, treffer: einEintrag},
		{name: "Kennung trifft zwei Einträge", kennung: "mmueller", passwort: testKontoPasswort,
			treffer: func(_, _ string) []string { return []string{testKontoDN, "cn=Zweiter,dc=schule,dc=test"} }},
		// Mehr als zwei holt die Suche nicht ab: Der Server bricht mit Code 4 ab.
		{name: "Kennung trifft drei Einträge", kennung: "mmueller", passwort: testKontoPasswort,
			treffer: func(_, _ string) []string {
				return []string{testKontoDN, "cn=Zweiter,dc=schule,dc=test", "cn=Dritter,dc=schule,dc=test"}
			}},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			v := &ldaptest.Verzeichnis{Treffer: f.treffer, Passwoerter: map[string]string{testKontoDN: testKontoPasswort}}
			ldaptest.Starte(t, v)
			err := pruefeLDAPAnmeldung(context.Background(), "konto-1", f.kennung, f.passwort)
			if !errors.Is(err, errAnmeldungAbgelehnt) {
				t.Fatalf("pruefeLDAPAnmeldung(…) = %v, erwartet errAnmeldungAbgelehnt", err)
			}
		})
	}
}

// Eine Kennung mit Zeichen des Filters ändert den Filter nicht: Ohne Maskierung träfe
// „*)(sAMAccountName=*" jeden Eintrag (RFC 4515, 3).
func TestPruefeLDAPAnmeldung_KennungAendertDenFilterNicht(t *testing.T) {
	v := &ldaptest.Verzeichnis{
		Treffer:     func(_, _ string) []string { return nil },
		Passwoerter: map[string]string{testKontoDN: testKontoPasswort},
	}
	ldaptest.Starte(t, v)

	err := pruefeLDAPAnmeldung(context.Background(), "konto-1", "*)(sAMAccountName=*", testKontoPasswort)
	if !errors.Is(err, errAnmeldungAbgelehnt) {
		t.Fatalf("pruefeLDAPAnmeldung(…) = %v, erwartet errAnmeldungAbgelehnt", err)
	}
	_, filter, _ := v.Gesehen()
	const want = `(sAMAccountName=\2a\29\28sAMAccountName=\2a)`
	if len(filter) != 1 || filter[0] != want {
		t.Errorf("Filter = %q, erwartet [%s]", filter, want)
	}
}

// Ein leeres Passwort wäre am Verzeichnisdienst eine anonyme Anmeldung, die gelingt; es kommt
// gar nicht erst dort an.
func TestPruefeLDAPAnmeldung_LeeresPasswortErreichtDenServerNicht(t *testing.T) {
	v := &ldaptest.Verzeichnis{Treffer: einEintrag, Passwoerter: map[string]string{testKontoDN: ""}}
	ldaptest.Starte(t, v)

	if err := pruefeLDAPAnmeldung(context.Background(), "konto-1", "mmueller", ""); !errors.Is(err, errAnmeldungAbgelehnt) {
		t.Fatalf("pruefeLDAPAnmeldung(…) = %v, erwartet errAnmeldungAbgelehnt", err)
	}
	if binds, _, _ := v.Gesehen(); len(binds) != 0 {
		t.Errorf("Binds = %q, erwartet keine", binds)
	}
}

// Ein Ausfall ist kein falsches Passwort: Die Tür antwortet 503 und zählt keinen Fehlversuch.
func TestPruefeLDAPAnmeldung_AusfallIstKeinFalschesPasswort(t *testing.T) {
	t.Run("Server tot", func(t *testing.T) {
		ldaptest.Starte(t, &ldaptest.Verzeichnis{Treffer: einEintrag})
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		adresse := l.Addr().String()
		if err := l.Close(); err != nil {
			t.Fatal(err)
		}
		t.Setenv("LDAP_URL", "ldaps://"+adresse)
		pruefeAusfall(t, context.Background())
	})
	t.Run("Dienstkonto abgelehnt", func(t *testing.T) {
		ldaptest.Starte(t, &ldaptest.Verzeichnis{Treffer: einEintrag})
		t.Setenv("LDAP_BIND_PASSWORT", "veraltet")
		pruefeAusfall(t, context.Background())
	})
	t.Run("Zertifikat ohne LDAP_CA_DATEI nicht vertraut", func(t *testing.T) {
		v := &ldaptest.Verzeichnis{Treffer: einEintrag}
		ldaptest.Starte(t, v)
		t.Setenv("LDAP_CA_DATEI", "")
		pruefeAusfall(t, context.Background())
		if binds, _, _ := v.Gesehen(); len(binds) != 0 {
			t.Errorf("Binds = %q, erwartet keine über eine Verbindung ohne geprüftes Zertifikat", binds)
		}
	})
	t.Run("Server schweigt", func(t *testing.T) {
		ldaptest.Starte(t, &ldaptest.Verzeichnis{Treffer: einEintrag, Schweigt: true})
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
		defer cancel()
		beginn := time.Now()
		pruefeAusfall(t, ctx)
		if dauer := time.Since(beginn); dauer > 3*time.Second {
			t.Errorf("pruefeLDAPAnmeldung kam nach %v zurück, erwartet kurz nach dem Ende des Kontexts", dauer)
		}
	})
	t.Run("LDAP nicht eingerichtet", func(t *testing.T) {
		t.Setenv("LDAP_URL", "")
		pruefeAusfall(t, context.Background())
	})
}

func pruefeAusfall(t *testing.T, ctx context.Context) {
	t.Helper()
	err := pruefeLDAPAnmeldung(ctx, "konto-1", "mmueller", testKontoPasswort)
	if !errors.Is(err, errAnmeldeserverNichtErreichbar) {
		t.Fatalf("pruefeLDAPAnmeldung(…) = %v, erwartet errAnmeldeserverNichtErreichbar", err)
	}
}

// Mit ldap:// geht nichts ohne TLS über die Leitung: StartTLS ist Pflicht, und lehnt der Server
// es ab, wird nicht im Klartext weitergemacht.
func TestPruefeLDAPAnmeldung_StartTLS(t *testing.T) {
	t.Run("angenommen", func(t *testing.T) {
		v := &ldaptest.Verzeichnis{Treffer: einEintrag, Passwoerter: map[string]string{testKontoDN: testKontoPasswort}, MitStartTLS: true}
		ldaptest.Starte(t, v)
		if err := pruefeLDAPAnmeldung(context.Background(), "konto-1", "mmueller", testKontoPasswort); err != nil {
			t.Fatalf("pruefeLDAPAnmeldung(…) = %v, erwartet nil", err)
		}
		if _, _, klartext := v.Gesehen(); klartext {
			t.Error("ein Bind kam vor StartTLS an")
		}
	})
	t.Run("abgelehnt", func(t *testing.T) {
		v := &ldaptest.Verzeichnis{Treffer: einEintrag, Passwoerter: map[string]string{testKontoDN: testKontoPasswort}, OhneStartTLS: true}
		ldaptest.Starte(t, v)
		pruefeAusfall(t, context.Background())
		if binds, _, _ := v.Gesehen(); len(binds) != 0 {
			t.Errorf("Binds = %q, erwartet keine ohne TLS", binds)
		}
	})
}

// Der Start prüft die Einstellungen, ohne den Server zu fragen: Ein unvollständiges LDAP fällt
// beim Start auf, nicht bei der ersten Anmeldung.
func TestPruefeAnmeldeKonfig_LDAP(t *testing.T) {
	gueltig := map[string]string{
		"APP_ENV": "production", "IMAP_HOST": "", "LDAP_URL": "ldaps://dc.schule.test",
		"LDAP_CA_DATEI": "", "LDAP_BIND_DN": ldaptest.DienstDN, "LDAP_BIND_PASSWORT": "geheim",
		"LDAP_BASIS_DN": "dc=schule,dc=test", "LDAP_FILTER": "(|(sAMAccountName=%s)(userPrincipalName=%s))",
	}
	faelle := []struct {
		name       string
		aenderung  map[string]string
		fehlerEnth string
	}{
		{name: "vollständig, ohne Mailserver", aenderung: nil},
		{name: "StartTLS-Adresse", aenderung: map[string]string{"LDAP_URL": "ldap://dc.schule.test:389"}},
		{name: "fremdes Schema", aenderung: map[string]string{"LDAP_URL": "http://dc.schule.test"}, fehlerEnth: "ldaps://"},
		{name: "ohne Dienstkonto", aenderung: map[string]string{"LDAP_BIND_DN": ""}, fehlerEnth: "LDAP_BIND_DN"},
		{name: "ohne Passwort des Dienstkontos", aenderung: map[string]string{"LDAP_BIND_PASSWORT": ""}, fehlerEnth: "LDAP_BIND_PASSWORT"},
		{name: "ohne Suchbasis", aenderung: map[string]string{"LDAP_BASIS_DN": ""}, fehlerEnth: "LDAP_BASIS_DN"},
		{name: "Filter ohne Platzhalter", aenderung: map[string]string{"LDAP_FILTER": "(sAMAccountName=x)"}, fehlerEnth: "%s"},
		{name: "kaputter Filter", aenderung: map[string]string{"LDAP_FILTER": "(sAMAccountName=%s"}, fehlerEnth: "kein gültiger Filter"},
		{name: "CA-Datei fehlt", aenderung: map[string]string{"LDAP_CA_DATEI": "/gibt/es/nicht.pem"}, fehlerEnth: "LDAP_CA_DATEI"},
		{name: "mehrere Suchordner", aenderung: map[string]string{"LDAP_BASIS_DN": "OU=A,DC=schule,DC=test;OU=B,DC=test"}},
		{name: "Suchordner nur Trennzeichen", aenderung: map[string]string{"LDAP_BASIS_DN": " ; "}, fehlerEnth: "keinen Suchordner"},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			for name, wert := range gueltig {
				t.Setenv(name, wert)
			}
			for name, wert := range f.aenderung {
				t.Setenv(name, wert)
			}
			err := PruefeAnmeldeKonfig()
			if f.fehlerEnth == "" {
				if err != nil {
					t.Fatalf("PruefeAnmeldeKonfig() = %v, erwartet nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), f.fehlerEnth) {
				t.Fatalf("PruefeAnmeldeKonfig() = %v, erwartet einen Fehler mit %q", err, f.fehlerEnth)
			}
		})
	}
}

// LDAP_BASIS_DN nennt mehrere Suchordner wie die Authentication containers der OPNsense: Gesucht
// wird in jedem, ein Eintrag zählt einmal, auch wenn zwei Ordner ineinander liegen, und ein
// Ordner, den es nicht gibt, sperrt die übrigen nicht aus.
func TestPruefeLDAPAnmeldung_MehrereSuchordner(t *testing.T) {
	const lehrkraefte, extern, fehlt = "ou=lehrkraefte,dc=schule,dc=test", "ou=extern,dc=test", "ou=vertippt,dc=schule,dc=test"
	nurIn := func(ordner string) func(string, string) []string {
		return func(basis, filter string) []string {
			if basis == ordner {
				return einEintrag(basis, filter)
			}
			return nil
		}
	}
	faelle := []struct {
		name    string
		basen   string
		treffer func(string, string) []string
		fehlend map[string]bool
		erfolg  bool
		gesucht []string
	}{
		{name: "Eintrag im zweiten Ordner", basen: lehrkraefte + "; " + extern, treffer: nurIn(extern),
			erfolg: true, gesucht: []string{lehrkraefte, extern}},
		{name: "Ordner ineinander, derselbe Eintrag zweimal", basen: "dc=schule,dc=test;" + lehrkraefte, treffer: einEintrag,
			erfolg: true, gesucht: []string{"dc=schule,dc=test", lehrkraefte}},
		{name: "je Ordner ein anderer Eintrag", basen: lehrkraefte + ";" + extern,
			treffer: func(basis, _ string) []string { return []string{"cn=Muster," + basis} },
			gesucht: []string{lehrkraefte, extern}},
		{name: "erster Ordner fehlt", basen: fehlt + ";" + extern, treffer: nurIn(extern), fehlend: map[string]bool{fehlt: true},
			erfolg: true, gesucht: []string{fehlt, extern}},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			v := &ldaptest.Verzeichnis{Treffer: f.treffer, FehlendeBasen: f.fehlend,
				Passwoerter: map[string]string{testKontoDN: testKontoPasswort}}
			ldaptest.Starte(t, v)
			t.Setenv("LDAP_BASIS_DN", f.basen)

			err := pruefeLDAPAnmeldung(context.Background(), "konto-1", "mmueller", testKontoPasswort)
			if f.erfolg && err != nil {
				t.Fatalf("pruefeLDAPAnmeldung(…) = %v, erwartet nil", err)
			}
			if !f.erfolg && !errors.Is(err, errAnmeldungAbgelehnt) {
				t.Fatalf("pruefeLDAPAnmeldung(…) = %v, erwartet errAnmeldungAbgelehnt", err)
			}
			gesucht := v.GesuchteBasen()
			if strings.Join(gesucht, "|") != strings.Join(f.gesucht, "|") {
				t.Errorf("gesucht in %q, erwartet %q", gesucht, f.gesucht)
			}
		})
	}
}

func TestSuchbasen(t *testing.T) {
	faelle := []struct {
		basisDN string
		want    []string
	}{
		{basisDN: "OU=A,DC=x", want: []string{"OU=A,DC=x"}},
		{basisDN: " OU=A,DC=x ; OU=B,DC=x;", want: []string{"OU=A,DC=x", "OU=B,DC=x"}},
		{basisDN: `OU=A\;B,DC=x;OU=C,DC=x`, want: []string{`OU=A\;B,DC=x`, "OU=C,DC=x"}},
		{basisDN: " ; ", want: nil},
	}
	for _, f := range faelle {
		if got := (ldapKonfig{basisDN: f.basisDN}).suchbasen(); strings.Join(got, "|") != strings.Join(f.want, "|") || len(got) != len(f.want) {
			t.Errorf("suchbasen(%q) = %q, erwartet %q", f.basisDN, got, f.want)
		}
	}
}
