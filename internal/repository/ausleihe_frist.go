package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// SperreOffeneAusleiheMitFrist liest die Frist einer offenen Ausleihe und hält ihre Zeile bis
// zum Ende der Transaktion gesperrt, damit zwei Verlängerungen zugleich nacheinander rechnen.
// pgx.ErrNoRows, wenn es die Ausleihe nicht gibt oder sie zurückgegeben ist.
func SperreOffeneAusleiheMitFrist(ctx context.Context, tx pgx.Tx, ausleiheID string) (time.Time, error) {
	var frist time.Time
	err := tx.QueryRow(ctx, `SELECT rueckgabe_frist FROM ausleihen WHERE id = $1 AND rueckgabe_am IS NULL FOR UPDATE`,
		ausleiheID).Scan(&frist)
	return frist, err
}

// LadeFristRegelDerAusleihe liest, was die Frist einer Ausleihe über ihre Tage hinaus bestimmt:
// die Klasse des Schülers (leer beim Kollegium und ohne Leser), ob es ein Lernmittel ist und ob
// ein Gerät verliehen ist; für ein Gerät gilt die Leihfrist der Geräte.
func LadeFristRegelDerAusleihe(ctx context.Context, db Datenbank, ausleiheID string) (klasse string, lernmittel, geraet bool, err error) {
	err = db.QueryRow(ctx, `
		SELECT CASE WHEN l.art = 'schueler' THEN coalesce(l.klasse, '') ELSE '' END,
		       coalesce(t.ist_lernmittel, false), a.geraet_id IS NOT NULL
		FROM ausleihen a
		LEFT JOIN leser l ON l.id = a.schueler_id
		LEFT JOIN buecher_exemplare e ON e.id = a.exemplar_id
		LEFT JOIN buecher_titel t ON t.id = e.titel_id
		WHERE a.id = $1`, ausleiheID).Scan(&klasse, &lernmittel, &geraet)
	return klasse, lernmittel, geraet, err
}

// LadeFristDerOffenenAusleihe liest die Frist einer offenen Ausleihe ohne Sperre der Zeile.
// pgx.ErrNoRows, wenn es die Ausleihe nicht gibt oder sie zurückgegeben ist.
func LadeFristDerOffenenAusleihe(ctx context.Context, db Datenbank, ausleiheID string) (time.Time, error) {
	var frist time.Time
	err := db.QueryRow(ctx, `SELECT rueckgabe_frist FROM ausleihen WHERE id = $1 AND rueckgabe_am IS NULL`,
		ausleiheID).Scan(&frist)
	return frist, err
}

// VerlaengereAusleihe setzt die neue Frist einer offenen Ausleihe und beginnt die Mahnfolge
// neu: Sonst überspränge dasselbe Buch beim nächsten Überziehen die erste Mahnstufe. Liefert
// den Leser (leer, wenn sie von ihm getrennt ist) und die gespeicherte Frist; pgx.ErrNoRows, wenn die
// Ausleihe nicht mehr offen ist.
func VerlaengereAusleihe(ctx context.Context, db Datenbank, ausleiheID string, neueFrist time.Time) (leserID string, frist time.Time, err error) {
	q := `
			UPDATE ausleihen
			SET rueckgabe_frist = $2,
			    mahnstufe = 0,
			    letztes_mahndatum = NULL
			WHERE id = $1 AND rueckgabe_am IS NULL
			RETURNING coalesce(schueler_id::text, ''), rueckgabe_frist
		`
	err = db.QueryRow(ctx, q, ausleiheID, neueFrist).Scan(&leserID, &frist)
	return leserID, frist, err
}

// FristVorDerAusleihe heißt: Die Frist von Hand läge vor dem Zeitpunkt der Ausleihe.
type FristVorDerAusleihe struct {
	Ausgeliehen time.Time
}

func (e *FristVorDerAusleihe) Error() string {
	return "frist vor der ausleihe vom " + e.Ausgeliehen.Format(time.RFC3339)
}

