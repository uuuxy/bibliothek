package system

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/repository"
	"bibliothek/internal/tuertest"

	"github.com/pashagolub/pgxmock/v6"
)

// Der Einstellungs-Endpunkt dekodiert streng: Ein Feld, das der Patch nicht kennt, ist
// ein Fehler (400) und kein stiller Verlust.
//
// Ein eigener Test und nicht der Paritäts-Ratsche nebenan überlassen: Sie prüft den Code von heute
// (Kategorien gegen Struct) und sagt nichts über einen anderen Absender, eine alte Oberfläche im
// Browser-Cache, ein Skript, eine zweite Oberfläche. Genau deren stiller Verlust ist die
// teuerste Fehlerklasse dieses Projekts: 200 zurück, nichts gespeichert, „erfolgreich" auf dem
// Bildschirm.
func TestEinstellungenSchreiben_UnbekanntesFeldWirdAbgelehnt(t *testing.T) {
	faelle := []struct {
		name    string
		rumpf   string
		erwarte int
	}{
		{
			name:    "bekanntes Feld",
			rumpf:   `{"lesehistorie_tage": 120}`,
			erwarte: http.StatusOK,
		},
		{
			name:    "unbekanntes Feld allein",
			rumpf:   `{"lesehistorie_tag": 120}`,
			erwarte: http.StatusBadRequest,
		},
		{
			// Der gefährliche Fall: Ein Teil kommt an, ein Teil verschwindet. Ohne
			// strenge Prüfung wäre das eine 200 mit halb gespeicherten Einstellungen.
			name:    "bekanntes und unbekanntes Feld gemischt",
			rumpf:   `{"lesehistorie_tage": 120, "smtp_host": "mail.example.org"}`,
			erwarte: http.StatusBadRequest,
		},
	}

	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			repo := &einstellungsAttrappe{}
			w := speichereAlsAdmin(t, &tuer.Basis{}, repo, f.rumpf)

			if w.Code != f.erwarte {
				t.Errorf("Status %d, erwartet %d — Antwort: %s", w.Code, f.erwarte, w.Body.String())
			}
			if f.erwarte == http.StatusBadRequest && repo.gespeichert {
				t.Error("bei abgelehntem Rumpf darf nichts gespeichert werden")
			}
		})
	}
}

// speichereAlsAdmin schickt rumpf mit der Sitzung eines Admins an PUT /api/einstellungen. Die
// Datenbank der Türen ist eine Attrappe, die nur den Eintrag ins Verwaltungsprotokoll annimmt,
// den ein gelungenes Speichern schreibt.
func speichereAlsAdmin(t *testing.T, basis *tuer.Basis, repo *einstellungsAttrappe, rumpf string) *httptest.ResponseRecorder {
	t.Helper()
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}
	t.Cleanup(mock.Close)
	mock.ExpectExec("INSERT INTO audit_logs").
		WithArgs("admin", "UPDATE_SETTINGS", pgxmock.AnyArg(), pgxmock.AnyArg()).
		WillReturnResult(pgxmock.NewResult("INSERT", 1)).Maybe()
	basis.DB = &db.Verbindung{Pool: mock}

	req := tuertest.AlsKonto(httptest.NewRequest(http.MethodPut, "/api/einstellungen", strings.NewReader(rumpf)), "admin")
	rec := httptest.NewRecorder()
	(&Tueren{Basis: basis}).EinstellungenSchreiben(repo).ServeHTTP(rec, req)
	return rec
}

// einstellungsAttrappe merkt sich nur, ob gespeichert wurde.
type einstellungsAttrappe struct {
	gespeichert bool
}

func (a *einstellungsAttrappe) Schreibe(ctx context.Context, p *repository.EinstellungenPatch) error {
	a.gespeichert = true
	return nil
}
