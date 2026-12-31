package repository

import (
	"context"
	"errors"
	"slices"
	"time"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
)

// Anliegen ist ein Wunsch oder eine Meldung einer Lehrkraft: „Ich möchte in der 8G3 den
// Markl 2" oder „die 8G3 hat die falschen Bücher". Beide Fälle stehen in einer Liste, die die
// LMF abarbeitet; beim Abhaken geht eine Mail an die Lehrkraft. In derselben Liste steht ein
// gesuchtes Buch (Art „gesucht“, ladeGesuchteAlsMeldungen); es wird nicht abgehakt, sondern
// verschwindet mit dem Ende der Ausleihe.
type Anliegen struct {
	ID        string `json:"id"`
	Art       string `json:"art"` // 'wunsch' | 'meldung' | 'gesucht'
	TitelText string `json:"titel_text"`
	// TitelID, ISBN und CoverURL gehören zum Buch, an dem gemeldet wurde. Leer ohne Buch, und
	// sobald es den Titel nicht mehr gibt; TitelText ist die Abschrift und bleibt.
	TitelID    string     `json:"titel_id,omitempty"`
	ISBN       string     `json:"isbn,omitempty"`
	CoverURL   string     `json:"cover_url,omitempty"`
	Klasse     string     `json:"klasse"`
	Kommentar  string     `json:"kommentar,omitempty"`
	ErstelltAm time.Time  `json:"erstellt_am"`
	ErledigtAm *time.Time `json:"erledigt_am,omitempty"`
	// ErledigtNotiz ist die Zeile der LMF beim Abhaken („bestellt", „getauscht am 3.9."); sie
	// steht auch in der Mail an die Lehrkraft.
	ErledigtNotiz string `json:"erledigt_notiz,omitempty"`
	// Von ist Vorname und Nachname der Lehrkraft und leer, wenn das Konto gelöscht ist.
	Von string `json:"von,omitempty"`
	// Nur bei einem gesuchten Buch: der Leser der Ausleihe mit Kennung, Name und Art (schueler,
	// lehrkraft …), Nummer und Kennung des Exemplars. Die Kennung braucht „Nicht gefunden“ für den
	// Vorschlag des Ersatzbetrags.
	LeserID    string `json:"leser_id,omitempty"`
	LeserName  string `json:"leser_name,omitempty"`
	LeserArt   string `json:"leser_art,omitempty"`
	BarcodeID  string `json:"barcode_id,omitempty"`
	ExemplarID string `json:"exemplar_id,omitempty"`
}

// AnliegenErledigt trägt, was die Mail nach dem Abhaken braucht.
type AnliegenErledigt struct {
	Art            string
	TitelText      string
	Klasse         string
	ErledigtNotiz  string
	AnfragendeMail *string
}

// AnliegenAbfragen liest und schreibt die Wünsche und Meldungen der Lehrkräfte.
type AnliegenAbfragen struct {
	pool db.Pool
}

// NewAnliegenAbfragen liefert die Abfragen der Anliegen am übergebenen Pool.
func NewAnliegenAbfragen(pool db.Pool) *AnliegenAbfragen {
	return &AnliegenAbfragen{pool: pool}
}

// NeuesAnliegen sind die Felder eines neu angelegten Anliegens. Sie stehen in einer Struktur
// und nicht als Zeichenketten in Reihe: Wer dort Klasse und Kommentar vertauscht, bekommt
// keinen Fehler des Compilers, nur eine falsch einsortierte Meldung in der Liste der LMF.
//
// Die Spalte isbn der Tabelle schreibt niemand; die ISBN gehört dem Titel.
type NeuesAnliegen struct {
	Art            string
	TitelText      string
	TitelID        string // leer: zu keinem Buch des Katalogs
	Klasse         string
	Kommentar      string
	AngefordertVon string // ID des Kontos der Lehrkraft
}

