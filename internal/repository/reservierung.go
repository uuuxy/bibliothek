package repository

import (
	"context"
	"errors"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/schulzeit"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Reservierung ist die Reservierung eines Klassensatzes durch eine Lehrkraft, wie die
// Bibliothek sie in ihrer Liste sieht.
type Reservierung struct {
	ID             string  `json:"id"`
	TitelID        string  `json:"titel_id"`
	TitelName      string  `json:"titel_name"`
	ISBN           string  `json:"isbn,omitempty"`
	CoverURL       string  `json:"cover_url,omitempty"`
	Klasse         string  `json:"klasse"`
	Anzahl         int     `json:"anzahl"`
	Notiz          *string `json:"notiz,omitempty"`
	AngefordertVon *string `json:"angefordert_von,omitempty"`
	Erledigt       bool    `json:"erledigt"`
	// ErledigtNotiz und ErledigtAm sind die Antwort der Bibliothek und der Zeitpunkt des
	// Abschlusses. Die Notiz steht hier und nicht nur in der Mail an die Lehrkraft: Scheitert
	// die Mail, bliebe sie sonst unsichtbar. ErledigtAm ist leer bei alten Reservierungen ohne
	// Zeitpunkt.
	ErledigtNotiz string `json:"erledigt_notiz,omitempty"`
	ErledigtAm    string `json:"erledigt_am,omitempty"`
	ErstelltAm    string `json:"erstellt_am"`
	// Verfuegbar ist der ausleihbare Bestand des Titels, gezählt wie im Katalog (ausleihbar,
	// nicht ausgesondert, keine offene Ausleihe): Die Bibliothek sieht beim Erledigen, ob der
	// Satz vollständig ist, ohne am Regal zu zählen.
	Verfuegbar int `json:"verfuegbar"`
}

// OffeneReservierung ist die schmale Sicht für das Portal des Kollegiums: wer vor der eigenen
// Reservierung steht (Titel, Klasse, Menge), ohne Personendaten des Anfordernden. Der Titel ist
// keine Person und steht ohnehin im öffentlichen Katalog; ohne ihn sagte die Zeile nicht, worum
// es geht.
type OffeneReservierung struct {
	TitelID    string `json:"titel_id"`
	Titel      string `json:"titel"`
	Klasse     string `json:"klasse"`
	Anzahl     int    `json:"anzahl"`
	ErstelltAm string `json:"erstellt_am"`
}

// ReservierungsAbfragen liest und schreibt die Reservierungen von Klassensätzen.
type ReservierungsAbfragen struct {
	db db.Pool
}

// NewReservierungsAbfragen liefert die Abfragen der Reservierungen an Postgres.
func NewReservierungsAbfragen(pool db.Pool) *ReservierungsAbfragen {
	return &ReservierungsAbfragen{db: pool}
}

// IstTitelVorhanden meldet, ob es den Titel gibt.
func (a *ReservierungsAbfragen) IstTitelVorhanden(ctx context.Context, titelID string) (bool, error) {
	var vorhanden bool
	err := a.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM buecher_titel WHERE id = $1)`, titelID).Scan(&vorhanden)
	return vorhanden, err
}

// ZaehleReservierbare zählt die Exemplare eines Titels, die sich für einen Klassensatz
// reservieren lassen: die im Bestand und die bestellten, noch nicht gelieferten, also
// SQLBestandGesamt und SQLBestandImZulauf zusammen. Eine Lehrkraft reserviert oft, bevor die
// Lieferung da ist; die Liste der Bibliothek zeigt bis dahin, dass nichts im Regal steht.
// Ausgesonderte zählen nicht: Eine Reservierung darüber hinaus ließe sich nie erfüllen.
func (a *ReservierungsAbfragen) ZaehleReservierbare(ctx context.Context, titelID string) (int, error) {
	var anzahl int
	err := a.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM buecher_exemplare e
		WHERE e.titel_id = $1 AND e.ist_ausgesondert = false`,
		titelID).Scan(&anzahl)
	return anzahl, err
}

