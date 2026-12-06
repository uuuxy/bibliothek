package katalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Wer in der Buchakte ein gesperrtes, bestelltes oder verlorenes Exemplar auf „Verfügbar“
// stellt, gibt es dem, der auf den Titel wartet, wie bei einer Rückgabe: Die Vormerkung wird
// abholbereit, und die Antwort nennt ihn fürs Abholfach. War es schon verfügbar, teilt das
// Speichern nichts zu.
func TestExemplarStatus_VerfuegbarBedientWartenden(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := t.Context()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	handler := srv.ExemplarStatusAendern(repository.NewKatalogAbfragen(pool), repository.NewBescheidAbfragen(pool))
	bearbeiter := testdaten.LegeBearbeiterAn(t, pool)

	for _, f := range []struct {
		name, vorher string
		zuteilen     bool
	}{
		{"gesperrt", `ist_ausleihbar = false, zustand_notiz = 'Wasserschaden'`, true},
		{"bestellt", `ist_ausleihbar = false, bestellstatus = 'im_zulauf'`, true},
		{"verloren", `ist_ausleihbar = false, ist_ausgesondert = true, aussonderung_grund = 'VERLUST'`, true},
		{"verfuegbar", `ist_ausleihbar = true`, false},
	} {
		t.Run(f.name, func(t *testing.T) {
			titelID := testdaten.LegeTitelMitSignaturAn(t, pool, "Warte-"+f.name, "War "+f.name)
			exemplarID := testdaten.LegeExemplarAn(t, pool, titelID, "WAR-"+f.name, true, "")
			if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET `+f.vorher+` WHERE id = $1`, exemplarID); err != nil {
				t.Fatalf("Stand vorher: %v", err)
			}
			schuelerID := testdaten.LegeSchuelerMitNamenAn(t, pool, "S-WAR-"+f.name, "Anna", "Warte", "07B", 2031)
			if _, err := pool.Exec(ctx, `INSERT INTO vormerkungen (titel_id, schueler_id, status) VALUES ($1, $2, 'wartend')`,
				titelID, schuelerID); err != nil {
				t.Fatalf("Vormerkung anlegen: %v", err)
			}

			req := httptest.NewRequest(http.MethodPut, "/api/buecher/exemplare/"+exemplarID+"/status",
				strings.NewReader(`{"ist_ausleihbar":true,"ist_ausgesondert":false,"zustand_notiz":""}`))
			req.SetPathValue("id", exemplarID)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, tuertest.AlsKonto(req, bearbeiter))
			if rec.Code != http.StatusOK {
				t.Fatalf("Status %d, erwartet 200: %s", rec.Code, rec.Body.String())
			}
			var antwort struct {
				AbholfachFuer string `json:"abholfach_fuer"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
				t.Fatalf("Antwort unlesbar (%s): %v", rec.Body.String(), err)
			}
			var status string
			if err := pool.QueryRow(ctx, `SELECT status FROM vormerkungen WHERE schueler_id = $1`, schuelerID).Scan(&status); err != nil {
				t.Fatalf("Vormerkung lesen: %v", err)
			}
			soll, sollStatus := "", "wartend"
			if f.zuteilen {
				soll, sollStatus = "Anna Warte, 07B", "abholbereit"
			}
			if antwort.AbholfachFuer != soll || status != sollStatus {
				t.Errorf("Abholfach für %q, Vormerkung %q; erwartet %q und %q", antwort.AbholfachFuer, status, soll, sollStatus)
			}
		})
	}
}
