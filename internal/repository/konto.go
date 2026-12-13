package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Konto ist der Zugang einer Person zum Programm: Lehrkraft, Verwaltung oder Helfer (Tabelle
// benutzer).
type Konto struct {
	// ID ist die UUID des Kontos.
	ID string `json:"id"`
	// BarcodeID ist die Ausweisnummer aus der Leserzeile des Kontos.
	BarcodeID string `json:"barcode_id"`
	Vorname   string `json:"vorname"`
	Nachname  string `json:"nachname"`
	// Rolle ist die Rechteklasse des Kontos (Aufzählung benutzer_rolle).
	Rolle string `json:"rolle"`
	// Email ist die Adresse, mit der sich die Person anmeldet.
	Email string `json:"email"`
	// Aktiv sagt, ob sich die Person anmelden darf.
	Aktiv      bool      `json:"aktiv"`
	ErstelltAm time.Time `json:"erstellt_am"`
	// ZugangBeantragtAm setzt die Selbstanmeldung, das Freischalten leert es; nil heißt kein
	// offener Antrag.
	ZugangBeantragtAm *time.Time `json:"zugang_beantragt_am"`
	// LeserID ist die Leserzeile des Kontos: Dort stehen Ausweis und Ausleihen. Jedes Konto
	// hat eine; dafür sorgt ein Trigger und nicht der Rufer.
	LeserID string `json:"leser_id"`
	// Anmeldeverfahren nennt den Server, der das Passwort prüft (AnmeldeverfahrenIMAP oder
	// AnmeldeverfahrenLDAP).
	Anmeldeverfahren string `json:"anmeldeverfahren"`
	// LDAPKennung ist der Name des Kontos im Verzeichnisdienst; leer bei IMAP.
	LDAPKennung string `json:"ldap_kennung"`
	// Zustaendig nennt die Bereiche, aus denen das Konto Klassensätze und Meldungen sieht.
	Zustaendig []string `json:"zustaendig"`
}

// KontoAbfragen liest und schreibt die Konten: die Zugänge von Lehrkräften, Verwaltung und
// Helfern zum Programm (Tabelle benutzer).
type KontoAbfragen struct {
	pool db.Pool
}

// NewKontoAbfragen liefert die Abfragen der Konten an Postgres.
func NewKontoAbfragen(pool db.Pool) *KontoAbfragen {
	return &KontoAbfragen{pool: pool}
}

// Wer ausleihen darf, entscheidet die Leserzeile und nicht das Konto: Die Theke sucht einen
// aktiven Leser, kein Konto.

// LadeAlle lädt alle Konten mit der Ausweisnummer ihrer Leserzeile, sortiert nach Nachname und
// Vorname.
func (a *KontoAbfragen) LadeAlle(ctx context.Context) ([]Konto, error) {
	query := `
		SELECT b.id, coalesce(l.barcode_id, ''), b.vorname, b.nachname, b.email, b.rolle, b.aktiv,
		       b.erstellt_am, b.zugang_beantragt_am, coalesce(b.leser_id::text, ''),
		       b.anmeldeverfahren, coalesce(b.ldap_kennung, ''), b.zustaendig
		FROM benutzer b
		LEFT JOIN leser l ON l.id = b.leser_id
		ORDER BY b.nachname COLLATE deutsch, b.vorname COLLATE deutsch, b.id
	`
	rows, err := a.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	konten := []Konto{}
	for rows.Next() {
		var k Konto
		err := rows.Scan(&k.ID, &k.BarcodeID, &k.Vorname, &k.Nachname, &k.Email, &k.Rolle, &k.Aktiv, &k.ErstelltAm,
			&k.ZugangBeantragtAm, &k.LeserID, &k.Anmeldeverfahren, &k.LDAPKennung, &k.Zustaendig)
		if err != nil {
			return nil, err
		}
		konten = append(konten, k)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return konten, nil
}

// IstEmailVergeben meldet, ob eine Adresse schon zu einem Konto gehört; ausserID nimmt das
// Konto aus, das gerade bearbeitet wird. Verglichen wird in der Normalform der Anmeldung, ohne
// Rücksicht auf Groß- und Kleinschreibung (LadeAnmeldeKonto). Bei einem genauen Vergleich
// gingen zwei Konten durch, die sich nur in der Schreibweise unterscheiden, und welches die
// Anmeldung öffnet, entschiede die Reihenfolge in der Tabelle. Der Index
// uniq_benutzer_email_lower hält dasselbe in der Datenbank.
func (a *KontoAbfragen) IstEmailVergeben(ctx context.Context, email string, ausserID string) (bool, error) {
	var vergeben bool
	var err error
	if ausserID == "" {
		err = a.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM benutzer WHERE LOWER(email) = LOWER($1))", email).Scan(&vergeben)
	} else {
		err = a.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM benutzer WHERE LOWER(email) = LOWER($1) AND id != $2)", email, ausserID).Scan(&vergeben)
	}
	return vergeben, err
}

