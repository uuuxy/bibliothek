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

// PreisAenderung ist, was ein neuer Ladenpreis an einer Bestellung geändert hat.
type PreisAenderung struct {
	Titel string
	// Alt ist der Ladenpreis der Position davor.
	Alt betrag.Cent
	// Exemplare ist die Zahl der Exemplare, deren Einkaufspreis neu geschrieben wurde.
	Exemplare int64
	// ListenpreisGesetzt sagt, dass der Ladenpreis zum Listenpreis des Titels wurde;
	// ListenpreisVorher ist dann der Listenpreis davor, nil, wenn keiner erfasst war.
	ListenpreisGesetzt bool
	ListenpreisVorher  *betrag.Cent
}

// sqlPreiseWieBezahlt trifft eine Bestellung aus der Übernahme ohne Nachlass (Alias b): Ihre
// Einzelpreise sind, was die Schule je Exemplar zahlte, und ihre Summe ist die ihres Dokuments.
const sqlPreiseWieBezahlt = `(b.herkunft IS NOT NULL AND b.nachlass IS NULL)`

// AenderePositionspreis setzt den Ladenpreis einer Bestellposition neu und zieht mit, was an ihm
// hängt: den Einkaufspreis der Exemplare dieses Titels aus der Bestellung (Ladenpreis nach dem
// Nachlass der Bestellung), die Summe der Bestellung und den Listenpreis des Titels, der Neupreis
// für Ersatz ist; ein Preis von null lässt den Listenpreis stehen. Alles läuft in einer
// Transaktion; pgx.ErrNoRows, wenn die Position nicht zu dieser Bestellung gehört.
//
// In einer Bestellung, deren Preise wie bezahlt sind (sqlPreiseWieBezahlt), ist der Preis der nach
// Rabatt: Der Listenpreis bleibt, und die Summe ändert sich um die Zeile, denn neu gerechnet wiche
// sie vom Dokument in jeder Zeile ab, deren Preis je Buch gerundet ist.
//
// Ein Titel steht in einer Bestellung einmal (service.ErrTitelDoppelt); titel_id trifft deshalb
// genau die Exemplare dieser Position. Nur wer zwei zusammen bestellte Titel später zusammenführt,
// hat ihn zweimal: Dann gilt der Preis für die Exemplare beider Positionen, es ist dasselbe Buch
// auf derselben Rechnung. Ohne Titel (ON DELETE SET NULL) gibt es keine Exemplare mehr, und nur
// Position und Summe ändern sich.
func AenderePositionspreis(ctx context.Context, pool db.Pool, bestellungID, positionID string, preis betrag.Cent) (PreisAenderung, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return PreisAenderung{}, err
	}
	defer db.Verwerfe(ctx, tx)

	// Gesperrt wird auch die Bestellung: Ändert ein anderer Platz zugleich eine andere Position,
	// rechnet der zweite die Summe mit dem Preis des ersten.
	var a PreisAenderung
	var titelID *string
	var nachlass *int
	var menge int
	var summe betrag.Cent
	var wieBezahlt bool
	if err := tx.QueryRow(ctx, `
		SELECT p.titel_name, p.einzelpreis, p.titel_id::text, b.nachlass, p.menge, b.gesamtbetrag, `+sqlPreiseWieBezahlt+`
		FROM bestellungen_verlauf b JOIN bestellungen_positionen p ON p.bestellung_id = b.id
		WHERE p.id = $1 AND b.id = $2
		FOR UPDATE OF b, p`, positionID, bestellungID).Scan(&a.Titel, &a.Alt, &titelID, &nachlass, &menge, &summe, &wieBezahlt); err != nil {
		return PreisAenderung{}, err
	}
	tag, err := tx.Exec(ctx, `UPDATE bestellungen_positionen SET einzelpreis = $2 WHERE id = $1`, positionID, preis)
	if err != nil {
		return PreisAenderung{}, err
	}
	if tag.RowsAffected() != 1 {
		return PreisAenderung{}, fmt.Errorf("position %s: %d Zeilen geändert, erwartet 1", positionID, tag.RowsAffected())
	}
	satz := satzDer(nachlass)
	// Null Exemplare ist kein Fehler: Eine Bestellung ohne Barcodes oder eine alte Bestellung
	// hat keine.
	if titelID != nil {
		if err := zieheTitelMit(ctx, tx, bestellungID, *titelID, preis, satz, !wieBezahlt, &a); err != nil {
			return PreisAenderung{}, err
		}
	}
	if wieBezahlt {
		// Unter null fiele die Summe nur, wo das Dokument weniger nennt als die gerundeten Preise.
		err = schreibeSumme(ctx, tx, bestellungID, max(summe+betrag.Cent(menge)*(preis-a.Alt), 0))
	} else {
		err = schreibeSummeNachNachlass(ctx, tx, bestellungID, satz)
	}
	if err != nil {
		return PreisAenderung{}, err
	}
	return a, tx.Commit(ctx)
}

// zieheTitelMit schreibt den Einkaufspreis der Exemplare des Titels aus der Bestellung in a und,
// wenn preis ein Ladenpreis über null ist, den Listenpreis des Titels.
func zieheTitelMit(ctx context.Context, tx pgx.Tx, bestellungID, titelID string, preis betrag.Cent, satz int, ladenpreis bool, a *PreisAenderung) error {
	var err error
	if a.Exemplare, err = setzeEinkaufspreis(ctx, tx, bestellungID, titelID, preis.NachNachlass(satz)); err != nil {
		return err
	}
	if preis == 0 || !ladenpreis {
		return nil
	}
	if err := tx.QueryRow(ctx, `
		UPDATE buecher_titel t SET listenpreis = $2
		  FROM (SELECT id, listenpreis FROM buecher_titel WHERE id = $1 FOR UPDATE) alt
		 WHERE t.id = alt.id
		RETURNING alt.listenpreis`, titelID, preis).Scan(&a.ListenpreisVorher); err != nil {
		return err
	}
	a.ListenpreisGesetzt = true
	return nil
}

