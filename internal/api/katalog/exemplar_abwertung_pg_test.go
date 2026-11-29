package katalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
)

// Der Beschädigungsgrad am echten Postgres — Schreiben, Lesen und das Nicht-Anfassen.
//
// Drei Dinge fängt nur dieser Test:
//
//  1. Die Spalte gibt es wirklich und sie nimmt den Wert (der Mock-Test glaubt jedes SQL).
//  2. Die Lese-Tür liefert ihn in der richtigen Reihenfolge mit. Beim Einfügen einer
//     Spalte in die Mitte eines SELECTs verschiebt sich jeder Scan danach — das ergibt
//     stille Verwechslungen, hier zwischen „beschädigt" und „verfügbar".
//  3. Ein Statuswechsel ohne das Feld lässt den erfassten Schaden stehen.
func TestExemplarAbwertung_SchreibenLesenUndUnangetastet(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	testdaten.LegeAusleihbaresExemplarAn(t, pool, "Atlas mit Wasserrand", "B-ABW-1")
	var exID, titelID string
	if err := pool.QueryRow(ctx,
		`SELECT id, titel_id FROM buecher_exemplare WHERE barcode_id = 'B-ABW-1'`,
	).Scan(&exID, &titelID); err != nil {
		t.Fatalf("Exemplar lesen: %v", err)
	}

	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	statusTuer := srv.ExemplarStatusAendern(repository.NewKatalogAbfragen(pool), repository.NewBescheidAbfragen(pool))

	setze := func(t *testing.T, koerper string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodPut, "/api/buecher/exemplare/"+exID+"/status",
			strings.NewReader(koerper))
		req.SetPathValue("id", exID)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		statusTuer.ServeHTTP(rec, tuertest.AlsKonto(req, testdaten.LegeBearbeiterAn(t, pool)))
		if rec.Code != http.StatusOK {
			t.Fatalf("Status setzen (%s) = %d, erwartet 200: %s", koerper, rec.Code, rec.Body.String())
		}
		return rec
	}
	grad := func(t *testing.T) int {
		t.Helper()
		var p int
		if err := pool.QueryRow(ctx,
			`SELECT zustand_abwertung_prozent FROM buecher_exemplare WHERE id = $1`, exID).Scan(&p); err != nil {
			t.Fatalf("Grad lesen: %v", err)
		}
		return p
	}

	// Ausgangslage: jedes Exemplar startet bei 0 (NOT NULL DEFAULT 0, Migration 127).
	if p := grad(t); p != 0 {
		t.Fatalf("Startwert = %d, erwartet 0", p)
	}

	// 1. Erfassen: 20 % Wasserschaden, Buch bleibt im Umlauf.
	rec := setze(t, `{"ist_ausleihbar":true,"ist_ausgesondert":false,"zustand_notiz":"","zustand_abwertung_prozent":20}`)
	if p := grad(t); p != 20 {
		t.Fatalf("nach dem Erfassen = %d, erwartet 20", p)
	}

	// Die Antwort trägt den neuen Ersatzwert zurück: Der Dialog zeigt sofort,
	// was das Buch mit diesem Schaden noch wert ist, statt den alten Betrag stehen zu
	// lassen. Der Titel hat hier keinen Preis, also ist die Zahl 0 — die Felder müssen
	// trotzdem da sein, sonst hätte die Oberfläche nichts zu übernehmen.
	var antwort map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Antwort der Status-Tür lesen: %v — %s", err, rec.Body.String())
	}
	if _, da := antwort["ersatzwert"]; !da {
		t.Errorf("Antwort ohne ersatzwert: %s", rec.Body.String())
	}
	if _, da := antwort["ersatzwert_herleitung"]; !da {
		t.Errorf("Antwort ohne ersatzwert_herleitung: %s", rec.Body.String())
	}

	// 2. Ein Statuswechsel ohne das Feld darf den Schaden nicht räumen.
	setze(t, `{"ist_ausleihbar":false,"ist_ausgesondert":false,"zustand_notiz":"in Reparatur"}`)
	if p := grad(t); p != 20 {
		t.Errorf("nach dem Sperren = %d, erwartet 20 — ein Statuswechsel ohne das Feld "+
			"hat den erfassten Schaden gelöscht", p)
	}

	// 3. Freigeben räumt die Notiz (bestehende Regel), den Schaden aber nicht.
	setze(t, `{"ist_ausleihbar":true,"ist_ausgesondert":false,"zustand_notiz":"in Reparatur"}`)
	var notiz string
	if err := pool.QueryRow(ctx,
		`SELECT coalesce(zustand_notiz, '') FROM buecher_exemplare WHERE id = $1`, exID).Scan(&notiz); err != nil {
		t.Fatalf("Notiz lesen: %v", err)
	}
	if notiz != "" {
		t.Errorf("Notiz = %q, erwartet leer — Freigeben räumt sie", notiz)
	}
	if p := grad(t); p != 20 {
		t.Errorf("nach dem Freigeben = %d, erwartet 20 — ein Band mit Wasserrand darf "+
			"ausleihbar sein und trägt seinen Abschlag weiter", p)
	}

	// Ein schon verfügbares Exemplar behält seine Notiz: Sie ist ein Hinweis („1 CD“), den der
	// Dialog nicht zeigt. Wer dort nur den Wertverlust einträgt, löschte sie sonst.
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET zustand_notiz = '1 CD' WHERE id = $1`, exID); err != nil {
		t.Fatalf("Hinweis eintragen: %v", err)
	}
	for _, schritt := range []struct{ koerper, want string }{
		{`{"ist_ausleihbar":true,"ist_ausgesondert":false,"zustand_notiz":"","zustand_abwertung_prozent":20}`, "1 CD"},
		{`{"ist_ausleihbar":false,"ist_ausgesondert":false,"zustand_notiz":"1 CD, Einband lose"}`, "1 CD, Einband lose"},
		{`{"ist_ausleihbar":true,"ist_ausgesondert":false,"zustand_notiz":""}`, ""},
	} {
		setze(t, schritt.koerper)
		if err := pool.QueryRow(ctx,
			`SELECT coalesce(zustand_notiz, '') FROM buecher_exemplare WHERE id = $1`, exID).Scan(&notiz); err != nil {
			t.Fatalf("Notiz lesen: %v", err)
		}
		if notiz != schritt.want {
			t.Errorf("Notiz nach %s = %q, erwartet %q", schritt.koerper, notiz, schritt.want)
		}
	}

	// Ein ausgesondertes Exemplar kehrt zurück, auch wenn es sich noch ausleihbar nennt: Seine Notiz
	// ist der Grund der Aussonderung und geht.
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET zustand_notiz = 'Verlust bei Inventur', ist_ausleihbar = true,
		ist_ausgesondert = true, aussonderung_grund = 'VERLUST' WHERE id = $1`, exID); err != nil {
		t.Fatalf("Exemplar aussondern: %v", err)
	}
	setze(t, `{"ist_ausleihbar":true,"ist_ausgesondert":false,"zustand_notiz":""}`)
	if err := pool.QueryRow(ctx,
		`SELECT coalesce(zustand_notiz, '') FROM buecher_exemplare WHERE id = $1`, exID).Scan(&notiz); err != nil {
		t.Fatalf("Notiz lesen: %v", err)
	}
	if notiz != "" {
		t.Errorf("Notiz = %q, erwartet leer — die Rückkehr räumt den Grund der Aussonderung", notiz)
	}

	// 4. Die Lese-Tür der Buchakte liefert den Grad mit — an der richtigen Stelle.
	leseReq := httptest.NewRequest(http.MethodGet, "/api/buecher/titel/"+titelID+"/exemplare", nil)
	leseReq.SetPathValue("id", titelID)
	leseRec := httptest.NewRecorder()
	srv.TitelExemplare(repository.NewBescheidAbfragen(pool)).ServeHTTP(leseRec, leseReq)
	if leseRec.Code != http.StatusOK {
		t.Fatalf("Exemplare lesen = %d, erwartet 200: %s", leseRec.Code, leseRec.Body.String())
	}
	var gelesen []struct {
		BarcodeID               string `json:"barcode_id"`
		ZustandAbwertungProzent int    `json:"zustand_abwertung_prozent"`
		IstAusleihbar           bool   `json:"ist_ausleihbar"`
		IstVerfuegbar           bool   `json:"ist_verfuegbar"`
	}
	if err := json.Unmarshal(leseRec.Body.Bytes(), &gelesen); err != nil {
		t.Fatalf("Antwort lesen: %v — %s", err, leseRec.Body.String())
	}
	if len(gelesen) != 1 {
		t.Fatalf("len(gelesen) = %d, erwartet ein Exemplar", len(gelesen))
	}
	if gelesen[0].ZustandAbwertungProzent != 20 {
		t.Errorf("gelesener Grad = %d, erwartet 20", gelesen[0].ZustandAbwertungProzent)
	}
	// Die beiden Nachbarfelder belegen, dass die Scan-Reihenfolge stimmt: Das Exemplar
	// ist ausleihbar und nicht verliehen. Wäre der Scan verschoben, stünde hier false.
	if !gelesen[0].IstAusleihbar || !gelesen[0].IstVerfuegbar {
		t.Errorf("ist_ausleihbar=%v, ist_verfuegbar=%v — beide müssen true sein; "+
			"false heißt: die neue Spalte hat den Scan verschoben",
			gelesen[0].IstAusleihbar, gelesen[0].IstVerfuegbar)
	}
	if gelesen[0].BarcodeID != "B-ABW-1" {
		t.Errorf("barcode_id = %q, erwartet B-ABW-1", gelesen[0].BarcodeID)
	}
}

