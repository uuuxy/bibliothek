package repository

import (
	"context"
	"time"
)

// TitelExemplar ist ein Exemplar in der Akte seines Titels. ImBestand heißt weder ausgesondert
// noch bestellt (SQLExemplarImBestand), IstVerfuegbar heißt nicht verliehen, ImAbholfach liegt
// für eine Vormerkung zurück, solange die Abholfrist läuft (sqlExemplarNichtImAbholfach).
// IstVorgemerkt tragen so viele Exemplare, wie aus dem Regal zurückzulegen sind; welches es wird,
// entscheidet erst der Scan (sqlVorgemerktImRegal). Eigentum und
// seine Herkunft folgen der einen Regel (ExemplarTopfSQL, exemplarTopfHerkunftSQL);
// AltsoftwareEigentumsvermerk ist der Wortlaut aus der bisherigen Bibliothekssoftware, wenn es einen gab. LMFBarcode ist die
// Nummer eines alten LMF-Etiketts, leer ohne.
type TitelExemplar struct {
	ID                          string
	BarcodeID                   string
	LMFBarcode                  string
	ZustandNotiz                string
	IstAusleihbar               bool
	IstAusgesondert             bool
	ImBestand                   bool
	ZustandAbwertungProzent     int
	IstVerfuegbar               bool
	ImAbholfach                 bool
	IstVorgemerkt               bool
	Eigentum                    string
	EigentumHerkunft            string
	AltsoftwareEigentumsvermerk string
	Standort                    string
	// Hinweis zeigt die Theke, sobald das Exemplar gescannt wird, leer ohne.
	Hinweis string
	// Signatur ist die eigene des Exemplars, leer, wenn es die seines Titels trägt (Migration 204).
	Signatur string
}

