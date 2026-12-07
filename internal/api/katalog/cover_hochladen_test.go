package katalog

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v6"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pkg/coverablage"
	"bibliothek/internal/pkg/imageutil"
)

// erzeugeTestbild liefert die Bytes eines Bildes im genannten Format.
func erzeugeTestbild(format string, breite, hoehe int) []byte {
	bild := image.NewRGBA(image.Rect(0, 0, breite, hoehe))
	for y := 0; y < hoehe; y++ {
		for x := 0; x < breite; x++ {
			bild.Set(x, y, color.RGBA{255, 0, 0, 255})
		}
	}

	var puffer bytes.Buffer
	switch format {
	case "png":
		_ = png.Encode(&puffer, bild) //nolint:errcheck
	case "jpeg", "jpg":
		_ = jpeg.Encode(&puffer, bild, nil) //nolint:errcheck
	case "webp":
		daten, _ := imageutil.ErzeugeWebP(bild, 80) //nolint:errcheck
		return daten
	}
	return puffer.Bytes()
}

// baueMultipartAnfrage baut eine Anfrage multipart mit einer Bilddatei.
func baueMultipartAnfrage(t *testing.T, feldname, dateiname, format string, daten []byte) *http.Request {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)

	fw, err := w.CreateFormFile(feldname, dateiname)
	if err != nil {
		t.Fatalf("failed to create form file: %v", err)
	}
	if _, err := fw.Write(daten); err != nil {
		t.Fatalf("failed to write data: %v", err)
	}
	_ = w.Close() //nolint:errcheck

	anfrage := httptest.NewRequest(http.MethodPost, "/api/books/123/cover-upload", &b)
	anfrage.Header.Set("Content-Type", w.FormDataContentType())
	return anfrage
}

func TestVerarbeiteHochgeladenesBild(t *testing.T) {
	t.Run("Valid JPEG", func(t *testing.T) {
		bildDaten := erzeugeTestbild("jpeg", 100, 150)
		ergebnis, ext, err := verarbeiteHochgeladenesBild(bildDaten, "test-id")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ext != ".jpg" {
			t.Errorf("verarbeiteHochgeladenesBild(jpeg) = Endung %s, erwartet .jpg", ext)
		}
		if len(ergebnis) == 0 {
			t.Error("verarbeiteHochgeladenesBild(jpeg) lieferte keine Bilddaten")
		}
	})

	t.Run("Valid PNG", func(t *testing.T) {
		bildDaten := erzeugeTestbild("png", 100, 150)
		ergebnis, ext, err := verarbeiteHochgeladenesBild(bildDaten, "test-id")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ext != ".png" {
			t.Errorf("verarbeiteHochgeladenesBild(png) = Endung %s, erwartet .png", ext)
		}
		if len(ergebnis) == 0 {
			t.Error("verarbeiteHochgeladenesBild(png) lieferte keine Bilddaten")
		}
	})

	// Die Oberfläche verkleinert jedes Cover vor dem Hochladen zu WebP (bildVerkleinern.js).
	t.Run("Valid WebP", func(t *testing.T) {
		bildDaten := erzeugeTestbild("webp", 100, 150)
		ergebnis, ext, err := verarbeiteHochgeladenesBild(bildDaten, "test-id")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ext != ".webp" {
			t.Errorf("verarbeiteHochgeladenesBild(webp) = Endung %s, erwartet .webp", ext)
		}
		if len(ergebnis) == 0 {
			t.Error("verarbeiteHochgeladenesBild(webp) lieferte keine Bilddaten")
		}
	})

	t.Run("Invalid Format", func(t *testing.T) {
		bildDaten := []byte("not an image")
		_, _, err := verarbeiteHochgeladenesBild(bildDaten, "test-id")
		if err == nil {
			t.Fatal("verarbeiteHochgeladenesBild(kein Bild) = nil, erwartet einen Fehler")
		}
	})

	t.Run("Resize Large Image", func(t *testing.T) {
		bildDaten := erzeugeTestbild("jpeg", 1200, 1800)
		ergebnis, ext, err := verarbeiteHochgeladenesBild(bildDaten, "test-id")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ext != ".jpg" {
			t.Errorf("verarbeiteHochgeladenesBild(großes JPEG) = Endung %s, erwartet .jpg", ext)
		}

		bild, format, err := image.Decode(bytes.NewReader(ergebnis))
		if err != nil {
			t.Fatalf("failed to decode result image: %v", err)
		}
		if format != "jpeg" {
			t.Errorf("image.Decode(ergebnis) = Format %s, erwartet jpeg", format)
		}
		bounds := bild.Bounds()
		if bounds.Dx() > 600 || bounds.Dy() > 900 {
			t.Errorf("verarbeiteHochgeladenesBild(1200×1800) = %d×%d Pixel, erwartet höchstens 600×900", bounds.Dx(), bounds.Dy())
		}
	})
}

