package druck

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"syscall"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
)

// geschlossen ist die Antwort an ein Fenster, das es nicht mehr gibt.
type geschlossen struct{ http.ResponseWriter }

func (geschlossen) Write([]byte) (int, error) { return 0, syscall.EPIPE }

// Schließt jemand das Fenster, während der Bogen noch übertragen wird, ist das kein Fehler des
// Servers (docs/STIL.md 11): Er stünde sonst in der Alarm-Mail.
func TestEtikettenboegen_AbgebrocheneUebertragung(t *testing.T) {
	pool := pgtest.Pool(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	for name, fall := range map[string]struct {
		tuer  http.HandlerFunc
		rumpf string
	}{
		"Buch-Etiketten": {srv.Etikettenbogen(),
			`{"formatId": "standard_52", "startPosition": 1, "items": [{"BarcodeID": "B-1", "Titel": "Momo", "Autor": "Ende"}]}`},
		"Schüler-Etiketten": {srv.SchuelerEtiketten(repository.NewLeserAbfragen(pool)), `{"muster": true}`},
	} {
		t.Run(name, func(t *testing.T) {
			var protokoll bytes.Buffer
			vorher := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&protokoll, nil)))
			t.Cleanup(func() { slog.SetDefault(vorher) })

			fall.tuer(geschlossen{httptest.NewRecorder()}, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(fall.rumpf)))

			if zeilen := protokoll.String(); !strings.Contains(zeilen, "level=WARN") || strings.Contains(zeilen, "level=ERROR") {
				t.Errorf("Log = %q, erwartet eine Warnung und keinen Fehler", zeilen)
			}
		})
	}
}
