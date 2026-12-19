package portal

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// eigeneAusleihe ist, was „Deine Ausleihen“ an einer Zeile der Antwort unterscheidet.
type eigeneAusleihe struct {
	Titel     string `json:"titel"`
	IstGeraet bool   `json:"ist_geraet"`
}

// „Deine Ausleihen“ zeigt die offenen Ausleihen der angemeldeten Person, Bücher und Geräte, die
// jüngste zuerst. Fremde und zurückgegebene fehlen, auch wenn die Adresse einen anderen nennt.
func TestEigeneAusleihen_NurOffeneDerAngemeldetenPerson(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	konto := testdaten.LegeKollegiumskontoAn(t, pool, "ausleihen-a@test.invalid")
	leser := leserZumKonto(t, pool, konto)
	fremderLeser := leserZumKonto(t, pool, testdaten.LegeKollegiumskontoAn(t, pool, "ausleihen-b@test.invalid"))

	frist := time.Now().AddDate(1, 0, 0)
	testdaten.LegeAusleiheAmTagAn(t, pool, leser, "Die Physiker", time.Now().AddDate(0, 0, -30), frist)
	testdaten.LegeAusleiheMitFristAn(t, pool, fremderLeser, "Fremdes Buch", frist)
	zurueck := testdaten.LegeAusleiheMitFristAn(t, pool, leser, "Schon zurück", frist)
	if _, err := pool.Exec(ctx, `UPDATE ausleihen SET rueckgabe_am = now() WHERE id = $1`, zurueck); err != nil {
		t.Fatalf("Rückgabe eintragen: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		WITH geraet AS (INSERT INTO geraete (modellname, barcode_id) VALUES ('Tablet 3', 'G-TABLET-3') RETURNING id)
		INSERT INTO ausleihen (geraet_id, schueler_id, rueckgabe_frist, ist_handapparat)
		SELECT id, $1, $2, true FROM geraet`, leser, frist); err != nil {
		t.Fatalf("Ausleihe des Geräts anlegen: %v", err)
	}

	rec := rufeEigeneAusleihen(t, srv, konto, "?leser_id="+fremderLeser)
	var ist []eigeneAusleihe
	if err := json.Unmarshal(rec.Body.Bytes(), &ist); err != nil {
		t.Fatalf("Antwort unlesbar: %v / %s", err, rec.Body.String())
	}
	erwartet := []eigeneAusleihe{{Titel: "Tablet 3", IstGeraet: true}, {Titel: "Die Physiker"}}
	if diff := cmp.Diff(erwartet, ist); diff != "" {
		t.Errorf("EigeneAusleihen (-erwartet +ist):\n%s", diff)
	}
}

// Wer nichts ausgeliehen hat, bekommt eine leere Liste, auch ein Konto, dessen Leserzeile
// gelöscht ist: Die Oberfläche zeigte sonst einen Fehler statt „Keine Ausleihen“.
func TestEigeneAusleihen_OhneAusleiheLeereListe(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	mitLeser := testdaten.LegeKollegiumskontoAn(t, pool, "ausleihen-leer@test.invalid")
	ohneLeser := testdaten.LegeKollegiumskontoAn(t, pool, "ausleihen-ohne-leser@test.invalid")
	if _, err := pool.Exec(context.Background(), `DELETE FROM leser WHERE id = $1`,
		leserZumKonto(t, pool, ohneLeser)); err != nil {
		t.Fatalf("Leserzeile löschen: %v", err)
	}

	for fall, konto := range map[string]string{"nichts ausgeliehen": mitLeser, "Konto ohne Leserzeile": ohneLeser} {
		if got := strings.TrimSpace(rufeEigeneAusleihen(t, srv, konto, "").Body.String()); got != "[]" {
			t.Errorf("EigeneAusleihen, %s = %s, erwartet []", fall, got)
		}
	}
}

// leserZumKonto liefert die Leserzeile, die jedes neue Konto von selbst bekommt.
func leserZumKonto(t *testing.T, pool *pgxpool.Pool, kontoID string) string {
	t.Helper()
	leserID, err := repository.LadeLeserIDVonKonto(context.Background(), pool, kontoID)
	if err != nil || leserID == "" {
		t.Fatalf("Leserzeile zum Konto: %q, %v", leserID, err)
	}
	return leserID
}

func rufeEigeneAusleihen(t *testing.T, srv *Tueren, kontoID, anhang string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	srv.EigeneAusleihen()(rec, sitzungVon(httptest.NewRequest(http.MethodGet, "/api/ausleihen/eigene"+anhang, nil), kontoID))
	if rec.Code != http.StatusOK {
		t.Fatalf("EigeneAusleihen: HTTP %d: %s", rec.Code, rec.Body.String())
	}
	return rec
}