// IstLDAPKennungVergeben meldet, ob eine LDAP-Kennung schon zu einem anderen Konto gehört, als
// Kennung oder als E-Mail; ausserID nimmt das Konto aus, das gerade bearbeitet wird. Die
// Anmeldung findet ein Konto über beides, und eine Eingabe, die zwei Konten trifft, meldet keines
// an (ErrAnmeldungMehrdeutig).
func (a *KontoAbfragen) IstLDAPKennungVergeben(ctx context.Context, kennung string, ausserID string) (bool, error) {
	var vergeben bool
	err := a.pool.QueryRow(ctx, `
		SELECT EXISTS(
		    SELECT 1 FROM benutzer
		     WHERE (LOWER(ldap_kennung) = LOWER($1) OR LOWER(email) = LOWER($1))
		       AND id IS DISTINCT FROM NULLIF($2, '')::uuid)`,
		kennung, ausserID).Scan(&vergeben)
	return vergeben, err
}

// IstAusweisnummerVergeben sucht in der Lesertabelle: Dort steht jede Ausweisnummer, und der
// Index uniq_schueler_barcode_active hält sie eindeutig. Gelöschte Leser geben ihre Nummer
// frei.
//
// ausserID ist die ID des Kontos; ausgenommen wird seine Leserzeile. Der Rufer muss die ID
// des Lesers dafür nicht kennen.
func (a *KontoAbfragen) IstAusweisnummerVergeben(ctx context.Context, ausweisnummer string, ausserID string) (bool, error) {
	var vergeben bool
	err := a.pool.QueryRow(ctx, `
		SELECT EXISTS(
		    SELECT 1 FROM leser
		     WHERE barcode_id = $1
		       AND deleted_at IS NULL
		       AND id IS DISTINCT FROM (SELECT leser_id FROM benutzer WHERE id = NULLIF($2, '')::uuid))`,
		ausweisnummer, ausserID).Scan(&vergeben)
	return vergeben, err
}

