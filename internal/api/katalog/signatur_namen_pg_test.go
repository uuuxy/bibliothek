package katalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// Anlegen, Benennen und Löschen an den drei Türen: Jede Ablehnung nennt ihren Grund, und was
// angenommen wurde, steht in der Liste.
func TestSignaturNamen_Tueren(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	if _, err := pool.Exec(context.Background(), `TRUNCATE signatur_namen`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pgtest.RaeumeAuf(t, pool, `TRUNCATE signatur_namen`) })
	testdaten.LegeExemplarMitSignaturAn(t, pool, "Eng / Abc", "SIGN-1")
	// Aus der bisherigen Bibliothekssoftware kommen auch Kürzel, die sich hier nicht mehr anlegen ließen.
	langesKuerzel := strings.Repeat("L", 60)
	testdaten.LegeExemplarMitSignaturAn(t, pool, langesKuerzel, "SIGN-2")
	tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	const anlegen, benennen = http.MethodPost, http.MethodPut
	for _, f := range []struct {
		name, methode, signatur, bezeichnung string
		status                               int
		meldung                              string
	}{
		{"anlegen", anlegen, " Klima ", " Klima und Umwelt ", http.StatusCreated, ""},
		{"noch einmal, klein geschrieben", anlegen, "klima", "Anders", http.StatusConflict, "Diese Signatur gibt es schon"},
		{"anlegen, was an Büchern steht", anlegen, "Eng", "Englisch", http.StatusConflict, "Diese Signatur gibt es schon"},
		{"ohne Kürzel", anlegen, "  ", "Klima", http.StatusBadRequest, "Bitte ein Kürzel eintragen"},
		{"ohne Namen", anlegen, "Neu", "  ", http.StatusBadRequest, "Bitte einen Namen eintragen"},
		{"Kürzel zu lang", anlegen, strings.Repeat("ä", 51), "Lang", http.StatusBadRequest, "Das Kürzel ist zu lang"},
		{"Kürzel gerade noch", anlegen, strings.Repeat("ä", 50), "Lang", http.StatusCreated, ""},
		{"Name zu lang", anlegen, "Neu", strings.Repeat("ä", 101), http.StatusBadRequest, "Der Name ist zu lang"},
		{"mit der zweiten Zeile des Etiketts", anlegen, "Neu / Rah", "Neu", http.StatusBadRequest, "Das Kürzel darf keinen Schrägstrich"},
		{"Schrägstrich im Kürzel", anlegen, "Film/Dok", "Dokumentarfilm", http.StatusCreated, ""},
		{"benennen, was an Büchern steht", benennen, "Eng", "Englisch", http.StatusOK, ""},
		{"benennen, was lang aus der bisherigen Bibliothekssoftware kam", benennen, langesKuerzel, "Lang aus der bisherigen Bibliothekssoftware", http.StatusOK, ""},
		{"benennen, was es nicht gibt", benennen, "Xyz", "Nichts", http.StatusNotFound, "Diese Signatur gibt es nicht mehr"},
		{"benennen ohne Namen", benennen, "Eng", "", http.StatusBadRequest, "Bitte einen Namen eintragen"},
	} {
		rumpf, err := json.Marshal(signaturAnfrage{Signatur: f.signatur, Name: f.bezeichnung})
		if err != nil {
			t.Fatal(err)
		}
		tuerFunktion := tueren.SignaturAnlegen()
		if f.methode == benennen {
			tuerFunktion = tueren.SignaturBenennen()
		}
		rec := httptest.NewRecorder()
		tuerFunktion.ServeHTTP(rec, httptest.NewRequest(f.methode, "/api/signaturen", strings.NewReader(string(rumpf))))
		if rec.Code != f.status || !strings.Contains(rec.Body.String(), f.meldung) {
			t.Errorf("%s: %d %s; erwartet %d %q", f.name, rec.Code, rec.Body, f.status, f.meldung)
		}
	}

	for _, f := range []struct {
		name, signatur string
		status         int
		meldung        string
	}{
		{"löschen, was an Büchern steht", "Eng", http.StatusConflict, "steht noch an Büchern"},
		{"löschen", "Film/Dok", http.StatusNoContent, ""},
		{"noch einmal löschen", "Film/Dok", http.StatusNotFound, "Diese Signatur gibt es nicht mehr"},
		{"löschen ohne Angabe", " ", http.StatusBadRequest, "Bitte eine Signatur angeben"},
	} {
		rec := httptest.NewRecorder()
		tueren.SignaturLoeschen().ServeHTTP(rec,
			httptest.NewRequest(http.MethodDelete, "/api/signaturen?signatur="+url.QueryEscape(f.signatur), nil))
		if rec.Code != f.status || !strings.Contains(rec.Body.String(), f.meldung) {
			t.Errorf("%s: %d %s; erwartet %d %q", f.name, rec.Code, rec.Body, f.status, f.meldung)
		}
	}

	rec := httptest.NewRecorder()
	tueren.Signaturen().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/signaturen", nil))
	var gruppen []signaturGruppe
	if err := json.Unmarshal(rec.Body.Bytes(), &gruppen); err != nil {
		t.Fatalf("Liste unlesbar: %v", err)
	}
	namen := map[string]string{}
	for _, g := range gruppen {
		namen[g.Signatur] = g.Name
	}
	if len(namen) != 4 || namen[langesKuerzel] != "Lang aus der bisherigen Bibliothekssoftware" || namen["Klima"] != "Klima und Umwelt" || namen["Eng"] != "Englisch" {
		t.Errorf("Liste: %v", namen)
	}
}
