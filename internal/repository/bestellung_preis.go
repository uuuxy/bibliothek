package repository

import (
	"context"
	"errors"
	"fmt"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/betrag"

	"github.com/jackc/pgx/v5"
)

// HoechsteBestellsumme ist der größte Betrag, den die Summe einer Bestellung fasst
// (bestellungen_verlauf.gesamtbetrag, NUMERIC(10,2)). Sechs Positionen zu 200 Stück zum höchsten
// Einzelpreis überschreiten ihn schon; ohne die Prüfung endete das mit einem Serverfehler.
const HoechsteBestellsumme = betrag.Cent(9_999_999_999)

// ErrBestellsummeZuHoch heißt: Die Summe der Bestellung überstiege HoechsteBestellsumme.
var ErrBestellsummeZuHoch = errors.New("die summe der bestellung überstiege 99.999.999,99 €")

// pruefeBestellsumme liefert ErrBestellsummeZuHoch, wenn die Positionen der Bestellung zusammen
// mehr ergeben, als die Summe der Bestellung fasst.
func pruefeBestellsumme(ctx context.Context, tx pgx.Tx, bestellungID string) error {
	var summe betrag.Cent
	if err := tx.QueryRow(ctx, `
		SELECT coalesce(sum(menge * einzelpreis), 0) FROM bestellungen_positionen WHERE bestellung_id = $1`,
		bestellungID).Scan(&summe); err != nil {
		return err
	}
	if summe > HoechsteBestellsumme {
		return ErrBestellsummeZuHoch
	}
	return nil
}

// AenderePositionspreis setzt den Einzelpreis einer Bestellposition neu und zieht mit, was ihn
// beim Bestellen übernommen hat: den Einkaufspreis der Exemplare dieses Titels aus der Bestellung
// und die Summe der Bestellung, alles in einer Transaktion. Es liefert den Titel, den alten Preis
// und die Zahl der geänderten Exemplare; pgx.ErrNoRows, wenn die Position nicht zu dieser
// Bestellung gehört.
//
// Ein Titel steht in einer Bestellung einmal (service.ErrTitelDoppelt); titel_id trifft deshalb
// genau die Exemplare dieser Position. Nur wer zwei zusammen bestellte Titel später zusammenführt,
// hat ihn zweimal: Dann gilt der Preis für die Exemplare beider Positionen, es ist dasselbe Buch
// auf derselben Rechnung. Ohne Titel (ON DELETE SET NULL) gibt es keine Exemplare mehr, und nur
// Position und Summe ändern sich.
func AenderePositionspreis(ctx context.Context, pool db.Pool, bestellungID, positionID string, preis betrag.Cent) (titel string, alt betrag.Cent, exemplare int64, err error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", 0, 0, err
	}
	defer db.Verwerfe(ctx, tx)

	// Gesperrt wird auch die Bestellung: Ändert ein anderer Platz zugleich eine andere Position,
	// rechnet der zweite die Summe mit dem Preis des ersten.
	var titelID *string
	if err := tx.QueryRow(ctx, `
		SELECT p.titel_name, p.einzelpreis, p.titel_id::text
		FROM bestellungen_verlauf b JOIN bestellungen_positionen p ON p.bestellung_id = b.id
		WHERE p.id = $1 AND b.id = $2
		FOR UPDATE OF b, p`, positionID, bestellungID).Scan(&titel, &alt, &titelID); err != nil {
		return "", 0, 0, err
	}
	tag, err := tx.Exec(ctx, `UPDATE bestellungen_positionen SET einzelpreis = $2 WHERE id = $1`, positionID, preis)
	if err != nil {
		return "", 0, 0, err
	}
	if tag.RowsAffected() != 1 {
		return "", 0, 0, fmt.Errorf("position %s: %d Zeilen geändert, erwartet 1", positionID, tag.RowsAffected())
	}
	if err := pruefeBestellsumme(ctx, tx, bestellungID); err != nil {
		return "", 0, 0, err
	}
	// Null Exemplare ist kein Fehler: Eine Bestellung ohne Barcodes oder eine alte Bestellung
	// hat keine.
	if titelID != nil {
		tag, err := tx.Exec(ctx, `
			UPDATE buecher_exemplare SET einkaufspreis = $3
			WHERE bestellung_id = $1 AND titel_id = $2`, bestellungID, *titelID, preis)
		if err != nil {
			return "", 0, 0, err
		}
		exemplare = tag.RowsAffected()
	}
	tag, err = tx.Exec(ctx, `
		UPDATE bestellungen_verlauf SET gesamtbetrag = (
			SELECT coalesce(sum(menge * einzelpreis), 0) FROM bestellungen_positionen WHERE bestellung_id = $1)
		WHERE id = $1`, bestellungID)
	if err != nil {
		return "", 0, 0, err
	}
	if tag.RowsAffected() != 1 {
		return "", 0, 0, fmt.Errorf("bestellung %s: Summe nicht geändert (%d Zeilen)", bestellungID, tag.RowsAffected())
	}
	return titel, alt, exemplare, tx.Commit(ctx)
}
