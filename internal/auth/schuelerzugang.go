package auth

import (
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"bibliothek/internal/apierrors"

	"github.com/go-ldap/ldap/v3"
	"github.com/golang-jwt/jwt/v5"
)

// Der Zugang der Schüler zum Schülerkonto im Katalog. Er teilt mit der Anmeldung des Personals den
// Verzeichnisdienst und sonst nichts: keine Zeile in benutzer, keine Sitzung, keine gemeinsame
// Bremse. Das Token öffnet nur die Türen des Schülerkontos (internal/api/tuer/schueler.go).

// VerzeichnisPerson ist, was der Verzeichnisdienst über eine Person sagt, deren Passwort stimmt.
type VerzeichnisPerson struct {
	Vorname, Nachname, Klasse string
}

// Die Attribute, unter denen das Schulportal Name und Klasse im Verzeichnisdienst der Schule
// führt. Ein eigenes Attribut für die Klasse kennt ein Active Directory nicht; sie steht bei
// Lernenden in streetAddress, bei Lehrkräften bleibt es leer.
const (
	attributVorname  = "givenName"
	attributNachname = "sn"
	attributKlasse   = "streetAddress"
)

// schuelerImLog steht in den Logzeilen des Verzeichnisdienstes, wo beim Personal die Kennung des
// Kontos steht: Der Benutzername eines Schülers ist sein Name.
const schuelerImLog = "Schülerkonto"

// IstLDAPEingerichtet sagt, ob es einen Verzeichnisdienst gibt; ohne ihn gibt es kein
// Schülerkonto.
func IstLDAPEingerichtet() bool {
	return leseLDAPKonfig().istEingerichtet()
}

// schueleransichtVariable öffnet auf einem Server zum Vorführen die Schüleransicht.
const schueleransichtVariable = "SCHUELERANSICHT"

// IstSchueleransichtOffen sagt, ob dieser Server die Schüleransicht zeigt: Im Katalog öffnet dann ein
// Demo-Zugang „Deine Ausleihen“ eines erfundenen Kindes. Prüfung und Antworten gibt der Browser selbst
// (frontend/src/lib/components/katalog/beispielkonto.js); eine Tür öffnet der Server dafür nicht.
func IstSchueleransichtOffen() bool {
	return strings.TrimSpace(os.Getenv(schueleransichtVariable)) == "true"
}

