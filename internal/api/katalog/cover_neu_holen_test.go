package katalog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pkg/coverablage"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v6"
)

// mockTransportCover ist eine eigene Attrappe des Transports dieses Tests.
type mockTransportCover struct {
	roundTripFunc func(anfrage *http.Request) (*http.Response, error)
}

func (m *mockTransportCover) RoundTrip(anfrage *http.Request) (*http.Response, error) {
	return m.roundTripFunc(anfrage)
}

func TestCoverAktualisieren_UngueltigeKennung(t *testing.T) {
	for _, id := range []string{"", "123", "urn:uuid:0f8fad5b-d9cb-469f-a165-70867728950e"} {
		anfrage := httptest.NewRequest(http.MethodPost, "/api/books/x/refresh-cover", nil)
		anfrage.SetPathValue("id", id)
		w := httptest.NewRecorder()

		tueren := &Tueren{}
		tueren.CoverAktualisieren()(w, anfrage)

		if w.Code != http.StatusBadRequest {
			t.Errorf("CoverAktualisieren(Kennung %q): Status %d, erwartet %d", id, w.Code, http.StatusBadRequest)
		}
	}
}

func TestCoverAktualisieren_TitelFehlt(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create pgxmock: %v", err)
	}
	defer mock.Close()

	tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}}

	mock.ExpectQuery(`SELECT id, COALESCE\(isbn, ''\)`).
		WithArgs("00000000-0000-0000-0000-000000000000").
		WillReturnError(pgx.ErrNoRows)

	anfrage := httptest.NewRequest(http.MethodPost, "/api/books/00000000-0000-0000-0000-000000000000/refresh-cover", nil)
	anfrage.SetPathValue("id", "00000000-0000-0000-0000-000000000000")
	w := httptest.NewRecorder()

	tueren.CoverAktualisieren()(w, anfrage)

	if w.Code != http.StatusNotFound {
		t.Errorf("w.Code = %d, erwartet %d", w.Code, http.StatusNotFound)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

// Gegenprobe: Ein Fehler der Datenbank ist kein „nicht gefunden"; als 404 verkleidet bliebe ein
// Auseinanderlaufen des Schemas unsichtbar.
func TestCoverAktualisieren_DatenbankfehlerIst500(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create pgxmock: %v", err)
	}
	defer mock.Close()

	tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}}

	mock.ExpectQuery(`SELECT id, COALESCE\(isbn, ''\)`).
		WithArgs("00000000-0000-0000-0000-000000000000").
		WillReturnError(errTest)

	anfrage := httptest.NewRequest(http.MethodPost, "/api/books/00000000-0000-0000-0000-000000000000/refresh-cover", nil)
	anfrage.SetPathValue("id", "00000000-0000-0000-0000-000000000000")
	w := httptest.NewRecorder()

	tueren.CoverAktualisieren()(w, anfrage)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("w.Code = %d, erwartet %d", w.Code, http.StatusInternalServerError)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

func TestCoverAktualisieren_SucheScheitert(t *testing.T) {
	faelle := []struct {
		name    string
		dnb     func() (*http.Response, error) // die Suche nach dem Titel bei der DNB; nil: 404
		status  int
		meldung string
	}{
		{"keine Quelle kennt die ISBN", nil,
			http.StatusNotFound, "Kein Cover: Zu dieser ISBN kennen DNB, Google Books und OpenLibrary keinen Titel"},
		// Ein Schulbuch kennt oft nur die DNB: Fehlt sie, ist offen, ob es ein Cover gibt.
		{"die DNB antwortet nicht, die übrigen kennen die ISBN nicht",
			func() (*http.Response, error) { return nil, errors.New("dial tcp: i/o timeout") },
			http.StatusBadGateway, "Kein Cover: Nicht jede Quelle war vom Server aus erreichbar"},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			mock, err := pgxmock.NewPool()
			if err != nil {
				t.Fatalf("failed to create pgxmock: %v", err)
			}
			defer mock.Close()

			mockTr := &mockTransportCover{
				roundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
					if f.dnb != nil && anfrage.URL.Host == "services.dnb.de" {
						return f.dnb()
					}
					return &http.Response{
						StatusCode: http.StatusNotFound,
						Body:       io.NopCloser(bytes.NewBufferString("")),
						Header:     make(http.Header),
					}, nil
				},
			}
			metadaten := metadatenUeber(&http.Client{Transport: mockTr})

			tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}, Katalogdienste: metadaten}

			titelID := "11111111-1111-1111-1111-111111111111"
			zuletztGezaehlt := "2023-01-01"

			// ladeTitel nachspielen.
			mock.ExpectQuery(`SELECT id, COALESCE\(isbn, ''\)`).
				WithArgs(titelID).
				WillReturnRows(pgxmock.NewRows([]string{"id", "isbn", "title", "author", "signatur", "cover_url", "subject", "track", "stock", "last_counted", "sort_order", "medientyp", "jahrgang_von", "jahrgang_bis", "erweiterte_eigenschaften", "auflage"}).
					AddRow(titelID, "9783161484100", "Old Title", "Old Author", "Sig", "", "Subject", "Track", 1, &zuletztGezaehlt, 1, "Buch", 5, 10, map[string]any{}, "4. Aufl. 2023"))

			anfrage := httptest.NewRequest(http.MethodPost, "/api/books/"+titelID+"/refresh-cover", nil)
			anfrage.SetPathValue("id", titelID)
			anfrage = anfrage.WithContext(context.Background())
			w := httptest.NewRecorder()

			tueren.CoverAktualisieren()(w, anfrage)

			if w.Code != f.status {
				t.Errorf("w.Code = %d, erwartet %d", w.Code, f.status)
			}

			var antwort map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &antwort); err != nil {
				t.Fatalf("Failed to parse response: %v", err)
			}

			if antwort["error"] != f.meldung {
				t.Errorf("Meldung %q, erwartet %q", antwort["error"], f.meldung)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unfulfilled expectations: %s", err)
			}
		})
	}
}

