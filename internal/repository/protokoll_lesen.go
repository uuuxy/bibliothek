package repository

import (
	"context"
	"time"
)

// ProtokollZeile ist ein Eintrag im Protokoll der Vorgänge mit dem Namen des Bearbeiters.
// Akteur unterscheidet USER von SYSTEM: Ein Eintrag ohne Bearbeiter wäre sonst nicht von
// einem Datenfehler zu unterscheiden.
type ProtokollZeile struct {
	ID                 string
	Tabelle            string
	Aktion             string
	DatensatzID        string
	Zeitstempel        time.Time
	BearbeiterID       string
	BearbeiterVorname  string
	BearbeiterNachname string
	Akteur             string
}

// sqlProtokollJuengsteZuerst ist die Reihenfolge der Einträge aus audit_log (Alias l). Bucht das
// Nachbuchen ein Buch vom vorigen Leser auf den nächsten um, tragen Rückgabe und Ausleihe dieselbe
// Zeit; die Rückgabe ging voraus und steht unter der Ausleihe.
const sqlProtokollJuengsteZuerst = `l.timestamp DESC, (l.aktion = 'RETURN'), l.id`

// LadeProtokoll liefert die jüngsten Einträge des Protokolls der Vorgänge, höchstens grenze.
//
// LEFT JOIN, weil Vorgänge des Programms selbst (Bereinigung, Sicherung, automatische Sperre)
// keinen Bearbeiter tragen und trotzdem im Protokoll stehen müssen. COALESCE, weil Bearbeiter
// und Name damit leer sein können und die Felder der Zeile es nicht sind.
func LadeProtokoll(ctx context.Context, db Datenbank, grenze int) ([]ProtokollZeile, error) {
	query := `
			SELECT l.id, l.tabelle, l.aktion, l.datensatz_id, l.timestamp,
			       COALESCE(l.bearbeiter_id::text, ''),
			       COALESCE(b.vorname, ''), COALESCE(b.nachname, ''),
			       l.akteur
			FROM audit_log l
			LEFT JOIN benutzer b ON l.bearbeiter_id = b.id
			ORDER BY ` + sqlProtokollJuengsteZuerst + `
			LIMIT $1`
	rows, err := db.Query(ctx, query, grenze)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var zeilen []ProtokollZeile
	for rows.Next() {
		var l ProtokollZeile
		err := rows.Scan(&l.ID, &l.Tabelle, &l.Aktion, &l.DatensatzID, &l.Zeitstempel,
			&l.BearbeiterID, &l.BearbeiterVorname, &l.BearbeiterNachname, &l.Akteur)
		if err != nil {
			return nil, err
		}
		zeilen = append(zeilen, l)
	}
	return zeilen, rows.Err()
}

// AdminProtokollZeile ist ein Eintrag im Protokoll der Verwaltung. AdminID ist leer bei
// Einträgen ohne Bearbeiter (Nachtlauf, Migration); sie stehen trotzdem im Protokoll.
type AdminProtokollZeile struct {
	ID          string
	AdminID     *string
	AdminName   string
	Aktion      string
	Details     any
	IPAdresse   string
	Zeitstempel time.Time
}

// LadeAdminProtokoll liefert die jüngsten Einträge des Protokolls der Verwaltung, höchstens
// grenze. Eine Zeile, die sich nicht lesen lässt, wird ausgelassen.
func LadeAdminProtokoll(ctx context.Context, db Datenbank, grenze int) ([]AdminProtokollZeile, error) {
	query := `
			SELECT 
				a.id, a.admin_id, coalesce(b.vorname || ' ' || b.nachname, 'System/Unbekannt'),
				a.aktion, a.details, coalesce(a.ip_adresse, ''), a.zeitstempel
			FROM audit_logs a
			LEFT JOIN benutzer b ON a.admin_id = b.id
			ORDER BY a.zeitstempel DESC, a.id
			LIMIT $1
		`
	rows, err := db.Query(ctx, query, grenze)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var zeilen []AdminProtokollZeile
	for rows.Next() {
		var l AdminProtokollZeile
		if err := rows.Scan(&l.ID, &l.AdminID, &l.AdminName, &l.Aktion, &l.Details, &l.IPAdresse, &l.Zeitstempel); err != nil {
			return nil, zeileUnlesbar(err)
		}
		zeilen = append(zeilen, l)
	}
	return zeilen, rows.Err()
}
