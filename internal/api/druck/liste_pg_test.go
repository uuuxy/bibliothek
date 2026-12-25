package druck_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/pdftest"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/routertest"
	"bibliothek/internal/testdaten"
)

// Eine Liste kommt so auf das Blatt, wie die Seite sie schickt, und trägt den Kopf der Schule; je
// Zettel entsteht ein eigenes Blatt.
func TestListe_DruckMitDemKopfDerSchule(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.SetzeBescheidAngaben(t, pool)
	_, rufe := routertest.MitAufruf(t, pool)

	liste := rufe(t, http.MethodPost, "/api/print/liste", `{"titel":"Fehlbestand","nebenzeile":"Inventur 2026 · 2 Exemplare",
		"spalten":[{"kopf":"Titel"},{"kopf":"Nummer","art":"einzeilig"},{"kopf":"Frist","art":"frist"},{"kopf":"Anzahl","art":"zahl"},{"kopf":"Erledigt","art":"kaestchen"}],
		"zeilen":[{"gruppe":"Regal Physik"},{"zellen":["Tintenherz","4711","01.12.2026","3"],"ueberfaellig":true}]}`)
	pruefeBlatt(t, liste, 1, "Testschule", "Fehlbestand",
		"Inventur 2026 · 2 Exemplare", "Nummer", "Erledigt", "Regal Physik", "Tintenherz", "4711", "01.12.2026")

	zettel := rufe(t, http.MethodPost, "/api/print/zettel",
		`{"zettel":[{"fuer":"Klasse 9b","titel":"Der Vorleser","zeilen":["28 Exemplare"]},{"fuer":"Klasse 10a","titel":"Emil","zeilen":[]}]}`)
	pruefeBlatt(t, zettel, 2, "Testschule", "Klasse 9b", "Der Vorleser",
		"28 Exemplare", "Klasse 10a", "Emil")
}

func pruefeBlatt(t *testing.T, rec *httptest.ResponseRecorder, seiten int, texte ...string) {
	t.Helper()
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("Status %d, %q — %s", rec.Code, rec.Header().Get("Content-Type"), pdftest.ErsteBytes(rec.Body.Bytes(), 200))
	}
	if n, _, _ := pdftest.Seiten(t, rec.Body.Bytes()); n != seiten {
		t.Errorf("%d Seiten, erwartet %d", n, seiten)
	}
	gedruckt := pdftest.Suchtext(t, rec.Body.Bytes())
	for _, text := range texte {
		if !strings.Contains(gedruckt, text) {
			t.Errorf("auf dem Blatt fehlt %q", text)
		}
	}
}

// Was nicht vollständig auf das Blatt käme, weist die Tür ab, statt eine Liste mit Lücken zu drucken.
func TestListe_WeistUnvollstaendigesAb(t *testing.T) {
	_, rufe := routertest.MitAufruf(t, pgtest.Pool(t))
	for name, fall := range map[string]struct{ pfad, rumpf string }{
		"ohne Titel":           {"liste", `{"spalten":[{"kopf":"Titel"}],"zeilen":[]}`},
		"ohne Spalten":         {"liste", `{"titel":"Liste","spalten":[],"zeilen":[]}`},
		"Spalte ohne Kopf":     {"liste", `{"titel":"Liste","spalten":[{"kopf":""}],"zeilen":[]}`},
		"unbekannte Art":       {"liste", `{"titel":"Liste","spalten":[{"kopf":"Titel","art":"bunt"}],"zeilen":[]}`},
		"mehr Werte als Köpfe": {"liste", `{"titel":"Liste","spalten":[{"kopf":"Titel"}],"zeilen":[{"zellen":["a","b"]}]}`},
		"unbekanntes Feld":     {"liste", `{"titel":"Liste","spalten":[{"kopf":"Titel"}],"zeilen":[],"fusszeile":"x"}`},
		"Zettel ohne Eintrag":  {"zettel", `{"zettel":[]}`},
	} {
		t.Run(name, func(t *testing.T) {
			if rec := rufe(t, http.MethodPost, "/api/print/"+fall.pfad, fall.rumpf); rec.Code != http.StatusBadRequest {
				t.Errorf("Status %d statt 400 — %s", rec.Code, pdftest.ErsteBytes(rec.Body.Bytes(), 200))
			}
		})
	}
}
