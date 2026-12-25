package repository

import (
	"context"
	"fmt"

	"bibliothek/internal/pkg/schulzeit"
)

// FachAusleihen ist eine Zeile der Statistik je Fach: die Exemplare im Bestand und ihre
// Ausleihen im Zeitraum. Fach "" = ohne Fach.
type FachAusleihen struct {
	Fach      string `json:"fach"`
	Exemplare int    `json:"exemplare"`
	// Alter ist das durchschnittliche Alter der Exemplare in Jahren ab dem Erscheinungsjahr ihres
	// Titels; nil, wenn keiner eines trägt.
	Alter     *int `json:"alter"`
	Ausleihen int  `json:"ausleihen"`
}

// LadeAusleihenJeFach zählt je Fach (buecher_titel.subject) die Exemplare im Bestand und die
// Ausleihen im Zeitraum. Zum Bestand zählt, was eingetroffen und nicht ausgesondert ist, wie der
// aktive Bestand der Kennzahlen; die Ausleihen eines inzwischen ausgesonderten Exemplars zählen
// weiter, sie haben stattgefunden. Ein Fach mit Ausleihen, aber ohne Exemplar im Bestand bleibt
// deshalb als Zeile stehen. Titel ohne Fach stehen als eigene Zeile am Ende. Ins Alter geht nur ein
// Jahr ein, das eines sein kann (katalogdienste.IstErscheinungsjahr); die Übernahme speicherte jedes.
func LadeAusleihenJeFach(ctx context.Context, db Datenbank, ausleihenFilter, typFilter string) ([]FachAusleihen, error) {
	q := fmt.Sprintf(`
		WITH bestand AS (
			SELECT COALESCE(t.subject, '') AS fach, COUNT(*)::int AS n,
			       ROUND(AVG(GREATEST(EXTRACT(YEAR FROM %[4]s) - t.erscheinungsjahr, 0))
			             FILTER (WHERE t.erscheinungsjahr BETWEEN 1001 AND 2099))::int AS jahre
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
		SELECT COALESCE(b.fach, al.fach), COALESCE(b.n, 0), b.jahre, COALESCE(al.n, 0)
		FROM bestand b
		FULL JOIN ausl al ON al.fach = b.fach
		ORDER BY (COALESCE(b.fach, al.fach) = ''), COALESCE(b.fach, al.fach) COLLATE deutsch
	`, ausleihenFilter, typFilter, sqlWarImBestand, schulzeit.SQLHeute)
	zeilen, err := db.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer zeilen.Close()
	faecher := []FachAusleihen{}
	for zeilen.Next() {
		var f FachAusleihen
		if err := zeilen.Scan(&f.Fach, &f.Exemplare, &f.Alter, &f.Ausleihen); err != nil {
			return nil, zeileUnlesbar(err)
		}
		faecher = append(faecher, f)
	}
	return faecher, zeilen.Err()
}

// FachTitel ist ein Titel auf der Seite eines Fachs, mit den Feldern einer Zeile der Renner, seinen
// Exemplaren im Bestand und seinen Ausleihen im Zeitraum.
type FachTitel struct {
	ID               string `json:"id"`
	Titel            string `json:"titel"`
	Autor            string `json:"autor"`
	ISBN             string `json:"isbn"`
	CoverURL         string `json:"cover_url"`
	Systematik       string `json:"systematik,omitempty"`
	Erscheinungsjahr int    `json:"erscheinungsjahr,omitempty"`
	Exemplare        int    `json:"exemplare"`
	Anzahl           int    `json:"count"`
	// FrueherGeliehen: Ausleihen des Titels wurden mit ihren Exemplaren gelöscht
	// (letzte_ausleihe_geloeschter). Anzahl zählt sie nicht mehr, „nie geliehen“ stimmte aber nicht.
	FrueherGeliehen bool `json:"frueher_geliehen,omitempty"`
	// Signaturen sind die eigenen Signaturen von Exemplaren im Bestand, wie in der Bücherliste; die
	// übrigen stehen unter der des Titels (Systematik).
	Signaturen []SignaturBestand `json:"signaturen,omitempty"`
}

// LadeTitelImFach liefert die Titel eines Fachs ("" = ohne Fach) und zählt wie
// LadeAusleihenJeFach: die Titel mit Exemplaren im Bestand und die mit Ausleihen im Zeitraum, auch
// wenn keins ihrer Exemplare mehr im Bestand ist. Zusammen ergeben die Zeilen so die Zahlen des
// Fachs. Die meistgeliehenen stehen vorn. Die Liste ist vollständig, weil die Seite sie druckt.
func LadeTitelImFach(ctx context.Context, db Datenbank, fach, ausleihenFilter, typFilter string) ([]FachTitel, error) {
	q := fmt.Sprintf(`
		WITH bestand AS (
			SELECT e.titel_id, COUNT(*)::int AS n
			FROM buecher_exemplare e
			JOIN buecher_titel t ON t.id = e.titel_id
			WHERE COALESCE(t.subject, '') = $1 AND %[3]s AND NOT e.ist_ausgesondert %[2]s
			GROUP BY 1
		), ausl AS (
			SELECT e.titel_id, COUNT(*)::int AS n
			FROM ausleihen a
			JOIN buecher_exemplare e ON e.id = a.exemplar_id
			JOIN buecher_titel t ON t.id = e.titel_id
			WHERE COALESCE(t.subject, '') = $1 %[1]s %[2]s
			GROUP BY 1
		)
		SELECT t.id, t.titel, coalesce(t.autor, ''), coalesce(t.isbn, ''), coalesce(t.cover_url, ''),
		       coalesce(t.signatur, ''), coalesce(t.erscheinungsjahr, 0), COALESCE(b.n, 0), COALESCE(al.n, 0),
		       t.letzte_ausleihe_geloeschter IS NOT NULL
		FROM bestand b
		FULL JOIN ausl al ON al.titel_id = b.titel_id
		JOIN buecher_titel t ON t.id = COALESCE(b.titel_id, al.titel_id)
		ORDER BY COALESCE(al.n, 0) DESC, t.titel COLLATE deutsch, t.id
	`, ausleihenFilter, typFilter, sqlWarImBestand)
	zeilen, err := db.Query(ctx, q, fach)
	if err != nil {
		return nil, err
	}
	defer zeilen.Close()
	titel := []FachTitel{}
	for zeilen.Next() {
		var f FachTitel
		if err := zeilen.Scan(&f.ID, &f.Titel, &f.Autor, &f.ISBN, &f.CoverURL, &f.Systematik,
			&f.Erscheinungsjahr, &f.Exemplare, &f.Anzahl, &f.FrueherGeliehen); err != nil {
			return nil, zeileUnlesbar(err)
		}
		titel = append(titel, f)
	}
	if err := zeilen.Err(); err != nil {
		return nil, err
	}
	ids := make([]string, len(titel))
	for i, f := range titel {
		ids[i] = f.ID
	}
	signaturen, err := ladeSignaturenDerTitel(ctx, db, ids)
	if err != nil {
		return nil, err
	}
	for i := range titel {
		titel[i].Signaturen = signaturen[titel[i].ID]
	}
	return titel, nil
}
