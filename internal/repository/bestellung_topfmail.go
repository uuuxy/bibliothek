package repository

import (
	"context"
	"time"
)

// Die kurze Mail an den Händler, wenn der Topf einer Bestellung wechselt. Sie geht nur zu einer
// Bestellung, die per Mail bei ihm ist: Eine aus der Übernahme oder eine, deren Mail nie
// hinausging, kennt er nicht aus einer Mail.

// sqlPerMailHinaus sagt, ob die Bestellung per Mail beim Händler ist: im Programm bestellt und
// ohne vermerkten gescheiterten Versand. Die Bestellung muss als `b` gebunden sein.
const sqlPerMailHinaus = `(b.herkunft IS NULL AND b.mail_gescheitert_am IS NULL)`

// TopfmailAnschrift ist, was die Mail zum Topfwechsel über die Bestellung braucht.
type TopfmailAnschrift struct {
	PerMailHinaus bool
	// LinkWartet: Die Bestellung wartet auf die Bestätigung über ihren Link, und der Link geht
	// noch auf. Dort holt der Händler die Etiketten; die Mail hängt dann keine an.
	LinkWartet bool
	// Empfaenger ist die heutige Adresse des Lieferanten, ohne ihn die am Beleg.
	Empfaenger   string
	Bestelldatum time.Time
	Titel        int
	Exemplare    int
}

// LadeTopfmailAnschrift liest Empfänger, Datum und Menge der Bestellung für die Mail zum
// Topfwechsel; pgx.ErrNoRows, wenn es die Bestellung nicht gibt.
func LadeTopfmailAnschrift(ctx context.Context, db Datenbank, bestellungID string) (TopfmailAnschrift, error) {
	var a TopfmailAnschrift
	err := db.QueryRow(ctx, `
		SELECT `+sqlPerMailHinaus+`, b.bestaetigt_am IS NULL AND `+sqlLinkGilt+`,
		       COALESCE(l.email, b.lieferant_email), b.bestelldatum,
		       (SELECT count(*) FROM bestellungen_positionen p WHERE p.bestellung_id = b.id),
		       b.anzahl_exemplare
		FROM bestellungen_verlauf b
		LEFT JOIN lieferanten l ON l.id = b.lieferant_id
		WHERE b.id = $1`, bestellungID).Scan(&a.PerMailHinaus, &a.LinkWartet, &a.Empfaenger, &a.Bestelldatum, &a.Titel, &a.Exemplare)
	return a, err
}
