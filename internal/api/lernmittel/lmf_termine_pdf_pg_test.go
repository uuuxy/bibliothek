package lernmittel

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pdftest"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// „Als PDF" im Planer ist das Blatt, das die Schulleitung abnimmt. Darauf stehen die Pläne, die
// der Planer zeigt, auch als Entwurf: je Art der neueste, solange er nicht vorbei ist. Die Ausgabe
// des Vorjahres stünde sonst mit der nächsten in einem Abschnitt.
func TestLMFPlanPDF_DerPlanerDrucktWasErZeigt(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	raeume := func() { pgtest.RaeumeAuf(t, pool, `DELETE FROM lmf_plaene`) }
	raeume()
	t.Cleanup(raeume)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	stelleUhr := func(zeitpunkt string) {
		t.Helper()
		jetzt, err := time.ParseInLocation("2006-01-02 15:04", zeitpunkt, schulzeit.Zone())
		if err != nil {
			t.Fatal(err)
		}
		srv.Uhr = func() time.Time { return jetzt }
	}
	speichere := func(art, rumpf string) {
		t.Helper()
		if rec := lmfPlanAufruf(t, srv, http.MethodPut, art, rumpf); rec.Code != http.StatusOK {
			t.Fatalf("%s speichern: %d %s", art, rec.Code, rec.Body.String())
		}
	}
	pruefeBlatt := func(wann string, erwartet ...string) {
		t.Helper()
		stelleUhr(wann)
		termine, err := srv.lmfPlanFuerPDF(context.Background(), repository.NewLMFAbfragen(pool), true)
		if err != nil {
			t.Fatal(err)
		}
		var zeilen []string
		for _, z := range termine {
			zeilen = append(zeilen, fmt.Sprintf("%s, %d. Std.: %s", z.Datum, z.Stunde, z.Vermerk))
		}
		if diff := cmp.Diff(erwartet, zeilen); diff != "" {
			t.Errorf("Blatt am %s (-erwartet +ist):\n%s", wann, diff)
		}
	}

	stelleUhr("2026-08-03 10:00")
	speichere("ausgabe", `{"erster_tag":"2026-08-10","startstunde":2,"stunden_je_tag":6,"zeilen":[{"vermerk":"alte Ausgabe"}]}`)
	if rec := lmfPlanAufruf(t, srv, http.MethodPost, "ausgabe", ""); rec.Code != http.StatusOK {
		t.Fatalf("Ausgabe 2026 veröffentlichen: %d %s", rec.Code, rec.Body.String())
	}
	stelleUhr("2027-04-15 10:00")
	speichere("rueckgabe", `{"letzter_tag":"2027-06-24","letzte_stunde":4,"stunden_je_tag":6,"zeilen":[{"vermerk":"Tausch A"},{"vermerk":"Tausch B"}]}`)
	tausch := []string{"2027-06-24, 3. Std.: Tausch A", "2027-06-24, 4. Std.: Tausch B"}
	pruefeBlatt("2027-04-15 10:00", tausch...)

	// Die Zeile mit dem festen Platz steht im Planer zuerst, auf dem Blatt zu ihrer Stunde.
	speichere("ausgabe", `{"erster_tag":"2027-08-09","startstunde":2,"stunden_je_tag":6,
		"zeilen":[{"vermerk":"fester Platz","fest":{"datum":"2027-08-09","stunde":4}},{"vermerk":"Ausgabe A"}]}`)
	ausgabe := []string{"2027-08-09, 2. Std.: Ausgabe A", "2027-08-09, 4. Std.: fester Platz"}
	pruefeBlatt("2027-05-10 10:00", slices.Concat(tausch, ausgabe)...)
	pruefeBlatt("2027-06-24 23:30", slices.Concat(tausch, ausgabe)...)
	pruefeBlatt("2027-06-25 00:30", ausgabe...)

	// Oben auf dem Blatt steht die Schule aus den Einstellungen.
	testdaten.SetzeBescheidAngaben(t, pool)
	blatt := httptest.NewRecorder()
	srv.LMFPlanPDF(true)(blatt, httptest.NewRequest(http.MethodGet, "/api/lmf-termine/entwurf/pdf", nil))
	if blatt.Code != http.StatusOK {
		t.Fatalf("PDF des Planers: %d %s", blatt.Code, blatt.Body.String())
	}
	if texte := pdftest.TexteInReihenfolge(t, blatt.Body.Bytes()); texte[0] != "Testschule" {
		t.Errorf("der Plan beginnt mit %q, erwartet den Namen der Schule", texte[0])
	}

	pruefeBlatt("2027-08-10 08:00")
	rec := httptest.NewRecorder()
	srv.LMFPlanPDF(true)(rec, httptest.NewRequest(http.MethodGet, "/api/lmf-termine/entwurf/pdf", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("PDF ohne aktuellen Plan: %d, erwartet 404", rec.Code)
	}
}