// LegeAn legt eine Reservierung an; der zweite Wert ist false, wenn dieselbe Anfrage schon
// angelegt war. Einen Titel, den ein anderer Platz inzwischen gelöscht hat, meldet der
// Fremdschlüssel als ErrTitelNichtGefunden.
func (a *ReservierungsAbfragen) LegeAn(ctx context.Context, titelID, klasse string, anzahl int, notiz *string, angefordertVon string, idempotenzSchluessel *string) (string, bool, error) {
	// Schutz vor dem Doppelklick: Mit demselben idempotenz_schluessel läuft das zweite INSERT
	// auf den partiellen Unique-Index, DO NOTHING liefert keine Zeile, und zurück geht die
	// schon angelegte Reservierung (keine zweite Mail). Ohne Schlüssel (NULL) kollidiert
	// nichts.
	var id string
	err := a.db.QueryRow(ctx, `
		INSERT INTO klassensatz_reservierungen
			(titel_id, klasse, anzahl, notiz, angefordert_von, idempotenz_schluessel)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (idempotenz_schluessel) WHERE idempotenz_schluessel IS NOT NULL DO NOTHING
		RETURNING id
	`, titelID, klasse, anzahl, notiz, angefordertVon, idempotenzSchluessel).Scan(&id)
	if err == nil {
		return id, true, nil
	}
	if errors.Is(err, pgx.ErrNoRows) && idempotenzSchluessel != nil {
		// Dieselbe Anfrage lief schon durch: die ID der bestehenden Reservierung liefern.
		errBestehend := a.db.QueryRow(ctx,
			`SELECT id FROM klassensatz_reservierungen WHERE idempotenz_schluessel = $1`,
			*idempotenzSchluessel).Scan(&id)
		return id, false, errBestehend
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" && pgErr.ConstraintName == "klassensatz_reservierungen_titel_id_fkey" {
		return "", false, ErrTitelNichtGefunden
	}
	return "", false, err
}