// LegeAn legt ein Anliegen an und liefert seine ID.
func (a *AnliegenAbfragen) LegeAn(ctx context.Context, neu NeuesAnliegen) (string, error) {
	// Gibt es den Titel nicht mehr (gelöscht, zusammengeführt), bleibt die Meldung mit ihrem
	// Text; sie darf daran nicht scheitern. FOR KEY SHARE wartet auf eine laufende Löschung:
	// Ohne die Sperre sähe die Unterabfrage den Titel noch, und der Fremdschlüssel lehnte ab.
	var id string
	err := a.pool.QueryRow(ctx, `
		INSERT INTO lehrer_anliegen (art, titel_text, titel_id, klasse, kommentar, angefordert_von)
		VALUES ($1, $2, (SELECT id FROM buecher_titel WHERE id = NULLIF($3, '')::uuid FOR KEY SHARE), $4, $5, $6)
		RETURNING id`,
		neu.Art, neu.TitelText, neu.TitelID, neu.Klasse, neu.Kommentar, neu.AngefordertVon).Scan(&id)
	return id, err
}

// LadeOffene liefert die offenen Anliegen aus den Bereichen des Kontos kontoID für die Liste der
// Bibliothek, das älteste zuerst: Wer zuerst fragt, ist zuerst an der Reihe. mitGesuchten nimmt
// die gesuchten Bücher dazu, an der Stelle ihrer Meldung.
func (a *AnliegenAbfragen) LadeOffene(ctx context.Context, kontoID string, mitGesuchten bool) ([]Anliegen, error) {
	offene, err := a.lade(ctx, `
		SELECT a.id, a.art, a.titel_text,
		       COALESCE(a.titel_id::text, ''), COALESCE(t.isbn, ''), COALESCE(t.cover_url, ''),
		       a.klasse, a.kommentar, a.erstellt_am, a.erledigt_am, a.erledigt_notiz,
		       COALESCE(btrim(b.vorname || ' ' || b.nachname), '')
		FROM lehrer_anliegen a
		LEFT JOIN buecher_titel t ON t.id = a.titel_id
		LEFT JOIN benutzer b ON a.angefordert_von = b.id
		WHERE a.erledigt_am IS NULL AND `+sqlKontoSiehtTitel("t", "$1")+`
		ORDER BY a.erstellt_am ASC`, kontoID)
	if err != nil || !mitGesuchten {
		return offene, err
	}
	gesuchte, err := ladeGesuchteAlsMeldungen(ctx, a.pool, kontoID)
	if err != nil {
		return nil, err
	}
	alle := append(offene, gesuchte...)
	slices.SortStableFunc(alle, func(x, y Anliegen) int { return x.ErstelltAm.Compare(y.ErstelltAm) })
	return alle, nil
}

// ZaehleOffene zählt die offenen Anliegen aus den Bereichen des Kontos kontoID für die Zahl am
// Menüpunkt „Anfragen“, mit den gesuchten Büchern, wenn mitGesuchten.
func (a *AnliegenAbfragen) ZaehleOffene(ctx context.Context, kontoID string, mitGesuchten bool) (int, error) {
	var n int
	err := a.pool.QueryRow(ctx, `
		SELECT count(*) FROM lehrer_anliegen a
		LEFT JOIN buecher_titel t ON t.id = a.titel_id
		WHERE a.erledigt_am IS NULL AND `+sqlKontoSiehtTitel("t", "$1"), kontoID).Scan(&n)
	if err != nil || !mitGesuchten {
		return n, err
	}
	gesucht, err := zaehleGesuchte(ctx, a.pool, kontoID)
	return n + gesucht, err
}

// ladeAnzeigeTage liefert, wie viele Tage „Mein Portal“ Erledigtes noch zeigt.
func ladeAnzeigeTage(ctx context.Context, db SpurenDatenbank) (int, error) {
	einstellungen, err := LadeEinstellungen(ctx, db)
	if err != nil {
		return 0, err
	}
	return TageOderVorgabe(einstellungen.AnliegenAnzeigeTage, AnliegenAnzeigeTageVorgabe), nil
}

// sqlErledigtNochZuSehen ist die Bedingung, unter der „Mein Portal“ Erledigtes noch zeigt:
// spalte liegt höchstens so viele Tage zurück, wie der Parameter tage nennt; bei 0 Tagen steht
// es, bis es gelöscht ist. Ohne Zeitpunkt der Erledigung ist sie nie erfüllt.
func sqlErledigtNochZuSehen(spalte, tage string) string {
	return `(` + spalte + ` > NOW() - make_interval(days => ` + tage + `::int)
		       OR (` + tage + `::int = 0 AND ` + spalte + ` IS NOT NULL))`
}

