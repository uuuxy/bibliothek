package altsoftware

import (
	"context"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// bestellung ist eine Zeile der Tabelle BestellungenMetaData vom tag. März 2007. Das Dokument setzt seine
// Attribute in einfache Anführungszeichen, damit das Feld der CSV keine verdoppelten braucht.
func bestellung(nummer, tag, wert string, positionen ...string) string {
	kopf := "<Bestellung>"
	if wert != "" {
		kopf = "<Bestellung bestellwert='" + wert + "'>"
	}
	return nummer + `,"03/` + tag + `/07 00:00:00",39,"` + kopf + strings.Join(positionen, "") + "</Bestellung>\"\n"
}

func position(titel, preis, rabatt, menge string) string {
	return "<Position haupttitel='" + titel + "' preis='" + preis + "' rabatt='" + rabatt + "' menge='" + menge + "'/>"
}

// Nachgetragen wird eine Bestellung aus der Übernahme, deren Dokument für alle Zeilen denselben Rabatt in
// ganzen Prozent nennt, deren Summe die Zeilen je Zeile gerundet ergeben und deren Zeilen seit der Übernahme
// gleich sind. Danach ergeben ihre Zeilen die Summe, und ein zweiter Lauf findet nichts.
func TestTrageBestellpreiseNach(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	klassensatz, heft := position("Klassensatz", "9.95", "12", "30"), position("Heft", "4.99", "12", "3")
	dateien := probeDateien()
	dateien[dateiBestellungen] = "Buchungsnummer,BestellDatum,LieferantenId,DirekterwerbOrderDocument\n" +
		// Zwei Exemplare der Bestellung nennt das Dokument nicht; eines bekommt eine eigene Zeile.
		bestellung("7", "04", "17.51", "<Position haupttitel='Ein Buch' preis='9.95' rabatt='12' menge='2'><Exemplare><Ex en='101'/></Exemplare></Position>") +
		bestellung("20", "10", "275.85", klassensatz, heft) +
		bestellung("21", "11", "276.15", klassensatz, position("Heft", "4.99", "10", "3")) +
		bestellung("22", "12", "275.85", klassensatz, heft) +
		bestellung("23", "13", "275.86", klassensatz, heft) +
		bestellung("24", "14", "", position("Weg", "4", "", "3")) +
		bestellung("25", "15", "275.85", klassensatz, heft)
	uebernimm(t, pool, schreibeExport(t, dateien))
	ctx := context.Background()
	// Nach der Übernahme geändert: in der einen der Preis einer Zeile; die andere gilt als im Programm bestellt.
	for _, sql := range []string{
		`UPDATE bestellungen_positionen SET einzelpreis = 9 WHERE titel_name = 'Heft' AND bestellung_id =
			(SELECT id FROM bestellungen_verlauf WHERE bestelldatum = '2007-03-12 00:00:00+00')`,
		`UPDATE bestellungen_verlauf SET herkunft = NULL WHERE bestelldatum = '2007-03-15 00:00:00+00'`,
	} {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}

	if n, err := TrageBestellpreiseNach(ctx, pool); err != nil || n != 2 {
		t.Fatalf("TrageBestellpreiseNach = %d, %v; erwartet 2", n, err)
	}
	got := texte(t, pool, `SELECT concat_ws('|', extract(day FROM b.bestelldatum AT TIME ZONE 'UTC'), p.titel_name, p.menge,
		p.einzelpreis, coalesce(b.nachlass::text, '-'), b.gesamtbetrag)
		FROM bestellungen_verlauf b JOIN bestellungen_positionen p ON p.bestellung_id = b.id ORDER BY b.bestelldatum, p.titel_name`)
	want := []string{
		"4|Dasselbe|1|0.00|-|17.51", "4|Ein Buch|2|8.76|-|17.51",
		"10|Heft|3|4.99|12|275.85", "10|Klassensatz|30|9.95|12|275.85",
		"11|Heft|3|4.49|-|276.15", "11|Klassensatz|30|8.76|-|276.15",
		"12|Heft|3|9.00|-|275.85", "12|Klassensatz|30|8.76|-|275.85",
		"13|Heft|3|4.39|-|275.86", "13|Klassensatz|30|8.76|-|275.86",
		"14|Weg|3|4.00|0|12.00",
		"15|Heft|3|4.39|-|275.85", "15|Klassensatz|30|8.76|-|275.85",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Bestellungen (-erwartet +ist):\n%s", diff)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM bestellungen_verlauf b WHERE nachlass IS NOT NULL AND gesamtbetrag <>
		(SELECT sum(round(p.einzelpreis * p.menge * (100 - b.nachlass) / 100, 2)) FROM bestellungen_positionen p
		 WHERE p.bestellung_id = b.id)`); n != 0 {
		t.Errorf("bei %d Bestellungen mit Nachlass ergeben die Zeilen die Summe nicht", n)
	}
	if n, err := TrageBestellpreiseNach(ctx, pool); err != nil || n != 0 {
		t.Errorf("zweiter Lauf = %d, %v; erwartet 0", n, err)
	}
}