func TestLeseCoverUpload(t *testing.T) {
	bildDaten := erzeugeTestbild("jpeg", 100, 100)

	t.Run("Valid Upload", func(t *testing.T) {
		anfrage := baueMultipartAnfrage(t, "cover", "test.jpg", "jpeg", bildDaten)
		w := httptest.NewRecorder()

		daten, ok := leseCoverUpload(w, anfrage, "123")
		if !ok {
			t.Fatal("leseCoverUpload() failed unexpectedly")
		}
		if !bytes.Equal(daten, bildDaten) {
			t.Error("read data does not match uploaded data")
		}
	})

	t.Run("Invalid Field Name", func(t *testing.T) {
		anfrage := baueMultipartAnfrage(t, "wrong_field", "test.jpg", "jpeg", bildDaten)
		w := httptest.NewRecorder()

		_, ok := leseCoverUpload(w, anfrage, "123")
		if ok {
			t.Error("leseCoverUpload() mit falschem Feldnamen = ok, erwartet eine Ablehnung")
		}
		if w.Code != http.StatusBadRequest {
			t.Errorf("w.Code = %d, erwartet %d", w.Code, http.StatusBadRequest)
		}
	})

	t.Run("Invalid Extension", func(t *testing.T) {
		anfrage := baueMultipartAnfrage(t, "cover", "test.txt", "txt", bildDaten)
		w := httptest.NewRecorder()

		_, ok := leseCoverUpload(w, anfrage, "123")
		if ok {
			t.Error("leseCoverUpload() mit ungültiger Endung = ok, erwartet eine Ablehnung")
		}
		if w.Code != http.StatusBadRequest {
			t.Errorf("w.Code = %d, erwartet %d", w.Code, http.StatusBadRequest)
		}
	})

	t.Run("Empty File", func(t *testing.T) {
		anfrage := baueMultipartAnfrage(t, "cover", "test.jpg", "jpeg", []byte{})
		w := httptest.NewRecorder()

		_, ok := leseCoverUpload(w, anfrage, "123")
		if ok {
			t.Error("leseCoverUpload() mit leerer Datei = ok, erwartet eine Ablehnung")
		}
		if w.Code != http.StatusBadRequest {
			t.Errorf("w.Code = %d, erwartet %d", w.Code, http.StatusBadRequest)
		}
	})
}

func TestSpeichereHochgeladenesCover(t *testing.T) {
	// Das Arbeitsverzeichnis bleibt, wie es ist (das bräche das parallele Laufen): Die Funktion legt
	// `uploads/` im aktuellen Verzeichnis an, für `go test` das Verzeichnis des Pakets; die erzeugte
	// Datei wird nach dem Test gelöscht.

	t.Run("Valid Save", func(t *testing.T) {
		w := httptest.NewRecorder()
		bildDaten := erzeugeTestbild("jpeg", 100, 100)
		id := "test-id"

		adresse, ok := speichereHochgeladenesCover(w, id, bildDaten, ".jpg")

		if !ok {
			t.Fatalf("speichereHochgeladenesCover() failed unexpectedly. Status: %d, Body: %s", w.Code, w.Body.String())
		}

		if !strings.HasPrefix(adresse, "/uploads/") {
			t.Errorf("speichereHochgeladenesCover() = %s, erwartet eine Adresse unter /uploads/", adresse)
		}

		if !strings.HasSuffix(adresse, ".jpg") {
			t.Errorf("speichereHochgeladenesCover() = %s, erwartet die Endung .jpg", adresse)
		}

		// Die Datei muss bestehen.
		dateiname := filepath.Base(adresse)
		dateipfad := filepath.Join("uploads", dateiname)
		if _, err := os.Stat(dateipfad); os.IsNotExist(err) {
			t.Errorf("Datei %s fehlt nach speichereHochgeladenesCover()", dateipfad)
		}

		// Die erzeugte Datei löschen.
		defer func() { _ = os.Remove(dateipfad) }() //nolint:errcheck
	})

	t.Run("Path Traversal Protection", func(t *testing.T) {
		w := httptest.NewRecorder()
		bildDaten := erzeugeTestbild("jpeg", 100, 100)

		// filepath.Base in der Tür macht daraus einen harmlosen Namen.
		id := "../../../etc/passwd"

		adresse, ok := speichereHochgeladenesCover(w, id, bildDaten, ".jpg")

		if !ok {
			t.Fatalf("speichereHochgeladenesCover() failed unexpectedly")
		}

		// Die Adresse darf keinen Weg aus dem Verzeichnis heraus enthalten.
		if strings.Contains(adresse, "..") {
			t.Errorf("speichereHochgeladenesCover() = %s, erwartet eine Adresse ohne „..“", adresse)
		}

		dateiname := filepath.Base(adresse)
		if strings.Contains(dateiname, "passwd") { // since filepath.Base("../../../etc/passwd") is "passwd"
			// Übrig bleibt "passwd", sicher innerhalb von uploads.
			dateipfad := filepath.Join("uploads", dateiname)
			if !strings.HasPrefix(filepath.Clean(dateipfad), filepath.Clean("uploads")) {
				t.Errorf("file path escapes uploads directory: %s", dateipfad)
			}

			// Die erzeugte Datei löschen.
			defer func() { _ = os.Remove(dateipfad) }() //nolint:errcheck
		}
	})
}

