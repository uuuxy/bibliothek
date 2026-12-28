package repository

import (
	"context"
	"errors"
	"time"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ErrTitelBereitsAusgeliehen meldet, dass ein Schüler einen Titel vormerken will, den er selbst
// ausgeliehen hat: Er könnte das Buch sonst bei der Rückgabe sofort wieder für sich bekommen
// und die Warteschlange auf Dauer besetzen. Die Tür antwortet mit 409.
var ErrTitelBereitsAusgeliehen = errors.New("schüler hat den titel selbst ausgeliehen")

// ErrVormerkungBereitsVorhanden meldet die zweite Vormerkung desselben Schülers auf denselben
// Titel. UNIQUE(titel_id, schueler_id) fängt sie in der Datenbank ab; ohne den eigenen
// Fehlerwert käme für „steht schon auf der Liste" eine Störungsmeldung (500). Die Tür antwortet
// mit 409.
var ErrVormerkungBereitsVorhanden = errors.New("schüler hat den titel schon vorgemerkt")

// ErrVormerkungNurFuerSchueler meldet eine Vormerkung für einen Leser, der kein Schüler ist
// oder den es nicht gibt. Die Warteschlange liest die Sicht schueler: Eine Vormerkung für einen
// Kollegen würde nie bedient und stünde ohne Namen in der Liste. Die Regel steht deshalb an
// LegeAn und nicht nur in der Oberfläche, die zum Vormerken ohnehin nur Schüler anbietet. Die
// Tür antwortet mit 409.
var ErrVormerkungNurFuerSchueler = errors.New("vormerkung nur für schüler")

// ErrVormerkungNurFuerAktive meldet eine Vormerkung für einen Ehemaligen, einen Leser im
// Papierkorb oder einen anonymisierten. Ihre Vormerkungen enden oder ruhen (FACHKONZEPT 4.1, „Wer
// geht, holt nichts ab“), und die Warteschlange bedient sie nie. Die Oberfläche bietet sie nicht an,
// ein Suchtreffer von vor dem Abgang käme sonst aber durch. Die Tür antwortet mit 409.
var ErrVormerkungNurFuerAktive = errors.New("vormerkung nur für aktive schüler")

// ErrVormerkungExemplarFrei meldet eine Vormerkung auf einen Titel, von dem ein Exemplar frei ist
// (FACHKONZEPT 4.1: vormerken, wenn kein Exemplar mehr frei ist). Bedient wird eine Vormerkung
// erst bei einer Rückgabe; mit einem Buch im Regal wartete der Schüler, bis jemand ein anderes
// zurückbringt. Die Tür antwortet mit 409.
var ErrVormerkungExemplarFrei = errors.New("ein exemplar des titels ist frei")

// Vormerkung ist die Vormerkung eines Schülers auf einen Titel.
type Vormerkung struct {
	ID        string `json:"id"`
	TitelID   string `json:"titel_id"`
	TitelName string `json:"titel"`
	// ISBN und CoverURL sind für das Bild des Buchs im Schülerkonto.
	ISBN         string    `json:"isbn,omitempty"`
	CoverURL     string    `json:"cover_url,omitempty"`
	Notiz        string    `json:"notiz,omitempty"`
	ErstelltAm   time.Time `json:"erstellt_am"`
	SchuelerID   string    `json:"schueler_id,omitempty"`
	SchuelerName string    `json:"schueler_name,omitempty"`
	// Status ist 'wartend' oder 'abholbereit' (chk_vormerkung_status). Die Oberfläche
	// unterscheidet daran „wartet seit …" von einer Vormerkung, die zur Abholung bereitliegt
	// und deren Frist läuft.
	Status string `json:"status"`
	// BereitgestelltBis ist nur bei 'abholbereit' gesetzt: das Ende der Abholfrist
	// (BestimmeAbholfrist).
	BereitgestelltBis *time.Time `json:"bereitgestellt_bis,omitempty"`
}

// VormerkungsAbfragen liest und schreibt die Vormerkungen.
type VormerkungsAbfragen struct {
	db db.Pool
	// jetzt ist die Uhr, ab der eine neue Abholfrist zählt (Nachrücken im Verfall-Lauf und
	// beim Löschen); nil heißt time.Now. Tests setzen einen festen Tag vor einem Wochenende
	// oder vor den Ferien.
	jetzt func() time.Time
}

// LasseAbgelaufeneVerfallen behandelt bereitgelegte Vormerkungen, deren Abholfrist abgelaufen
// ist: Wer nicht abholt, verliert seinen Platz, und der Nächste ist an der Reihe. Ohne diesen
// Lauf bliebe die Vormerkung für immer abholbereit, und das Exemplar würde nie wieder
// zugeteilt. Geliefert wird, wie viele verfallen sind und wie viele neu bereitgestellt wurden.
//
//   - Die abgelaufene Vormerkung wird gelöscht; RETURNING liefert Exemplar und Titel.
//   - Ist das Exemplar noch frei (nicht ausgeliehen, nicht ausgesondert), bekommt es der
//     nächste wartende Schüler, der abholen darf, mit neuer Abholfrist ab a.uhr(). Sonst
//     bedient die nächste Rückgabe die Warteschlange.
//
// Alles in einer Transaktion. Erst wird das Exemplar gesperrt, dann die Vormerkung, wie an der
// Theke. Eines, das sie gerade bucht, lässt der Lauf aus (SKIP LOCKED): Es ist in einer Stunde
// wieder dran, und keiner wartet auf den anderen.
func (a *VormerkungsAbfragen) LasseAbgelaufeneVerfallen(ctx context.Context) (int, int, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer db.Verwerfe(ctx, tx)

	rows, err := tx.Query(ctx, `
		WITH fach AS MATERIALIZED (
			SELECT id FROM buecher_exemplare
			WHERE id IN (SELECT bereitgestellt_exemplar_id FROM vormerkungen
				WHERE status = 'abholbereit' AND bereitgestellt_bis < CURRENT_TIMESTAMP)
			FOR UPDATE SKIP LOCKED)
		DELETE FROM vormerkungen
		WHERE status = 'abholbereit' AND bereitgestellt_bis < CURRENT_TIMESTAMP
		  AND (bereitgestellt_exemplar_id IS NULL OR bereitgestellt_exemplar_id IN (SELECT id FROM fach))
		RETURNING bereitgestellt_exemplar_id, titel_id`)
	if err != nil {
		return 0, 0, err
	}
	freigaben, err := sammleFreigaben(rows)
	if err != nil {
		return 0, 0, err
	}

	neuBereit := 0
	for _, f := range freigaben {
		if f.exemplarID == nil || f.titelID == nil {
			continue
		}
		// Den nächsten Wartenden nur bedienen, wenn das Exemplar noch frei ist, wie beim
		// endgültigen Löschen eines Schülers (vormerkung_nachruecken.go).
		bedient, err := bedieneNaechstenWartenden(ctx, tx, *f.exemplarID, *f.titelID, a.uhr())
		if err != nil {
			return 0, 0, err
		}
		if bedient {
			neuBereit++
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, 0, err
	}
	return len(freigaben), neuBereit, nil
}

// uhr liefert den Zeitpunkt, ab dem eine neue Abholfrist zählt.
func (a *VormerkungsAbfragen) uhr() time.Time {
	if a.jetzt != nil {
		return a.jetzt()
	}
	return time.Now()
}

// NewVormerkungsAbfragen liefert die Abfragen der Vormerkungen an Postgres.
func NewVormerkungsAbfragen(db db.Pool) *VormerkungsAbfragen {
	return &VormerkungsAbfragen{db: db}
}

// ErrVormerkungFilterFehlt meldet einen Aufruf von LadeListe ohne Titel und ohne Schüler. Er
// lieferte sonst alle Vormerkungen mit Namen und Klassen: einen Abzug, den die Oberfläche nie
// anfordert und der Personendaten preisgäbe, sobald das Recht manage_vormerkungen an eine
// Helfer-Rolle vergeben ist. Der Filter ist deshalb Pflicht.
var ErrVormerkungFilterFehlt = errors.New("vormerkungen ohne titel und ohne schüler")

// LadeListe liefert die Vormerkungen eines Titels oder eines Schülers, die ältesten zuerst. Am
// Titel fehlt, wer im Papierkorb liegt: Er wird nicht bedient, bis er zurückkommt. Ohne einen der
// beiden Filter liefert es ErrVormerkungFilterFehlt.
func (a *VormerkungsAbfragen) LadeListe(ctx context.Context, titelID, schuelerID string) ([]Vormerkung, error) {
	var bedingung, kennung string
	switch {
	case titelID != "":
		bedingung, kennung = "v.titel_id = $1 AND s.deleted_at IS NULL", titelID
	case schuelerID != "":
		bedingung, kennung = "v.schueler_id = $1", schuelerID
	default:
		return nil, ErrVormerkungFilterFehlt
	}

	rows, err := a.db.Query(ctx, `
		SELECT v.id, v.titel_id, bt.titel, COALESCE(bt.isbn, ''), COALESCE(bt.cover_url, ''),
		       COALESCE(v.notiz, ''), v.erstellt_am,
		       COALESCE(s.id::text, ''), COALESCE(s.vorname || ' ' || s.nachname || ', ' || s.klasse, ''),
		       v.status, v.bereitgestellt_bis
		FROM vormerkungen v
		JOIN buecher_titel bt ON bt.id = v.titel_id
		LEFT JOIN schueler s ON s.id = v.schueler_id
		WHERE `+bedingung+`
		ORDER BY v.erstellt_am ASC`, kennung)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vormerkungen []Vormerkung
	for rows.Next() {
		var v Vormerkung
		if err := rows.Scan(&v.ID, &v.TitelID, &v.TitelName, &v.ISBN, &v.CoverURL, &v.Notiz, &v.ErstelltAm,
			&v.SchuelerID, &v.SchuelerName, &v.Status, &v.BereitgestelltBis); err != nil {
			return nil, err
		}
		vormerkungen = append(vormerkungen, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return vormerkungen, nil
}

// LegeAn legt eine Vormerkung an. Mit schuelerID prüft es erst den Schüler
// (pruefeSchuelerFuerVormerkung); eine Vormerkung ohne Schüler ist davon nicht betroffen. Fehlt der
// Titel, weil ihn ein anderer Platz inzwischen gelöscht hat, ist das ErrTitelNichtGefunden.
//
// Geprüft wird unter den Sperren von Schüler, Titel und Exemplaren: Eine Rückgabe im selben
// Augenblick sähe die Vormerkung sonst nicht, und der Schüler wartete auf ein Buch, das im Regal
// steht.
func (a *VormerkungsAbfragen) LegeAn(ctx context.Context, titelID, notiz, schuelerID string) (string, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer db.Verwerfe(ctx, tx)
	id, err := schreibeVormerkung(ctx, tx, titelID, notiz, schuelerID)
	if err != nil {
		return "", err
	}
	return id, tx.Commit(ctx)
}

// schreibeVormerkung prüft Schüler und Titel und schreibt die Vormerkung, für die Theke (LegeAn)
// und das Schülerkonto (LegeEigeneAn).
func schreibeVormerkung(ctx context.Context, tx pgx.Tx, titelID, notiz, schuelerID string) (string, error) {
	if schuelerID != "" {
		if err := pruefeSchuelerFuerVormerkung(ctx, tx, titelID, schuelerID); err != nil {
			return "", err
		}
	}
	if err := pruefeTitelFuerVormerkung(ctx, tx, titelID); err != nil {
		return "", err
	}

	var id string
	err := tx.QueryRow(ctx, `
		INSERT INTO vormerkungen (titel_id, notiz, schueler_id)
		VALUES ($1, NULLIF($2, ''), NULLIF($3, '')::uuid)
		RETURNING id
	`, titelID, notiz, schuelerID).Scan(&id)
	// Die zweite Vormerkung ist kein Serverfehler, sondern eine Antwort: Der Schüler steht
	// schon auf der Liste. Erkannt wird sie am Constraint der Tabelle und nicht an einer
	// Abfrage davor; die ließe zwischen Prüfen und Schreiben ein Fenster (zwei Arbeitsplätze,
	// derselbe Titel).
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "vormerkungen_titel_id_schueler_id_key" {
		return "", ErrVormerkungBereitsVorhanden
	}
	return id, err
}

// pruefeTitelFuerVormerkung lehnt einen Titel ab, den es nicht gibt (ErrTitelNichtGefunden) oder
// von dem ein Exemplar frei ist (ErrVormerkungExemplarFrei). Frei heißt verfügbar wie im Katalog:
// im Bestand, ausleihbar, nicht verliehen, nicht im Abholfach. Ein bestelltes oder ganz
// verliehenes Buch lässt sich vormerken. Erst der Titel, dann die Exemplare: wie beim Löschen.
func pruefeTitelFuerVormerkung(ctx context.Context, tx pgx.Tx, titelID string) error {
	var gefunden string
	err := tx.QueryRow(ctx, `SELECT id::text FROM buecher_titel WHERE id = $1 FOR KEY SHARE`, titelID).Scan(&gefunden)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTitelNichtGefunden
	}
	if err != nil {
		return err
	}
	if err := sperreExemplareDerTitel(ctx, tx, []string{titelID}); err != nil {
		return err
	}
	var frei int
	if err := tx.QueryRow(ctx, `SELECT `+SQLBestandVerfuegbar+` FROM buecher_titel b WHERE b.id = $1`,
		titelID).Scan(&frei); err != nil {
		return err
	}
	if frei > 0 {
		return ErrVormerkungExemplarFrei
	}
	return nil
}

// pruefeSchuelerFuerVormerkung lehnt ab, für wen nicht vorgemerkt wird: eine Kennung, die keinem
// Schüler gehört (ErrVormerkungNurFuerSchueler), einen Ehemaligen, einen Leser im Papierkorb oder
// einen anonymisierten (ErrVormerkungNurFuerAktive) und einen Schüler, der ein Exemplar des Titels
// selbst ausgeliehen hat (ErrTitelBereitsAusgeliehen).
//
// Gegen die Sicht schueler, mit Absicht: Es ist dieselbe Frage, die die Warteschlange beim Bedienen
// stellt. Aktiv heißt wie in der Liste „Aktive Schüler“, aus der die Oberfläche anbietet, und nicht
// anonymisiert.
//
// Die Zeile bleibt bis zum Ende der Transaktion gesperrt: Der LUSD-Import, der den Schüler eben zum
// Ehemaligen macht, hat dessen Vormerkungen schon gelöscht und fände eine neue nicht mehr.
func pruefeSchuelerFuerVormerkung(ctx context.Context, tx pgx.Tx, titelID, schuelerID string) error {
	var aktiv bool
	err := tx.QueryRow(ctx, `
		SELECT `+sqlSchuelerAktiv+` FROM schueler WHERE id = $1 FOR SHARE`, schuelerID).Scan(&aktiv)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrVormerkungNurFuerSchueler
	}
	if err != nil {
		return err
	}
	if !aktiv {
		return ErrVormerkungNurFuerAktive
	}

	var bereitsAusgeliehen bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM ausleihen a
			JOIN buecher_exemplare e ON e.id = a.exemplar_id
			WHERE e.titel_id = $1 AND a.schueler_id = $2 AND a.rueckgabe_am IS NULL
		)
	`, titelID, schuelerID).Scan(&bereitsAusgeliehen); err != nil {
		return err
	}
	if bereitsAusgeliehen {
		return ErrTitelBereitsAusgeliehen
	}
	return nil
}

// Loesche löscht eine Vormerkung, gleich wem sie gehört: Das Recht manage_vormerkungen ist das
// Verwaltungsrecht der Theke, und Vormerkungen anderer auf Zuruf zu löschen ist sein Zweck.
//
// Lag für die Vormerkung schon ein Exemplar im Abholfach, rückt der Nächste in derselben
// Transaktion nach (vormerkung_nachruecken.go); sonst bliebe er für immer wartend, und das
// Exemplar gälte als frei. Geliefert wird der Leser, dessen Akte sich geändert hat; leer, wenn ein
// zweiter nachgerückt ist.
func (a *VormerkungsAbfragen) Loesche(ctx context.Context, id string) (string, error) {
	return a.loesche(ctx, id, "")
}

// loesche löscht die Vormerkung; mit nurVon nur, wenn sie diesem Schüler gehört. Eine fremde ist
// dann ErrVormerkungNichtGefunden, wie eine, die es nicht gibt.
func (a *VormerkungsAbfragen) loesche(ctx context.Context, id, nurVon string) (string, error) {
	tx, err := a.db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer db.Verwerfe(ctx, tx)
	const diese = `id = $1 AND ($2 = '' OR schueler_id::text = $2)`
	if err := sperreAbholfach(ctx, tx, diese, id, nurVon); err != nil {
		return "", err
	}
	var titelID, leserID string
	var bereitgestellt *string
	err = tx.QueryRow(ctx, `
		DELETE FROM vormerkungen WHERE `+diese+`
		RETURNING titel_id::text, COALESCE(schueler_id::text, ''),
		          CASE WHEN status = 'abholbereit' THEN bereitgestellt_exemplar_id::text END`,
		id, nurVon).Scan(&titelID, &leserID, &bereitgestellt)
	// Keine Zeile heißt unbekannte ID; „gelöscht" wäre dann falsch.
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrVormerkungNichtGefunden
	}
	if err != nil {
		return "", err
	}
	if bereitgestellt != nil {
		nachgerueckt, err := bedieneNaechstenWartenden(ctx, tx, *bereitgestellt, titelID, a.uhr())
		if err != nil {
			return "", err
		}
		if nachgerueckt {
			leserID = ""
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return leserID, nil
}

// ErrVormerkungNichtGefunden meldet eine unbekannte ID einer Vormerkung.
var ErrVormerkungNichtGefunden = errors.New("vormerkung nicht gefunden")
