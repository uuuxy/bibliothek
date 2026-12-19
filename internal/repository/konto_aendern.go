package repository

import (
	"context"
	"errors"
	"fmt"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
)

// ErrKontoEinesEhemaligen weist ab, einer Person, die als ehemalig markiert ist, das Konto
// einzuschalten oder ein neues anzulegen. Es öffnet sich wieder, wenn die Akte sie aktiv setzt
// (SetzeEhemalig).
var ErrKontoEinesEhemaligen = errors.New("konto eines ehemaligen wird nicht geöffnet")

// KontoAenderung nennt, was an einem Konto geändert wird. Ein Feld ohne Wert (nil) ist nicht
// genannt und bleibt, wie es ist: Was ein anderer Platz inzwischen daran gespeichert hat,
// überschreibt die Änderung nicht.
type KontoAenderung struct {
	ID       string
	Vorname  *string
	Nachname *string
	Email    *string
	Rolle    *string
	Aktiv    *bool
	// Anmeldeverfahren und LDAPKennung: Wechselt das Konto zu IMAP, fällt die Kennung weg; ein
	// LDAP-Konto ohne Kennung lehnt die Datenbank ab (benutzer_ldap_kennung_nur_bei_ldap).
	Anmeldeverfahren *string
	LDAPKennung      *string
	// BarcodeGenannt: Die Änderung nennt die Ausweisnummer. Barcode nil oder leer heißt dann
	// „kein Ausweis"; ohne BarcodeGenannt bleibt die Nummer der Leserzeile stehen.
	BarcodeGenannt bool
	Barcode        *string
	// Zustaendig nil lässt die Bereiche stehen.
	Zustaendig []string
	// EmailBisher: Geändert wird nur, wenn das Konto noch diese Adresse trägt; sonst
	// ErrKontoNichtGefunden. Der Adressabgleich überschreibt so keine Adresse, die inzwischen
	// jemand von Hand eingetragen hat.
	EmailBisher *string
	// SitzungBehalten ist die Anmeldung des Aufrufers. Ändert er sein eigenes Konto, bleibt sie
	// bestehen, wenn die übrigen Anmeldungen des Kontos enden; ein Tippfehler in der eigenen
	// Adresse soll ihn nicht sofort aussperren.
	SitzungBehalten string
	// MitAbgang: Aktiv folgt dem Markieren als ehemalig (schalteKontoMitAbgang). Ohne es hat
	// jemand in der Benutzerverwaltung entschieden, und „Wieder aktiv setzen" in der Akte rührt
	// das Konto nicht mehr an.
	MitAbgang bool
}

// KontoStand ist ein Konto nach dem Ändern: was der Protokolleintrag darüber festhält.
type KontoStand struct {
	Email            string
	Rolle            string
	Aktiv            bool
	Anmeldeverfahren string
	LDAPKennung      string
	Zustaendig       []string
}

// Aendere ändert die genannten Felder eines Kontos und führt die Leserzeile mit, in einer
// Transaktion; es liefert den Stand des Kontos danach.
//
// Name und Ausweis stehen für die Theke in der Leserzeile, für die Anmeldung am Konto. Liefen
// sie auseinander, hieße dieselbe Person an der Theke anders als in der Verwaltung der Konten,
// und der Ausweis, den jemand hier einträgt, bliebe wirkungslos.
func (a *KontoAbfragen) Aendere(ctx context.Context, p KontoAenderung) (KontoStand, error) {
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return KontoStand{}, err
	}
	defer db.Verwerfe(ctx, tx)

	stand, err := aendereKonto(ctx, tx, p)
	if err != nil {
		return stand, err
	}
	return stand, tx.Commit(ctx)
}

