package system

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"

	"github.com/google/go-cmp/cmp"
	"github.com/pashagolub/pgxmock/v6"
)

// Der LMF-Filter muss in allen sechs Abfragen der Statistik ankommen (Renner, Ladenhüter,
// Kennzahlen, Monatstrend, Fächer, Titel eines Fachs): pgxmock vergleicht per Muster, ein
// fehlendes Stück des Filters ließe die Erwartung fehlschlagen. Die Signaturen der Exemplare
// liest eine siebte Abfrage zu den schon gefilterten Titeln.
func TestStatistik_BestandsFilterErreichtJedeAbfrage(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}
	defer mock.Close()
	server := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}}

	mock.ExpectQuery(`COUNT\(a\.id\) AS count[\s\S]*AND t\.ist_lernmittel`).
		WillReturnRows(pgxmock.NewRows([]string{"id", "titel", "autor", "isbn", "cover_url", "subject", "signatur", "erscheinungsjahr", "count"}).
			AddRow("t1", "LMF-Mathe 7", "Verlag", "978-3", "", "Mathematik", "Ma 7", 2023, 42))
	mock.ExpectQuery(`AS last_loan[\s\S]*AND t\.ist_lernmittel`).
		WillReturnRows(pgxmock.NewRows([]string{"id", "titel", "autor", "isbn", "cover_url", "subject", "signatur", "erscheinungsjahr", "last_loan"}).
			AddRow("sw1", "LMF-Physik 9", "", "978-1", "https://bilder.example/ph9.jpg", "Physik", "Ph 9", 2019, nil))
	mock.ExpectQuery(`aktive_ausleihen AS \([\s\S]*wiederbeschaffung[\s\S]*AND t\.ist_lernmittel`).
		WillReturnRows(pgxmock.NewRows([]string{"gesamt", "aktiv", "verliehen", "verlorene", "wiederbeschaffung", "verlust_quote", "zirkulationsquote"}).
			AddRow(200, 190, 57, 4, 129.90, 2.0, 30.0))
	mock.ExpectQuery(`WITH monate AS \([\s\S]*AND t\.ist_lernmittel`).
		WillReturnRows(pgxmock.NewRows([]string{"monat", "ausleihen", "rueckgaben", "ausleihen_vorjahr"}).AddRow("2026-10", 3, 1, 2))
	mock.ExpectQuery(`WITH bestand AS \([\s\S]*AND t\.ist_lernmittel[\s\S]*FULL JOIN`).
		WillReturnRows(pgxmock.NewRows([]string{"fach", "exemplare", "jahre", "ausleihen"}).AddRow("Mathematik", 120, 12, 35))
	mock.ExpectQuery(`WITH bestand AS \(\s*SELECT e\.titel_id[\s\S]*AND t\.ist_lernmittel[\s\S]*FULL JOIN`).
		WithArgs("Mathematik").
		WillReturnRows(pgxmock.NewRows([]string{"id", "titel", "autor", "isbn", "cover_url", "signatur", "erscheinungsjahr", "exemplare", "count", "frueher_geliehen"}).
			AddRow("t1", "LMF-Mathe 7", "Verlag", "978-3", "", "Ma 7", 2023, 30, 42, false))
	mock.ExpectQuery(`WITH je_standort AS`).
		WithArgs([]string{"t1"}).
		WillReturnRows(pgxmock.NewRows([]string{"titel_id", "signatur", "gesamt", "verfuegbar", "verliehen", "standorte"}))

	req := httptest.NewRequest(http.MethodGet, "/api/statistiken?type=lmf&fach=Mathematik", nil)
	rec := httptest.NewRecorder()
	server.Statistik()(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("rec.Code = %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		`"filter_type":"lmf"`,
		`"wiederbeschaffungswert_defekt":129.9`,
		`"zirkulationsquote":30`,
		`"fachbereich":"Mathematik"`,
		`"systematik":"Ph 9"`,
		`"erscheinungsjahr":2023`,
		`"letzte_aus":"Nie ausgeliehen"`,
		`"cover_url":"https://bilder.example/ph9.jpg"`,
		`"aktuell_verliehen":57`,
		`"nicht_gelesen":[]`,
		`"ausleihen_vorjahr":2`,
		`"faecher":[{"fach":"Mathematik","exemplare":120,"alter":12,"ausleihen":35}]`,
		`"fach_titel":[{"id":"t1","titel":"LMF-Mathe 7","autor":"Verlag","isbn":"978-3","cover_url":"","systematik":"Ma 7","erscheinungsjahr":2023,"exemplare":30,"count":42}]`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("Antwort enthält %s nicht: %s", want, body)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Filter kam nicht in allen Queries an: %v", err)
	}
}