// LadeExemplareDesTitels liefert alle Exemplare eines Titels, die ausgesonderten zuletzt,
// sonst nach der Nummer. Eine unlesbare Zeile ist ein Fehler, kein Exemplar, das still aus der
// Akte verschwindet.
func LadeExemplareDesTitels(ctx context.Context, db Datenbank, titelID string) ([]TitelExemplar, error) {
	query := `
		SELECT e.id, e.barcode_id, coalesce(e.lmf_barcode, ''), coalesce(e.zustand_notiz, ''), e.ist_ausleihbar, e.ist_ausgesondert,
		       (` + SQLExemplarImBestand + `) AS im_bestand,
		       coalesce(e.zustand_abwertung_prozent, 0),
		       NOT EXISTS (SELECT 1 FROM ausleihen a WHERE a.exemplar_id = e.id AND a.rueckgabe_am IS NULL) AS ist_verfuegbar,
		       NOT (` + sqlExemplarNichtImAbholfach + `) AS im_abholfach,
		       NOT (` + sqlExemplarNichtVorgemerkt + `) AS ist_vorgemerkt,
		       ` + ExemplarTopfSQL + `, ` + exemplarTopfHerkunftSQL + `,
		       coalesce(e.erweiterte_eigenschaften->>'altsoftware_eigentumsvermerk', ''),
		       coalesce(e.standort, ''), coalesce(e.hinweis, ''), coalesce(e.signatur, '')
		FROM buecher_exemplare e
		JOIN buecher_titel t ON t.id = e.titel_id
		` + ExemplarTopfJoin + `
		WHERE e.titel_id = $1
		ORDER BY e.ist_ausgesondert ASC, ` + sqlNachGedruckterNummer("e.barcode_id")
	rows, err := db.Query(ctx, query, titelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	exemplare := []TitelExemplar{}
	for rows.Next() {
		var e TitelExemplar
		if err := rows.Scan(&e.ID, &e.BarcodeID, &e.LMFBarcode, &e.ZustandNotiz, &e.IstAusleihbar,
			&e.IstAusgesondert, &e.ImBestand, &e.ZustandAbwertungProzent, &e.IstVerfuegbar, &e.ImAbholfach,
			&e.IstVorgemerkt, &e.Eigentum, &e.EigentumHerkunft, &e.AltsoftwareEigentumsvermerk, &e.Standort, &e.Hinweis, &e.Signatur); err != nil {
			return nil, err
		}
		exemplare = append(exemplare, e)
	}
	return exemplare, rows.Err()
}

// TitelAusleiher ist eine offene Ausleihe eines Titels mit ihrem Ausleiher. Art ist die Art
// des Lesers (leer bei einer getrennten Ausleihe); IstDauerleihe ist die Ausleihe an jemanden,
// der kein Schüler ist. GesuchtSeit ist gesetzt, solange die Bibliothek das Buch sucht.
type TitelAusleiher struct {
	Vorname          string
	Nachname         string
	Klasse           string
	Art              string
	AusleiherBarcode string
	ExemplarBarcode  string
	AusgeliehenAm    time.Time
	RueckgabeFrist   time.Time
	IstDauerleihe    bool
	GesuchtSeit      *time.Time
}

// LadeAusleiherDesTitels liefert die offenen Ausleihen eines Titels, die früheste Frist
// zuerst, bei gleicher Frist nach Namen.
//
// LEFT JOIN auf beide Ausleiher-Arten: Eine Ausleihe an eine Lehrkraft trägt keine
// schueler_id, und der frühere INNER JOIN auf schueler ließ sie damit verschwinden
// — der Reiter zeigte weniger Ausleiher, als der Titel hat, und wer das Exemplar
// suchte, suchte im Regal. Die Art reist mit: Beim Kollegen zeigt die Tür statt der Klasse
// das Wort seiner Art (leserart.KlasseOderArt), dieselbe Auskunft wie in der Titel-Historie; der
// Klassenfilter des Reiters liest dieses Feld. COALESCE auf 'Anonym' deckt die getrennte Ausleihe
// ab — laufende trifft die Lesehistorie-Befristung zwar nicht, aber die Antwort soll
// auch dann keinen leeren Namen tragen.
func LadeAusleiherDesTitels(ctx context.Context, db Datenbank, titelID string) ([]TitelAusleiher, error) {
	query := `
			SELECT
			  COALESCE(l.vorname, 'Anonym') AS vorname,
			  COALESCE(l.nachname, '') AS nachname,
			  ` + sqlKlasseOderEhemalige("l") + ` AS klasse,
			  COALESCE(l.art, '') AS art,
			  COALESCE(l.barcode_id, '') AS ausleiher_barcode,
			  e.barcode_id, a.ausgeliehen_am, a.rueckgabe_frist, a.ist_handapparat, a.gesucht_seit
			FROM ausleihen a
			JOIN buecher_exemplare e ON a.exemplar_id = e.id
			LEFT JOIN leser l ON a.schueler_id = l.id
			WHERE e.titel_id = $1 AND a.rueckgabe_am IS NULL
			ORDER BY a.rueckgabe_frist, l.nachname COLLATE deutsch, l.vorname COLLATE deutsch, ` + sqlNachGedruckterNummer("e.barcode_id")
	rows, err := db.Query(ctx, query, titelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ausleiher := []TitelAusleiher{}
	for rows.Next() {
		var a TitelAusleiher
		if err := rows.Scan(&a.Vorname, &a.Nachname, &a.Klasse, &a.Art, &a.AusleiherBarcode, &a.ExemplarBarcode, &a.AusgeliehenAm, &a.RueckgabeFrist, &a.IstDauerleihe, &a.GesuchtSeit); err != nil {
			return nil, err
		}
		ausleiher = append(ausleiher, a)
	}
	return ausleiher, rows.Err()
}

// TitelAusleihe ist ein Vorgang der Ausleihhistorie eines Titels. Name, Klasse und Art sind
// nil, wenn die Ausleihe von ihrem Leser getrennt ist.
type TitelAusleihe struct {
	Vorname         *string
	Nachname        *string
	Klasse          *string
	Art             *string
	ExemplarBarcode string
	AusgeliehenAm   time.Time
	RueckgabeAm     *time.Time
}

// LadeAusleihhistorieDesTitels liefert die letzten 200 Ausleihen eines Titels, die jüngste
// zuerst.
func LadeAusleihhistorieDesTitels(ctx context.Context, db Datenbank, titelID string) ([]TitelAusleihe, error) {
	query := `
			SELECT 
			  l.vorname AS vorname,
			  l.nachname AS nachname,
			  l.klasse AS klasse,
			  l.art AS art,
			  e.barcode_id, a.ausgeliehen_am, a.rueckgabe_am
			FROM ausleihen a
			JOIN buecher_exemplare e ON a.exemplar_id = e.id
			LEFT JOIN leser l ON a.schueler_id = l.id
			WHERE e.titel_id = $1
			ORDER BY a.ausgeliehen_am DESC, l.nachname COLLATE deutsch, l.vorname COLLATE deutsch, a.id
			LIMIT 200
		`
	rows, err := db.Query(ctx, query, titelID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	historie := []TitelAusleihe{}
	for rows.Next() {
		var h TitelAusleihe
		if err := rows.Scan(&h.Vorname, &h.Nachname, &h.Klasse, &h.Art, &h.ExemplarBarcode, &h.AusgeliehenAm, &h.RueckgabeAm); err != nil {
			return nil, err
		}
		historie = append(historie, h)
	}
	return historie, rows.Err()
}
