package portal

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Löscht die Bibliothek den Titel, während eine Lehrkraft ihn reserviert, wartet die Reservierung
// auf das Löschen und sagt danach wie bei einer unbekannten Kennung, dass es ihn nicht gibt.
func TestKlassensatzReservierungAnlegen_TitelWirdGeradeGeloescht(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	konto := testdaten.LegeKollegiumskontoAn(t, pool, "geloescht@test.invalid")
	titel := testdaten.LegeTitelAn(t, pool, "Geht")
	testdaten.LegeExemplarAn(t, pool, titel, "BC-GEHT", true, "")

	loeschen, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(ctx, loeschen)
	if _, err := loeschen.Exec(ctx, `DELETE FROM buecher_titel WHERE id = $1`, titel); err != nil {
		t.Fatalf("Titel löschen: %v", err)
	}
	var sperrer int
	if err := loeschen.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&sperrer); err != nil {
		t.Fatal(err)
	}

	fertig := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		rec := httptest.NewRecorder()
		req := tuertest.JSONPost("/api/reservierungen/klassensatz", fmt.Sprintf(`{"titel_id":%q,"klasse":"07A","anzahl":1}`, titel))
		srv.KlassensatzReservierungAnlegen()(rec, sitzungVon(req, konto))
		fertig <- rec
	}()
	for frist := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM pg_stat_activity WHERE $1 = ANY (pg_blocking_pids(pid))`, sperrer) > 0 {
			break
		}
		if time.Now().After(frist) {
			t.Fatal("die Reservierung wartet nicht auf das Löschen")
		}
	}
	if err := loeschen.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	rec := <-fertig
	if rec.Code != http.StatusNotFound {
		t.Fatalf("Status %d, erwartet 404: %s", rec.Code, rec.Body.String())
	}
	if meldung := tuertest.Fehlermeldung(t, rec); meldung != tuer.MeldungTitelNichtGefunden {
		t.Errorf("Meldung %q, erwartet %q", meldung, tuer.MeldungTitelNichtGefunden)
	}
}
