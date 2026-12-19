package repository

import (
	"context"
	"errors"
	"strings"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Die Leserzeile und ihr Anmeldekonto — die Abfragen, die beide zusammen betreffen.
//
// Eine Person steht in einer Leserzeile (`leser`); wer sich anmelden
// können soll, hat zusätzlich ein Konto (`benutzer.leser_id`). Die Adresse am Konto ist
// dabei keine Kontaktangabe, sondern der Schlüssel: An ihr erkennt die Anmeldung (IMAP)
// die Person, und `benutzer_email_unique` verhindert darüber den Doppeleintrag.
//
// Warum die Abfragen hier und nicht im Handler stehen: Eine Tür formuliert kein SQL
// (schichtung_ratsche_test.go). Die Regeln — welche Zeile bei mehreren Konten gilt, dass ein
// fehlendes Konto kein Fehler ist, dass die Namen aus der Leserzeile kommen — gehören an
// eine Stelle.

// KontoSchreiber ist der kleinste gemeinsame Nenner von pgx.Tx und Pool: Beim Anlegen
// entsteht das Konto in derselben Transaktion wie die Leserzeile, beim Nachtragen steht
// die Zeile längst.
type KontoSchreiber interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// ErrLeserNichtGefunden meldet eine Leser-ID, zu der es keine Zeile gibt. Der Handler
// macht daraus eine 404 statt einer 500 — „nicht gefunden" ist keine Störung.
var ErrLeserNichtGefunden = errors.New("leser nicht gefunden")

// LadeLeserArt liefert die Art einer Leserzeile (chk_leser_art).
func LadeLeserArt(ctx context.Context, pool db.Pool, leserID string) (string, error) {
	var art string
	err := pool.QueryRow(ctx, `SELECT art FROM leser WHERE id = $1`, leserID).Scan(&art)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrLeserNichtGefunden
	}
	return art, err
}

// LadeLeserArtUndKontoEmail liefert die Art der Leserzeile und die Adresse an ihrem Konto
// ("" = kein Konto) in einer Abfrage — der Handler entscheidet an genau diesem Paar.
//
// Bei mehreren Konten an derselben Zeile gilt das älteste. Das ist der Normalfall-Fall
// von einem Konto (trg_benutzer_hat_leserzeile), aber die Reihenfolge macht die Antwort
// eindeutig, statt sich auf eine Zusage zu verlassen, die kein Index hält.
func LadeLeserArtUndKontoEmail(ctx context.Context, pool db.Pool, leserID string) (art, email string, err error) {
	err = pool.QueryRow(ctx, `
		SELECT l.art,
		       COALESCE((SELECT b.email FROM benutzer b
		                  WHERE b.leser_id = l.id
		                  ORDER BY b.erstellt_am, b.id LIMIT 1), '')
		FROM leser l
		WHERE l.id = $1`, leserID).Scan(&art, &email)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrLeserNichtGefunden
	}
	return art, email, err
}

// LadeKontoZugang liefert Schul-Adresse und LDAP-Kennung am Konto dieser Leserzeile ("" = kein
// Konto) und ob sich mit dem Konto jemand anmeldet (IstZugangskonto).
func LadeKontoZugang(ctx context.Context, pool db.Pool, leserID string) (email, ldapKennung string, zugang bool, err error) {
	err = pool.QueryRow(ctx, `
		SELECT COALESCE(email, ''), COALESCE(ldap_kennung, '') FROM benutzer
		WHERE leser_id = $1
		ORDER BY erstellt_am, id LIMIT 1`, leserID).Scan(&email, &ldapKennung)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", false, nil // kein Konto ist kein Fehler
	}
	return email, ldapKennung, IstZugangskonto(email, ldapKennung), err
}

// IstZugangskonto sagt, ob sich mit einem Konto jemand anmeldet. Am Verzeichnisdienst zählt die
// LDAP-Kennung, gleich welche Adresse das Konto trägt. Am Mailserver der Schule zählt die
// Adresse.
func IstZugangskonto(email, ldapKennung string) bool {
	return strings.TrimSpace(ldapKennung) != "" || IstZustellbar(email)
}

// IstZustellbar sagt, ob es die Adresse eines Kontos gibt: Eine leere und die Ersatzadresse der
// Übernahme aus der bisherigen Bibliothekssoftware (PlatzhalterDomain) gibt es nirgends. Ein Mailserver, der weiterleitet, nimmt
// sie trotzdem an.
func IstZustellbar(email string) bool {
	adresse := strings.ToLower(strings.TrimSpace(email))
	return adresse != "" && !strings.HasSuffix(adresse, PlatzhalterDomain)
}

// KontoDerLeserzeile ist ein Konto, das mit seiner Leserzeile in den Papierkorb fiele.
type KontoDerLeserzeile struct {
	Rolle       string
	Email       string
	LDAPKennung string
}

