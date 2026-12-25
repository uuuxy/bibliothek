package repository

import (
	"context"
	"time"

	"bibliothek/internal/pkg/schulzeit"
)

// JahresstatistikTeil sind die Zahlen eines Zeitraums für einen Teil des Bestands.
type JahresstatistikTeil struct {
	// Bestand zählt, was am letzten Tag im Bestand war.
	Bestand  int
	Zugaenge int
	Abgaenge int
	// Verluste sind die Abgänge, die verloren oder beschädigt waren.
	Verluste  int
	Ausleihen int
}

// Jahresstatistik trennt die Zahlen wie der Filter der Statistik: Lernmittel und alles andere.
type Jahresstatistik struct {
	Bibliothek JahresstatistikTeil
	Lernmittel JahresstatistikTeil
}

// LadeJahresstatistik zählt Bestand, Zugänge, Abgänge und Ausleihen eines Zeitraums; von und bis sind
// Kalendertage der Schule, beide einschließlich. Zugänge und Abgänge sind die Zeilen von Zugangs- und
// Abgangsbuch.
//
// Ein Exemplar ohne Zugangsdatum kennt nur das Abgangsbuch: Es war bis zu seinem Abgang im Bestand.
// Eins, das ohne Datum ausgesondert ist, war an keinem Tag nachweislich da und zählt nicht.
func LadeJahresstatistik(ctx context.Context, db Datenbank, von, bis time.Time) (Jahresstatistik, error) {
	loc := schulzeit.Zone()
	beginn := time.Date(von.Year(), von.Month(), von.Day(), 0, 0, 0, 0, loc)
	ende := time.Date(bis.Year(), bis.Month(), bis.Day()+1, 0, 0, 0, 0, loc)

	var j Jahresstatistik
	zeilen, err := db.Query(ctx, `
		WITH buecher AS (
			SELECT t.ist_lernmittel AS lernmittel, e.zugang_am, e.ist_ausgesondert AS weg,
			       e.ausgesondert_am AS abgang_am, e.aussonderung_grund AS grund
			FROM buecher_exemplare e
			JOIN buecher_titel t ON t.id = e.titel_id
			WHERE `+sqlWarImBestand+`
			UNION ALL
			-- Vor Migration 185 trägt die Zeile die Art des Titels nicht; dann gilt ihr Topf.
			SELECT COALESCE(g.ist_lernmittel, g.topf = 'land'), g.zugang_am, true, g.abgang_am, g.grund
			FROM geloeschte_exemplare g
		), bestand AS (
			SELECT lernmittel,
			       COUNT(*) FILTER (WHERE (zugang_am IS NULL OR zugang_am < $2::date) AND (NOT weg OR abgang_am >= $4)) AS bestand,
			       COUNT(*) FILTER (WHERE zugang_am >= $1::date AND zugang_am < $2::date) AS zugaenge,
			       COUNT(*) FILTER (WHERE weg AND abgang_am >= $3 AND abgang_am < $4) AS abgaenge,
			       COUNT(*) FILTER (WHERE weg AND abgang_am >= $3 AND abgang_am < $4
			                          AND grund IN ('VERLUST', 'BESCHAEDIGUNG')) AS verluste
			FROM buecher
			GROUP BY lernmittel
		), ausgeliehen AS (
			SELECT t.ist_lernmittel AS lernmittel, COUNT(*) AS n
			FROM ausleihen a
			JOIN buecher_exemplare e ON e.id = a.exemplar_id
			JOIN buecher_titel t ON t.id = e.titel_id
			WHERE a.ausgeliehen_am >= $3 AND a.ausgeliehen_am < $4
			GROUP BY 1
		)
		SELECT art.lernmittel, COALESCE(b.bestand, 0)::int, COALESCE(b.zugaenge, 0)::int, COALESCE(b.abgaenge, 0)::int,
		       COALESCE(b.verluste, 0)::int, COALESCE(a.n, 0)::int
		FROM (VALUES (false), (true)) AS art(lernmittel)
		LEFT JOIN bestand b USING (lernmittel)
		LEFT JOIN ausgeliehen a USING (lernmittel)
	`, beginn, ende, beginn, ende)
	if err != nil {
		return j, err
	}
	defer zeilen.Close()
	for zeilen.Next() {
		var lernmittel bool
		var teil JahresstatistikTeil
		if err := zeilen.Scan(&lernmittel, &teil.Bestand, &teil.Zugaenge, &teil.Abgaenge, &teil.Verluste, &teil.Ausleihen); err != nil {
			return j, zeileUnlesbar(err)
		}
		if lernmittel {
			j.Lernmittel = teil
		} else {
			j.Bibliothek = teil
		}
	}
	return j, zeilen.Err()
}