// uploadTestBuchID: eine UUID, weil buchIDAusPfad alles andere mit 400 abweist. Die
// Upload-Dateien heißen danach (cover_<id>_…), das Aufräumen unten sucht sie so.
const uploadTestBuchID = "6ba7b810-9dad-41d1-80b4-00c04fd430c8"

func TestCoverHochladen(t *testing.T) {
	faelle := []struct {
		name           string
		method         string
		id             string
		bodyData       []byte
		dateiname      string
		contentType    string
		setupMock      func(pgxmock.PgxPoolIface)
		expectedStatus int
	}{
		{
			name:           "Kennung ist keine UUID",
			method:         http.MethodPost,
			id:             "123",
			bodyData:       erzeugeTestbild("jpeg", 100, 100),
			dateiname:      "test.jpg",
			contentType:    "multipart/form-data",
			setupMock:      func(m pgxmock.PgxPoolIface) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Empty ID",
			method:         http.MethodPost,
			id:             "",
			bodyData:       nil,
			dateiname:      "",
			contentType:    "",
			setupMock:      func(m pgxmock.PgxPoolIface) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Missing File Data",
			method:         http.MethodPost,
			id:             uploadTestBuchID,
			bodyData:       nil,
			dateiname:      "",
			contentType:    "multipart/form-data",
			setupMock:      func(m pgxmock.PgxPoolIface) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:        "Success Upload",
			method:      http.MethodPost,
			id:          uploadTestBuchID,
			bodyData:    erzeugeTestbild("jpeg", 100, 100),
			dateiname:   "test.jpg",
			contentType: "multipart/form-data",
			setupMock: func(m pgxmock.PgxPoolIface) {
				m.ExpectQuery("(?s)SELECT id, COALESCE.*").
					WithArgs(uploadTestBuchID).
					WillReturnRows(pgxmock.NewRows([]string{
						"id", "isbn", "title", "author", "signatur", "cover_url", "subject", "track", "stock", "last_counted", "sort_order", "medientyp", "jahrgang_von", "jahrgang_bis", "erweiterte_eigenschaften", "auflage",
					}).AddRow(
						uploadTestBuchID, "9781234567890", "Test Title", "Test Author", "", "/uploads/old_cover.jpg", "", "", 1, nil, 1, "Buch", 5, 10, nil, "",
					))

				m.ExpectExec("(?s)UPDATE buecher_titel.*").
					WithArgs("", "", pgxmock.AnyArg(), uploadTestBuchID).
					WillReturnResult(pgxmock.NewResult("UPDATE", 1))
			},
			expectedStatus: http.StatusOK,
		},
		{
			// Das Buch fehlt: 404, bevor eine Datei geschrieben oder ein UPDATE geschickt
			// wird (cover_upload_reihenfolge_test.go).
			name:        "Buch unbekannt",
			method:      http.MethodPost,
			id:          uploadTestBuchID,
			bodyData:    erzeugeTestbild("jpeg", 100, 100),
			dateiname:   "test.jpg",
			contentType: "multipart/form-data",
			setupMock: func(m pgxmock.PgxPoolIface) {
				m.ExpectQuery("(?s)SELECT id, COALESCE.*").
					WithArgs(uploadTestBuchID).
					WillReturnError(pgx.ErrNoRows)
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, fall := range faelle {
		t.Run(fall.name, func(t *testing.T) {
			mock, err := pgxmock.NewPool()
			if err != nil {
				t.Fatalf("pgxmock.NewPool() = %v", err)
			}
			defer mock.Close()

			tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: mock}}}

			fall.setupMock(mock)

			pfad := "/api/books/" + fall.id + "/cover-upload"
			var anfrage *http.Request
			if fall.contentType == "multipart/form-data" && len(fall.bodyData) > 0 {
				var b bytes.Buffer
				w := multipart.NewWriter(&b)
				fw, _ := w.CreateFormFile("cover", fall.dateiname) //nolint:errcheck
				_, _ = fw.Write(fall.bodyData)                     //nolint:errcheck
				_ = w.Close()                                      //nolint:errcheck

				anfrage = httptest.NewRequest(fall.method, pfad, &b)
				anfrage.Header.Set("Content-Type", w.FormDataContentType())
			} else if fall.contentType == "multipart/form-data" && len(fall.bodyData) == 0 {
				var b bytes.Buffer
				w := multipart.NewWriter(&b)
				_ = w.Close() //nolint:errcheck
				anfrage = httptest.NewRequest(fall.method, pfad, &b)
				anfrage.Header.Set("Content-Type", w.FormDataContentType())
			} else {
				anfrage = httptest.NewRequest(fall.method, pfad, nil)
			}
			// Den Platzhalter {id} füllt im Betrieb der Mux (api_routen.go).
			anfrage.SetPathValue("id", fall.id)

			w := httptest.NewRecorder()

			tueren.CoverHochladen()(w, anfrage)

			if w.Code != fall.expectedStatus {
				t.Errorf("CoverHochladen: Status %d, erwartet %d: %s", w.Code, fall.expectedStatus, w.Body.String())
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expectations: %s", err)
			}
		})
	}

	// Clean up created upload files during tests
	dateipfade, _ := filepath.Glob("uploads/cover_" + uploadTestBuchID + "_*.jpg") //nolint:errcheck
	for _, f := range dateipfade {
		_ = os.Remove(f) //nolint:errcheck
	}
}

