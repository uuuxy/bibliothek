package katalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"

	"github.com/jackc/pgx/v5"
)

// Steht statt der ISBN ein Strich oder ein Wort in der Spalte, ist das Buch nicht drin, und die
// Meldung zählt es. Sonst stünde „-“ als Titel ohne Exemplar im Katalog, und alle Bücher mit
// „keine“ fielen zu einem Titel zusammen. Eine ganz leere Zeile zählt nicht.
func TestListenimport_ZeileOhneISBNZaehltAlsGescheitert(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}, Katalogdienste: offlineMetadatenClient()}

	liste := "isbn,titel,bestand\n9783551551672,Mit ISBN,2\n-,Strich,1\nkeine,Atlas,30\nkeine,Duden,10\n–,Chronik,1\n,Leer,3\n , ,\n"
	rec := httptest.NewRecorder()
	tueren.ExcelImport()(rec, listenAnfrage(t, liste, ""))
	var antwort struct{ Message string }
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Antwort lesen: %v", err)
	}
	if rec.Code != http.StatusOK || antwort.Message != "1 Titel importiert, 5 fehlgeschlagen" {
		t.Errorf("Listenimport: %d %q, erwartet 200 und 5 fehlgeschlagen", rec.Code, antwort.Message)
	}

	zeilen, err := pool.Query(ctx, `
		SELECT t.titel || ': ' || count(e.id) FROM buecher_titel t LEFT JOIN buecher_exemplare e ON e.titel_id = t.id
		WHERE t.titel = ANY($1) GROUP BY t.id ORDER BY 1`, []string{"Mit ISBN", "Strich", "Atlas", "Duden", "Chronik", "Leer"})
	if err != nil {
		t.Fatalf("Titel lesen: %v", err)
	}
	got, err := pgx.CollectRows(zeilen, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("Titel lesen: %v", err)
	}
	if want := []string{"Mit ISBN: 2"}; !slices.Equal(got, want) {
		t.Errorf("Titel mit ihren Exemplaren: %q, erwartet %q", got, want)
	}
}
