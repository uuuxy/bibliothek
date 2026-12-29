package repository

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/pashagolub/pgxmock/v6"
)

func TestTitelAbfragen_LadeTitelListe(t *testing.T) {
	ctx := context.Background()
	zuletztGezaehlt := "2023-01-01"

	t.Run("success", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("pgxmock.NewPool: %v", err)
		}
		defer mock.Close()
		abfragen := NewTitelAbfragen(mock)
		// Unter der Kappung schreibt die Liste keine Zeile der Stufe ERROR: Jede zählt der
		// Fehlerstand, und sein Wächter mailt sie.
		var protokoll bytes.Buffer
		vorher := slog.Default()
		slog.SetDefault(slog.New(slog.NewJSONHandler(&protokoll, nil)))
		t.Cleanup(func() { slog.SetDefault(vorher) })

		mock.ExpectQuery(`SELECT.+FROM buecher_titel bt LEFT JOIN buecher_exemplare e.+`).
			WithArgs("Math", 50000, "algebra").
			WillReturnRows(pgxmock.NewRows([]string{
				"id", "isbn", "title", "author", "signatur", "cover_url", "subject", "track", "ist_lernmittel",
				"verfuegbar", "gesamt", "verliehen", "im_zulauf", "last_counted", "sort_order", "medientyp", "jahrgang_von", "jahrgang_bis",
				"untertitel", "verlag", "erscheinungsjahr", "erweiterte_eigenschaften", "auflage",
				"listenpreis", "mehrjahresband", "reihe", "sprache", "werk_id", "werk_rang",
			}).AddRow(
				"book-1", "123", "Algebra", "Smith", "SIG-1", "url", "Math", "A", false,
				2, 3, 1, 0, &zuletztGezaehlt, 1, "Buch", 5, 6,
				"", "", 2020, map[string]any{}, "4. Aufl. 2023", nil, false, "", "", "werk-1", 2,
			))
		mock.ExpectQuery(`SELECT tsw.titel_id.+FROM schlagworte sw`).
			WithArgs([]string{"book-1"}).
			WillReturnRows(pgxmock.NewRows([]string{"titel_id", "woerter"}))
		mock.ExpectQuery(`SELECT e.titel_id::text, e.standort.+FROM buecher_exemplare e`).
			WithArgs([]string{"book-1"}).
			WillReturnRows(pgxmock.NewRows([]string{"titel_id", "standort", "anzahl"}).
				AddRow("book-1", "Lehrerschrank", 2))
		mock.ExpectQuery(`WITH je_standort AS.+FROM buecher_exemplare e`).
			WithArgs([]string{"book-1"}).
			WillReturnRows(pgxmock.NewRows([]string{"titel_id", "signatur", "gesamt", "verfuegbar", "verliehen", "standorte"}))
		mock.ExpectQuery(`SELECT t.id::text,.+letzte_ausleihe`).
			WithArgs([]string{"book-1"}).
			WillReturnRows(pgxmock.NewRows([]string{"titel_id", "letzte_ausleihe", "aeltester_zugang"}).
				AddRow("book-1", &zuletztGezaehlt, nil))

		eintraege, err := abfragen.LadeTitelListe(ctx, "Math", "algebra", false)
		if err != nil {
			t.Fatalf("abfragen.LadeTitelListe: %v", err)
		}
		if len(eintraege) != 1 {
			t.Errorf("len(eintraege) = %d, erwartet %d", len(eintraege), 1)
		}
		if len(eintraege) > 0 {
			if eintraege[0].ID != "book-1" {
				t.Errorf("eintraege[0].ID = %q, erwartet %q", eintraege[0].ID, "book-1")
			}
			if eintraege[0].Bestand != 3 {
				t.Errorf("eintraege[0].Bestand = %v, erwartet %v", eintraege[0].Bestand, 3)
			}
			// Die Standorte der Exemplare kommen mit der Liste.
			if diff := cmp.Diff([]StandortZahl{{Standort: "Lehrerschrank", Anzahl: 2}}, eintraege[0].Standorte); diff != "" {
				t.Errorf("eintraege[0].Standorte weicht ab (-erwartet +ist):\n%s", diff)
			}
			// Buch und Rang der Auflage stehen am Ende der Zeile.
			if eintraege[0].WerkID != "werk-1" {
				t.Errorf("eintraege[0].WerkID = %q, erwartet %q", eintraege[0].WerkID, "werk-1")
			}
			if eintraege[0].WerkRang != 2 {
				t.Errorf("eintraege[0].WerkRang = %v, erwartet %v", eintraege[0].WerkRang, 2)
			}
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
		if strings.Contains(protokoll.String(), `"level":"ERROR"`) {
			t.Errorf("die Liste unter der Kappung schreibt ERROR ins Log:\n%s", protokoll.String())
		}
	})

	t.Run("db error", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("pgxmock.NewPool: %v", err)
		}
		defer mock.Close()
		abfragen := NewTitelAbfragen(mock)

		mock.ExpectQuery(`SELECT.+FROM buecher_titel bt LEFT JOIN buecher_exemplare e.+`).
			WithArgs("", 50000).
			WillReturnError(fmt.Errorf("db connection failed"))

		eintraege, err := abfragen.LadeTitelListe(ctx, "", "", false)
		if err == nil || !strings.Contains(err.Error(), "bücher konnten nicht geladen werden") {
			t.Errorf("abfragen.LadeTitelListe: Fehler %v, erwartet einen mit %q", err, "bücher konnten nicht geladen werden")
		}
		if eintraege != nil {
			t.Errorf("eintraege = %v, erwartet nil", eintraege)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})
}

