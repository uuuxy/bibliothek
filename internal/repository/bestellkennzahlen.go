package repository

import (
	"context"
	"time"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/schulzeit"
)

// BestellKennzahlen sind die Kennzahlen im Kopf der Bestellhistorie: Gesamt, OffeneBestaetigungen
// und MailsGescheitert über alle Bestellungen, Betrag und Exemplare in einem Kalenderjahr.
type BestellKennzahlen struct {
	Gesamt               int
	BetragImJahr         betrag.Cent
	ExemplareImJahr      int
	OffeneBestaetigungen int
	MailsGescheitert     int
}

// kalenderjahr liefert die Grenzen eines Kalenderjahres in der Zone der Schule, dieselben wie im
// Jahresbericht (1.1. bis 31.12.). In UTC gezogen, fiele eine Bestellung aus der ersten Stunde
// des Jahres ins Vorjahr.
func kalenderjahr(jahr int) (von, bisExklusiv time.Time) {
	von = time.Date(jahr, time.January, 1, 0, 0, 0, 0, schulzeit.Zone())
	return von, von.AddDate(1, 0, 0)
}

// LadeBestellKennzahlen liest die Kennzahlen aus dem Kopf der Bestellungen, ohne die Positionen;
// Betrag und Exemplare im Kalenderjahr jahr.
//
// „Wartet auf Bestätigung" zählt am Token der Bestellung, nicht am Merkmal des Lieferanten:
// Der Token entsteht beim Bestellen, wenn der Lieferant den Bestelllink trägt, und bleibt.
// Am Merkmal gezählt, fielen die offenen Bestellungen aus der Zahl, sobald der Bestelllink an
// einen anderen Händler geht, obwohl weiter auf ihre Bestätigung gewartet wird.
//
// Eine Bestellung, deren Mail nicht rausging, wartet nicht auf den Händler: Den Link darin hat er
// nie bekommen, auch wenn er auf anderem Weg geliefert hat. Beide Zahlen folgen dem Chip der Zeile
// (BestellStandChip.svelte).
func LadeBestellKennzahlen(ctx context.Context, db Datenbank, jahr int) (BestellKennzahlen, error) {
	von, bis := kalenderjahr(jahr)
	var k BestellKennzahlen
	err := db.QueryRow(ctx, `
			SELECT count(*),
			       coalesce(sum(b.gesamtbetrag) FILTER (WHERE b.bestelldatum >= $1 AND b.bestelldatum < $2), 0),
			       coalesce(sum(b.anzahl_exemplare) FILTER (WHERE b.bestelldatum >= $1 AND b.bestelldatum < $2), 0),
			       count(*) FILTER (
			           WHERE b.bestaetigt_am IS NULL AND `+sqlBestellungMitBestaetigung+`
			             AND NOT `+sqlBestelllinkNichtErhalten+`
			       ),
			       count(*) FILTER (WHERE (`+sqlBestellmailOffen+`) IS NOT NULL)
			FROM bestellungen_verlauf b
		`, von, bis).Scan(&k.Gesamt, &k.BetragImJahr, &k.ExemplareImJahr, &k.OffeneBestaetigungen, &k.MailsGescheitert)
	return k, err
}

// BestellTopfKennzahlen sind die Kennzahlen eines Topfs, mit denselben Zeiträumen wie
// BestellKennzahlen; Mittel ist leer für Bestellungen ohne Zuordnung.
type BestellTopfKennzahlen struct {
	Mittel          string
	Gesamt          int
	AnzahlImJahr    int
	BetragImJahr    betrag.Cent
	ExemplareImJahr int
}

// LadeBestellKennzahlenJeTopf liefert die Summen je Topf, nach dem Wert der Spalte mittel. Eine
// eigene Abfrage neben LadeBestellKennzahlen: Die Gesamtzahlen sollen nicht davon
// abhängen, dass die Gruppierung gelingt.
func LadeBestellKennzahlenJeTopf(ctx context.Context, db Datenbank, jahr int) (map[string]BestellTopfKennzahlen, error) {
	von, bis := kalenderjahr(jahr)
	rows, err := db.Query(ctx, `
		SELECT coalesce(mittel, ''), count(*),
		       count(*) FILTER (WHERE bestelldatum >= $1 AND bestelldatum < $2),
		       coalesce(sum(gesamtbetrag) FILTER (WHERE bestelldatum >= $1 AND bestelldatum < $2), 0),
		       coalesce(sum(anzahl_exemplare) FILTER (WHERE bestelldatum >= $1 AND bestelldatum < $2), 0)
		FROM bestellungen_verlauf
		GROUP BY coalesce(mittel, '')
	`, von, bis)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	gezaehlt := map[string]BestellTopfKennzahlen{}
	for rows.Next() {
		var t BestellTopfKennzahlen
		if err := rows.Scan(&t.Mittel, &t.Gesamt, &t.AnzahlImJahr, &t.BetragImJahr, &t.ExemplareImJahr); err != nil {
			return nil, err
		}
		gezaehlt[t.Mittel] = t
	}
	return gezaehlt, rows.Err()
}
