package altsoftware

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/repository"
)

// Eine Bestellung aus der Übernahme trägt je Zeile den Preis eines Buchs nach Rabatt und keinen Nachlass
// (schreibeBestellungen). Ihre Summe rechnete die bisherige Bibliothekssoftware je Zeile, deshalb ergeben
// die je Buch gerundeten Preise sie oft nicht. Nennt ihr Dokument in den Altdaten für alle Zeilen denselben
// Rabatt in ganzen Prozent und ergibt er die Summe, trägt sie danach Ladenpreis und Nachlass wie eine
// Bestellung aus dem Programm.

// offeneBestellung ist eine Bestellung aus der Übernahme ohne Nachlass.
type offeneBestellung struct {
	id       string
	bestellt time.Time
	summe    betrag.Cent
	zeilen   []offeneZeile
}

// offeneZeile ist eine Zeile einer offenen Bestellung, wie die Übernahme sie schrieb.
type offeneZeile struct {
	id, titel, isbn string
	menge           int
	preis           betrag.Cent
}

const sqlOffeneBestellungen = `
	SELECT b.id::text, b.bestelldatum, b.gesamtbetrag, p.id::text, p.titel_name, p.isbn, p.menge, p.einzelpreis
	FROM bestellungen_verlauf b
	JOIN bestellungen_positionen p ON p.bestellung_id = b.id
	WHERE b.herkunft = 'altsoftware' AND b.nachlass IS NULL
	ORDER BY b.bestelldatum, b.id, p.id
	FOR UPDATE OF b, p`

// TrageBestellpreiseNach gibt den Bestellungen aus der Übernahme Ladenpreis und Nachlass, wo ihr Dokument
// beides eindeutig nennt (satzJeZeile), und liefert ihre Zahl. Es läuft bei jedem Start; eine Bestellung,
// die schon einen Nachlass trägt, und eine, deren Zeilen seit der Übernahme geändert wurden, bleibt, wie
// sie ist.
func TrageBestellpreiseNach(ctx context.Context, db repository.Datenbank) (int, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }() //nolint:errcheck
	offen, err := ladeOffeneBestellungen(ctx, tx)
	if err != nil || len(offen) == 0 {
		return 0, err
	}
	dokumente, err := ladeBestelldokumente(ctx, tx)
	if err != nil {
		return 0, err
	}
	batch := &pgx.Batch{}
	n := 0
	for _, dokument := range dokumente {
		i, satz, ladenpreise := passende(dokument, offen)
		if i < 0 {
			continue
		}
		for id, preis := range ladenpreise {
			batch.Queue(`UPDATE bestellungen_positionen SET einzelpreis = $2 WHERE id = $1`, id, preis)
		}
		batch.Queue(`UPDATE bestellungen_verlauf SET nachlass = $2 WHERE id = $1 AND nachlass IS NULL`, offen[i].id, satz)
		offen = slices.Delete(offen, i, i+1)
		n++
	}
	if n == 0 {
		return 0, nil
	}
	if err := schreibeJeEine(ctx, tx, batch); err != nil {
		return 0, err
	}
	return n, tx.Commit(ctx)
}

// passende sucht zu einem Dokument die offene Bestellung mit gleichem Datum, gleicher Summe und gleichen
// Zeilen und liefert dazu den Satz und je Zeile der Bestellung den Ladenpreis. i < 0 heißt: keine.
func passende(dokument Bestellung, offen []offeneBestellung) (int, int, map[string]betrag.Cent) {
	var zeilen []bestellzeile
	for _, p := range dokument.Positionen {
		if z, ok := zeileAusDokument(p); ok {
			zeilen = append(zeilen, z)
		}
	}
	summe := uebernommeneSumme(dokument, zeilen)
	satz, ok := satzJeZeile(zeilen, summe)
	if !ok {
		return -1, 0, nil
	}
	for i, o := range offen {
		if !o.bestellt.Equal(dokument.Bestellt) || o.summe != summe {
			continue
		}
		if ladenpreise := o.paare(zeilen); ladenpreise != nil {
			return i, satz, ladenpreise
		}
	}
	return -1, 0, nil
}

