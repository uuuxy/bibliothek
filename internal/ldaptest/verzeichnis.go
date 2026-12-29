// Package ldaptest stellt einen kleinen Verzeichnisdienst für Tests bereit, der LDAP über die
// Leitung spricht (Bind, Suche, StartTLS), statt die eigene Logik nachzuahmen. Geprüft wird
// damit, was beim Server ankommt: welcher Filter, welche Anmeldung, und ob vor TLS schon etwas
// kam.
//
// Wie internal/smtptest ist es ein gewöhnliches Paket, das nur Tests einbinden: Die Anmeldung
// prüft internal/auth/, die Türen dahinter internal/api/.
package ldaptest

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	ber "github.com/go-asn1-ber/asn1-ber"
	"github.com/go-ldap/ldap/v3"
)

// Das Dienstkonto, das der Verzeichnisdienst kennt; Starte trägt es in die Umgebung ein.
const (
	DienstDN       = "cn=leser,dc=schule,dc=test"
	dienstPasswort = "dienst-geheim"
)

// Verzeichnis ist ein Verzeichnisdienst mit einem Dienstkonto und festen Einträgen.
type Verzeichnis struct {
	// Treffer liefert zu Suchordner und Filter, wie sie ankamen, die DNs der Einträge.
	Treffer func(basis, filter string) []string
	// FehlendeBasen sind Suchordner und Einträge, die es für den Fragenden nicht gibt: Der Server
	// antwortet mit Code 32. VerweigerteBasen gibt es, lesen darf er sie nicht: Code 50. An
	// GestoerteBasen scheitert der Server selbst: Code 51.
	FehlendeBasen, VerweigerteBasen, GestoerteBasen map[string]bool
	// Passwoerter ordnet einem DN sein Passwort zu.
	Passwoerter map[string]string
	// Felder ordnet einem DN seine Attribute zu; geliefert wird, wonach die Suche fragt.
	Felder map[string]map[string]string
	// NurSelbstLesbar nennt Attribute, die nur sieht, wer als dieser Eintrag angemeldet ist,
	// NurVomDienst die, die nur das Dienstkonto sieht.
	NurSelbstLesbar, NurVomDienst []string
	// MitStartTLS: Der Server spricht zuerst ohne TLS (ldap://) und nimmt StartTLS an;
	// OhneStartTLS: ohne TLS, und StartTLS lehnt er ab. Schweigt: Er beantwortet kein Bind.
	MitStartTLS, OhneStartTLS, Schweigt bool

	mu       sync.Mutex
	binds    []string
	filter   []string
	basen    []string
	klartext bool
}

// Gesehen liefert die Anmeldungen und die Filter in der Reihenfolge, in der sie ankamen, und ob
// eine Anmeldung ohne TLS kam.
func (v *Verzeichnis) Gesehen() (binds, filter []string, klartext bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return slices.Clone(v.binds), slices.Clone(v.filter), v.klartext
}

// GesuchteBasen liefert die Suchordner in der Reihenfolge, in der die Suchen ankamen.
func (v *Verzeichnis) GesuchteBasen() []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return slices.Clone(v.basen)
}

func (v *Verzeichnis) merkeBind(dn string, istTLS bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.binds = append(v.binds, dn)
	if !istTLS {
		v.klartext = true
	}
}

func (v *Verzeichnis) merkeSuche(basis, filter string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.filter = append(v.filter, filter)
	v.basen = append(v.basen, basis)
}

// Starte startet den Server und stellt die Umgebung darauf ein, mit dem Zertifikat des Servers
// als LDAP_CA_DATEI und dem Filter (sAMAccountName=%s).
func Starte(t *testing.T, v *Verzeichnis) {
	t.Helper()
	zertifikat, pemDaten := erzeugeZertifikat(t)
	caDatei := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(caDatei, pemDaten, 0o600); err != nil {
		t.Fatal(err)
	}
	tlsKonfig := &tls.Config{Certificates: []tls.Certificate{zertifikat}, MinVersion: tls.VersionTLS12}

	schema := "ldaps"
	var l net.Listener
	var err error
	if v.MitStartTLS || v.OhneStartTLS {
		schema = "ldap"
		l, err = net.Listen("tcp", "127.0.0.1:0")
	} else {
		l, err = tls.Listen("tcp", "127.0.0.1:0", tlsKonfig)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := l.Close(); err != nil {
			t.Logf("Listener schließen: %v", err)
		}
	})
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go v.bediene(c, tlsKonfig, schema == "ldaps")
		}
	}()

	t.Setenv("LDAP_URL", schema+"://"+l.Addr().String())
	t.Setenv("LDAP_CA_DATEI", caDatei)
	t.Setenv("LDAP_BIND_DN", DienstDN)
	t.Setenv("LDAP_BIND_PASSWORT", dienstPasswort)
	t.Setenv("LDAP_BASIS_DN", "dc=schule,dc=test")
	t.Setenv("LDAP_FILTER", "(sAMAccountName=%s)")
}