// Der heutige Ersatzwert steht an jedem Exemplar der Buchakte.
//
// Die Zahl kommt aus derselben Funktion wie der Vorschlag im Melde-Dialog
// (service.ErsatzwertVorschlagAus) — deshalb prüft dieser Test nicht die Staffel noch einmal,
// sondern nur, dass die Buchakte sie überhaupt anzeigt und dabei die Größen dieses
// Exemplars benutzt: den Listenpreis des Titels, das Verleihjahr und den erfassten
// Beschädigungsgrad.
func TestTitelExemplare_ZeigtDenHeutigenErsatzwert(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	testdaten.LegeAusleihbaresExemplarAn(t, pool, "Mathematik 8", "B-EW-1")
	var exID, titelID string
	if err := pool.QueryRow(ctx,
		`SELECT id, titel_id FROM buecher_exemplare WHERE barcode_id = 'B-EW-1'`,
	).Scan(&exID, &titelID); err != nil {
		t.Fatalf("Exemplar lesen: %v", err)
	}

	// Ein Lernmittel mit Listenpreis, im dritten Verleihjahr, mit 20 % Wasserschaden:
	// 60 % von 41,50 € = 24,90 €, abzüglich 20 % = 19,92 €.
	if _, err := pool.Exec(ctx, `
		UPDATE buecher_titel SET ist_lernmittel = true, listenpreis = 41.50 WHERE id = $1`,
		titelID); err != nil {
		t.Fatalf("Titel vorbereiten: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE buecher_exemplare
		SET einkaufspreis = 20.00, zustand_abwertung_prozent = 20,
		    -- Beide Daten, wie beim Altbestand: Die Staffel liest den Zugang (Migration 129),
		    -- und ein UPDATE von erworben_am allein zieht ihn nicht nach (Trigger nur bei INSERT).
		    -- Der Zugang ist ein Tag der Schule: In UTC ist am 1. August morgens noch Juli.
		    erworben_am = now() - interval '2 years', zugang_am = `+schulzeit.SQLHeute+` - interval '2 years'
		WHERE id = $1`, exID); err != nil {
		t.Fatalf("Exemplar vorbereiten: %v", err)
	}

	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	req := httptest.NewRequest(http.MethodGet, "/api/buecher/titel/"+titelID+"/exemplare", nil)
	req.SetPathValue("id", titelID)
	rec := httptest.NewRecorder()
	srv.TitelExemplare(repository.NewBescheidAbfragen(pool)).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Exemplare lesen = %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}

	var gelesen []struct {
		Ersatzwert           float64 `json:"ersatzwert"`
		ErsatzwertHerleitung string  `json:"ersatzwert_herleitung"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &gelesen); err != nil {
		t.Fatalf("Antwort lesen: %v — %s", err, rec.Body.String())
	}
	if len(gelesen) != 1 {
		t.Fatalf("len(gelesen) = %d, erwartet ein Exemplar", len(gelesen))
	}
	if gelesen[0].Ersatzwert != 19.92 {
		t.Errorf("Ersatzwert = %.2f, erwartet 19.92 (Herleitung: %q)",
			gelesen[0].Ersatzwert, gelesen[0].ErsatzwertHerleitung)
	}
	// Die Herleitung ist der Teil, den ein Mensch nachrechnet — ohne sie ist die Zahl
	// nur eine Behauptung.
	for _, teil := range []string{"3. Verleihjahr", "60 %", "41,50", "Listenpreis",
		"abzüglich 20 % für den Zustand"} {
		if !strings.Contains(gelesen[0].ErsatzwertHerleitung, teil) {
			t.Errorf("Herleitung = %q, erwartet darin %q", gelesen[0].ErsatzwertHerleitung, teil)
		}
	}
}

// Die wählbare Berechnungsgrundlage am Draht.
//
// Eine Einstellung, deren Wirkung niemand am Live-Pfad geprüft hat, ist ein Schalter
// ohne Leitung: Er speichert, die Oberfläche zeigt ihn an, und gerechnet wird weiter wie
// vorher. Deshalb steht hier der ganze Weg — Schlüssel in der Tabelle, Aufruf der
// Exemplar-Liste, Betrag und Begründung in der Antwort.
func TestTitelExemplare_BerechnungsgrundlageIstWaehlbar(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	testdaten.LegeAusleihbaresExemplarAn(t, pool, "Geschichte 9", "B-GRD-1")
	var exID, titelID string
	if err := pool.QueryRow(ctx,
		`SELECT id, titel_id FROM buecher_exemplare WHERE barcode_id = 'B-GRD-1'`,
	).Scan(&exID, &titelID); err != nil {
		t.Fatalf("Exemplar lesen: %v", err)
	}
	// Drittes Verleihjahr (60 %), Kaufpreis 20 €, Listenpreis 41,50 €.
	if _, err := pool.Exec(ctx, `
		UPDATE buecher_titel SET ist_lernmittel = true, listenpreis = 41.50 WHERE id = $1`,
		titelID); err != nil {
		t.Fatalf("Titel vorbereiten: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE buecher_exemplare
		SET einkaufspreis = 20.00,
		    -- Der Zugang ist ein Tag der Schule: In UTC ist am 1. August morgens noch Juli.
		    erworben_am = now() - interval '2 years', zugang_am = `+schulzeit.SQLHeute+` - interval '2 years'
		WHERE id = $1`, exID); err != nil {
		t.Fatalf("Exemplar vorbereiten: %v", err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(),
			`DELETE FROM system_einstellungen WHERE schluessel = 'ersatzwert_immer_kaufpreis'`); err != nil {
			t.Errorf("Einstellung aufräumen: %v", err)
		}
	})

	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	lies := func(t *testing.T) (float64, string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/api/buecher/titel/"+titelID+"/exemplare", nil)
		req.SetPathValue("id", titelID)
		rec := httptest.NewRecorder()
		srv.TitelExemplare(repository.NewBescheidAbfragen(pool)).ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("Exemplare lesen: %d — %s", rec.Code, rec.Body.String())
		}
		var gelesen []struct {
			Ersatzwert           float64 `json:"ersatzwert"`
			ErsatzwertHerleitung string  `json:"ersatzwert_herleitung"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &gelesen); err != nil {
			t.Fatalf("Antwort lesen: %v", err)
		}
		if len(gelesen) != 1 {
			t.Fatalf("len(gelesen) = %d, erwartet ein Exemplar", len(gelesen))
		}
		return gelesen[0].Ersatzwert, gelesen[0].ErsatzwertHerleitung
	}

	setzeGrundlage := func(t *testing.T, wert string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `
			INSERT INTO system_einstellungen (schluessel, wert)
			VALUES ('ersatzwert_immer_kaufpreis', $1)
			ON CONFLICT (schluessel) DO UPDATE SET wert = EXCLUDED.wert`, wert); err != nil {
			t.Fatalf("Einstellung setzen: %v", err)
		}
	}

	// 1. Ohne die Einstellung gilt die Arbeitshilfe: 60 % vom Listenpreis.
	betrag, satz := lies(t)
	if betrag != 24.90 {
		t.Errorf("ohne Einstellung: %.2f, erwartet 24.90 (Herleitung: %q)", betrag, satz)
	}
	if !strings.Contains(satz, "Listenpreis") {
		t.Errorf("Herleitung = %q, erwartet den Listenpreis", satz)
	}

	// 2. Ausdrücklich auf „false" gesetzt — dasselbe Ergebnis. Das ist der Zustand nach
	//    einem Speichern, in dem der Schalter aus ist.
	setzeGrundlage(t, "false")
	if betrag, satz = lies(t); betrag != 24.90 {
		t.Errorf("mit false: %.2f, erwartet 24.90 (Herleitung: %q)", betrag, satz)
	}

	// 3. Angehakt: 60 % vom Einkaufspreis — und die Begründung sagt warum. „kein
	//    Listenpreis hinterlegt" wäre hier eine falsche Auskunft über die Datenlage.
	setzeGrundlage(t, "true")
	betrag, satz = lies(t)
	if betrag != 12.00 {
		t.Errorf("mit true: %.2f, erwartet 12.00 (60 %% von 20 €) — die Einstellung wirkt "+
			"nicht am Live-Pfad (Herleitung: %q)", betrag, satz)
	}
	if !strings.Contains(satz, "so eingestellt") {
		t.Errorf("Herleitung = %q, erwartet „Kaufpreis, so eingestellt“", satz)
	}
}