// Lässt sich das Cover nicht ablegen, sagt die Antwort es mit derselben Meldung wie „Cover neu
// holen“ statt der eines Serverfehlers, und die Ursache steht als Fehler im Log.
// /uploads/ lässt den Browser ein Cover ein Jahr behalten (Uploads): Ein zweites Bild für denselben
// Titel braucht einen neuen Namen, auch wenn es in derselben Sekunde kommt.
func TestSpeichereHochgeladenesCover_JedesMalEinNeuerName(t *testing.T) {
	t.Chdir(t.TempDir())
	erstes, ok := speichereHochgeladenesCover(httptest.NewRecorder(), "titel-1", []byte("erstes"), ".webp")
	if !ok {
		t.Fatal("erstes Cover nicht gespeichert")
	}
	zweites, ok := speichereHochgeladenesCover(httptest.NewRecorder(), "titel-1", []byte("zweites"), ".webp")
	if !ok {
		t.Fatal("zweites Cover nicht gespeichert")
	}
	if erstes == zweites {
		t.Fatalf("beide Cover unter %s: Wer das erste geladen hat, sähe das zweite ein Jahr lang nicht", erstes)
	}
	inhalt, err := os.ReadFile(filepath.Join("uploads", filepath.Base(erstes)))
	if err != nil || string(inhalt) != "erstes" {
		t.Errorf("unter %s liegt %q (%v), erwartet das erste Bild", erstes, inhalt, err)
	}
}

func TestSpeichereHochgeladenesCover_AblageGesperrt(t *testing.T) {
	t.Chdir(t.TempDir())
	// Eine Datei, wo der Ordner der Cover hingehört: Das Ablegen scheitert auch für root.
	if err := os.WriteFile(coverablage.Wurzel, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var protokoll bytes.Buffer
	vorher := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&protokoll, nil)))
	t.Cleanup(func() { slog.SetDefault(vorher) })

	w := httptest.NewRecorder()
	if _, ok := speichereHochgeladenesCover(w, "test-id", erzeugeTestbild("jpeg", 10, 10), ".jpg"); ok {
		t.Fatal("das Ablegen gelang, obwohl an der Stelle des Ordners eine Datei liegt")
	}
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "ließ sich auf dem Server aber nicht speichern") {
		t.Errorf("Antwort %d %s", w.Code, w.Body.String())
	}
	if !strings.Contains(protokoll.String(), "level=ERROR") || !strings.Contains(protokoll.String(), "Datei nicht gespeichert") {
		t.Errorf("keine Fehlerzeile im Log: %s", protokoll.String())
	}
}