// schreibeJeEine schickt die Änderungen ab; jede muss genau eine Zeile treffen.
func schreibeJeEine(ctx context.Context, tx pgx.Tx, batch *pgx.Batch) error {
	ergebnisse := tx.SendBatch(ctx, batch)
	defer func() { _ = ergebnisse.Close() }() //nolint:errcheck
	for range batch.Len() {
		tag, err := ergebnisse.Exec()
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("%d statt einer Zeile geändert", tag.RowsAffected())
		}
	}
	return ergebnisse.Close()
}

// satzJeZeile ist der Nachlass in Prozent, mit dem die Zeilen eines Dokuments seine Summe ergeben, je Zeile
// gerundet wie im Programm (betrag.Cent.ZeileNachNachlass). Nein heißt: keine Zeile, verschiedene Rabatte,
// ein Rabatt, der kein ganzes Prozent ist, oder eine andere Summe.
func satzJeZeile(zeilen []bestellzeile, summe betrag.Cent) (int, bool) {
	if len(zeilen) == 0 {
		return 0, false
	}
	rabatt := zeilen[0].Rabatt
	if rabatt < 0 || rabatt > 100_00 || rabatt%100 != 0 {
		return 0, false
	}
	satz := int(rabatt / 100)
	var gerechnet betrag.Cent
	for _, z := range zeilen {
		if z.Rabatt != rabatt {
			return 0, false
		}
		gerechnet += z.Ladenpreis.ZeileNachNachlass(z.Menge, satz)
	}
	if gerechnet != summe {
		return 0, false
	}
	return satz, true
}

// paare ordnet jeder Zeile des Dokuments eine Zeile der Bestellung mit gleichem Titel, ISBN, Menge und
// Preis zu und liefert je Zeile der Bestellung den Ladenpreis. Nil heißt: Die Zeilen sind andere, oder die
// Bestellung trägt eine, die nicht im Dokument steht (ergaenze).
func (o offeneBestellung) paare(zeilen []bestellzeile) map[string]betrag.Cent {
	if len(zeilen) != len(o.zeilen) {
		return nil
	}
	ladenpreise := make(map[string]betrag.Cent, len(zeilen))
	for _, z := range zeilen {
		i := slices.IndexFunc(o.zeilen, func(p offeneZeile) bool {
			_, vergeben := ladenpreise[p.id]
			return !vergeben && p.titel == z.Titel && p.isbn == z.ISBN && p.menge == z.Menge && p.preis == z.Preis
		})
		if i < 0 {
			return nil
		}
		ladenpreise[o.zeilen[i].id] = z.Ladenpreis
	}
	return ladenpreise
}

func ladeOffeneBestellungen(ctx context.Context, tx pgx.Tx) ([]offeneBestellung, error) {
	rows, err := tx.Query(ctx, sqlOffeneBestellungen)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var offen []offeneBestellung
	for rows.Next() {
		var b offeneBestellung
		var z offeneZeile
		if err := rows.Scan(&b.id, &b.bestellt, &b.summe, &z.id, &z.titel, &z.isbn, &z.menge, &z.preis); err != nil {
			return nil, err
		}
		if len(offen) == 0 || offen[len(offen)-1].id != b.id {
			offen = append(offen, b)
		}
		letzte := &offen[len(offen)-1]
		letzte.zeilen = append(letzte.zeilen, z)
	}
	return offen, rows.Err()
}

// ladeBestelldokumente liest die Bestellungen aus den Teilen, in denen die Übernahme ihre Tabelle in den
// Altdaten ablegte (altdatenteil); jeder Teil beginnt mit der Kopfzeile.
func ladeBestelldokumente(ctx context.Context, tx pgx.Tx) ([]Bestellung, error) {
	tabellen := Quelltabellen()
	i := slices.IndexFunc(tabellen, func(t Quelltabelle) bool { return t.Datei() == dateiBestellungen })
	rows, err := tx.Query(ctx, `SELECT inhalt FROM altdaten WHERE tabelle = $1 ORDER BY teil`, tabellen[i].Name)
	if err != nil {
		return nil, err
	}
	teile, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	var bestellungen []Bestellung
	for _, inhalt := range teile {
		teil, err := leseBestellungen(strings.NewReader(inhalt), nil)
		if err != nil {
			return nil, fmt.Errorf("die Bestellungen in den Altdaten sind unlesbar: %w", err)
		}
		bestellungen = append(bestellungen, teil...)
	}
	return bestellungen, nil
}