// LadeEigene liefert die offenen Anliegen einer Lehrkraft für das Portal und die erledigten der
// letzten Tage (ladeAnzeigeTage), das neueste zuerst und höchstens 50: Das Portal ist kein Archiv.
func (a *AnliegenAbfragen) LadeEigene(ctx context.Context, benutzerID string) ([]Anliegen, error) {
	tage, err := ladeAnzeigeTage(ctx, a.pool)
	if err != nil {
		return nil, err
	}
	return a.lade(ctx, `
		SELECT a.id, a.art, a.titel_text,
		       COALESCE(a.titel_id::text, ''), COALESCE(t.isbn, ''), COALESCE(t.cover_url, ''),
		       a.klasse, a.kommentar, a.erstellt_am, a.erledigt_am, a.erledigt_notiz, ''
		FROM lehrer_anliegen a
		LEFT JOIN buecher_titel t ON t.id = a.titel_id
		WHERE a.angefordert_von = $1
		  AND (a.erledigt_am IS NULL OR `+sqlErledigtNochZuSehen("a.erledigt_am", "$2")+`)
		ORDER BY a.erstellt_am DESC
		LIMIT 50`, benutzerID, tage)
}

func (a *AnliegenAbfragen) lade(ctx context.Context, query string, args ...any) ([]Anliegen, error) {
	rows, err := a.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	anliegen := []Anliegen{}
	for rows.Next() {
		var eines Anliegen
		if err := rows.Scan(&eines.ID, &eines.Art, &eines.TitelText,
			&eines.TitelID, &eines.ISBN, &eines.CoverURL,
			&eines.Klasse, &eines.Kommentar, &eines.ErstelltAm, &eines.ErledigtAm, &eines.ErledigtNotiz, &eines.Von); err != nil {
			return nil, err
		}
		anliegen = append(anliegen, eines)
	}
	return anliegen, rows.Err()
}

// Erledige hakt ein offenes Anliegen ab und liefert die Angaben für die Mail genau einmal:
// Klicken zwei Arbeitsplätze zugleich, trifft WHERE erledigt_am IS NULL nur den ersten; der
// zweite bekommt nil und verschickt keine zweite Mail. kontoID ist das Konto, das abhakt; ein
// Anliegen außerhalb seiner Bereiche bleibt offen (ErrNichtZustaendig).
func (a *AnliegenAbfragen) Erledige(ctx context.Context, id, notiz, kontoID string) (*AnliegenErledigt, error) {
	var e AnliegenErledigt
	err := a.pool.QueryRow(ctx, `
		WITH erledigt AS (
			UPDATE lehrer_anliegen a
			SET erledigt_am = CURRENT_TIMESTAMP, erledigt_notiz = $2
			FROM (SELECT x.id FROM lehrer_anliegen x
			      LEFT JOIN buecher_titel t ON t.id = x.titel_id
			      WHERE x.id = $1 AND `+sqlKontoSiehtTitel("t", "$3")+`) sichtbar
			WHERE a.id = sichtbar.id AND a.erledigt_am IS NULL
			RETURNING a.art, a.titel_text, a.klasse, a.erledigt_notiz, a.angefordert_von
		)
		SELECT e.art, e.titel_text, e.klasse, e.erledigt_notiz, b.email
		FROM erledigt e
		LEFT JOIN benutzer b ON e.angefordert_von = b.id`,
		id, notiz, kontoID).Scan(&e.Art, &e.TitelText, &e.Klasse, &e.ErledigtNotiz, &e.AnfragendeMail)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, a.pruefeZustaendig(ctx, id, kontoID)
		}
		return nil, err
	}
	return &e, nil
}

// pruefeZustaendig sagt, warum Erledige nichts abhakte: ErrNichtZustaendig, wenn das Anliegen
// offen ist und außerhalb der Bereiche des Kontos liegt, sonst nil.
func (a *AnliegenAbfragen) pruefeZustaendig(ctx context.Context, id, kontoID string) error {
	var ausserhalb bool
	err := a.pool.QueryRow(ctx, `
		SELECT true FROM lehrer_anliegen a
		LEFT JOIN buecher_titel t ON t.id = a.titel_id
		WHERE a.id = $1 AND a.erledigt_am IS NULL AND NOT `+sqlKontoSiehtTitel("t", "$2"),
		id, kontoID).Scan(&ausserhalb)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return ErrNichtZustaendig
}