// LadeAlle liefert die Reservierungen aus den Bereichen des Kontos kontoID: die offenen in der
// Reihenfolge der Warteschlange (die älteste zuerst), dahinter die erledigten, die zuletzt
// bereitgestellte zuerst; alte ohne Zeitpunkt des Bereitstellens stehen am Ende.
func (a *ReservierungsAbfragen) LadeAlle(ctx context.Context, kontoID string) ([]Reservierung, error) {
	// Verfuegbar zählt wie der Katalog: ausleihbar, nicht ausgesondert, keine offene Ausleihe.
	//
	// Die Zählung steht als LATERAL-Join und nicht in der SELECT-Liste: So kann Postgres sie je
	// Titel zwischenspeichern (Memoize), und mehrere Reservierungen desselben Titels zählen
	// einmal. Gemessen an 2.000 Reservierungen über 252 Titel: 17 ms statt 98 ms, 252 statt
	// 2.000 Zählungen.
	rows, err := a.db.Query(ctx, `
		SELECT r.id, r.titel_id, t.titel, coalesce(t.isbn,''), coalesce(t.cover_url,''),
		       r.klasse, r.anzahl, r.notiz, r.erledigt, r.erstellt_am,
		       CASE WHEN b.id IS NULL THEN NULL
		            ELSE btrim(b.vorname || ' ' || b.nachname) END AS angefordert_von,
		       v.verfuegbar,
		       r.erledigt_notiz, r.erledigt_am
		FROM klassensatz_reservierungen r
		JOIN buecher_titel t ON r.titel_id = t.id
		LEFT JOIN benutzer b ON r.angefordert_von = b.id
		CROSS JOIN LATERAL (
		       SELECT COUNT(*) AS verfuegbar FROM buecher_exemplare e
		       WHERE e.titel_id = r.titel_id
		         AND e.ist_ausleihbar = true AND e.ist_ausgesondert = false
		         AND NOT EXISTS (SELECT 1 FROM ausleihen a
		                         WHERE a.exemplar_id = e.id AND a.rueckgabe_am IS NULL)
		         AND `+sqlExemplarNichtImAbholfach+`
		) v
		WHERE `+sqlKontoSiehtTitel("t", "$1")+`
		ORDER BY r.erledigt ASC,
		         CASE WHEN r.erledigt THEN r.erledigt_am END DESC NULLS LAST,
		         CASE WHEN r.erledigt THEN r.erstellt_am END DESC,
		         CASE WHEN NOT r.erledigt THEN r.erstellt_am END ASC
	`, kontoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reservierungen []Reservierung
	for rows.Next() {
		var r Reservierung
		var t time.Time
		var erledigtAm *time.Time // NULL bei alten Reservierungen ohne Zeitpunkt
		if err := rows.Scan(
			&r.ID, &r.TitelID, &r.TitelName, &r.ISBN, &r.CoverURL,
			&r.Klasse, &r.Anzahl, &r.Notiz, &r.Erledigt, &t, &r.AngefordertVon, &r.Verfuegbar,
			&r.ErledigtNotiz, &erledigtAm,
		); err != nil {
			return nil, zeileUnlesbar(err)
		}
		r.ErstelltAm = t.In(schulzeit.Zone()).Format(datumsformat)
		if erledigtAm != nil {
			r.ErledigtAm = erledigtAm.In(schulzeit.Zone()).Format(datumsformat)
		}
		reservierungen = append(reservierungen, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return reservierungen, nil
}

// LadeOffene liefert die offenen Reservierungen in der Reihenfolge der Warteschlange (die
// älteste zuerst), wie die Lehrkräfte sie im Portal sehen.
func (a *ReservierungsAbfragen) LadeOffene(ctx context.Context) ([]OffeneReservierung, error) {
	// Mit LEFT JOIN: Ein gelöschter Titel nimmt seine Reservierung nicht aus der Warteschlange
	// der anderen; dort steht dann ein leerer Name.
	rows, err := a.db.Query(ctx, `
		SELECT k.titel_id, COALESCE(t.titel, ''), k.klasse, k.anzahl, k.erstellt_am
		FROM klassensatz_reservierungen k
		LEFT JOIN buecher_titel t ON t.id = k.titel_id
		WHERE k.erledigt = false
		ORDER BY k.erstellt_am ASC
	`)
	if err != nil {
		return nil, err
	}
	return sammleOffene(rows)
}

// LadeVorgaenger liefert die offenen Reservierungen desselben Titels, die in der Warteschlange
// vor der Reservierung id stehen, die älteste zuerst. Die Warteschlange im Portal kann älter
// sein als die Anfrage; so erfährt die Lehrkraft beim Anlegen trotzdem, hinter wem sie steht.
func (a *ReservierungsAbfragen) LadeVorgaenger(ctx context.Context, id string) ([]OffeneReservierung, error) {
	rows, err := a.db.Query(ctx, `
		SELECT k.titel_id, COALESCE(t.titel, ''), k.klasse, k.anzahl, k.erstellt_am
		FROM klassensatz_reservierungen r
		JOIN klassensatz_reservierungen k ON k.titel_id = r.titel_id
		LEFT JOIN buecher_titel t ON t.id = k.titel_id
		WHERE r.id = $1 AND k.erledigt = false AND k.erstellt_am < r.erstellt_am
		ORDER BY k.erstellt_am ASC
	`, id)
	if err != nil {
		return nil, err
	}
	return sammleOffene(rows)
}

// sammleOffene liest die Zeilen der Warteschlange; eine leere ist eine leere Liste, nicht null.
func sammleOffene(rows pgx.Rows) ([]OffeneReservierung, error) {
	defer rows.Close()
	offene := []OffeneReservierung{}
	for rows.Next() {
		var o OffeneReservierung
		var t time.Time
		if err := rows.Scan(&o.TitelID, &o.Titel, &o.Klasse, &o.Anzahl, &t); err != nil {
			return nil, err
		}
		o.ErstelltAm = t.In(schulzeit.Zone()).Format(datumsformat)
		offene = append(offene, o)
	}
	return offene, rows.Err()
}

// EigeneReservierung ist die Sicht einer Lehrkraft im Portal auf ihre Reservierungen: offene
// und kürzlich abgeschlossene, mit der Antwort der Bibliothek. So bleibt die Antwort sichtbar,
// wenn die Mail scheitert.
type EigeneReservierung struct {
	ID            string `json:"id"`
	TitelID       string `json:"titel_id"`
	Titel         string `json:"titel"`
	ISBN          string `json:"isbn,omitempty"`
	CoverURL      string `json:"cover_url,omitempty"`
	Klasse        string `json:"klasse"`
	Anzahl        int    `json:"anzahl"`
	Notiz         string `json:"notiz,omitempty"`
	Erledigt      bool   `json:"erledigt"`
	ErledigtNotiz string `json:"erledigt_notiz,omitempty"`
	ErledigtAm    string `json:"erledigt_am,omitempty"` // leer bei alten Reservierungen ohne Zeitpunkt
	ErstelltAm    string `json:"erstellt_am"`
}

// LadeEigene liefert die eigenen offenen Reservierungen und die in den letzten 60 Tagen
// abgeschlossenen; das Portal ist kein Archiv. Alte Reservierungen ohne erledigt_am bleiben
// draußen. Offene zuerst, dann die neuesten, höchstens 50.
func (a *ReservierungsAbfragen) LadeEigene(ctx context.Context, benutzerID string) ([]EigeneReservierung, error) {
	rows, err := a.db.Query(ctx, `
		SELECT k.id, k.titel_id, COALESCE(t.titel, ''), COALESCE(t.isbn, ''), COALESCE(t.cover_url, ''),
		       k.klasse, k.anzahl, COALESCE(k.notiz, ''), k.erledigt, k.erledigt_notiz, k.erledigt_am, k.erstellt_am
		FROM klassensatz_reservierungen k
		LEFT JOIN buecher_titel t ON t.id = k.titel_id
		WHERE k.angefordert_von = $1
		  AND (k.erledigt = false OR k.erledigt_am > NOW() - INTERVAL '60 days')
		ORDER BY k.erledigt ASC, k.erstellt_am DESC
		LIMIT 50`, benutzerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	meine := []EigeneReservierung{}
	for rows.Next() {
		var m EigeneReservierung
		var erstellt time.Time
		var erledigtAm *time.Time
		if err := rows.Scan(&m.ID, &m.TitelID, &m.Titel, &m.ISBN, &m.CoverURL,
			&m.Klasse, &m.Anzahl, &m.Notiz, &m.Erledigt, &m.ErledigtNotiz, &erledigtAm, &erstellt); err != nil {
			return nil, err
		}
		m.ErstelltAm = erstellt.In(schulzeit.Zone()).Format(datumsformat)
		if erledigtAm != nil {
			m.ErledigtAm = erledigtAm.In(schulzeit.Zone()).Format(datumsformat)
		}
		meine = append(meine, m)
	}
	return meine, rows.Err()
}

// ZaehleOffene zählt die offenen Reservierungen aus den Bereichen des Kontos kontoID.
func (a *ReservierungsAbfragen) ZaehleOffene(ctx context.Context, kontoID string) (int, error) {
	var anzahl int
	err := a.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM klassensatz_reservierungen r
		JOIN buecher_titel t ON t.id = r.titel_id
		WHERE r.erledigt = false AND `+sqlKontoSiehtTitel("t", "$1"), kontoID).Scan(&anzahl)
	return anzahl, err
}

// ErledigteReservierung sind die Angaben für die Mail an die Lehrkraft nach dem Abschluss.
type ErledigteReservierung struct {
	TitelName      string
	Klasse         string
	Anzahl         int
	Notiz          string  // was die Lehrkraft beim Reservieren schrieb ('' wenn nichts)
	ErledigtNotiz  string  // Antwort der Bibliothek beim Abschließen ('' wenn nichts)
	AnfragendeMail *string // nil: ohne Konto angefragt oder Konto gelöscht
}

// Erledige schließt eine offene Reservierung ab und liefert die Angaben für die Mail an die
// Lehrkraft; notiz ist die Antwort der Bibliothek, kontoID das Konto, das abschließt. nil ohne
// Fehler heißt, sie war nicht mehr offen; ErrNichtZustaendig, sie liegt außerhalb seiner
// Bereiche und bleibt offen.
func (a *ReservierungsAbfragen) Erledige(ctx context.Context, id, notiz, kontoID string) (*ErledigteReservierung, error) {
	// Die Bedingung erledigt = false: Ein zweiter Klick schließt nicht doppelt ab und löst
	// keine zweite Mail aus.
	row := a.db.QueryRow(ctx, `
		WITH abgeschlossen AS (
			UPDATE klassensatz_reservierungen r
			SET erledigt = true, erledigt_notiz = $2, erledigt_am = CURRENT_TIMESTAMP
			FROM buecher_titel t
			WHERE r.id = $1 AND r.erledigt = false AND t.id = r.titel_id
			  AND `+sqlKontoSiehtTitel("t", "$3")+`
			RETURNING r.titel_id, r.klasse, r.anzahl, r.notiz, r.erledigt_notiz, r.angefordert_von
		)
		SELECT t.titel, a.klasse, a.anzahl, COALESCE(a.notiz, ''), a.erledigt_notiz, b.email
		FROM abgeschlossen a
		JOIN buecher_titel t ON t.id = a.titel_id
		LEFT JOIN benutzer b ON b.id = a.angefordert_von
	`, id, notiz, kontoID)

	var e ErledigteReservierung
	if err := row.Scan(&e.TitelName, &e.Klasse, &e.Anzahl, &e.Notiz, &e.ErledigtNotiz, &e.AnfragendeMail); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, a.pruefeZustaendig(ctx, id, kontoID)
		}
		return nil, err
	}
	return &e, nil
}

// pruefeZustaendig sagt, warum Erledige nichts abschloss: ErrNichtZustaendig, wenn die
// Reservierung offen ist und außerhalb der Bereiche des Kontos liegt, sonst nil.
func (a *ReservierungsAbfragen) pruefeZustaendig(ctx context.Context, id, kontoID string) error {
	var ausserhalb bool
	err := a.db.QueryRow(ctx, `
		SELECT true FROM klassensatz_reservierungen r
		JOIN buecher_titel t ON t.id = r.titel_id
		WHERE r.id = $1 AND r.erledigt = false AND NOT `+sqlKontoSiehtTitel("t", "$2"),
		id, kontoID).Scan(&ausserhalb)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return ErrNichtZustaendig
}