// Angaben gefunden, aber kein Bild: 404, und kein Schreibzugriff. Die Tür darf weder Titel noch
// Autor ins Buch schreiben, der Aufrufer wollte nur ein Cover; die Attrappe meldete jedes
// UPDATE, das käme.
func TestCoverAktualisieren_KeinCoverIst404OhneSchreiben(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create pgxmock: %v", err)
	}
	defer mock.Close()

	mockTr := &mockTransportCover{
		roundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
			if strings.Contains(anfrage.URL.String(), "googleapis.com") {
				googleJSON := `{
					"items": [{
						"volumeInfo": {
							"title": "New Title",
							"authors": ["New Author"],
							"imageLinks": {"thumbnail": ""}
						}
					}]
				}`
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewBufferString(googleJSON)),
					Header:     make(http.Header),
				}, nil
			}
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       io.NopCloser(bytes.NewBufferString("")),
				Header:     make(http.Header),
			}, nil
		},
	}
	metadaten := metadatenUeber(&http.Client{Transport: mockTr})

	tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}, Katalogdienste: metadaten}

	titelID := "22222222-2222-2222-2222-222222222222"
	zuletztGezaehlt := "2023-01-01"

	// ladeTitel nachspielen.
	mock.ExpectQuery(`SELECT id, COALESCE\(isbn, ''\)`).
		WithArgs(titelID).
		WillReturnRows(pgxmock.NewRows([]string{"id", "isbn", "title", "author", "signatur", "cover_url", "subject", "track", "stock", "last_counted", "sort_order", "medientyp", "jahrgang_von", "jahrgang_bis", "erweiterte_eigenschaften", "auflage"}).
			AddRow(titelID, "9783161484100", "Old Title", "Old Author", "Sig", "", "Subject", "Track", 1, &zuletztGezaehlt, 1, "Buch", 5, 10, map[string]any{}, "4. Aufl. 2023"))

	anfrage := httptest.NewRequest(http.MethodPost, "/api/books/"+titelID+"/refresh-cover", nil)
	anfrage.SetPathValue("id", titelID)
	anfrage = anfrage.WithContext(context.Background())
	w := httptest.NewRecorder()

	tueren.CoverAktualisieren()(w, anfrage)

	if w.Code != http.StatusNotFound {
		t.Errorf("w.Code = %d, erwartet 404: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "kein Cover") {
		t.Errorf("die Antwort sagt nicht, dass es KEIN Cover gibt: %s", w.Body.String())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

// Erfolg: Google liefert Metadaten, DNB das Bild. Geschrieben wird nur das Cover — Titel
// und Autor gehen mit leeren Werten an aendereTitelMetadaten, das einen leeren Wert übergeht
// (NULLIF auf den leeren Text, dann COALESCE mit dem alten Wert); die Antwort trägt den alten
// Titel und den neuen lokalen Cover-Pfad.
// dienstMitCover stellt die Katalogdienste nach: Google kennt den Titel, die DNB liefert ein Bild.
func dienstMitCover(t *testing.T) *mockTransportCover {
	t.Helper()
	bild := image.NewRGBA(image.Rect(0, 0, 15, 15))
	for x := 0; x < 15; x++ {
		for y := 0; y < 15; y++ {
			bild.Set(x, y, color.RGBA{255, 0, 0, 255})
		}
	}
	var pngDaten bytes.Buffer
	if err := png.Encode(&pngDaten, bild); err != nil {
		t.Fatalf("png encode: %v", err)
	}

	return &mockTransportCover{
		roundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
			if strings.Contains(anfrage.URL.String(), "portal.dnb.de/opac/mvb/cover") {
				antwort := &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewReader(pngDaten.Bytes())),
					Header:     make(http.Header),
				}
				antwort.Header.Set("Content-Type", "image/png")
				return antwort, nil
			}
			if strings.Contains(anfrage.URL.String(), "googleapis.com") {
				googleJSON := `{
					"items": [{
						"volumeInfo": {
							"title": "New Title",
							"authors": ["New Author"],
							"imageLinks": {"thumbnail": ""}
						}
					}]
				}`
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(bytes.NewBufferString(googleJSON)),
					Header:     make(http.Header),
				}, nil
			}
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       io.NopCloser(bytes.NewBufferString("")),
				Header:     make(http.Header),
			}, nil
		},
	}
}

