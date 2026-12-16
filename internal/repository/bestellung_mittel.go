package repository

import (
	"context"
	"fmt"

	"bibliothek/internal/db"
)

// TopfKorrektur ist, was ein neuer Topf an einer Bestellung geändert hat.
type TopfKorrektur struct {
	// Vorher ist der Topf davor, nil bei einer alten Bestellung ohne Zuordnung.
	Vorher *string
	// KundennummerVorher und Kundennummer sind die Nummer auf der Bestellung davor und danach.
	KundennummerVorher, Kundennummer string
	// NachlassVorher und Nachlass sind der Satz davor und danach; nil bei einer Bestellung von vor
	// dem Nachlass.
	NachlassVorher, Nachlass *int
}

// KorrigiereBestellungMittel setzt den Topf einer Bestellung neu und zieht mit, was der Händler am
// Topf festmacht: die Kundennummer dieses Topfs und, wenn die Bestellung mit Nachlass gerechnet
// ist, dessen Satz samt Einkaufspreisen der Exemplare und Summe. Nummer und Satz kommen vom
// Lieferanten, wie er jetzt ist; gibt es ihn nicht mehr, bleiben beide. Eine Bestellung von vor
// dem Nachlass behält ihre Beträge, derselbe Topf ändert nichts. Name und Adresse des Händlers
// bleiben die Abschrift dessen, was er bekommen hat. Alles läuft in einer Transaktion über der
// gesperrten Bestellung; pgx.ErrNoRows, wenn es sie nicht gibt.
func KorrigiereBestellungMittel(ctx context.Context, pool db.Pool, bestellungID, mittel string) (TopfKorrektur, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return TopfKorrektur{}, err
	}
	defer db.Verwerfe(ctx, tx)

	var k TopfKorrektur
	var lieferantID *string
	if err := tx.QueryRow(ctx, `
		SELECT mittel, kundennummer, nachlass, lieferant_id::text
		FROM bestellungen_verlauf WHERE id = $1 FOR UPDATE`, bestellungID).
		Scan(&k.Vorher, &k.KundennummerVorher, &k.NachlassVorher, &lieferantID); err != nil {
		return TopfKorrektur{}, err
	}
	k.Kundennummer, k.Nachlass = k.KundennummerVorher, k.NachlassVorher
	if k.Vorher != nil && *k.Vorher == mittel {
		return k, nil
	}
	if lieferantID != nil {
		var l Lieferant
		if err := tx.QueryRow(ctx, `
			SELECT kundennummer, kundennummer_schultraeger, nachlass_land, nachlass_schultraeger
			FROM lieferanten WHERE id = $1`, *lieferantID).
			Scan(&l.Kundennummer, &l.KundennummerSchultraeger, &l.NachlassLand, &l.NachlassSchultraeger); err != nil {
			return TopfKorrektur{}, err
		}
		k.Kundennummer = l.KundennummerFuer(mittel)
		if k.Nachlass != nil {
			satz := l.NachlassFuer(mittel)
			k.Nachlass = &satz
			if err := rechneMitNachlass(ctx, tx, bestellungID, satz); err != nil {
				return TopfKorrektur{}, err
			}
		}
	}
	tag, err := tx.Exec(ctx, `
		UPDATE bestellungen_verlauf SET mittel = $2, kundennummer = $3, nachlass = $4 WHERE id = $1`,
		bestellungID, mittel, k.Kundennummer, k.Nachlass)
	if err != nil {
		return TopfKorrektur{}, err
	}
	if tag.RowsAffected() != 1 {
		return TopfKorrektur{}, fmt.Errorf("bestellung %s: Topf nicht geändert (%d Zeilen)", bestellungID, tag.RowsAffected())
	}
	return k, tx.Commit(ctx)
}