func TestTitelAbfragen_LadeTitelMitFremdemCover(t *testing.T) {
	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("pgxmock.NewPool: %v", err)
		}
		defer mock.Close()
		abfragen := NewTitelAbfragen(mock)

		mock.ExpectQuery(`SELECT id, COALESCE\(isbn, ''\) AS isbn, titel AS title, COALESCE\(cover_url, ''\) AS cover_url FROM buecher_titel WHERE cover_url LIKE 'http%' ORDER BY id ASC LIMIT \$1`).
			WithArgs(10).
			WillReturnRows(pgxmock.NewRows([]string{"id", "isbn", "title", "cover_url"}).
				AddRow("book-1", "123", "Title 1", "http://example.com/1.jpg"))

		eintraege, err := abfragen.LadeTitelMitFremdemCover(ctx, 10)
		if err != nil {
			t.Fatalf("abfragen.LadeTitelMitFremdemCover: %v", err)
		}
		if len(eintraege) != 1 {
			t.Errorf("len(eintraege) = %d, erwartet %d", len(eintraege), 1)
		}
		if len(eintraege) > 0 {
			if eintraege[0].ID != "book-1" {
				t.Errorf("eintraege[0].ID = %q, erwartet %q", eintraege[0].ID, "book-1")
			}
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	t.Run("success with default limit", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("pgxmock.NewPool: %v", err)
		}
		defer mock.Close()
		abfragen := NewTitelAbfragen(mock)

		mock.ExpectQuery(`SELECT id, COALESCE\(isbn, ''\) AS isbn, titel AS title, COALESCE\(cover_url, ''\) AS cover_url FROM buecher_titel WHERE cover_url LIKE 'http%' ORDER BY id ASC LIMIT \$1`).
			WithArgs(100).
			WillReturnRows(pgxmock.NewRows([]string{"id", "isbn", "title", "cover_url"}).
				AddRow("book-1", "123", "Title 1", "http://example.com/1.jpg"))

		eintraege, err := abfragen.LadeTitelMitFremdemCover(ctx, 0)
		if err != nil {
			t.Fatalf("abfragen.LadeTitelMitFremdemCover: %v", err)
		}
		if len(eintraege) != 1 {
			t.Errorf("len(eintraege) = %d, erwartet %d", len(eintraege), 1)
		}
		if len(eintraege) > 0 {
			if eintraege[0].ID != "book-1" {
				t.Errorf("eintraege[0].ID = %q, erwartet %q", eintraege[0].ID, "book-1")
			}
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	t.Run("db error", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("pgxmock.NewPool: %v", err)
		}
		defer mock.Close()
		abfragen := NewTitelAbfragen(mock)

		mock.ExpectQuery(`SELECT id, COALESCE\(isbn, ''\) AS isbn, titel AS title, COALESCE\(cover_url, ''\) AS cover_url FROM buecher_titel WHERE cover_url LIKE 'http%' ORDER BY id ASC LIMIT \$1`).
			WithArgs(100).
			WillReturnError(fmt.Errorf("db failure"))

		eintraege, err := abfragen.LadeTitelMitFremdemCover(ctx, -1)
		if err == nil || !strings.Contains(err.Error(), "bücher mit externen covern konnten nicht geladen werden") {
			t.Errorf("abfragen.LadeTitelMitFremdemCover: Fehler %v, erwartet einen mit %q", err, "bücher mit externen covern konnten nicht geladen werden")
		}
		if eintraege != nil {
			t.Errorf("eintraege = %v, erwartet nil", eintraege)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	t.Run("scan error", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("pgxmock.NewPool: %v", err)
		}
		defer mock.Close()
		abfragen := NewTitelAbfragen(mock)

		mock.ExpectQuery(`SELECT id, COALESCE\(isbn, ''\) AS isbn, titel AS title, COALESCE\(cover_url, ''\) AS cover_url FROM buecher_titel WHERE cover_url LIKE 'http%' ORDER BY id ASC LIMIT \$1`).
			WithArgs(10).
			WillReturnRows(pgxmock.NewRows([]string{"id", "isbn", "title"}). // Missing column to trigger scan error
												AddRow("book-1", "123", "Title 1"))

		eintraege, err := abfragen.LadeTitelMitFremdemCover(ctx, 10)
		if err == nil || !strings.Contains(err.Error(), "bücher mit externen covern konnten nicht gelesen werden") {
			t.Errorf("abfragen.LadeTitelMitFremdemCover: Fehler %v, erwartet einen mit %q", err, "bücher mit externen covern konnten nicht gelesen werden")
		}
		if eintraege != nil {
			t.Errorf("eintraege = %v, erwartet nil", eintraege)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	t.Run("iteration error", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("pgxmock.NewPool: %v", err)
		}
		defer mock.Close()
		abfragen := NewTitelAbfragen(mock)

		mock.ExpectQuery(`SELECT id, COALESCE\(isbn, ''\) AS isbn, titel AS title, COALESCE\(cover_url, ''\) AS cover_url FROM buecher_titel WHERE cover_url LIKE 'http%' ORDER BY id ASC LIMIT \$1`).
			WithArgs(10).
			WillReturnRows(pgxmock.NewRows([]string{"id", "isbn", "title", "cover_url"}).
				AddRow("book-1", "123", "Title 1", "http://example.com/1.jpg").
				RowError(1, fmt.Errorf("row error")))

		eintraege, err := abfragen.LadeTitelMitFremdemCover(ctx, 10)
		if err == nil || !strings.Contains(err.Error(), "fehler beim iterieren externer cover-bücher") {
			t.Errorf("abfragen.LadeTitelMitFremdemCover: Fehler %v, erwartet einen mit %q", err, "fehler beim iterieren externer cover-bücher")
		}
		if eintraege != nil {
			t.Errorf("eintraege = %v, erwartet nil", eintraege)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})
}

func TestTitelAbfragen_LadeTitelNachIDs(t *testing.T) {
	ctx := context.Background()
	zuletztGezaehlt := "2023-01-01"

	t.Run("empty ids", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("pgxmock.NewPool: %v", err)
		}
		defer mock.Close()
		abfragen := NewTitelAbfragen(mock)

		eintraege, err := abfragen.LadeTitelNachIDs(ctx, []string{})
		if err != nil {
			t.Fatalf("abfragen.LadeTitelNachIDs: %v", err)
		}
		if len(eintraege) != 0 {
			t.Errorf("eintraege = %v, erwartet leer", eintraege)
		}
		// No query expected
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	t.Run("success", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("pgxmock.NewPool: %v", err)
		}
		defer mock.Close()
		abfragen := NewTitelAbfragen(mock)

		ids := []string{"book-1"}
		mock.ExpectQuery(`SELECT.+FROM buecher_titel bt LEFT JOIN buecher_exemplare e.+`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows([]string{
				"id", "isbn", "title", "author", "signatur", "cover_url", "subject", "track", "ist_lernmittel",
				"verfuegbar", "gesamt", "verliehen", "im_zulauf", "last_counted", "sort_order", "medientyp", "jahrgang_von", "jahrgang_bis",
				"untertitel", "verlag", "erscheinungsjahr", "erweiterte_eigenschaften", "auflage",
				"listenpreis", "mehrjahresband", "reihe", "sprache", "werk_id", "werk_rang",
			}).AddRow(
				"book-1", "123", "Algebra", "Smith", "SIG-1", "url", "Math", "A", false,
				2, 3, 1, 0, &zuletztGezaehlt, 1, "Buch", 5, 6,
				"", "", 2020, map[string]any{}, "4. Aufl. 2023", nil, false, "Musterreihe", "Deutsch", "", 0,
			))
		mock.ExpectQuery(`SELECT tsw.titel_id.+FROM schlagworte sw`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows([]string{"titel_id", "woerter"}).
				AddRow("book-1", []string{"Musterreihe"}))
		// Das Feld „Standort" der Titelmaske öffnet mit den Standorten aus dem Einzelabruf.
		mock.ExpectQuery(`SELECT e.titel_id::text, e.standort.+FROM buecher_exemplare e`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows([]string{"titel_id", "standort", "anzahl"}).
				AddRow("book-1", "Lehrerschrank", 3))
		mock.ExpectQuery(`WITH je_standort AS.+FROM buecher_exemplare e`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows([]string{"titel_id", "signatur", "gesamt", "verfuegbar", "verliehen", "standorte"}))
		mock.ExpectQuery(`SELECT t.id::text,.+letzte_ausleihe`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows([]string{"titel_id", "letzte_ausleihe", "aeltester_zugang"}))
		// Das Feld „Hinweis beim Scannen" ebenso; die Titelliste liest die Hinweise nicht.
		mock.ExpectQuery(`SELECT e.titel_id::text, e.hinweis.+FROM buecher_exemplare e`).
			WithArgs(ids).
			WillReturnRows(pgxmock.NewRows([]string{"titel_id", "hinweis", "anzahl"}).
				AddRow("book-1", "1 CD", 2))

		eintraege, err := abfragen.LadeTitelNachIDs(ctx, ids)
		if err != nil {
			t.Fatalf("abfragen.LadeTitelNachIDs: %v", err)
		}
		if len(eintraege) != 1 {
			t.Errorf("len(eintraege) = %d, erwartet %d", len(eintraege), 1)
		}
		if len(eintraege) > 0 {
			if eintraege[0].ID != "book-1" {
				t.Errorf("eintraege[0].ID = %q, erwartet %q", eintraege[0].ID, "book-1")
			}
			if w := eintraege[0].Suchwoerter; len(w) != 1 || w[0] != "Musterreihe" {
				t.Errorf("eintraege[0].Suchwoerter = %q, erwartet Musterreihe", w)
			}
			if s := eintraege[0].Standorte; len(s) != 1 || s[0] != (StandortZahl{Standort: "Lehrerschrank", Anzahl: 3}) {
				t.Errorf("eintraege[0].Standorte = %+v, erwartet Lehrerschrank: 3", s)
			}
			if h := eintraege[0].Hinweise; len(h) != 1 || h[0] != (HinweisZahl{Hinweis: "1 CD", Anzahl: 2}) {
				t.Errorf("eintraege[0].Hinweise = %+v, erwartet 1 CD: 2", h)
			}
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})

	t.Run("db error", func(t *testing.T) {
		mock, err := pgxmock.NewPool()
		if err != nil {
			t.Fatalf("pgxmock.NewPool: %v", err)
		}
		defer mock.Close()
		abfragen := NewTitelAbfragen(mock)

		ids := []string{"book-1"}
		mock.ExpectQuery(`SELECT.+FROM buecher_titel bt LEFT JOIN buecher_exemplare e.+`).
			WithArgs(ids).
			WillReturnError(fmt.Errorf("db connection failed"))

		eintraege, err := abfragen.LadeTitelNachIDs(ctx, ids)
		if err == nil || !strings.Contains(err.Error(), "bücher nach ids konnten nicht geladen werden") {
			t.Errorf("abfragen.LadeTitelNachIDs: Fehler %v, erwartet einen mit %q", err, "bücher nach ids konnten nicht geladen werden")
		}
		if eintraege != nil {
			t.Errorf("eintraege = %v, erwartet nil", eintraege)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("offene Erwartungen: %v", err)
		}
	})
}
