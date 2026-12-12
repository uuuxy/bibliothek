package katalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// klassensatzTitel liest, welche Titel einer Klasse zugeordnet sind.
func klassensatzTitel(t *testing.T, pool *pgxpool.Pool, klasse string) []string {
	t.Helper()
	var titel []string
	if err := pool.QueryRow(context.Background(), `SELECT coalesce(array_agg(t.titel ORDER BY t.titel), '{}')
		FROM class_books c JOIN buecher_titel t ON t.id = c.book_id WHERE c.class_name = $1`, klasse).Scan(&titel); err != nil {
		t.Fatalf("Klassensatz lesen: %v", err)
	}
	return titel
}

// Löscht ein anderer Platz einen Titel, während er im Dialog des Klassensatzes angehakt ist, nennt
// jede der beiden Türen das, und der Satz der Klasse bleibt, wie er war. Dieselbe Klasse in zwei
// Schreibweisen und ein doppelt genannter Titel sind dagegen ein Eintrag.
func TestKlassensaetze_GeloeschterTitelUndDoppelteAngabe(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	mathe, deutsch := testdaten.LegeTitelAn(t, pool, "Mathe 7"), testdaten.LegeTitelAn(t, pool, "Deutsch 7")
	const geloescht = "00000000-0000-4000-8000-000000000000"

	for _, f := range []struct {
		name     string
		tuer     http.HandlerFunc
		nachNeu  []string // Satz der 07A nach einer Zuordnung von „Deutsch 7“
		mitAltem bool
	}{
		{"zuordnen", tueren.KlassensaetzeZuordnen(), []string{"Deutsch 7", "Mathe 7"}, false},
		{"neu setzen", tueren.KlassensaetzeAendern(), []string{"Deutsch 7"}, true},
	} {
		t.Run(f.name, func(t *testing.T) {
			if _, err := pool.Exec(ctx, `DELETE FROM class_books`); err != nil {
				t.Fatal(err)
			}
			if _, err := pool.Exec(ctx, `INSERT INTO class_books (class_name, book_id) VALUES ('07A', $1)`, mathe); err != nil {
				t.Fatal(err)
			}
			rufe := func(klassen, ids []string) *httptest.ResponseRecorder {
				angaben := map[string]any{"classNames": klassen, "bookIds": ids}
				if f.mitAltem {
					angaben["oldClassName"] = "07A"
				}
				rumpf, err := json.Marshal(angaben)
				if err != nil {
					t.Fatal(err)
				}
				rec := httptest.NewRecorder()
				f.tuer(rec, httptest.NewRequest(http.MethodPost, "/api/admin/class-books", strings.NewReader(string(rumpf))))
				return rec
			}

			rec := rufe([]string{"07A"}, []string{deutsch, geloescht})
			if rec.Code != http.StatusNotFound {
				t.Errorf("gelöschter Titel: Status %d, erwartet 404: %s", rec.Code, rec.Body.String())
			} else if ist, soll := tuertest.Fehlermeldung(t, rec), "Ein gewählter Titel steht nicht mehr im Katalog, geändert wurde nichts. Bitte die Seite neu laden."; ist != soll {
				t.Errorf("Meldung %q, erwartet %q", ist, soll)
			}
			if diff := cmp.Diff([]string{"Mathe 7"}, klassensatzTitel(t, pool, "07A")); diff != "" {
				t.Errorf("Satz nach der Ablehnung (-soll +ist):\n%s", diff)
			}

			if rec := rufe([]string{"7a", "7A"}, []string{deutsch, deutsch}); rec.Code != http.StatusOK {
				t.Errorf("doppelte Angabe: Status %d, erwartet 200: %s", rec.Code, rec.Body.String())
			}
			if diff := cmp.Diff(f.nachNeu, klassensatzTitel(t, pool, "07A")); diff != "" {
				t.Errorf("Satz nach der doppelten Angabe (-soll +ist):\n%s", diff)
			}
		})
	}
}
