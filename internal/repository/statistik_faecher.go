package repository

import (
	"context"
	"fmt"
)

// FachAusleihen ist eine Zeile der Statistik je Fach: die Exemplare im Bestand und ihre
// Ausleihen im Zeitraum. Fach "" = ohne Fach.
type FachAusleihen struct {
	Fach      string `json:"fach"`
	Exemplare int    `json:"exemplare"`
	Ausleihen int    `json:"ausleihen"`
}

// LadeAusleihenJeFach zählt je Fach (buecher_titel.subject) die Exemplare im Bestand und die
// Ausleihen im Zeitraum. Zum Bestand zählt, was eingetroffen und nicht ausgesondert ist, wie der
// aktive Bestand der Kennzahlen; die Ausleihen eines inzwischen ausgesonderten Exemplars zählen
// weiter, sie haben stattgefunden. Ein Fach mit Ausleihen, aber ohne Exemplar im Bestand bleibt
// deshalb als Zeile stehen. Titel ohne Fach stehen als eigene Zeile am Ende.
func LadeAusleihenJeFach(ctx context.Context, db Datenbank, ausleihenFilter, typFilter string) ([]FachAusleihen, error) {
	q := fmt.Sprintf(`
		WITH bestand AS (
			SELECT COALESCE(t.subject, '') AS fach, COUNT(*)::int AS n
			FROM buecher_exemplare e
			JOIN buecher_titel t ON t.id = e.titel_id
			WHERE %[3]s AND NOT e.ist_ausgesondert %[2]s
			GROUP BY 1
		), ausl AS (
			SELECT COALESCE(t.subject, '') AS fach, COUNT(*)::int AS n
			FROM ausleihen a
			JOIN buecher_exemplare e ON e.id = a.exemplar_id
			JOIN buecher_titel t ON t.id = e.titel_id
			WHERE TRUE %[1]s %[2]s
			GROUP BY 1
		)
		SELECT COALESCE(b.fach, al.fach), COALESCE(b.n, 0), COALESCE(al.n, 0)
		FROM bestand b
		FULL JOIN ausl al ON al.fach = b.fach
		ORDER BY (COALESCE(b.fach, al.fach) = ''), COALESCE(b.fach, al.fach) COLLATE deutsch
	`, ausleihenFilter, typFilter, sqlWarImBestand)
	zeilen, err := db.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer zeilen.Close()
	faecher := []FachAusleihen{}
	for zeilen.Next() {
		var f FachAusleihen
		if err := zeilen.Scan(&f.Fach, &f.Exemplare, &f.Ausleihen); err != nil {
			return nil, zeileUnlesbar(err)
		}
		faecher = append(faecher, f)
	}
	return faecher, zeilen.Err()
}