// SetzeAusleihFrist setzt die Frist einer offenen Ausleihe von Hand und liefert den Leser wie
// VerlaengereAusleihe und die gespeicherte Frist; pgx.ErrNoRows, wenn die Ausleihe nicht mehr offen ist,
// und *FristVorDerAusleihe für ein Datum vor der Ausleihe. Ein vorgezogenes Datum (Rückruf) lässt die
// Mahnstufe unberührt; eine neue Frist in der Zukunft macht die Ausleihe wie bei der Verlängerung
// wieder „nicht überfällig" und beginnt die Mahnfolge neu.
func SetzeAusleihFrist(ctx context.Context, db Datenbank, ausleiheID string, neueFrist time.Time) (leserID string, frist time.Time, err error) {
	var ausgeliehen time.Time
	if err := db.QueryRow(ctx, `SELECT ausgeliehen_am FROM ausleihen WHERE id = $1 AND rueckgabe_am IS NULL`,
		ausleiheID).Scan(&ausgeliehen); err != nil {
		return "", time.Time{}, err
	}
	if neueFrist.Before(ausgeliehen) {
		return "", time.Time{}, &FristVorDerAusleihe{Ausgeliehen: ausgeliehen}
	}
	q := `
			UPDATE ausleihen
			SET rueckgabe_frist = $1,
			    mahnstufe = CASE WHEN $1 > CURRENT_TIMESTAMP THEN 0 ELSE mahnstufe END,
			    letztes_mahndatum = CASE WHEN $1 > CURRENT_TIMESTAMP THEN NULL ELSE letztes_mahndatum END
			WHERE id = $2 AND rueckgabe_am IS NULL
			RETURNING coalesce(schueler_id::text, ''), rueckgabe_frist
		`
	err = db.QueryRow(ctx, q, neueFrist, ausleiheID).Scan(&leserID, &frist)
	return leserID, frist, err
}

// VerlaengereLernmittelDerKlasse setzt die Frist der offenen Lernmittel-Ausleihen einer Klasse
// und liefert die Zahl der angepassten Ausleihen. Ausgenommen bleibt, wer die Frist nicht
// mitnimmt (sqlSchulbuchFristGehtMit), etwa ein Kind mit einer Sperre von Hand, und jede Ausleihe,
// deren Frist schon so lang ist oder länger: Verlängert wird, nicht verkürzt, und ein Band für
// mehrere Jahre behält seine Frist.
//
// Liegt die neue Frist in der Zukunft, beginnt auch hier die Mahnfolge neu; sonst liefe ein
// ganzer Klassensatz nach der Verlängerung auf der alten Mahnstufe weiter.
func VerlaengereLernmittelDerKlasse(ctx context.Context, db Datenbank, klasse string, neueFrist time.Time) (int64, error) {
	q := `
			UPDATE ausleihen a
			SET rueckgabe_frist = $1,
			    mahnstufe = CASE WHEN $1 > CURRENT_TIMESTAMP THEN 0 ELSE a.mahnstufe END,
			    letztes_mahndatum = CASE WHEN $1 > CURRENT_TIMESTAMP THEN NULL ELSE a.letztes_mahndatum END
			FROM schueler s, buecher_exemplare e, buecher_titel t
			WHERE a.schueler_id = s.id
			  AND a.exemplar_id = e.id
			  AND e.titel_id = t.id
			  AND a.rueckgabe_am IS NULL
			  AND a.rueckgabe_frist < $1
			  -- Die Sperre von Hand nimmt ein Kind aus: Sie soll zur Rückgabe zwingen, nicht
			  -- durch eine Fristverlängerung ausgehebelt werden. Die der Ehemaligen zählt beim
			  -- Schulbuch nicht, wie an der Theke.
			  AND ` + sqlSchulbuchFristGehtMit + `
			  -- Über den Normal-Schlüssel: „5a" aus einem Formular und
			  -- „05A" als registrierte Anzeigeform meinen dieselbe Klasse.
			  AND klassen_normkey(s.klasse) = klassen_normkey($2)
			  AND t.ist_lernmittel
		`
	tag, err := db.Exec(ctx, q, neueFrist, klasse)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// LadeLeserUndLernmittelDerAusleihe liest zu einer offenen Ausleihe ihren Leser (nil, wenn sie von
// ihm getrennt ist) und ob ihr Titel ein Lernmittel ist. pgx.ErrNoRows, wenn es die Ausleihe
// nicht gibt oder sie zurückgegeben ist.
func LadeLeserUndLernmittelDerAusleihe(ctx context.Context, db Datenbank, ausleiheID string) (leserID *string, lernmittel bool, err error) {
	err = db.QueryRow(ctx, `
		SELECT a.schueler_id, COALESCE(t.ist_lernmittel, false)
		FROM ausleihen a
		LEFT JOIN buecher_exemplare e ON e.id = a.exemplar_id
		LEFT JOIN buecher_titel t ON t.id = e.titel_id
		WHERE a.id = $1 AND a.rueckgabe_am IS NULL
	`, ausleiheID).Scan(&leserID, &lernmittel)
	return leserID, lernmittel, err
}