// bediene beantwortet die Anfragen einer Verbindung, bis der Client geht.
func (v *Verzeichnis) bediene(c net.Conn, tlsKonfig *tls.Config, istTLS bool) {
	l := &leitung{v: v, conn: c, tlsKonfig: tlsKonfig, istTLS: istTLS}
	defer func() { _ = l.conn.Close() }() //nolint:errcheck // Testserver: der Client ist dann schon fort
	for {
		paket, err := ber.ReadPacket(l.conn)
		if err != nil || len(paket.Children) < 2 {
			return
		}
		id, ok := paket.Children[0].Value.(int64)
		if !ok || !l.beantworte(id, paket.Children[1]) {
			return
		}
	}
}

// leitung ist die Verbindung eines Clients: ob sie schon TLS spricht und als wer er angemeldet ist.
type leitung struct {
	v          *Verzeichnis
	conn       net.Conn
	tlsKonfig  *tls.Config
	istTLS     bool
	angemeldet string
}

// beantworte beantwortet eine Anfrage; false heißt, die Verbindung endet.
func (l *leitung) beantworte(id int64, op *ber.Packet) bool {
	switch op.Tag {
	case ldap.ApplicationBindRequest:
		l.beantworteBind(id, op)
		return true
	case ldap.ApplicationSearchRequest:
		return l.v.beantworteSuche(l.conn, id, op, l.angemeldet)
	case ldap.ApplicationExtendedRequest:
		return l.beantworteStartTLS(id)
	}
	return false
}

func (l *leitung) beantworteBind(id int64, op *ber.Packet) {
	dn, passwort := op.Children[1].Data.String(), op.Children[2].Data.String()
	l.v.merkeBind(dn, l.istTLS)
	if l.v.Schweigt {
		return
	}
	code := ldap.LDAPResultInvalidCredentials
	if l.v.istPasswort(dn, passwort) {
		code, l.angemeldet = ldap.LDAPResultSuccess, dn
	}
	schreibe(l.conn, ergebnis(id, ldap.ApplicationBindResponse, code))
}

func (l *leitung) beantworteStartTLS(id int64) bool {
	if l.istTLS || l.v.OhneStartTLS {
		schreibe(l.conn, ergebnis(id, ldap.ApplicationExtendedResponse, ldap.LDAPResultProtocolError))
		return true
	}
	schreibe(l.conn, ergebnis(id, ldap.ApplicationExtendedResponse, ldap.LDAPResultSuccess))
	sicher := tls.Server(l.conn, l.tlsKonfig)
	if err := sicher.Handshake(); err != nil {
		return false
	}
	l.conn, l.istTLS = sicher, true
	return true
}

func (v *Verzeichnis) istPasswort(dn, passwort string) bool {
	if dn == DienstDN {
		return passwort == dienstPasswort
	}
	return v.Passwoerter[dn] != "" && v.Passwoerter[dn] == passwort
}