// ErgaenzeListenpreise macht den Ladenpreis jeder Position einer Bestellung zum Listenpreis ihres
// Titels, wo keiner erfasst ist, denn ab dem zweiten Verleihjahr rechnet der Schadensersatz mit
// ihm. Ein erfasster bleibt, auch 0, weil Preise beim Bestellen oft veraltet sind; korrigiert wird
// er mit „Preis ändern“ (AenderePositionspreis).
func ErgaenzeListenpreise(ctx context.Context, tx pgx.Tx, bestellungID string) error {
	// Gesperrt wird nach Kennung wie in SperreTitel: Zwei Bestellungen mit denselben Titeln warten
	// so aufeinander, statt sich gegenseitig festzuhalten.
	_, err := tx.Exec(ctx, `
		UPDATE buecher_titel t SET listenpreis = l.einzelpreis, aktualisiert_am = CURRENT_TIMESTAMP
		  FROM (SELECT b.id, p.einzelpreis
		          FROM bestellungen_positionen p JOIN buecher_titel b ON b.id = p.titel_id
		         WHERE p.bestellung_id = $1 AND b.listenpreis IS NULL AND p.einzelpreis > 0
		         ORDER BY b.id
		           FOR NO KEY UPDATE OF b) l
		 WHERE t.id = l.id`, bestellungID)
	return err
}

// satzDer ist der Satz, mit dem eine Bestellung rechnet: Eine Bestellung von vor dem Nachlass
// (NULL) bekommt keinen Abzug.
func satzDer(nachlass *int) int {
	if nachlass == nil {
		return 0
	}
	return *nachlass
}

// rechneMitNachlass schreibt Einkaufspreise und Summe einer Bestellung mit dem Satz nachlass neu
// aus ihren Positionen: je Titel den Ladenpreis nach Nachlass, die Summe je Zeile.
func rechneMitNachlass(ctx context.Context, tx pgx.Tx, bestellungID string, nachlass int) error {
	rows, err := tx.Query(ctx, `
		SELECT titel_id::text, einzelpreis FROM bestellungen_positionen
		WHERE bestellung_id = $1 AND titel_id IS NOT NULL`, bestellungID)
	if err != nil {
		return err
	}
	type posten struct {
		titelID string
		preis   betrag.Cent
	}
	var alle []posten
	for rows.Next() {
		var p posten
		if err := rows.Scan(&p.titelID, &p.preis); err != nil {
			rows.Close()
			return err
		}
		alle = append(alle, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, p := range alle {
		if _, err := setzeEinkaufspreis(ctx, tx, bestellungID, p.titelID, p.preis.NachNachlass(nachlass)); err != nil {
			return err
		}
	}
	return schreibeSummeNachNachlass(ctx, tx, bestellungID, nachlass)
}

// setzeEinkaufspreis schreibt den Einkaufspreis der Exemplare eines Titels aus der Bestellung und
// liefert, wie viele es sind.
func setzeEinkaufspreis(ctx context.Context, tx pgx.Tx, bestellungID, titelID string, preis betrag.Cent) (int64, error) {
	tag, err := tx.Exec(ctx, `
		UPDATE buecher_exemplare SET einkaufspreis = $3
		WHERE bestellung_id = $1 AND titel_id = $2`, bestellungID, titelID, preis)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// schreibeSummeNachNachlass setzt die Summe der Bestellung auf die ihrer Positionen, je Position
// Menge mal Ladenpreis nach Nachlass, je Zeile gerundet: dieselbe Rechnung und dieselbe Grenze wie
// beim Bestellen.
// ErrBestellsummeZuHoch, wenn die Spalte die Summe nicht fasst.
func schreibeSummeNachNachlass(ctx context.Context, tx pgx.Tx, bestellungID string, nachlass int) error {
	rows, err := tx.Query(ctx, `
		SELECT einzelpreis, menge FROM bestellungen_positionen WHERE bestellung_id = $1`, bestellungID)
	if err != nil {
		return err
	}
	var summe betrag.Cent
	for rows.Next() {
		var preis betrag.Cent
		var menge int
		if err := rows.Scan(&preis, &menge); err != nil {
			rows.Close()
			return err
		}
		summe += preis.ZeileNachNachlass(menge, nachlass)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	return schreibeSumme(ctx, tx, bestellungID, summe)
}

// schreibeSumme setzt die Summe der Bestellung; ErrBestellsummeZuHoch, wenn die Spalte sie nicht
// fasst.
func schreibeSumme(ctx context.Context, tx pgx.Tx, bestellungID string, summe betrag.Cent) error {
	if summe > HoechsteBestellsumme {
		return ErrBestellsummeZuHoch
	}
	tag, err := tx.Exec(ctx, `UPDATE bestellungen_verlauf SET gesamtbetrag = $2 WHERE id = $1`, bestellungID, summe)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("bestellung %s: Summe nicht geändert (%d Zeilen)", bestellungID, tag.RowsAffected())
	}
	return nil
}
