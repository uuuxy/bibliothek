package repository

import (
	"context"
	"errors"
	"time"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
)

// Der Versand der Bestellmail steht an der Bestellung: mail_gescheitert_am trägt den Zeitpunkt
// des letzten gescheiterten Versuchs; NULL heißt, dass kein gescheiterter Versand vermerkt ist.

// sqlBestellmailOffen ist der Vermerk, wie Liste, Detail und der erneute Versand ihn lesen:
// der Zeitpunkt des gescheiterten Versands, solange die Bestellung nicht bestätigt und kein
// Exemplar aus ihr eingetroffen ist (zugang_am stempelt nur das Eintreffen). Dann hat der
// Händler die Bestellung; „Mail nicht versendet" wäre falsch, und ein erneuter Versand brächte
// sie ein zweites Mal zu ihm. Die Bestellung muss als `b` gebunden sein.
const sqlBestellmailOffen = `CASE WHEN b.bestaetigt_am IS NULL AND NOT EXISTS (
	SELECT 1 FROM buecher_exemplare e WHERE e.bestellung_id = b.id AND e.zugang_am IS NOT NULL)
	THEN b.mail_gescheitert_am END`

// sqlBestelllinkNichtErhalten sagt, ob der Händler den Bestätigungs-Link nie bekam: Er stand in
// einer Mail, die nicht rausging, oder sie ging ohne ihn, weil die öffentliche Adresse fehlte. Dann
// endet er mit der Bestellung (ladeLinkEnde, LasseBestaetigungsLinkAblaufen); ein verschickter gilt
// mindestens bis zum nächsten Tag. Anders als der Vermerk bleibt das nach dem Wareneingang wahr:
// Geliefert hat der Händler dann auf einem anderen Weg. Die Bestellung muss als `b` gebunden sein.
const sqlBestelllinkNichtErhalten = `(` + sqlBestellungMitBestaetigung + ` AND (b.mail_gescheitert_am IS NOT NULL
	OR coalesce(b.token_gueltig_bis < b.bestelldatum + interval '1 minute', false)))`

// sqlBestellungMitBestaetigung sagt, ob die Bestellung mit einem Bestätigungs-Link rausging.
// Für sie zeigt die Oberfläche den Bestätigungsblock, in dem sich die Zusage des Händlers
// nachtragen lässt; Liste, Detail und NimmBestellmailVermerk lesen dieselbe Bedingung. Die
// Bestellung muss als `b` gebunden sein.
const sqlBestellungMitBestaetigung = `b.bestaetigungs_token_hash IS NOT NULL`

// sqlLinkGilt sagt, ob der Bestätigungs-Link der Bestellung noch aufgeht: Liste, Detail und die
// Mail zum Topfwechsel lesen dieselbe Bedingung. Die Bestellung muss als `b` gebunden sein.
const sqlLinkGilt = `(` + sqlBestellungMitBestaetigung + ` AND (b.token_gueltig_bis IS NULL OR b.token_gueltig_bis > now()))`

// ErrBestellmailNichtOffen meldet: Die Bestellung trägt keinen offenen gescheiterten Versand.
// Ihre Mail ging raus, ein anderer Arbeitsplatz sendet sie gerade erneut, sie ist bestätigt,
// oder sie ist älter als der Vermerk.
var ErrBestellmailNichtOffen = errors.New("für diese Bestellung ist kein gescheiterter Versand vermerkt")

// ErrBestellmailMitBestaetigung meldet: Die Bestellung ging mit einem Bestätigungs-Link raus.
// Ihren Vermerk nimmt die nachgetragene Zusage des Händlers, nicht NimmBestellmailVermerk.
var ErrBestellmailMitBestaetigung = errors.New("die Bestellung hat einen Bestätigungsschritt")

// BestellmailAuftrag ist, was der erneute Versand über die Bestellung wissen muss.
type BestellmailAuftrag struct {
	LieferantName string
	// Empfaenger ist die heutige Adresse des Lieferanten. Ist er gelöscht, bleibt es die
	// Adresse, die am Beleg steht.
	Empfaenger   string
	Kundennummer string
	Mittel       string
	// Nachlass ist der Satz der Bestellung, nil bei einer Bestellung von vor dem Nachlass.
	Nachlass   *int
	Positionen []BestellmailPosition
	// Bestelldatum ist der Tag der Bestellung; die Mail nennt ihn auch, wenn sie später geht.
	Bestelldatum time.Time
}

// BestellmailPosition ist eine bestellte Zeile, wie sie im Anschreiben steht.
type BestellmailPosition struct {
	Titel, Autor, ISBN, Verlag string
	Menge                      int
}

