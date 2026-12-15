package katalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Die Signatur in der Buchakte: PUT /api/exemplare/signatur gibt markierten Exemplaren eine eigene —
// alle oder keins, mit altem und neuem Wert im Protokoll —, und die Exemplarliste nennt nur die
// eigene. Die Signatur des Titels nimmt sie wieder weg.

// signaturRumpf schickt einen Körper wörtlich an PUT /api/exemplare/signatur, als Admin.
func signaturRumpf(t *testing.T, srv *Tueren, pool *pgxpool.Pool, rumpf string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/api/exemplare/signatur", strings.NewReader(rumpf))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
		&auth.Claims{KontoID: testdaten.LegeBearbeiterAn(t, pool), Rolle: auth.RolleAdmin}))
	rec := httptest.NewRecorder()
	srv.ExemplarSignaturSetzen()(rec, req)
	return rec
}

// signaturSetzen ruft PUT /api/exemplare/signatur mit Kennungen und einer Signatur.
func signaturSetzen(t *testing.T, srv *Tueren, pool *pgxpool.Pool, ids []string, signatur string) *httptest.ResponseRecorder {
	t.Helper()
	rumpf, err := json.Marshal(exemplarSignaturAnfrage{ExemplarIDs: ids, Signatur: &signatur})
	if err != nil {
		t.Fatal(err)
	}
	return signaturRumpf(t, srv, pool, string(rumpf))
}

func TestExemplarSignatur_AnzeigenUndAendern(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	andorra := testdaten.LegeTitelMitSignaturAn(t, pool, "Andorra", "Pa / Fri")
	regal := testdaten.LegeExemplarAn(t, pool, andorra, "TS-REGAL", true, "")
	k1 := testdaten.LegeExemplarAn(t, pool, andorra, "TS-K1", true, "")
	k2 := testdaten.LegeExemplarAn(t, pool, andorra, "TS-K2", true, "")

	// 1. Ändern: zwei markiert, Leerraum am Rand fällt weg. Die Karte nennt die eigene, die übrige keine.
	rec := signaturSetzen(t, srv, pool, []string{k1, k2}, "  KS 11 / Fri ")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"geaendert":2`) {
		t.Fatalf("Ändern: Status %d: %s — erwartet 200 und 2 geändert", rec.Code, rec.Body.String())
	}
	karten := exemplarKarten(t, srv, pool, andorra)
	for barcode, soll := range map[string]any{"TS-K1": "KS 11 / Fri", "TS-K2": "KS 11 / Fri", "TS-REGAL": nil} {
		if got := karten[barcode]["signatur"]; got != soll {
			t.Errorf("Karte %s: signatur %v, erwartet %v", barcode, got, soll)
		}
	}
	var alt, neu, desTitels string
	if err := pool.QueryRow(ctx, `SELECT details->>'signatur_alt', details->>'signatur_neu', details->>'signatur_des_titels'
		FROM audit_log WHERE datensatz_id = $1 AND kontext = 'Signatur geändert'`, k1).Scan(&alt, &neu, &desTitels); err != nil {
		t.Fatalf("Protokolleintrag lesen: %v", err)
	}
	if alt != "" || neu != "KS 11 / Fri" || desTitels != "Pa / Fri" {
		t.Errorf("Protokoll: alt %q, neu %q, des Titels %q", alt, neu, desTitels)
	}

	// 2. Abweisen, ohne etwas zu ändern — auch an den Exemplaren, die es gibt.
	unbekannt := "00000000-0000-4000-8000-000000000000"
	faelle := []struct {
		name     string
		ids      []string
		signatur string
		status   int
		meldung  string
	}{
		{"zu lang", []string{regal}, strings.Repeat("ä", 256), http.StatusBadRequest, "Signatur nicht geändert: höchstens 255 Zeichen"},
		{"keine Kennung", []string{"TS-REGAL"}, "KS 11 / Fri", http.StatusBadRequest, "Ungültige Kennung im Feld „exemplar_ids[0]“"},
		{"leere Auswahl", nil, "KS 11 / Fri", http.StatusBadRequest, "Bitte das Feld „exemplar_ids“ ausfüllen"},
		{"eine gibt es nicht", []string{regal, unbekannt}, "KS 11 / Fri", http.StatusNotFound,
			"Ein gewähltes Exemplar gibt es nicht mehr, geändert wurde nichts. Bitte die Seite neu laden."},
	}
	for _, f := range faelle {
		rec := signaturSetzen(t, srv, pool, f.ids, f.signatur)
		if rec.Code != f.status {
			t.Errorf("%s: Status %d, erwartet %d: %s", f.name, rec.Code, f.status, rec.Body.String())
		} else if got := tuertest.Fehlermeldung(t, rec); got != f.meldung {
			t.Errorf("%s: Meldung %q, erwartet %q", f.name, got, f.meldung)
		}
	}
	// Ein Körper ohne das Feld ist kein Auftrag, die eigene wegzunehmen.
	if rec := signaturRumpf(t, srv, pool, `{"exemplar_ids": ["`+k1+`"]}`); rec.Code != http.StatusBadRequest {
		t.Errorf("ohne das Feld signatur: Status %d, erwartet 400: %s", rec.Code, rec.Body.String())
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM buecher_exemplare WHERE signatur IS NOT NULL`); n != 2 {
		t.Errorf("eine abgewiesene Änderung hat geschrieben: %d Exemplare mit eigener Signatur, erwartet 2", n)
	}

	// 3. Die Länge zählt in Zeichen wie in der Datenbank: 255 Umlaute passen.
	if rec := signaturSetzen(t, srv, pool, []string{regal}, strings.Repeat("ä", 255)); rec.Code != http.StatusOK {
		t.Errorf("255 Zeichen: Status %d: %s — erwartet 200", rec.Code, rec.Body.String())
	}

	// 4. Die Signatur des Titels nimmt die eigene weg: Keine Karte nennt danach eine.
	if rec := signaturSetzen(t, srv, pool, []string{k1, k2, regal}, "Pa / Fri"); !strings.Contains(rec.Body.String(), `"geaendert":3`) {
		t.Errorf("zurück zur Signatur des Titels: %s — erwartet 3 geändert", rec.Body.String())
	}
	for barcode, k := range exemplarKarten(t, srv, pool, andorra) {
		if s, da := k["signatur"]; da {
			t.Errorf("%s nennt noch eine eigene Signatur: %v", barcode, s)
		}
	}

	// 5. Die Datenbank nimmt keine Signatur aus Leerraum an (chk_exemplar_signatur); die Tür schreibt
	// für „die des Titels" NULL.
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET signatur = '  ' WHERE id = $1`, regal); err == nil {
		t.Error("eine Signatur aus Leerraum wurde angenommen — chk_exemplar_signatur fehlt")
	}
}
