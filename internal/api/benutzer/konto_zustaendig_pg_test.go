package benutzer

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// „Zuständig für“ geht über dieselbe Tür wie die übrigen Felder des Kontos: ab Werk alle drei
// Bereiche, beim Anlegen und Ändern geprüft und in der Reihenfolge der Maske gespeichert, nicht
// genannt unangetastet, und die Liste der Konten nennt sie für den Dialog.
func TestKonto_ZustaendigFuer(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	admin := testdaten.LegeBearbeiterAn(t, pool)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	konten := repository.NewKontoAbfragen(pool)

	lege := func(t *testing.T, email, zusatz string) int {
		t.Helper()
		rec := tuertest.RufeAlsAdmin(t, admin, srv.KontoAnlegen(konten), http.MethodPost, "/api/benutzer",
			`{"vorname":"Zora","nachname":"Zustaendig","email":"`+email+`","rolle":"mitarbeiter"`+zusatz+`}`, nil)
		return rec.Code
	}
	lies := func(t *testing.T, email string) (id string, bereiche []string) {
		t.Helper()
		if err := pool.QueryRow(context.Background(), `SELECT id::text, zustaendig FROM benutzer WHERE email = $1`,
			email).Scan(&id, &bereiche); err != nil {
			t.Fatalf("Konto %s lesen: %v", email, err)
		}
		return id, bereiche
	}

	if code := lege(t, "ab-werk@zustaendig.invalid", ""); code != http.StatusOK {
		t.Fatalf("Anlegen ohne Bereiche: Status %d", code)
	}
	id, bereiche := lies(t, "ab-werk@zustaendig.invalid")
	if !slices.Equal(bereiche, repository.Bereiche) {
		t.Errorf("ab Werk = %v, erwartet %v", bereiche, repository.Bereiche)
	}
	if code := lege(t, "genannt@zustaendig.invalid", `,"zustaendig":["oberstufe","buecherei","oberstufe"]`); code != http.StatusOK {
		t.Fatalf("Anlegen mit Bereichen: Status %d", code)
	}
	if _, got := lies(t, "genannt@zustaendig.invalid"); !slices.Equal(got, []string{"buecherei", "oberstufe"}) {
		t.Errorf("beim Anlegen genannt = %v, erwartet [buecherei oberstufe]", got)
	}
	if code := lege(t, "leer@zustaendig.invalid", `,"zustaendig":[]`); code != http.StatusBadRequest {
		t.Errorf("Anlegen ohne einen Bereich: Status %d, erwartet 400", code)
	}

	aendere := func(t *testing.T, rumpf string) int {
		t.Helper()
		return tuertest.RufeAlsAdmin(t, admin, srv.KontoAendern(konten), http.MethodPut, "/api/benutzer/"+id, rumpf,
			map[string]string{"id": id}).Code
	}
	for _, schritt := range []struct {
		rumpf    string
		code     int
		bereiche []string
	}{
		{`{"zustaendig":["lernmittel"]}`, http.StatusOK, []string{"lernmittel"}},
		{`{"vorname":"Zoe"}`, http.StatusOK, []string{"lernmittel"}},
		{`{"zustaendig":null}`, http.StatusOK, []string{"lernmittel"}},
		{`{"zustaendig":[]}`, http.StatusBadRequest, []string{"lernmittel"}},
		{`{"zustaendig":["regal"]}`, http.StatusBadRequest, []string{"lernmittel"}},
	} {
		if code := aendere(t, schritt.rumpf); code != schritt.code {
			t.Errorf("%s: Status %d, erwartet %d", schritt.rumpf, code, schritt.code)
		}
		if _, got := lies(t, "ab-werk@zustaendig.invalid"); !slices.Equal(got, schritt.bereiche) {
			t.Errorf("nach %s = %v, erwartet %v", schritt.rumpf, got, schritt.bereiche)
		}
	}

	rec := tuertest.RufeAlsAdmin(t, admin, srv.Konten(konten), http.MethodGet, "/api/benutzer", "", nil)
	type eintrag struct {
		ID         string   `json:"id"`
		Zustaendig []string `json:"zustaendig"`
	}
	var liste []eintrag
	if err := json.Unmarshal(rec.Body.Bytes(), &liste); err != nil {
		t.Fatalf("Liste unlesbar: %v / %s", err, rec.Body.String())
	}
	i := slices.IndexFunc(liste, func(k eintrag) bool { return k.ID == id })
	if i < 0 || !slices.Equal(liste[i].Zustaendig, []string{"lernmittel"}) {
		t.Errorf("Liste der Konten nennt die Bereiche nicht: %s", rec.Body.String())
	}
}