func TestCoverAktualisieren_Erfolg(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("failed to create pgxmock: %v", err)
	}
	defer mock.Close()

	metadaten := metadatenUeber(&http.Client{Transport: dienstMitCover(t)})

	tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}, Katalogdienste: metadaten}

	titelID := "33333333-3333-3333-3333-333333333333"
	zuletztGezaehlt := "2023-01-01"

	// ladeTitel nachspielen.
	mock.ExpectQuery(`SELECT id, COALESCE\(isbn, ''\)`).
		WithArgs(titelID).
		WillReturnRows(pgxmock.NewRows([]string{"id", "isbn", "title", "author", "signatur", "cover_url", "subject", "track", "stock", "last_counted", "sort_order", "medientyp", "jahrgang_von", "jahrgang_bis", "erweiterte_eigenschaften", "auflage"}).
			AddRow(titelID, "9783161484100", "Old Title", "Old Author", "Sig", "", "Subject", "Track", 1, &zuletztGezaehlt, 1, "Buch", 5, 10, map[string]any{}, "4. Aufl. 2023"))

	// Geschrieben wird nur das Cover; Titel und Autor bleiben.
	erwarteErsetzeCover(mock, titelID, nil)

	anfrage := httptest.NewRequest(http.MethodPost, "/api/books/"+titelID+"/refresh-cover", nil)
	anfrage.SetPathValue("id", titelID)
	anfrage = anfrage.WithContext(context.Background())
	w := httptest.NewRecorder()

	tueren.CoverAktualisieren()(w, anfrage)

	if w.Code != http.StatusOK {
		t.Errorf("w.Code = %d, erwartet %d", w.Code, http.StatusOK)
	}

	var daten map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &daten); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}
	coverURL, ok := daten["coverUrl"].(string)
	if !ok || daten["title"] != "Old Title" || daten["author"] != "Old Author" || !strings.HasPrefix(coverURL, "/uploads/cover_auto_") {
		t.Fatalf("CoverAktualisieren: Antwort %v, erwartet Titel und Autor unverändert, Cover lokal", daten)
	}
	if err := os.Remove(filepath.Join("uploads", filepath.Base(coverURL))); err != nil {
		t.Errorf("heruntergeladenes Testbild aufräumen: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled expectations: %s", err)
	}
}