// LadeNamenFuerKonto liefert Vor- und Nachnamen der Leserzeile, an der ein Konto entsteht. Wer als
// ehemalig markiert ist, bekommt keines (ErrKontoEinesEhemaligen). Die Zeile bleibt bis zum Ende der
// Transaktion gesperrt: Ein Markieren dazwischen fände das neue Konto nicht und ließe es offen.
func LadeNamenFuerKonto(ctx context.Context, tx pgx.Tx, leserID string) (vorname, nachname string, err error) {
	var ehemalig bool
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(vorname, ''), nachname, ist_abgaenger FROM leser WHERE id = $1 FOR SHARE`,
		leserID).Scan(&vorname, &nachname, &ehemalig)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return "", "", ErrLeserNichtGefunden
	case err == nil && ehemalig:
		return "", "", ErrKontoEinesEhemaligen
	}
	return vorname, nachname, err
}

// ErrKontoNichtEntstanden meldet ein INSERT ohne Zeile. Es ist der Phantom-Erfolg, den
// die Ratsche phantom_erfolg_test.go abfängt: Der Dialog meldete „angelegt", die Person
// stünde in der Leserdatei und käme nie ins Portal.
var ErrKontoNichtEntstanden = errors.New("das Konto ist nicht entstanden")

// KollegiumskontoNeu trägt die Angaben des neuen Kontos. Als Struktur, weil
// Vorname, Nachname, E-Mail und Leserzeile nebeneinander string sind: Vor- und Nachname
// positionsweise vertauscht, stünde die Person ohne jeden Fehler falsch im Konto.
type KollegiumskontoNeu struct {
	Vorname  string
	Nachname string
	Email    string
	LeserID  string
	Aktiv    bool
	// LDAPKennung macht das Konto zu einem LDAP-Konto (ARCHITEKTUR A30); leer meldet es sich am
	// Mailserver an.
	LDAPKennung string
}

// LegeKollegiumskontoAn hängt an eine Leserzeile das Anmeldekonto.
//
// `LeserID` wird ausdrücklich mitgegeben, damit der Wächter trg_benutzer_hat_leserzeile
// nicht anspringt: Er legt zu jedem Konto ohne Leserzeile eine frische an, und das wäre
// die zweite — genau der Doppeleintrag, um den es geht.
//
// Aktiv=false hinterlässt einen Antrag (zugang_beantragt_am), den die Freischaltungs-Zeile
// der Benutzerverwaltung zeigt.
//
// Eine belegte Adresse kommt als pgconn.PgError 23505 zurück; der Aufrufer macht daraus
// eine Auskunft (409), keine Störung.
//
// Liefert die Kennung des neuen Kontos: Mit ihr schreibt der Aufrufer den Protokolleintrag
// über das Konto (ziel_id), an dem die Auskunft es findet — auch nachdem es gelöscht ist.
func LegeKollegiumskontoAn(ctx context.Context, q KontoSchreiber, neu KollegiumskontoNeu) (string, error) {
	var kontoID string
	err := q.QueryRow(ctx, `
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv, leser_id, zugang_beantragt_am,
		                      anmeldeverfahren, ldap_kennung)
		VALUES ($1, $2, $3, 'kollegium', $4, $5, CASE WHEN $4 THEN NULL ELSE CURRENT_TIMESTAMP END,
		        CASE WHEN $6 = '' THEN 'imap' ELSE 'ldap' END, NULLIF($6, ''))
		RETURNING id::text
	`, neu.Vorname, neu.Nachname, strings.ToLower(strings.TrimSpace(neu.Email)), neu.Aktiv, neu.LeserID,
		strings.TrimSpace(neu.LDAPKennung)).Scan(&kontoID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && kontoID == "") {
		return "", ErrKontoNichtEntstanden
	}
	if err != nil {
		return "", err
	}
	return kontoID, nil
}

// IstAdressenKollision erkennt die belegte E-Mail-Adresse (benutzer_email_unique).
func IstAdressenKollision(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// LadeLeserIDVonKonto liefert die Leserzeile zu einem Konto ("" = unbekanntes Konto oder eines
// ohne Leserzeile).
//
// Gebraucht für „Deine Ausleihen“ im Portal und für den Selbstschutz beim Löschen und beim
// Markieren als ehemalig: Beides nähme einem Kollegen im selben Vorgang den eigenen Zugang.
func LadeLeserIDVonKonto(ctx context.Context, pool db.Pool, kontoID string) (string, error) {
	var leserID string
	err := pool.QueryRow(ctx,
		`SELECT COALESCE(leser_id::text, '') FROM benutzer WHERE id = $1`, kontoID).Scan(&leserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return leserID, err
}
