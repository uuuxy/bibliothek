package katalog

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"

	"github.com/jackc/pgx/v5"
)

// Die Nachfragen bei den Katalogdiensten laufen nebeneinander und kommen in beliebiger Reihenfolge
// zurück. Geschrieben wird in der Reihenfolge der Liste: So laufen die Nummern der Exemplare und
// damit die Etiketten wie die Zeilen, und von zwei Zeilen zu einem Buch gilt die erste.
func TestListenimport_SchreibtInDerReihenfolgeDerListe(t *testing.T) {
	const erstes, zweites, drittes = "9783551551672", "9780306406157", "9783161484100"
	pool := pgtest.Pool(t)
	ctx := context.Background()
	metadaten := metadatenUeber(&http.Client{Transport: &mockTransportCover{
		roundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
			if strings.Contains(anfrage.URL.String(), erstes) {
				time.Sleep(100 * time.Millisecond)
			}
			return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody, Header: make(http.Header)}, nil
		},
	}})
	tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}, Katalogdienste: metadaten}
	// Das dritte Buch steht schon im Katalog, vor den beiden neuen.
	if _, err := pool.Exec(ctx, `INSERT INTO buecher_titel (titel, autor, isbn) VALUES ('Drittes', 'A', $1)`, drittes); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}

	liste := "isbn,titel,bestand\n" + erstes + ",Erstes,2\n" + zweites + ",Zweites,1\n" + drittes + ",Drittes,1\n"
	rec := httptest.NewRecorder()
	tueren.ExcelImport()(rec, listenAnfrage(t, liste, ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("Listenimport: Status %d: %s", rec.Code, rec.Body.String())
	}

	zeilen, err := pool.Query(ctx, `
		SELECT t.isbn FROM buecher_exemplare e JOIN buecher_titel t ON t.id = e.titel_id
		WHERE t.isbn = ANY($1) ORDER BY substring(e.barcode_id FROM '\d+')::int`, []string{erstes, zweites, drittes})
	if err != nil {
		t.Fatalf("Exemplare lesen: %v", err)
	}
	got, err := pgx.CollectRows(zeilen, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("Exemplare lesen: %v", err)
	}
	if want := []string{erstes, erstes, zweites, drittes}; !slices.Equal(got, want) {
		t.Errorf("Bücher in der Reihenfolge ihrer Nummern: %q, erwartet %q", got, want)
	}
}

// Welche von zwei Zeilen zu einem Buch gilt, hängt nicht davon ab, welche Nachfrage zuerst
// zurückkommt.
func TestVerarbeiteImportZeilen_BehaeltDieReihenfolge(t *testing.T) {
	tueren := &Tueren{Basis: &tuer.Basis{}, Katalogdienste: metadatenUeber(&http.Client{Transport: &mockTransportCover{
		roundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
			if strings.Contains(anfrage.URL.String(), "9783551551672") {
				time.Sleep(100 * time.Millisecond)
			}
			return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody, Header: make(http.Header)}, nil
		},
	}})}
	zeilen := [][]string{{"9783551551672", "Zeile 1"}, {""}, {"9780306406157", "Zeile 3"}, {"9783161484100", "Zeile 4"}}
	spalten := map[string]int{"isbn": 0, "titel": 1, "autor": -1, "fach": -1, "klasse": -1, "bestand": -1}

	eintraege, gescheitert, err := tueren.verarbeiteImportZeilen(context.Background(), zeilen, spalten)
	if err != nil || gescheitert != 0 {
		t.Fatalf("verarbeiteImportZeilen: %d gescheitert, %v", gescheitert, err)
	}
	var got []string
	for _, e := range eintraege {
		got = append(got, e.Titel)
	}
	if want := []string{"Zeile 1", "Zeile 3", "Zeile 4"}; !slices.Equal(got, want) {
		t.Errorf("Titel = %q, erwartet %q", got, want)
	}
}
