package repository

import (
	"context"
	"strings"
	"time"

	"bibliothek/internal/pkg/schulzeit"
)

// klassenGruppen sammelt Zeilen zu Klassen→Schüler→Medien. Bewusst index-basiert:
// Pointer in Slice-Elemente werden bei append-Reallokationen ungültig und haben
// Medien gleichnamiger Schüler still verschluckt.
type klassenGruppen struct {
	klassen     []MahnwesenKlasse
	klassenIdx  map[string]int
	schuelerIdx map[string]int
}

func newKlassenGruppen() *klassenGruppen {
	return &klassenGruppen{
		klassen:     make([]MahnwesenKlasse, 0),
		klassenIdx:  map[string]int{},
		schuelerIdx: map[string]int{},
	}
}

// merke ordnet ein Medium seiner Gruppe zu. Ehemalige bilden eine Gruppe für sich, gleich
// welche Klasse sie zuletzt trugen: Der Klassenname gehört nach der Versetzung einem
// anderen Jahrgang.
func (g *klassenGruppen) merke(klasse string, ehemalig bool, schuelerID, name, ausweis string, medium UeberfaelligesMedium) {
	schluessel := "klasse|" + klasse
	if ehemalig {
		klasse, schluessel = GruppeEhemalige, "ehemalige"
	}
	ki, ok := g.klassenIdx[schluessel]
	if !ok {
		g.klassen = append(g.klassen, MahnwesenKlasse{Klasse: klasse, Ehemalige: ehemalig})
		ki = len(g.klassen) - 1
		g.klassenIdx[schluessel] = ki
	}

	schuelerKey := schluessel + "|" + schuelerID
	si, ok := g.schuelerIdx[schuelerKey]
	if !ok {
		g.klassen[ki].Schueler = append(g.klassen[ki].Schueler, UeberfaelligerSchueler{
			SchuelerID: schuelerID,
			Name:       name,
			Klasse:     klasse,
			BarcodeID:  ausweis,
		})
		si = len(g.klassen[ki].Schueler) - 1
		g.schuelerIdx[schuelerKey] = si
	}

	g.klassen[ki].Schueler[si].Medien = append(g.klassen[ki].Schueler[si].Medien, medium)
}

