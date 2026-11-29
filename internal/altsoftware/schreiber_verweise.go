package altsoftware

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// Die Verweise der Schlagworte („Tierfantasy, siehe Fantasy“). Verweise_Schlagworte führt das Wort,
// Verweis_Zu_Schlagworte ordnet es einem Schlagwort zu, manches mehreren.

// Verweis ist ein Wort, das auf Schlagworte zeigt.
type Verweis struct {
	Wort  string
	Ziele []string // Wörter, in der Reihenfolge der Erfassung
}

// leseVerweise liest die beiden Tabellen; woerter sind die Schlagworte nach Nummer.
func leseVerweise(woerter map[string]string, verweise, zuordnungen io.Reader) ([]Verweis, error) {
	zeilen, err := leseTabelle(verweise)
	if err != nil {
		return nil, err
	}
	zu, err := leseTabelle(zuordnungen)
	if err != nil {
		return nil, err
	}
	if err := spaltenDa(zu, "Verweis", "Wort"); err != nil {
		return nil, err
	}
	ziele := map[string][]string{}
	for _, z := range zu {
		if wort := woerter[strings.TrimSpace(z["Wort"])]; wort != "" {
			nummer := strings.TrimSpace(z["Verweis"])
			ziele[nummer] = append(ziele[nummer], wort)
		}
	}
	liste := make([]Verweis, 0, len(zeilen))
	for _, z := range zeilen {
		if wort := strings.Join(strings.Fields(z["Verweis"]), " "); wort != "" {
			liste = append(liste, Verweis{Wort: wort, Ziele: ziele[strings.TrimSpace(z["Buchungsnummer"])]})
		}
	}
	return liste, nil
}

// schreibeVerweise legt die Verweise an. Das Programm führt je Verweis ein Ziel, und ein Verweis trägt
// selbst keine Titel: Von mehreren Zielen gilt das zuerst erfasste, und ein Wort, das selbst an Titeln
// steht, bleibt Schlagwort. Was dabei wegfällt, steht in den Altdaten.
func (s *schreiber) schreibeVerweise(ctx context.Context, verweise []Verweis, b *SchlagwortBericht) error {
	woerter, err := s.ladeSchlagworte(ctx)
	if err != nil {
		return err
	}
	for _, v := range verweise {
		_, istWort := woerter[schlagwortSchluessel(v.Wort)]
		ziel := ""
		for _, z := range v.Ziele {
			if ziel = woerter[schlagwortSchluessel(z)]; ziel != "" {
				break
			}
		}
		if istWort || ziel == "" {
			b.VerweiseOffen++
			continue
		}
		_, err := repository.SetzeSchlagwortVerweis(ctx, s.db, v.Wort, ziel)
		if errors.Is(err, repository.ErrSchlagwortRegel) || errors.Is(err, repository.ErrSchlagwortUngueltig) {
			b.VerweiseOffen++
			continue
		}
		if err != nil {
			return fmt.Errorf("bei den Verweisen: %w", err)
		}
		b.Verweise++
	}
	return nil
}

// ladeSchlagworte liest die Wörter, die an Titeln stehen, als Schlüssel → Kennung.
func (s *schreiber) ladeSchlagworte(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.Query(ctx, `SELECT wort, id::text FROM schlagworte WHERE verweis_auf IS NULL`)
	if err != nil {
		return nil, fmt.Errorf("konnte die Schlagworte nicht lesen: %w", err)
	}
	zeilen, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct{ Wort, ID string }])
	if err != nil {
		return nil, fmt.Errorf("konnte die Schlagworte nicht lesen: %w", err)
	}
	woerter := make(map[string]string, len(zeilen))
	for _, z := range zeilen {
		woerter[schlagwortSchluessel(z.Wort)] = z.ID
	}
	return woerter, nil
}

// schlagwortSchluessel ist die Form, in der zwei Schreibweisen dasselbe Wort sind.
func schlagwortSchluessel(wort string) string {
	return strings.ToLower(strings.Join(strings.Fields(wort), " "))
}
