package leser

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Eine Zeile im Papierkorb oder eine anonymisierte trägt keine Person mehr. Eine an einem anderen
// Platz noch offene Akte schreibt nichts mehr hinein: keine Stammdaten, kein Konto, kein Passbild,
// und Löschen legt eine anonymisierte Zeile nicht in den Papierkorb. Alle vier Türen antworten 404.
func TestLeserOhnePerson_NimmtNichtsMehrAn(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	bearbeiter := testdaten.LegeKollegiumskontoAn(t, pool, "ohne-person@test.invalid")

	mitAnmeldung := func(req *http.Request) *http.Request {
		return req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: bearbeiter, Rolle: auth.RolleAdmin}))
	}
	patch := func(id, body string) int {
		req := httptest.NewRequest(http.MethodPatch, "/api/schueler/"+id, strings.NewReader(body))
		req.SetPathValue("id", id)
		rec := httptest.NewRecorder()
		srv.LeserAendern(repository.NewProtokollAbfragen(pool))(rec, mitAnmeldung(req))
		return rec.Code
	}
	loeschen := func(id string) int {
		req := httptest.NewRequest(http.MethodDelete, "/api/schueler/"+id, nil)
		req.SetPathValue("id", id)
		rec := httptest.NewRecorder()
		srv.LeserLoeschen(repository.NewLeserAbfragen(pool))(rec, mitAnmeldung(req))
		return rec.Code
	}
	zaehle := func(sql, id string) int {
		var n int
		if err := pool.QueryRow(ctx, sql, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	kollege := testdaten.LegeLeserAn(t, pool, "", "Paul", "Papierkorb", "lehrkraft")
	if _, err := pool.Exec(ctx, `UPDATE leser SET deleted_at = now() WHERE id = $1`, kollege); err != nil {
		t.Fatal(err)
	}
	if code := patch(kollege, `{"email":"paul.papierkorb@schule.example"}`); code != http.StatusNotFound {
		t.Errorf("Schul-E-Mail an einer Zeile im Papierkorb: HTTP %d, erwartet 404", code)
	}
	if n := zaehle(`SELECT count(*) FROM benutzer WHERE leser_id = $1`, kollege); n != 0 {
		t.Errorf("an der Zeile im Papierkorb hängen %d Konten, erwartet keines", n)
	}
	if rec := fotoHochladen(t, srv, kollege, fotoRumpf(t, fotoJPEG(t))); rec.Code != http.StatusNotFound {
		t.Errorf("Passbild für eine Zeile im Papierkorb: HTTP %d, erwartet 404", rec.Code)
	}

	anonym := testdaten.LegeAbgaengerAn(t, pool, "S-ANON-1", "Anna", "10b")
	if _, err := pool.Exec(ctx, `UPDATE leser SET anonymized_at = now() WHERE id = $1`, anonym); err != nil {
		t.Fatal(err)
	}
	if code := patch(anonym, `{"vorname":"Lisa"}`); code != http.StatusNotFound {
		t.Errorf("Name an einer anonymisierten Zeile: HTTP %d, erwartet 404", code)
	}
	if code := loeschen(anonym); code != http.StatusNotFound {
		t.Errorf("anonymisierte Zeile löschen: HTTP %d, erwartet 404", code)
	}
	if n := zaehle(`SELECT count(*) FROM leser WHERE id = $1 AND (deleted_at IS NOT NULL OR vorname = 'Lisa')`, anonym); n != 0 {
		t.Error("die anonymisierte Zeile ist geändert oder liegt im Papierkorb")
	}

	// Gegenprobe: Ein Leser, den es gibt, nimmt alles an.
	da := testdaten.LegeSchuelerAn(t, pool, "S-DA-1", "Dora", "7a")
	if code := patch(da, `{"vorname":"Dorit"}`); code != http.StatusOK {
		t.Errorf("Name eines Lesers ändern: HTTP %d, erwartet 200", code)
	}
	if code := loeschen(da); code != http.StatusOK {
		t.Errorf("Leser löschen: HTTP %d, erwartet 200", code)
	}
}