// LadeUeberfaelligeNachKlasse ermittelt alle Ausleihen, deren Frist überschritten ist und die nicht
// gesucht werden, gruppiert nach Klasse und Schüler; Ehemalige stehen als eigene Gruppe am Ende. Ein
// optionaler Filter schränkt die Abfrage auf die heutigen Schüler einer Klasse ein.
func (a *MahnwesenAbfragen) LadeUeberfaelligeNachKlasse(ctx context.Context, klassenFilter string) ([]MahnwesenKlasse, error) {
	q := `
		SELECT a.id, s.id, s.vorname || ' ' || s.nachname, s.klasse, s.ist_abgaenger, coalesce(s.barcode_id, ''),
		       COALESCE(t.titel, g.modellname, ''), coalesce(t.autor,''), coalesce(t.isbn,''), coalesce(t.cover_url,''),
		       COALESCE(e.barcode_id, g.barcode_id, ''),
		       a.rueckgabe_frist,
		       GREATEST(0, EXTRACT(DAY FROM (CURRENT_TIMESTAMP - a.rueckgabe_frist))::int) AS tage_ueberfaellig,
		       a.mahnstufe, a.letztes_mahndatum
		FROM ausleihen a
		LEFT JOIN buecher_exemplare e ON a.exemplar_id = e.id
		LEFT JOIN buecher_titel t    ON e.titel_id = t.id
		LEFT JOIN geraete g          ON a.geraet_id = g.id
		-- Die Sicht schueler und nicht die Tabelle leser: Gemahnt werden Schüler, nicht
		-- das Kollegium (Entscheidung zum Lehrer-Anliegen). Der INNER JOIN lässt die
		-- Ausleihen von Kollegen aus dem Mahnlauf fallen — vor Migration 125 taten das
		-- die zwei getrennten Spalten.
		JOIN schueler s         ON a.schueler_id = s.id
		WHERE a.rueckgabe_am IS NULL
		  AND a.rueckgabe_frist < CURRENT_TIMESTAMP
		  AND s.deleted_at IS NULL
		  -- Ein gesuchtes Buch mahnt das Programm nicht (Migration 205).
		  AND ` + sqlAusleiheNichtGesucht + `
	`
	args := []any{}
	if klassenFilter != "" {
		q += " AND s.klasse = $1 AND s.ist_abgaenger = false"
		args = append(args, klassenFilter)
	}
	q += ` ORDER BY s.ist_abgaenger, CASE WHEN s.ist_abgaenger THEN '' ELSE s.klasse END COLLATE deutsch,
		s.nachname COLLATE deutsch, s.vorname COLLATE deutsch, s.id,
		a.rueckgabe_frist, COALESCE(t.titel, g.modellname, '') COLLATE deutsch, COALESCE(e.barcode_id, g.barcode_id)`

	rows, err := a.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	g := newKlassenGruppen()

	for rows.Next() {
		var ausleiheID, schuelerID, name, klasse, ausweis string
		var ehemalig bool
		var titel, autor, isbn, coverURL, exBarcode string
		var frist time.Time
		var tage, mahnstufe int
		var mahndatum *time.Time
		if err := rows.Scan(&ausleiheID, &schuelerID, &name, &klasse, &ehemalig, &ausweis,
			&titel, &autor, &isbn, &coverURL, &exBarcode,
			&frist, &tage, &mahnstufe, &mahndatum); err != nil {
			return nil, err
		}

		g.merke(klasse, ehemalig, schuelerID, name, ausweis, UeberfaelligesMedium{
			AusleiheID:       ausleiheID,
			Titel:            titel,
			Autor:            autor,
			ISBN:             isbn,
			Barcode:          exBarcode,
			CoverURL:         coverURL,
			FaelligAm:        frist.In(schulzeit.Zone()).Format(datumsformat),
			TageUeberfaellig: tage,
			Mahnstufe:        mahnstufe,
			LetztesMahndatum: mahndatumText(mahndatum),
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	klassen := g.klassen

	if err := a.reichereLehrerEmailsAn(ctx, klassen); err != nil {
		return nil, err
	}
	return klassen, nil
}

// KlassenSchluessel normalisiert ein Klassenkürzel für den Vergleich zwischen
// Schülerdaten und Klassenlehrer-Mapping. Die beiden Quellen werden von Menschen
// bzw. vom LUSD-Import befüllt und stimmen in Schreibweise und Leerzeichen nicht
// zuverlässig überein.
func KlassenSchluessel(klasse string) string {
	return strings.ToLower(strings.TrimSpace(klasse))
}

// reichereLehrerEmailsAn ordnet den Klassen die Adressen der Klassenleitungen zu. Fehlt eine
// Zuordnung, bleibt LehrerEmail leer. Scheitert das Lesen, liefert sie den Fehler: Eine leere
// Adresse hieße an der Oberfläche „keine E-Mail", und der Versand überspränge die Klasse still.
//
// Verglichen wird normalisiert: Bei einem genauen Vergleich träfe ein Kürzel, das als „5A" oder
// mit angehängtem Leerzeichen erfasst ist, die Klasse „5a" nicht.
func (a *MahnwesenAbfragen) reichereLehrerEmailsAn(ctx context.Context, klassen []MahnwesenKlasse) error {
	if len(klassen) == 0 {
		return nil
	}
	mRows, err := a.db.Query(ctx, `SELECT klasse, lehrer_email FROM klassen_lehrer_mapping`)
	if err != nil {
		return err
	}
	defer mRows.Close()

	emailMap := map[string]string{}
	for mRows.Next() {
		var k, e string
		if err := mRows.Scan(&k, &e); err != nil {
			return zeileUnlesbar(err)
		}
		emailMap[KlassenSchluessel(k)] = e
	}
	if err := mRows.Err(); err != nil {
		return err
	}
	for i := range klassen {
		if klassen[i].Ehemalige {
			continue
		}
		klassen[i].LehrerEmail = emailMap[KlassenSchluessel(klassen[i].Klasse)]
	}
	return nil
}