// Während der Suche bei den Diensten kann der Titel gelöscht werden: Das ist ein fehlender Titel,
// kein Serverfehler.
func TestCoverAktualisieren_TitelWaehrendDerSucheGeloescht(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}
	defer mock.Close()
	const titelID, isbn = "44444444-4444-4444-4444-444444444444", "9783161484100"
	t.Cleanup(func() {
		dateien, err := filepath.Glob(filepath.Join("uploads", "cover_auto_"+isbn+"_*"))
		if err != nil || len(dateien) != 1 {
			t.Fatalf("geholtes Testbild in uploads/: %v, %v; erwartet eins", dateien, err)
		}
		if err := os.Remove(dateien[0]); err != nil {
			t.Errorf("geholtes Testbild aufräumen: %v", err)
		}
	})
	mock.ExpectQuery(`SELECT id, COALESCE\(isbn, ''\)`).WithArgs(titelID).
		WillReturnRows(pgxmock.NewRows([]string{"id", "isbn", "title", "author", "signatur", "cover_url", "subject", "track", "stock", "last_counted", "sort_order", "medientyp", "jahrgang_von", "jahrgang_bis", "erweiterte_eigenschaften", "auflage"}).
			AddRow(titelID, isbn, "Titel", "Autor", "Sig", "", "", "", 0, nil, 0, "Buch", 0, 0, map[string]any{}, ""))
	mock.ExpectBegin()
	mock.ExpectExec("SELECT 1 FROM buecher_titel .* FOR UPDATE").WithArgs(titelID).WillReturnResult(pgxmock.NewResult("SELECT", 0))
	mock.ExpectRollback()

	tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}, Katalogdienste: metadatenUeber(&http.Client{Transport: dienstMitCover(t)})}
	anfrage := httptest.NewRequest(http.MethodPost, "/api/books/"+titelID+"/refresh-cover", nil)
	anfrage.SetPathValue("id", titelID)
	rec := httptest.NewRecorder()
	tueren.CoverAktualisieren()(rec, anfrage)

	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "Titel nicht gefunden") {
		t.Errorf("Status %d, %s; erwartet 404 „Titel nicht gefunden“", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

// Kam kein Cover, sagt die Meldung, warum: Eine Quelle, die nicht antwortet oder statt des Bildes
// eine Seite schickt, ist kein Buch ohne Cover. Ein Filter im Netz sah sonst genauso aus.
func TestCoverAktualisieren_SagtWarumKeinCoverKam(t *testing.T) {
	bild := image.NewRGBA(image.Rect(0, 0, 15, 15))
	for x := 0; x < 15; x++ {
		for y := 0; y < 15; y++ {
			bild.Set(x, y, color.RGBA{255, 0, 0, 255})
		}
	}
	var pngDaten bytes.Buffer
	if err := png.Encode(&pngDaten, bild); err != nil {
		t.Fatalf("png encode: %v", err)
	}
	antwort := func(typ string, inhalt []byte) func() (*http.Response, error) {
		return func() (*http.Response, error) {
			a := &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(inhalt)), Header: make(http.Header)}
			a.Header.Set("Content-Type", typ)
			return a, nil
		}
	}

	faelle := []struct {
		name         string
		dnb          func() (*http.Response, error)
		ablageKaputt bool
		status       int
		meldung      string
	}{
		{"DNB schickt eine Seite statt des Bildes", antwort("text/html", []byte("<html>Zugriff gesperrt</html>")), false,
			http.StatusBadGateway, "Das Cover kam nicht an: DNB hat statt des Bildes etwas anderes geschickt"},
		{"DNB antwortet nicht", func() (*http.Response, error) { return nil, errors.New("dial tcp: i/o timeout") }, false,
			http.StatusBadGateway, "Das Cover kam nicht an: DNB war vom Server aus nicht erreichbar"},
		{"das Bild lässt sich nicht ablegen", antwort("image/png", pngDaten.Bytes()), true,
			http.StatusConflict, "Das Cover kam an, ließ sich auf dem Server aber nicht speichern"},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if f.ablageKaputt {
				// Eine Datei, wo der Ordner der Cover hingehört: Das Ablegen scheitert auch für root.
				if err := os.WriteFile(coverablage.Wurzel, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			mock, err := pgxmock.NewPool()
			if err != nil {
				t.Fatalf("failed to create pgxmock: %v", err)
			}
			defer mock.Close()

			mockTr := &mockTransportCover{roundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
				adresse := anfrage.URL.String()
				switch {
				case strings.Contains(adresse, "portal.dnb.de/opac/mvb/cover"):
					return f.dnb()
				case strings.Contains(adresse, "googleapis.com"):
					return antwort("application/json", []byte(`{"items": [{"volumeInfo": {"title": "New Title", "authors": ["New Author"]}}]}`))()
				}
				return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(bytes.NewBufferString("")), Header: make(http.Header)}, nil
			}}
			tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}, Katalogdienste: metadatenUeber(&http.Client{Transport: mockTr})}

			titelID := "44444444-4444-4444-4444-444444444444"
			zuletztGezaehlt := "2023-01-01"
			mock.ExpectQuery(`SELECT id, COALESCE\(isbn, ''\)`).
				WithArgs(titelID).
				WillReturnRows(pgxmock.NewRows([]string{"id", "isbn", "title", "author", "signatur", "cover_url", "subject", "track", "stock", "last_counted", "sort_order", "medientyp", "jahrgang_von", "jahrgang_bis", "erweiterte_eigenschaften", "auflage"}).
					AddRow(titelID, "9783161484100", "Old Title", "Old Author", "Sig", "", "Subject", "Track", 1, &zuletztGezaehlt, 1, "Buch", 5, 10, map[string]any{}, "4. Aufl. 2023"))

			anfrage := httptest.NewRequest(http.MethodPost, "/api/books/"+titelID+"/refresh-cover", nil)
			anfrage.SetPathValue("id", titelID)
			w := httptest.NewRecorder()

			tueren.CoverAktualisieren()(w, anfrage)

			if w.Code != f.status || !strings.Contains(w.Body.String(), f.meldung) {
				t.Errorf("Antwort %d %s, erwartet %d mit „%s“", w.Code, w.Body.String(), f.status, f.meldung)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unfulfilled expectations: %s", err)
			}
		})
	}
}
