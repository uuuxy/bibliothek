package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Die Liste der Schlagwort-Pflege: was die Pflegeseite und die Wortsuche im Zusammenführen-Dialog
// lesen. Was sich an den Wörtern ändert, steht in schlagworte_pflege.go.

// schlagwortPflegeTrefferMax kappt die Zeilen einer Antwort; die Antwort sagt, wie viele zur
// Suche passen. Gesucht wird am Server über alle Wörter: die bisherige Bibliothekssoftware bringt über zehntausend
// verschiedene mit, und eine Liste, die nur die ersten Tausend ausliefert und im Browser
// durchsucht, zeigte die meisten davon nie. Dasselbe Muster wie die Serversuche der
// Leserdatei (schuelerSuche.svelte.js).
const schlagwortPflegeTrefferMax = 200

// SchlagwortPflegeZeile ist eine Zeile der Pflegeseite.
type SchlagwortPflegeZeile struct {
	ID   string `json:"id"`
	Wort string `json:"wort"`
	// Titel: wie viele Titel das Wort tragen. Ein Verweis trägt nie welche.
	Titel int `json:"titel"`
	// VerweisAuf: das Ziel, wenn das Wort ein Verweis ist; sonst leer.
	VerweisAufID string `json:"verweis_auf_id,omitempty"`
	VerweisAuf   string `json:"verweis_auf,omitempty"`
	// Verweise: die Wörter, die auf dieses zeigen, alphabetisch; nie nil.
	Verweise  []string `json:"verweise"`
	IstFilter bool     `json:"ist_filter"`
}

// SchlagwortPflegeListe ist die Antwort der Pflegeseite: die passenden Zeilen in der gewählten
// Ordnung, höchstens schlagwortPflegeTrefferMax, und die Zahlen dazu. Gesamt zählt jede Zeile der
// Tabelle, Verweise die Zeilen, die Verweise sind (die Wörter sind die Differenz), Filter die
// als Filter markierten Wörter — alle drei über die ganze Tabelle, unabhängig von der Suche.
// Treffer zählt, was zur Suche passt; liegt es über den gelieferten Zeilen, sagt die Seite das.
type SchlagwortPflegeListe struct {
	Zeilen   []SchlagwortPflegeZeile `json:"zeilen"`
	Gesamt   int                     `json:"gesamt"`
	Verweise int                     `json:"verweise"`
	Filter   int                     `json:"filter"`
	Treffer  int                     `json:"treffer"`
}

// sqlPflegeSuchePasst ist die Bedingung der Pflegesuche ($1 = Suchtext, leer = alle): Das
// Wort oder ein Verweis darauf enthält den Text, ohne Rücksicht auf Groß- und
// Kleinschreibung. Verglichen wird über lower() wie im eindeutigen
// Index der Wörter, nicht über LIKE; so braucht der Suchtext keine maskierten Joker.
const sqlPflegeSuchePasst = `($1 = ''
	OR strpos(lower(s.wort), lower($1)) > 0
	OR EXISTS (SELECT 1 FROM schlagworte v
	           WHERE v.verweis_auf = s.id AND strpos(lower(v.wort), lower($1)) > 0))`

// schlagwortPflegeSpalten sind die Spalten, nach denen die Pflegeseite ordnet. Am Server, weil die
// Liste gekappt ist. Aufsteigend stehen bei „filter“ die Filter zuerst, wie bei einem Status.
var schlagwortPflegeSpalten = []sortierSpalte{
	{"wort", "lower(s.wort) COLLATE deutsch"},
	{"titel", "titel"},
	{"filter", "NOT s.ist_filter"},
}

// SchlagwortPflegeSortierspalten sind die Spalten, die die Tür der Pflegeseite annimmt, als neue
// Liste je Aufruf: So hält das Paket keinen Wert, den ein Rufer ändern könnte.
func SchlagwortPflegeSortierspalten() []string { return spaltenNamen(schlagwortPflegeSpalten) }

// sqlSchlagwortFolge ist die Vorgabe der Pflegeseite: das Alphabet.
const sqlSchlagwortFolge = "lower(s.wort) COLLATE deutsch, s.id"

// LadeSchlagworteZurPflege liefert die Schlagworte, die zur Suche passen (leer = alle), mit
// Titelzahl, Verweisziel und den Verweisen darauf, alphabetisch oder nach der gewählten Spalte
// und höchstens schlagwortPflegeTrefferMax Zeilen, dazu die Zahlen der ganzen Tabelle.
func LadeSchlagworteZurPflege(ctx context.Context, q Datenbank, suche string, sortierung Sortierung) (SchlagwortPflegeListe, error) {
	liste := SchlagwortPflegeListe{Zeilen: []SchlagwortPflegeZeile{}}
	suche = schlagwortNormalform(suche)
	if err := q.QueryRow(ctx, `
		SELECT count(*)::int, count(verweis_auf)::int, count(*) FILTER (WHERE ist_filter)::int,
		       count(*) FILTER (WHERE `+sqlPflegeSuchePasst+`)::int
		FROM schlagworte s`, suche).
		Scan(&liste.Gesamt, &liste.Verweise, &liste.Filter, &liste.Treffer); err != nil {
		return liste, fmt.Errorf("schlagworte zählen: %w", err)
	}
	rows, err := q.Query(ctx, `
		SELECT s.id::text, s.wort,
		       (SELECT count(*)::int FROM titel_schlagworte ts WHERE ts.schlagwort_id = s.id) AS titel,
		       coalesce(z.id::text, ''), coalesce(z.wort, ''),
		       coalesce((SELECT array_agg(v.wort ORDER BY lower(v.wort) COLLATE deutsch)
		                 FROM schlagworte v WHERE v.verweis_auf = s.id), '{}'),
		       s.ist_filter
		FROM schlagworte s
		LEFT JOIN schlagworte z ON z.id = s.verweis_auf
		WHERE `+sqlPflegeSuchePasst+`
		ORDER BY `+sqlOrdnung(sortierung, schlagwortPflegeSpalten, sqlSchlagwortFolge)+`
		LIMIT $2`, suche, schlagwortPflegeTrefferMax)
	if err != nil {
		return liste, fmt.Errorf("schlagworte zur pflege lesen: %w", err)
	}
	zeilen, err := pgx.CollectRows(rows, pgx.RowToStructByPos[SchlagwortPflegeZeile])
	if err != nil {
		return liste, fmt.Errorf("schlagworte zur pflege lesen: %w", err)
	}
	liste.Zeilen = zeilen
	return liste, nil
}