// Ein Abschnitt, der nicht gelesen wurde, steht in nicht_gelesen. Sonst sähe die Seite einen
// leeren Abschnitt und zeigte den Leerzustand, bei den Ladenhütern „Keine Ladenhüter" in Grün.
// Die Abfragen danach werden beantwortet: Die Tür liest weiter, statt abzubrechen. Die Titel eines
// Fachs liest sie nur mit ?fach; ohne fragte eine sechste Abfrage ins Leere und stünde hier.
func TestStatistik_LesefehlerNenntDenAbschnitt(t *testing.T) {
	for _, scheitert := range []string{"renner", "ladenhueter", "kennzahlen", "monats_trend", "faecher", "fach_titel"} {
		t.Run(scheitert, func(t *testing.T) {
			mock, err := pgxmock.NewPool()
			if err != nil {
				t.Fatalf("pgxmock: %v", err)
			}
			defer mock.Close()
			server := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}}

			abfragen := []struct {
				abschnitt string
				muster    string
				zeilen    *pgxmock.Rows
			}{
				{"renner", `COUNT\(a\.id\) AS count`, pgxmock.NewRows([]string{"id", "titel", "autor", "isbn", "cover_url", "subject", "signatur", "erscheinungsjahr", "count"}).
					AddRow("t1", "Momo", "Ende", "978-3", "", "Deutsch", "De 1", 2001, 7)},
				{"ladenhueter", `AS last_loan`, pgxmock.NewRows([]string{"id", "titel", "autor", "isbn", "cover_url", "subject", "signatur", "erscheinungsjahr", "last_loan"}).
					AddRow("t2", "Krabat", "Preußler", "", "", "Deutsch", "De 2", 1971, nil)},
				{"kennzahlen", `aktive_ausleihen AS \(`, pgxmock.NewRows([]string{"gesamt", "aktiv", "verliehen", "verlorene", "wiederbeschaffung", "verlust_quote", "zirkulationsquote"}).
					AddRow(10, 9, 2, 0, 0.0, 0.0, 22.2)},
				{"monats_trend", `WITH monate AS \(`, pgxmock.NewRows([]string{"monat", "ausleihen", "rueckgaben", "ausleihen_vorjahr"}).AddRow("2026-10", 3, 1, 2)},
				{"faecher", `WITH bestand AS \(`, pgxmock.NewRows([]string{"fach", "exemplare", "jahre", "ausleihen"}).AddRow("Deutsch", 40, nil, 9)},
				{"fach_titel", `WITH bestand AS \(\s*SELECT e\.titel_id`, pgxmock.NewRows([]string{"id", "titel", "autor", "isbn", "cover_url", "signatur", "erscheinungsjahr", "exemplare", "count", "frueher_geliehen"}).
					AddRow("t3", "Tschick", "Herrndorf", "", "", "De 3", 2010, 2, 5, false)},
			}
			adresse := "/api/statistiken?fach=Deutsch"
			if scheitert != "fach_titel" {
				adresse, abfragen = "/api/statistiken", abfragen[:5]
			}
			for _, a := range abfragen {
				erwartung := mock.ExpectQuery(a.muster)
				if a.abschnitt == "fach_titel" {
					erwartung.WithArgs("Deutsch")
				}
				if a.abschnitt == scheitert {
					erwartung.WillReturnError(errors.New("verbindung abgebrochen"))
				} else {
					erwartung.WillReturnRows(a.zeilen)
				}
			}

			rec := httptest.NewRecorder()
			server.Statistik()(rec, httptest.NewRequest(http.MethodGet, adresse, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("rec.Code = %d, erwartet 200: %s", rec.Code, rec.Body.String())
			}
			var antwort struct {
				NichtGelesen []string `json:"nicht_gelesen"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
				t.Fatalf("Antwort unlesbar: %v", err)
			}
			if diff := cmp.Diff([]string{scheitert}, antwort.NichtGelesen); diff != "" {
				t.Errorf("nicht_gelesen (-erwartet +erhalten):\n%s", diff)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("Die Tür hat nach dem Fehler nicht weitergelesen: %v", err)
			}
		})
	}
}