// aendereKonto ist Aendere in der Transaktion des Rufers: der eine Schreibweg zu den Feldern
// eines Kontos, auch für das Markieren als ehemalig.
func aendereKonto(ctx context.Context, tx pgx.Tx, p KontoAenderung) (KontoStand, error) {
	var stand KontoStand
	if err := sperreLeserzeileDesKontos(ctx, tx, p.ID); err != nil {
		return stand, err
	}

	// Ein nicht genanntes Feld kommt als NULL an und behält seinen Wert; leeren lässt sich
	// über diese Tür keine der Spalten.
	//
	// zugangEndet: Das Konto ist deaktiviert, oder es meldet sich anders an als bei der
	// Anmeldung, die eine Sitzung geöffnet hat (Verfahren, bei IMAP die Adresse, bei LDAP die
	// Kennung). Deren Sitzungen enden dann samt Prüfwert des Passworts; sonst gälte ein altes
	// Cookie nach dem Reaktivieren wieder, und wer sich mit der früheren Adresse angemeldet hat,
	// bliebe im Konto.
	// oeffnetEhemaligen: Die Änderung schaltete den Zugang einer Person ein, die gegangen ist. Die
	// Leserzeile ist seit sperreLeserzeileDesKontos gesperrt; niemand markiert sie dazwischen.
	var leserID *string
	adresseBisher, zugangEndet, oeffnetEhemaligen := "", false, false
	err := tx.QueryRow(ctx, `
		UPDATE benutzer
		SET vorname = COALESCE($1, vorname), nachname = COALESCE($2, nachname),
		    email = COALESCE($3, email), rolle = COALESCE($4::benutzer_rolle, rolle),
		    aktiv = COALESCE($5, aktiv),
		    -- Freischalten erledigt den Antrag; ein späteres Deaktivieren soll nicht
		    -- wieder wie ein Antrag aussehen.
		    zugang_beantragt_am = CASE WHEN $5 IS TRUE THEN NULL ELSE zugang_beantragt_am END,
		    mit_abgang_deaktiviert = CASE WHEN $5 IS NULL THEN mit_abgang_deaktiviert
		                                  ELSE $11 AND NOT $5 END,
		    anmeldeverfahren = COALESCE($7, anmeldeverfahren),
		    ldap_kennung = CASE WHEN COALESCE($7, anmeldeverfahren) = 'imap' THEN NULL
		                        ELSE COALESCE(NULLIF($8, ''), ldap_kennung) END,
		    zustaendig = COALESCE($10::text[], zustaendig),
		    aktualisiert_am = CURRENT_TIMESTAMP
		WHERE id = $6 AND ($9::text IS NULL OR email = $9)
		RETURNING leser_id::text, old.email, email, rolle::text, aktiv, anmeldeverfahren, coalesce(ldap_kennung, ''), zustaendig,
		          NOT new.aktiv OR old.anmeldeverfahren IS DISTINCT FROM new.anmeldeverfahren
		          OR CASE WHEN new.anmeldeverfahren = 'imap' THEN lower(old.email) IS DISTINCT FROM lower(new.email)
		                  ELSE lower(old.ldap_kennung) IS DISTINCT FROM lower(new.ldap_kennung) END,
		          new.aktiv AND NOT old.aktiv AND EXISTS (
		              SELECT 1 FROM leser l WHERE l.id = new.leser_id AND l.ist_abgaenger)
	`, p.Vorname, p.Nachname, p.Email, p.Rolle, p.Aktiv, p.ID, p.Anmeldeverfahren, p.LDAPKennung, p.EmailBisher, p.Zustaendig, p.MitAbgang).Scan(
		&leserID, &adresseBisher, &stand.Email, &stand.Rolle, &stand.Aktiv, &stand.Anmeldeverfahren, &stand.LDAPKennung, &stand.Zustaendig, &zugangEndet, &oeffnetEhemaligen)
	if errors.Is(err, pgx.ErrNoRows) {
		return stand, ErrKontoNichtGefunden
	}
	if err != nil {
		return stand, err
	}
	if oeffnetEhemaligen {
		return stand, ErrKontoEinesEhemaligen
	}
	if zugangEndet {
		if _, err := tx.Exec(ctx,
			`DELETE FROM sitzungen WHERE benutzer_id = $1 AND id IS DISTINCT FROM NULLIF($2, '')::uuid`,
			p.ID, p.SitzungBehalten); err != nil {
			return stand, fmt.Errorf("sitzungen beenden: %w", err)
		}
	}
	if err := verschiebeKlassenleitungen(ctx, tx, adresseBisher, stand.Email); err != nil {
		return stand, err
	}

	// Die Leserzeile nur anfassen, wenn die Änderung eines ihrer Felder nennt.
	if leserID != nil && (p.Vorname != nil || p.Nachname != nil || p.BarcodeGenannt) {
		tag, err := tx.Exec(ctx, `
			UPDATE leser
			SET vorname = COALESCE($1, vorname), nachname = COALESCE($2, nachname),
			    barcode_id = CASE WHEN $3::boolean THEN NULLIF($4::text, '') ELSE barcode_id END
			WHERE id = $5
		`, p.Vorname, p.Nachname, p.BarcodeGenannt, barcodeText(p.Barcode), *leserID)
		if err != nil {
			return stand, err
		}
		// Keine Zeile getroffen hieße: Der Name ist am Konto geändert und an der Leserzeile
		// nicht, dieselbe Person hieße an der Theke anders als in der Verwaltung.
		if tag.RowsAffected() == 0 {
			return stand, fmt.Errorf("die Leserzeile %s zu Konto %s fehlt", *leserID, p.ID)
		}
	}
	return stand, nil
}

// sperreLeserzeileDesKontos sperrt die Leserzeile eines Kontos, bevor das Konto geschrieben
// wird: erst leser, dann benutzer, wie AendereLeser und die Folge Schüler → Ausleihe → Exemplar
// (ARCHITEKTUR 6.4). Andersherum verklemmten sich zwei Plätze, die dieselbe Person zugleich in
// der Akte und in der Benutzerverwaltung ändern. Ein Konto ohne Leserzeile sperrt nichts.
func sperreLeserzeileDesKontos(ctx context.Context, tx pgx.Tx, kontoID string) error {
	var leserID string
	err := tx.QueryRow(ctx, `
		SELECT l.id::text FROM leser l JOIN benutzer b ON b.leser_id = l.id
		WHERE b.id = $1 FOR UPDATE OF l`, kontoID).Scan(&leserID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("leserzeile des kontos sperren: %w", err)
	}
	return nil
}

// barcodeText macht aus dem Ausweis, der fehlen darf, einen Text: nil und "" heißen beide
// „kein Ausweis" und werden in der Leserzeile zu NULL. Ein leerer Text wäre dort eine vergebene
// Nummer und verletzte die Eindeutigkeit gegen den nächsten Leser ohne Ausweis.
func barcodeText(b *string) string {
	if b == nil {
		return ""
	}
	return *b
}