// MerkeBestellmailGescheitert vermerkt an der Bestellung, dass ihre Mail nicht rausging.
// pgx.ErrNoRows, wenn es die Bestellung nicht gibt.
func MerkeBestellmailGescheitert(ctx context.Context, pool db.Pool, bestellungID string) error {
	tag, err := pool.Exec(ctx,
		`UPDATE bestellungen_verlauf SET mail_gescheitert_am = now() WHERE id = $1`, bestellungID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// BeanspruchBestellmail nimmt der Bestellung den Vermerk und liefert, was der erneute Versand
// braucht. Nur eine Anfrage bekommt den Auftrag: Ein zweiter Klick und ein zweiter
// Arbeitsplatz finden keinen Vermerk mehr und bekommen ErrBestellmailNichtOffen, die Mail
// geht nicht doppelt an den Lieferanten. Scheitert der Versand danach, setzt
// MerkeBestellmailGescheitert den Vermerk wieder. pgx.ErrNoRows, wenn es die Bestellung
// nicht gibt. Die Positionen kommen zuerst: Scheitert ihr Lesen, behält die Bestellung den Vermerk.
func BeanspruchBestellmail(ctx context.Context, pool db.Pool, bestellungID string) (*BestellmailAuftrag, error) {
	positionen, err := ladeBestellmailPositionen(ctx, pool, bestellungID)
	if err != nil {
		return nil, err
	}
	a := BestellmailAuftrag{Positionen: positionen}
	err = pool.QueryRow(ctx, `
		UPDATE bestellungen_verlauf ziel
		   SET mail_gescheitert_am = NULL
		  FROM (SELECT b.id, COALESCE(l.email, b.lieferant_email) AS empfaenger
		          FROM bestellungen_verlauf b
		          LEFT JOIN lieferanten l ON l.id = b.lieferant_id
		         WHERE b.id = $1 AND `+sqlBestellmailOffen+` IS NOT NULL
		           FOR UPDATE OF b) offen
		 WHERE ziel.id = offen.id
		RETURNING ziel.lieferant_name, offen.empfaenger, COALESCE(ziel.kundennummer, ''), COALESCE(ziel.mittel, ''),
		          ziel.nachlass, ziel.bestelldatum`,
		bestellungID).Scan(&a.LieferantName, &a.Empfaenger, &a.Kundennummer, &a.Mittel, &a.Nachlass, &a.Bestelldatum)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, deuteBestellmailNichtOffen(ctx, pool, bestellungID)
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// deuteBestellmailNichtOffen unterscheidet die zwei Gründe, aus denen kein Auftrag
// zu haben war: Die Bestellung gibt es nicht, oder sie trägt keinen Vermerk.
func deuteBestellmailNichtOffen(ctx context.Context, pool db.Pool, bestellungID string) error {
	var vorhanden bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM bestellungen_verlauf WHERE id = $1)`, bestellungID).Scan(&vorhanden); err != nil {
		return err
	}
	if !vorhanden {
		return pgx.ErrNoRows
	}
	return ErrBestellmailNichtOffen
}

// ladeBestellmailPositionen liest die Zeilen der Bestellung für das Anschreiben. Titel und ISBN
// stehen an der Position, Autor und Verlag am Titel; ist der Titel gelöscht, bleiben sie leer.
func ladeBestellmailPositionen(ctx context.Context, pool db.Pool, bestellungID string) ([]BestellmailPosition, error) {
	rows, err := pool.Query(ctx, `
		SELECT p.titel_name, COALESCE(t.autor, ''), COALESCE(p.isbn, ''), COALESCE(t.verlag, ''), p.menge
		  FROM bestellungen_positionen p
		  LEFT JOIN buecher_titel t ON t.id = p.titel_id
		 WHERE p.bestellung_id = $1
		 ORDER BY p.titel_name COLLATE deutsch, p.id`, bestellungID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	positionen := []BestellmailPosition{}
	for rows.Next() {
		var p BestellmailPosition
		if err := rows.Scan(&p.Titel, &p.Autor, &p.ISBN, &p.Verlag, &p.Menge); err != nil {
			return nil, err
		}
		positionen = append(positionen, p)
	}
	return positionen, rows.Err()
}

// NimmBestellmailVermerk entfernt den Vermerk über den gescheiterten Versand, ohne zu senden:
// Die Bibliothek hat den Händler auf anderem Weg erreicht. Nur für Bestellungen ohne
// Bestätigungs-Link, sonst nennte der Bestätigungsblock den Link danach als mit der Mail
// verschickt. pgx.ErrNoRows, wenn es die Bestellung nicht gibt.
func NimmBestellmailVermerk(ctx context.Context, pool db.Pool, bestellungID string) error {
	tag, err := pool.Exec(ctx, `
		UPDATE bestellungen_verlauf b
		   SET mail_gescheitert_am = NULL
		 WHERE b.id = $1
		   AND `+sqlBestellmailOffen+` IS NOT NULL
		   AND NOT (`+sqlBestellungMitBestaetigung+`)`, bestellungID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	// Nichts entfernt: Die Bestellung gibt es nicht, sie trägt keinen Vermerk, oder sie hat
	// einen Bestätigungsschritt.
	var mitBestaetigung bool
	if err := pool.QueryRow(ctx, `
		SELECT `+sqlBestellungMitBestaetigung+` AND `+sqlBestellmailOffen+` IS NOT NULL
		  FROM bestellungen_verlauf b WHERE b.id = $1`, bestellungID).Scan(&mitBestaetigung); err != nil {
		return err
	}
	if mitBestaetigung {
		return ErrBestellmailMitBestaetigung
	}
	return ErrBestellmailNichtOffen
}

// MerkeBestellmailVersendet hält an der Bestellung die Adresse fest, an die der erneute
// Versand ging: Am Beleg steht, wohin die Bestellung gegangen ist. pgx.ErrNoRows, wenn es
// die Bestellung nicht gibt.
func MerkeBestellmailVersendet(ctx context.Context, pool db.Pool, bestellungID, empfaenger string) error {
	tag, err := pool.Exec(ctx, `
		UPDATE bestellungen_verlauf SET lieferant_email = $2, mail_gescheitert_am = NULL WHERE id = $1`,
		bestellungID, empfaenger)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
