package katalogdienste

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bibliothek/internal/pkg/coverablage"
)

func TestSpeichereCoverDatei(t *testing.T) {
	// Im vorübergehenden Verzeichnis, nicht im Verzeichnis des Pakets: Ein Test, der
	// internal/katalogdienste/uploads im Repository anlegt und wieder löscht, stört die Ratschen
	// in pruefung/, die parallel den Baum lesen (WalkDir) und über das verschwundene
	// Verzeichnis stolpern („open internal/katalogdienste/uploads: no such file").
	t.Chdir(t.TempDir())

	t.Run("successful save", func(t *testing.T) {
		ergebnis, err := speichereCoverDatei([]byte("dummy data"), "1234567890", ".webp")
		if err != nil {
			t.Fatalf("speichereCoverDatei(…): %v", err)
		}
		if !strings.HasPrefix(ergebnis, "/uploads/cover_auto_1234567890_") {
			t.Errorf("speichereCoverDatei(…) = %s, erwartet den Anfang /uploads/cover_auto_1234567890_", ergebnis)
		}
		if !strings.HasSuffix(ergebnis, ".webp") {
			t.Errorf("speichereCoverDatei(…) = %s, erwartet die Endung .webp", ergebnis)
		}

		// Die Datei muss bestehen.
		lokalerPfad := filepath.Join(".", ergebnis)
		if _, err := os.Stat(lokalerPfad); os.IsNotExist(err) {
			t.Errorf("Datei %s fehlt nach speichereCoverDatei(…)", lokalerPfad)
		}
	})

	// Der Name kommt aus dem Inhalt: Dieselbe Abfrage legt keine zweite Datei ab, ein
	// anderes Bild bekommt einen anderen Namen.
	t.Run("derselbe Inhalt, dieselbe Datei", func(t *testing.T) {
		speichere := func(inhalt string) string {
			t.Helper()
			pfad, err := speichereCoverDatei([]byte(inhalt), "9783551551672", ".webp")
			if err != nil {
				t.Fatalf("speichereCoverDatei(%q): %v", inhalt, err)
			}
			return pfad
		}
		erste, wieder, anderes := speichere("bild eins"), speichere("bild eins"), speichere("bild zwei")
		if erste == "" || erste != wieder {
			t.Errorf("zweimal derselbe Inhalt: %q und %q", erste, wieder)
		}
		if anderes == erste {
			t.Errorf("ein anderes Bild trägt denselben Namen %q", anderes)
		}
		dateien, err := filepath.Glob(filepath.Join("uploads", "cover_auto_9783551551672_*"))
		if err != nil || len(dateien) != 2 {
			t.Errorf("Dateien zur ISBN: %v (%v), erwartet zwei", dateien, err)
		}
	})

	t.Run("path traversal attempt in isbn is sanitized", func(t *testing.T) {
		ergebnis, err := speichereCoverDatei([]byte("dummy data"), "../../../etc/passwd", ".webp")
		if err != nil {
			t.Fatalf("speichereCoverDatei(…): %v", err)
		}
		if !strings.HasPrefix(ergebnis, "/uploads/cover_auto_passwd_") {
			t.Errorf("speichereCoverDatei(…, \"../../../etc/passwd\", …) = %s, erwartet den bereinigten Namen /uploads/cover_auto_passwd_…", ergebnis)
		}
	})
}

func TestSpeichereCoverLokal(t *testing.T) {
	ctx := context.Background()
	t.Chdir(t.TempDir()) // siehe TestSpeichereCoverDatei

	t.Run("invalid image data fails decode", func(t *testing.T) {
		client := &http.Client{
			Transport: &mockTransport{
				roundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
					antwort := &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(bytes.NewReader([]byte("not an image"))),
						Header:     make(http.Header),
					}
					antwort.Header.Set("Content-Type", "image/jpeg")
					return antwort, nil
				},
			},
		}
		ergebnis, err := speichereCoverLokal(ctx, client, "OpenLibrary", "https://covers.openlibrary.org/b/id/1-L.jpg", "123")
		if ergebnis != "" {
			t.Errorf("speichereCoverLokal(…) = %s, erwartet leer", ergebnis)
		}
		// Ein unlesbares Bild ist kein Buch ohne Cover: Die Quelle hat etwas anderes geschickt.
		var ausfall *CoverAusfallFehler
		if !errors.As(err, &ausfall) || ausfall.Unerreichbar {
			t.Errorf("Hindernis %v, erwartet: OpenLibrary hat etwas anderes als ein Bild geschickt", err)
		}
	})

	t.Run("small image is ignored", func(t *testing.T) {
		bild := image.NewRGBA(image.Rect(0, 0, 5, 5))
		var puffer bytes.Buffer
		if err := png.Encode(&puffer, bild); err != nil {
			t.Fatalf("png encode: %v", err)
		}

		client := &http.Client{
			Transport: &mockTransport{
				roundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
					antwort := &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(bytes.NewReader(puffer.Bytes())),
						Header:     make(http.Header),
					}
					antwort.Header.Set("Content-Type", "image/png")
					return antwort, nil
				},
			},
		}
		ergebnis, err := speichereCoverLokal(ctx, client, "OpenLibrary", "https://covers.openlibrary.org/b/id/1-L.jpg", "123")
		if ergebnis != "" || err != nil {
			t.Errorf("speichereCoverLokal(…) bei kleinem Bild = %q, %v, erwartet leer ohne Hindernis (Platzhalter)", ergebnis, err)
		}
	})

	t.Run("valid large image is saved", func(t *testing.T) {
		bild := image.NewRGBA(image.Rect(0, 0, 15, 15))
		for x := 0; x < 15; x++ {
			for y := 0; y < 15; y++ {
				bild.Set(x, y, color.RGBA{255, 0, 0, 255})
			}
		}
		var puffer bytes.Buffer
		if err := png.Encode(&puffer, bild); err != nil {
			t.Fatalf("png encode: %v", err)
		}

		client := &http.Client{
			Transport: &mockTransport{
				roundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
					antwort := &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(bytes.NewReader(puffer.Bytes())),
						Header:     make(http.Header),
					}
					antwort.Header.Set("Content-Type", "image/png")
					return antwort, nil
				},
			},
		}
		ergebnis, err := speichereCoverLokal(ctx, client, "OpenLibrary", "https://covers.openlibrary.org/b/id/1-L.jpg", "123")
		if err != nil {
			t.Fatalf("speichereCoverLokal(…): %v", err)
		}
		if !strings.HasPrefix(ergebnis, "/uploads/cover_auto_123_") {
			t.Errorf("speichereCoverLokal(…) = %s, erwartet den Anfang /uploads/cover_auto_123_", ergebnis)
		}
		// Die Datei liegt direkt in uploads/: Nur von dort liefert /uploads/ aus, und mit einer
		// Adresse im Unterordner zeigte die Oberfläche für den Titel kein Cover.
		datei := strings.TrimPrefix(ergebnis, "/")
		if filepath.Dir(datei) != coverablage.Wurzel {
			t.Errorf("abgelegt unter %s, erwartet direkt in %s/", datei, coverablage.Wurzel)
		}
		if info, err := os.Stat(datei); err != nil || info.Size() == 0 {
			t.Errorf("die Adresse %s zeigt auf keine Datei mit Inhalt (%v)", ergebnis, err)
		}
	})
}