// HatLeserzeileOhneKonto meldet, ob für den Namen schon ein Kollege ohne Konto in der
// Lesertabelle steht. So bleibt seine Zeile nach dem Löschen des Kontos zurück, weil die
// Ausleihen daran hängen, und so kommt sie aus der Übernahme aus Altsoftware.
//
// Nur das Kollegium zählt (ein Schüler gleichen Namens ist eine andere Person) und nur Zeilen
// ohne Konto: Hat der Namensvetter schon eines, ist der Neue ein zweiter Mensch. Verglichen
// wird in suchnorm wie bei der Namensdublette beim Anlegen eines Lesers.
func (a *KontoAbfragen) HatLeserzeileOhneKonto(ctx context.Context, vorname, nachname string) (bool, error) {
	var vorhanden bool
	err := a.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM leser l
			WHERE l.art <> 'schueler' AND l.deleted_at IS NULL
			  AND suchnorm(l.vorname) = suchnorm($1) AND suchnorm(l.nachname) = suchnorm($2)
			  AND NOT EXISTS (SELECT 1 FROM benutzer b WHERE b.leser_id = l.id))`,
		vorname, nachname).Scan(&vorhanden)
	return vorhanden, err
}

// KontoNeu sind die Angaben eines neuen Kontos.
type KontoNeu struct {
	Vorname  string
	Nachname string
	Email    string
	Rolle    string
	// Anmeldeverfahren ist AnmeldeverfahrenIMAP oder AnmeldeverfahrenLDAP; LDAPKennung gehört
	// nur zu LDAP.
	Anmeldeverfahren string
	LDAPKennung      string
	// Ausweisnummer nil oder leer lässt die Leserzeile ohne Nummer.
	Ausweisnummer *string
	// Zustaendig nil lässt die Vorgabe der Spalte stehen: für alle Bereiche zuständig.
	Zustaendig []string
}

// LegeAn legt ein Konto an, trägt die Ausweisnummer in seine Leserzeile ein und liefert die ID
// des Kontos. Beides geschieht in einer Transaktion: Ein Konto ohne Leserzeile fände die Theke
// nicht, eine Leserzeile ohne Konto stünde namenlos in der Lesertabelle. Die Zeile legt der
// Trigger an (trg_benutzer_hat_leserzeile); die Ausweisnummer kennt er nicht.
func (a *KontoAbfragen) LegeAn(ctx context.Context, neu KontoNeu) (string, error) {
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer db.Verwerfe(ctx, tx)

	var kontoID, leserID string
	err = tx.QueryRow(ctx, `
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv, anmeldeverfahren, ldap_kennung)
		VALUES ($1, $2, $3, $4::benutzer_rolle, true, COALESCE(NULLIF($5, ''), 'imap'), NULLIF($6, ''))
		RETURNING id, leser_id::text
	`, neu.Vorname, neu.Nachname, neu.Email, neu.Rolle, neu.Anmeldeverfahren, neu.LDAPKennung).Scan(&kontoID, &leserID)
	if err != nil {
		return "", err
	}

	if neu.Ausweisnummer != nil && *neu.Ausweisnummer != "" {
		tag, err := tx.Exec(ctx, `UPDATE leser SET barcode_id = $1 WHERE id = $2`, *neu.Ausweisnummer, leserID)
		if err != nil {
			return "", err
		}
		// Keine Zeile getroffen hieße: Das Konto hat keine Leserzeile. Der Trigger sichert sie
		// zu; ohne diese Prüfung entstünde sonst ein Konto, dessen Ausweisnummer nirgends
		// steht und das die Theke nicht findet.
		if tag.RowsAffected() == 0 {
			return "", fmt.Errorf("die Leserzeile des neuen Kontos fehlt (id %s)", leserID)
		}
	}
	if err := setzeZustaendig(ctx, tx, kontoID, neu.Zustaendig); err != nil {
		return "", err
	}
	return kontoID, tx.Commit(ctx)
}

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

// ErrKontoNichtGefunden meldet eine unbekannte ID beim Ändern oder Löschen. Keine getroffene
// Zeile ist hier ein Fehler: Die Tür schriebe sonst einen Protokolleintrag über eine Änderung,
// die es nicht gab.
var ErrKontoNichtGefunden = errors.New("benutzer nicht gefunden")

// Aendere ändert die genannten Felder eines Kontos und führt die Leserzeile mit, in einer
// Transaktion; es liefert den Stand des Kontos danach.
//
// Name und Ausweis stehen für die Theke in der Leserzeile, für die Anmeldung am Konto. Liefen
// sie auseinander, hieße dieselbe Person an der Theke anders als in der Verwaltung der Konten,
// und der Ausweis, den jemand hier einträgt, bliebe wirkungslos.
func (a *KontoAbfragen) Aendere(ctx context.Context, p KontoAenderung) (KontoStand, error) {
	var stand KontoStand
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return stand, err
	}
	defer db.Verwerfe(ctx, tx)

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
	var leserID *string
	adresseBisher, zugangEndet := "", false
	err = tx.QueryRow(ctx, `
		UPDATE benutzer
		SET vorname = COALESCE($1, vorname), nachname = COALESCE($2, nachname),
		    email = COALESCE($3, email), rolle = COALESCE($4::benutzer_rolle, rolle),
		    aktiv = COALESCE($5, aktiv),
		    -- Freischalten erledigt den Antrag; ein späteres Deaktivieren soll nicht
		    -- wieder wie ein Antrag aussehen.
		    zugang_beantragt_am = CASE WHEN $5 IS TRUE THEN NULL ELSE zugang_beantragt_am END,
		    anmeldeverfahren = COALESCE($7, anmeldeverfahren),
		    ldap_kennung = CASE WHEN COALESCE($7, anmeldeverfahren) = 'imap' THEN NULL
		                        ELSE COALESCE(NULLIF($8, ''), ldap_kennung) END,
		    zustaendig = COALESCE($10::text[], zustaendig),
		    aktualisiert_am = CURRENT_TIMESTAMP
		WHERE id = $6 AND ($9::text IS NULL OR email = $9)
		RETURNING leser_id::text, old.email, email, rolle::text, aktiv, anmeldeverfahren, coalesce(ldap_kennung, ''), zustaendig,
		          NOT new.aktiv OR old.anmeldeverfahren IS DISTINCT FROM new.anmeldeverfahren
		          OR CASE WHEN new.anmeldeverfahren = 'imap' THEN lower(old.email) IS DISTINCT FROM lower(new.email)
		                  ELSE lower(old.ldap_kennung) IS DISTINCT FROM lower(new.ldap_kennung) END
	`, p.Vorname, p.Nachname, p.Email, p.Rolle, p.Aktiv, p.ID, p.Anmeldeverfahren, p.LDAPKennung, p.EmailBisher, p.Zustaendig).Scan(
		&leserID, &adresseBisher, &stand.Email, &stand.Rolle, &stand.Aktiv, &stand.Anmeldeverfahren, &stand.LDAPKennung, &stand.Zustaendig, &zugangEndet)
	if errors.Is(err, pgx.ErrNoRows) {
		return stand, ErrKontoNichtGefunden
	}
	if err != nil {
		return stand, err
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
	return stand, tx.Commit(ctx)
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

// LadeRolle liefert die gespeicherte Rolle eines Kontos in Großschreibung; ohne Treffer ("",
// nil). rolle::text, weil die Spalte die Aufzählung benutzer_rolle ist.
func (a *KontoAbfragen) LadeRolle(ctx context.Context, id string) (string, error) {
	var rolle string
	err := a.pool.QueryRow(ctx, `SELECT UPPER(rolle::text) FROM benutzer WHERE id = $1`, id).Scan(&rolle)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("konnte die Rolle des Benutzers nicht lesen: %w", err)
	}
	return rolle, nil
}

// IstLDAPKennungKollision erkennt die Ablehnung einer LDAP-Kennung, die schon ein anderes Konto
// trägt (Index uniq_benutzer_ldap_kennung_lower).
func IstLDAPKennungKollision(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" &&
		pgErr.ConstraintName == "uniq_benutzer_ldap_kennung_lower"
}

// IstLDAPKennungFehlend erkennt die Ablehnung eines LDAP-Kontos ohne Kennung
// (benutzer_ldap_kennung_nur_bei_ldap).
func IstLDAPKennungFehlend(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23514" &&
		pgErr.ConstraintName == "benutzer_ldap_kennung_nur_bei_ldap"
}
