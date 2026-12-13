package katalogdienste

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"path/filepath"

	"bibliothek/internal/pkg/coverablage"
	"bibliothek/internal/pkg/coverquelle"
)

// ErrCoverNichtGespeichert heißt: Ein Cover kam an, ließ sich in uploads/ aber nicht ablegen.
var ErrCoverNichtGespeichert = errors.New("cover nicht gespeichert")

// CoverAusfallFehler sagt, warum eine Quelle kein Cover geliefert hat, ohne dass sie gesagt hat,
// sie habe keins: Sie war nicht erreichbar, oder statt des Bildes kam etwas anderes, etwa die
// Seite eines Filters.
type CoverAusfallFehler struct {
	Quelle       string // DNB, Google Books oder OpenLibrary, wie die Meldungen sie nennen
	Unerreichbar bool   // keine Antwort; sonst kam statt des Bildes etwas anderes
	Ursache      error
}

func (f *CoverAusfallFehler) Error() string {
	return fmt.Sprintf("cover von %s nicht angekommen: %v", f.Quelle, f.Ursache)
}

func (f *CoverAusfallFehler) Unwrap() error { return f.Ursache }

// coverHindernis hält fest, was einem Cover im Weg stand: den ersten Ausfall einer Quelle oder,
// vorrangig, ein Cover, das sich nicht ablegen ließ.
type coverHindernis struct{ err error }

func (h *coverHindernis) merke(err error) {
	if err != nil && (h.err == nil || errors.Is(err, ErrCoverNichtGespeichert)) {
		h.err = err
	}
}

// speichereCoverDatei schreibt das aufbereitete Cover in uploads/ und liefert den
// öffentlichen Pfad. Der Name trägt die ISBN und eine Prüfsumme des Inhalts:
// Dieselbe Abfrage legt dieselbe Datei ab statt bei jedem Mal eine weitere, und ein anderes
// Bild bekommt einen anderen Namen, sodass kein Browser das alte weiter zeigt.
func speichereCoverDatei(fertig []byte, isbn, endung string) (string, error) {
	summe := sha256.Sum256(fertig)
	dateiname := fmt.Sprintf(coverablage.PraefixGeholt+"%s_%x%s", filepath.Base(isbn), summe[:6], endung)

	if coverablage.IstVorhanden(dateiname) {
		return "/uploads/" + dateiname, nil
	}
	if err := coverablage.Schreibe(dateiname, fertig); err != nil {
		return "", fmt.Errorf("%w: %w", ErrCoverNichtGespeichert, err)
	}
	return "/uploads/" + dateiname, nil
}

// speichereCoverLokal holt das Cover von einer Adresse im Netz, legt es in uploads/ ab und
// liefert den lokalen Pfad. "" ohne Fehler heißt, die Quelle hat keins; ein CoverAusfallFehler
// oder ErrCoverNichtGespeichert, dass offen ist, ob sie eins hat, oder dass es nicht abgelegt
// wurde. Die Regeln des Abrufs stehen in coverquelle.Hole und gelten ebenso für die Anzeige im
// Katalog.
//
// Geloggt wird hier, weil nicht jeder Aufrufer das Hindernis meldet: Beim Anlegen eines Titels
// bleibt nur das Cover leer.
func speichereCoverLokal(ctx context.Context, client *http.Client, quelle, coverURL, isbn string) (string, error) {
	fertig, err := coverquelle.Hole(ctx, client, coverURL, coverquelle.IstErsatzbild)
	if errors.Is(err, coverquelle.ErrKeinCover) {
		return "", nil
	}
	if err != nil {
		// Der Client meldet jedes Scheitern der Verbindung als *url.Error, auch eine Frist und ein
		// abgewiesenes Zertifikat; was danach scheitert, hat geantwortet.
		var verbindung *url.Error
		slog.Warn("Cover-Download: kein Cover übernommen", "quelle", quelle, "url", coverURL, "fehler", err)
		return "", &CoverAusfallFehler{Quelle: quelle, Unerreichbar: errors.As(err, &verbindung), Ursache: err}
	}
	lokal, err := speichereCoverDatei(fertig, isbn, ".webp")
	if err != nil {
		slog.Error("Cover-Download: Datei nicht gespeichert", "fehler", err)
		return "", err
	}
	return lokal, nil
}
