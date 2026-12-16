package altsoftware

import (
	"context"
	"fmt"
	"slices"
	"time"

	"bibliothek/internal/uebernahme"
)

// fruehereJeAnweisung ist die Zahl der früheren Ausleihen je INSERT.
const fruehereJeAnweisung = 5000

// Die Frist einer zurückgegebenen Ausleihe kennt die bisherige Bibliothekssoftware nicht mehr. Sie steht auf dem Tag der Rückgabe:
// Die Spalte ist Pflicht, und jede andere Angabe machte das Buch pünktlich oder verspätet, ohne dass es
// jemand weiß.
const sqlFruehereEinfuegen = `
	INSERT INTO ausleihen
		(exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am, ist_handapparat, erfasst_am)
	SELECT e, l, am, zurueck, zurueck, dauer, am
	FROM unnest($1::uuid[], $2::uuid[], $3::timestamptz[], $4::timestamptz[], $5::boolean[]) AS z(e, l, am, zurueck, dauer)`

// schreibeFruehere überträgt die zurückgegebenen Ausleihen. Anders als die laufenden in großen Schritten
// statt einzeln: Was eine Zeile scheitern ließe, ist vorher geprüft.
func (s *schreiber) schreibeFruehere(ctx context.Context, ab *Altbestand, bestand BestandBericht, personen PersonenBericht) (geschrieben, ohneLeser int, err error) {
	for teil := range slices.Chunk(ab.Frueher, fruehereJeAnweisung) {
		var exemplare []string
		var leser []*string
		var am, zurueck []time.Time
		var dauer []bool
		for _, a := range teil {
			exemplar, ok := bestand.ExemplarIDs[a.ExemplarID]
			if !ok {
				s.prot.Fehler(a.ID, a.ExemplarID,
					"das Exemplar steht nicht im übernommenen Bestand, frühere Ausleihe nicht übernommen")
				continue
			}
			person, bekannt := personen.Zielleser[a.LeserID]
			if !bekannt {
				ohneLeser++
			}
			exemplare, leser = append(exemplare, exemplar), append(leser, uebernahme.Nullbar(person.LeserID))
			am, zurueck = append(am, a.AusgeliehenAm), append(zurueck, a.RueckgabeAm)
			dauer = append(dauer, bekannt && !person.IstSchueler)
		}
		tag, err := s.db.Exec(ctx, sqlFruehereEinfuegen, exemplare, leser, am, zurueck, dauer)
		if err != nil {
			return geschrieben, ohneLeser, fmt.Errorf("bei den früheren Ausleihen: %w", err)
		}
		geschrieben += int(tag.RowsAffected())
	}
	return geschrieben, ohneLeser, nil
}
