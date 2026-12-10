package inventurlauf

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Fehlt beim Abschluss ein Buch, das für einen Wartenden im Abholfach lag, wartet er wieder; wird es
// gefunden, liegt es wieder für ihn bereit. Beide Male ändert sich seine Akte, und die Meldung geht an
// alle Arbeitsplätze. Ein Abschluss ohne Verlust oder mit einem Verlust aus dem Regal bleibt still.
// Im Bereich liegt ein Buch aus dem Abholfach nur, wenn seine Abholfrist vor dem Beginn des Laufs ablief
// und der stündliche Lauf es noch nicht freigegeben hat (InventurBereich.bedingung).
func TestInventurAbholfach_AbschlussUndFundMeldenDenWartenden(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE inventur_sessions RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("Sessions leeren: %v", err)
	}
	testdaten.LeereBestandsdaten(t, pool)
	broker, rundrufeNach := tuertest.HoereRundrufe(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Broker: broker}}
	bearbeiter := testdaten.LegeBearbeiterAn(t, pool)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	sigVollstaendig, sigRegal, sigFach := "INV-AF-Voll-"+suffix, "INV-AF-Regal-"+suffix, "INV-AF-Fach-"+suffix
	testdaten.LegeExemplarMitSignaturAn(t, pool, sigVollstaendig, "B-AF-V-"+suffix)
	testdaten.LegeExemplarMitSignaturAn(t, pool, sigRegal, "B-AF-R-"+suffix)
	imFach := testdaten.LegeExemplarMitSignaturAn(t, pool, sigFach, "B-AF-F-"+suffix)
	wartend := testdaten.LegeSchuelerAn(t, pool, "INV-AF-"+suffix, "Wartekind", "05B")
	if _, err := pool.Exec(ctx, `
		INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis)
		SELECT titel_id, $2, 'abholbereit', id, now() - interval '1 hour' FROM buecher_exemplare WHERE id = $1`,
		imFach, wartend); err != nil {
		t.Fatalf("Abholfach: %v", err)
	}
	vormerkung := func() string {
		t.Helper()
		var status string
		if err := pool.QueryRow(ctx, `SELECT status FROM vormerkungen WHERE schueler_id = $1`, wartend).Scan(&status); err != nil {
			t.Fatalf("Vormerkung lesen: %v", err)
		}
		return status
	}

	invRepo := repository.NewInventurAbfragen(pool)
	vollstaendig, err := invRepo.LegeLaufAn(ctx, "signature", repository.InventurBereich{Signatur: &sigVollstaendig}, "Vollständig", "")
	if err != nil {
		t.Fatalf("Lauf anlegen: %v", err)
	}
	regal, err := invRepo.LegeLaufAn(ctx, "signature", repository.InventurBereich{Signatur: &sigRegal}, "Regal", "")
	if err != nil {
		t.Fatalf("Lauf anlegen: %v", err)
	}
	fach, err := invRepo.LegeLaufAn(ctx, "signature", repository.InventurBereich{Signatur: &sigFach}, "Abholfach", "")
	if err != nil {
		t.Fatalf("Lauf anlegen: %v", err)
	}
	if rec := inventurScan(t, srv, vollstaendig.ID, "B-AF-V-"+suffix); rec.Code != http.StatusOK {
		t.Fatalf("Scan = %d: %s", rec.Code, rec.Body.String())
	}

	nurAenderungFuerAlle := func(rundrufe []string) bool {
		return len(rundrufe) == 1 && strings.Contains(rundrufe[0], `"event":"aenderung"`) && !strings.Contains(rundrufe[0], "student_id")
	}
	for _, f := range []struct {
		name, laufID string
		meldet       bool
		vormerkung   string
	}{
		{"Abschluss ohne Verlust", vollstaendig.ID, false, "abholbereit"},
		{"Abschluss, ein Buch im Regal fehlt", regal.ID, false, "abholbereit"},
		{"Abschluss, das Buch im Abholfach fehlt", fach.ID, true, "wartend"},
	} {
		rundrufe := rundrufeNach(func() {
			if rec := inventurPost(t, srv.InventurAbschliessen(), "/api/inventur/finish", f.laufID, bearbeiter); rec.Code != http.StatusOK {
				t.Fatalf("%s = %d: %s", f.name, rec.Code, rec.Body.String())
			}
		})
		if f.meldet != nurAenderungFuerAlle(rundrufe) || (!f.meldet && len(rundrufe) != 0) {
			t.Errorf("%s: Rundrufe %q, erwartet eine Meldung an alle: %t", f.name, rundrufe, f.meldet)
		}
		if s := vormerkung(); s != f.vormerkung {
			t.Errorf("%s: Vormerkung %q, erwartet %q", f.name, s, f.vormerkung)
		}
	}

	rundrufe := rundrufeNach(func() {
		req := httptest.NewRequest(http.MethodPost, "/api/buecher/exemplare/"+imFach+"/gefunden", nil)
		req.SetPathValue("id", imFach)
		rec := httptest.NewRecorder()
		srv.FundMelden().ServeHTTP(rec, tuertest.AlsKonto(req, bearbeiter))
		if rec.Code != http.StatusOK {
			t.Fatalf("Fund = %d: %s", rec.Code, rec.Body.String())
		}
	})
	if !nurAenderungFuerAlle(rundrufe) {
		t.Errorf("Fund: Rundrufe %q, erwartet eine Meldung an alle", rundrufe)
	}
	if s := vormerkung(); s != "abholbereit" {
		t.Errorf("Fund: Vormerkung %q, erwartet abholbereit", s)
	}
}