// PruefeSchuelerZugang prüft Benutzername und Passwort am Verzeichnisdienst und liefert, wen er
// dort führt. Welcher Leser das ist, entscheidet der Rufer.
//
// Gebremst wird je Benutzername allein, nicht wie beim Personal je Adresse dazu: Das Passwort
// gilt für alles an der Schule, und ein Verzeichnisdienst, der nach Fehlversuchen sperrt, sperrte
// ein Kind sonst über den offenen Katalog überall aus. Gezählt wird dazu am gefundenen Eintrag, denn
// mancher Verzeichnisdienst findet ihn unter mehreren Schreibweisen, und jede hätte ihre eigenen
// Versuche.
func (a *Anmeldung) PruefeSchuelerZugang(ctx context.Context, kennung, passwort string) (VerzeichnisPerson, error) {
	kennung = strings.TrimSpace(kennung)
	var belegt []string
	belege := func(schluessel string) error {
		if !a.schuelerBremse.belege(schluessel) {
			return apierrors.New(http.StatusTooManyRequests, MeldungZuVieleFehlversuche, nil)
		}
		belegt = append(belegt, schluessel)
		return nil
	}
	defer func() {
		for _, schluessel := range belegt {
			a.schuelerBremse.gibFrei(schluessel)
		}
	}()
	if err := belege("name " + strings.ToLower(kennung)); err != nil {
		return VerzeichnisPerson{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, AnmeldeFrist)
	defer cancel()

	beginn := time.Now()
	person, err := pruefeLDAPPerson(ctx, kennung, passwort, func(dn string) error { return belege("eintrag " + dn) })
	if errors.Is(err, errAnmeldungAbgelehnt) {
		for _, schluessel := range belegt {
			a.schuelerBremse.merkeFehlversuch(schluessel)
		}
		a.warteBisZurAbsage(ctx, beginn)
		return VerzeichnisPerson{}, apierrors.Unauthorized(meldungBenutzernameFalsch, nil)
	}
	if gebremst := (*apierrors.Fehler)(nil); errors.As(err, &gebremst) {
		return VerzeichnisPerson{}, gebremst
	}
	if err != nil {
		return VerzeichnisPerson{}, apierrors.New(http.StatusServiceUnavailable, meldungAnmeldeserverNichtErreichbar, err)
	}
	return person, nil
}

// pruefeLDAPPerson prüft das Passwort wie pruefeLDAPAnmeldung und liest dazu Name und Klasse.
// vorPasswort steht an ldapZugang.
func pruefeLDAPPerson(ctx context.Context, kennung, passwort string, vorPasswort func(dn string) error) (VerzeichnisPerson, error) {
	var person VerzeichnisPerson
	attribute := []string{attributVorname, attributNachname, attributKlasse}
	err := alsLDAPEintrag(ctx, ldapZugang{
		konto: schuelerImLog, kennung: kennung, passwort: passwort, attribute: attribute, vorPasswort: vorPasswort,
	},
		func(verbindung *ldap.Conn, eintrag *ldap.Entry) error {
			person = lesePerson(eintrag)
			if len(person.fehlendeAttribute()) == 0 {
				return nil
			}
			// Ein Verzeichnisdienst kann dem Dienstkonto die Angaben der Lernenden verschließen; den
			// eigenen Eintrag darf jeder lesen.
			eigener, err := leseEigenenEintrag(verbindung, eintrag.DN, attribute)
			if err != nil {
				return err
			}
			person = person.ergaenzt(lesePerson(eigener))
			person.meldeFehlendeAttribute()
			return nil
		})
	if errors.Is(err, errKennungOhneEintrag) {
		// Trifft es jeden, sucht LDAP_BASIS_DN nicht im Ordner der Lernenden.
		slog.Info("Schülerkonto: Der Benutzername trifft keinen Eintrag im Verzeichnisdienst")
	}
	return person, err
}

// leseEigenenEintrag liest den Eintrag, als der die Verbindung angemeldet ist.
func leseEigenenEintrag(verbindung *ldap.Conn, dn string, attribute []string) (*ldap.Entry, error) {
	ergebnis, err := verbindung.Search(ldap.NewSearchRequest(dn, ldap.ScopeBaseObject, ldap.NeverDerefAliases,
		1, int(ldapBefehlsfrist/time.Second), false, "(objectClass=*)", attribute, nil))
	if ldap.IsErrorAnyOf(err, ldap.LDAPResultInsufficientAccessRights, ldap.LDAPResultNoSuchObject) {
		// Der Verzeichnisdienst antwortet und verweigert nur das Lesen; was fehlt, meldet der Rufer.
		return &ldap.Entry{DN: dn}, nil
	}
	if err != nil {
		slog.Warn("LDAP: Den eigenen Eintrag zu lesen ist gescheitert", "konto", schuelerImLog, "fehler", err)
		return nil, errAnmeldeserverNichtErreichbar
	}
	if len(ergebnis.Entries) == 0 {
		return &ldap.Entry{DN: dn}, nil
	}
	return ergebnis.Entries[0], nil
}

func lesePerson(eintrag *ldap.Entry) VerzeichnisPerson {
	return VerzeichnisPerson{
		Vorname:  strings.TrimSpace(eintrag.GetEqualFoldAttributeValue(attributVorname)),
		Nachname: strings.TrimSpace(eintrag.GetEqualFoldAttributeValue(attributNachname)),
		Klasse:   strings.TrimSpace(eintrag.GetEqualFoldAttributeValue(attributKlasse)),
	}
}

// ergaenzt übernimmt von der anderen Lesung, was dieser fehlt: Welche Angaben das Dienstkonto und
// welche nur der Schüler selbst lesen darf, legt der Verzeichnisdienst je Attribut fest.
func (p VerzeichnisPerson) ergaenzt(andere VerzeichnisPerson) VerzeichnisPerson {
	return VerzeichnisPerson{
		Vorname:  cmp.Or(p.Vorname, andere.Vorname),
		Nachname: cmp.Or(p.Nachname, andere.Nachname),
		Klasse:   cmp.Or(p.Klasse, andere.Klasse),
	}
}

// fehlendeAttribute nennt die Attribute, die der Eintrag nicht trägt oder die niemand lesen darf.
func (p VerzeichnisPerson) fehlendeAttribute() []string {
	var fehlend []string
	for _, angabe := range []struct{ attribut, wert string }{
		{attributVorname, p.Vorname}, {attributNachname, p.Nachname}, {attributKlasse, p.Klasse},
	} {
		if angabe.wert == "" {
			fehlend = append(fehlend, angabe.attribut)
		}
	}
	return fehlend
}

// meldeFehlendeAttribute schreibt ins Log, was der Zuordnung zum Leser fehlt. Ohne Namen liegt es am
// Verzeichnisdienst und trifft jeden; ohne Klasse kann es eine Lehrkraft sein.
func (p VerzeichnisPerson) meldeFehlendeAttribute() {
	fehlend := p.fehlendeAttribute()
	switch {
	case len(fehlend) == 0:
	case p.Vorname == "" || p.Nachname == "":
		slog.Error("Schülerkonto: Der Verzeichnisdienst nennt zu einer Person keinen Namen", "attribute", fehlend)
	default:
		slog.Warn("Schülerkonto: Der Verzeichnisdienst nennt zu einer Person keine Klasse", "attribute", fehlend)
	}
}

// schuelerTokenLaufzeit begrenzt ein Token, das niemand mehr braucht. Die Seite hält es nur im
// Speicher und verwirft es schon nach fünf Minuten ohne Eingabe (katalog/eigenesKonto.svelte.js).
const schuelerTokenLaufzeit = time.Hour

// schuelerTokenSchluessel leitet den Schlüssel aus dem Token-Geheimnis ab, damit ein Token des
// Schülerkontos nie als Sitzung des Personals gilt und umgekehrt.
func schuelerTokenSchluessel(geheimnis []byte) []byte {
	mac := hmac.New(sha256.New, geheimnis)
	mac.Write([]byte("bibliothek/schuelerkonto/token/v1"))
	return mac.Sum(nil)
}

// ErzeugeSchuelerToken stellt das Token aus, mit dem ein angemeldeter Schüler sein Schülerkonto
// sieht.
func (a *Anmeldung) ErzeugeSchuelerToken(leserID string) (string, error) {
	jetzt := time.Now()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   leserID,
		IssuedAt:  jwt.NewNumericDate(jetzt),
		ExpiresAt: jwt.NewNumericDate(jetzt.Add(schuelerTokenLaufzeit)),
	}).SignedString(schuelerTokenSchluessel(a.geheimnis))
	if err != nil {
		return "", fmt.Errorf("token des schülerkontos signieren: %w", err)
	}
	return token, nil
}

// PruefeSchuelerToken prüft Signatur und Laufzeit und liefert die Kennung des Lesers. Bei einem
// fremden, abgelaufenen oder leeren Token ist ok false.
func (a *Anmeldung) PruefeSchuelerToken(token string) (leserID string, ok bool) {
	var angaben jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &angaben, func(*jwt.Token) (any, error) {
		return schuelerTokenSchluessel(a.geheimnis), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil || angaben.Subject == "" {
		return "", false
	}
	return angaben.Subject, true
}