// beantworteSuche beantwortet eine Suche im Baum über Treffer und das Lesen eines einzelnen
// Eintrags (Reichweite „base") über seinen DN. false heißt, der Filter war unlesbar.
func (v *Verzeichnis) beantworteSuche(c net.Conn, id int64, op *ber.Packet, angemeldet string) bool {
	basis := op.Children[0].Data.String()
	filter, err := ldap.DecompileFilter(op.Children[6])
	if err != nil {
		return false
	}
	reichweite, ok := op.Children[1].Value.(int64)
	imBaum := !ok || reichweite != ldap.ScopeBaseObject
	if imBaum {
		v.merkeSuche(basis, filter)
	}
	if v.FehlendeBasen[basis] {
		schreibe(c, ergebnis(id, ldap.ApplicationSearchResultDone, ldap.LDAPResultNoSuchObject))
		return true
	}
	if v.VerweigerteBasen[basis] {
		schreibe(c, ergebnis(id, ldap.ApplicationSearchResultDone, ldap.LDAPResultInsufficientAccessRights))
		return true
	}
	if v.GestoerteBasen[basis] {
		schreibe(c, ergebnis(id, ldap.ApplicationSearchResultDone, ldap.LDAPResultBusy))
		return true
	}
	dns := []string{basis}
	if imBaum {
		dns = v.Treffer(basis, filter)
	}
	code := ldap.LDAPResultSuccess
	if grenze, ok := op.Children[3].Value.(int64); ok && grenze > 0 && int64(len(dns)) > grenze {
		dns, code = dns[:grenze], ldap.LDAPResultSizeLimitExceeded
	}
	for _, dn := range dns {
		schreibe(c, eintrag(id, dn, v.lesbareFelder(dn, angemeldet, op.Children[7])))
	}
	schreibe(c, ergebnis(id, ldap.ApplicationSearchResultDone, code))
	return true
}

// lesbareFelder liefert die Attribute eines Eintrags, nach denen die Suche fragt und die der
// Angemeldete sehen darf.
func (v *Verzeichnis) lesbareFelder(dn, angemeldet string, gefragt *ber.Packet) map[string]string {
	verschlossen := v.NurSelbstLesbar
	if angemeldet == dn {
		verschlossen = v.NurVomDienst
	}
	lesbar := map[string]string{}
	for _, name := range gefragt.Children {
		for feld, wert := range v.Felder[dn] {
			if strings.EqualFold(feld, name.Data.String()) && !slices.Contains(verschlossen, feld) {
				lesbar[feld] = wert
			}
		}
	}
	return lesbar
}

// schreibe schickt eine Antwort; ist der Client fort, endet die Verbindung beim nächsten Lesen
// ohnehin.
func schreibe(c net.Conn, p *ber.Packet) {
	_, _ = c.Write(p.Bytes()) //nolint:errcheck // Testserver, siehe oben
}

func huelle(id int64) *ber.Packet {
	p := ber.Encode(ber.ClassUniversal, ber.TypeConstructed, ber.TagSequence, nil, "LDAP Response")
	p.AppendChild(ber.NewInteger(ber.ClassUniversal, ber.TypePrimitive, ber.TagInteger, id, "MessageID"))
	return p
}

func ergebnis(id int64, tag ber.Tag, code int) *ber.Packet {
	op := ber.Encode(ber.ClassApplication, ber.TypeConstructed, tag, nil, "Response")
	op.AppendChild(ber.NewInteger(ber.ClassUniversal, ber.TypePrimitive, ber.TagEnumerated, int64(code), "resultCode"))
	op.AppendChild(text("", "matchedDN"))
	op.AppendChild(text("", "diagnosticMessage"))
	p := huelle(id)
	p.AppendChild(op)
	return p
}

func eintrag(id int64, dn string, felder map[string]string) *ber.Packet {
	op := ber.Encode(ber.ClassApplication, ber.TypeConstructed, ldap.ApplicationSearchResultEntry, nil, "Entry")
	op.AppendChild(text(dn, "objectName"))
	attribute := ber.Encode(ber.ClassUniversal, ber.TypeConstructed, ber.TagSequence, nil, "attributes")
	for name, wert := range felder {
		attribut := ber.Encode(ber.ClassUniversal, ber.TypeConstructed, ber.TagSequence, nil, "attribute")
		attribut.AppendChild(text(name, "type"))
		werte := ber.Encode(ber.ClassUniversal, ber.TypeConstructed, ber.TagSet, nil, "vals")
		werte.AppendChild(text(wert, "value"))
		attribut.AppendChild(werte)
		attribute.AppendChild(attribut)
	}
	op.AppendChild(attribute)
	p := huelle(id)
	p.AppendChild(op)
	return p
}

func text(wert, beschreibung string) *ber.Packet {
	return ber.NewString(ber.ClassUniversal, ber.TypePrimitive, ber.TagOctetString, wert, beschreibung)
}

// erzeugeZertifikat erzeugt ein selbst signiertes Zertifikat für 127.0.0.1 und liefert es samt PEM.
func erzeugeZertifikat(t *testing.T) (tls.Certificate, []byte) {
	t.Helper()
	schluessel, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	vorlage := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "127.0.0.1"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
		IsCA:        true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, vorlage, vorlage, &schluessel.PublicKey, schluessel)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: schluessel},
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}
