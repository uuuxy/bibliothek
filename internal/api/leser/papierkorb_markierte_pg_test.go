package leser

import (
	"context"
	"encoding/json"
	"fmt"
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

// Ehemalige samt Büchern löschen: Mit dem Häkchen gehen auch die mit Büchern oder Geräten in den
// Papierkorb, jede offene Ausleihe als Verlust gebucht und ohne Forderung. Ohne das Häkchen, ohne
// das Recht, bei einem Aktiven und bei einer unbezahlten Forderung bleibt alles, wie es war.
func TestMarkierteLeserLoeschen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	admin := testdaten.LegeAdminKontoAn(t, pool, "papierkorb.admin@schule.invalid", "Papier", "Korb")

	loesche := func(t *testing.T, rolle auth.Rolle, verlust bool, ids ...string) (*httptest.ResponseRecorder, map[string]any) {
		t.Helper()
		rumpf, err := json.Marshal(map[string]any{"ids": ids, "verlust": verlust})
		if err != nil {
			t.Fatalf("Rumpf: %v", err)
		}
		req := httptest.NewRequest(http.MethodDelete, "/api/schueler", strings.NewReader(string(rumpf)))
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: admin, Rolle: rolle}))
		rec := httptest.NewRecorder()
		srv.MarkierteLeserLoeschen(repository.NewLeserAbfragen(pool))(rec, req)
		var antwort map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
			t.Fatalf("Antwort %d ist kein JSON: %v (%s)", rec.Code, err, rec.Body.String())
		}
		return rec, antwort
	}
	zaehle := func(t *testing.T, sql string, args ...any) int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatalf("zählen: %v", err)
		}
		return n
	}
	imPapierkorb := func(t *testing.T, id string) bool {
		t.Helper()
		return zaehle(t, `SELECT count(*) FROM leser WHERE id = $1 AND deleted_at IS NOT NULL`, id) == 1
	}
	offen := func(t *testing.T, id string) int {
		t.Helper()
		return zaehle(t, `SELECT count(*) FROM ausleihen WHERE schueler_id = $1 AND rueckgabe_am IS NULL`, id)
	}
	geraetGeliehen := func(t *testing.T, leserID, barcode string) string {
		t.Helper()
		var geraet string
		if err := pool.QueryRow(ctx, `INSERT INTO geraete (modellname, barcode_id) VALUES ('Tablet', $1) RETURNING id::text`,
			barcode).Scan(&geraet); err != nil {
			t.Fatalf("Gerät anlegen: %v", err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO ausleihen (geraet_id, schueler_id, rueckgabe_frist) VALUES ($1, $2, now() + interval '14 days')`,
			geraet, leserID); err != nil {
			t.Fatalf("Gerät ausleihen: %v", err)
		}
		return geraet
	}

	t.Run("mit Häkchen gehen Bücher und Geräte als Verlust ohne Forderung", func(t *testing.T) {
		ida := testdaten.LegeAbgaengerAn(t, pool, "S-EH-1", "Ida", "07A")
		testdaten.LegeOffeneAusleiheAn(t, pool, ida, "eh1a")
		testdaten.LegeOffeneAusleiheAn(t, pool, ida, "eh1b")
		geraet := geraetGeliehen(t, ida, "G-EH-1")
		emma := testdaten.LegeAbgaengerAn(t, pool, "S-EH-2", "Emma", "07A")

		rec, antwort := loesche(t, auth.RolleAdmin, true, ida, emma)
		if rec.Code != http.StatusOK {
			t.Fatalf("Status %d, Rumpf %s", rec.Code, rec.Body.String())
		}
		if got := fmt.Sprint(antwort["im_papierkorb"], antwort["geblieben"]); got != fmt.Sprint([]any{ida, emma}, []any{}) {
			t.Errorf("Antwort = %s", got)
		}
		if !imPapierkorb(t, ida) || !imPapierkorb(t, emma) {
			t.Errorf("beide gehören in den Papierkorb")
		}
		if n := offen(t, ida); n != 0 {
			t.Errorf("%d Ausleihen noch offen, alle drei gehören beendet", n)
		}
		if n := zaehle(t, `SELECT count(*) FROM schadensfaelle`); n != 0 {
			t.Errorf("%d Forderungen, gebucht wird ohne", n)
		}
		if n := zaehle(t, `SELECT count(*) FROM buecher_exemplare WHERE barcode_id LIKE 'EX-eh1%' AND ist_ausgesondert AND aussonderung_grund = 'VERLUST'`); n != 2 {
			t.Errorf("%d Exemplare als Verlust ausgesondert, erwartet 2", n)
		}
		if n := zaehle(t, `SELECT count(*) FROM geraete WHERE id = $1 AND NOT ist_ausleihbar`, geraet); n != 1 {
			t.Errorf("das Gerät gehört stillgelegt")
		}
		// Je Buch und je Gerät ein Eintrag mit dem Weg, wie bei „Verlust oder Schaden melden“.
		if n := zaehle(t, `SELECT count(*) FROM audit_log WHERE kontext = $1`, repository.AussonderungsWegEhemaligerGeloescht); n != 3 {
			t.Errorf("%d Einträge im Protokoll, erwartet 3", n)
		}
	})

	t.Run("ein als ehemalig markierter Kollege geht wie ein Schüler", func(t *testing.T) {
		karl := testdaten.LegeLeserAn(t, pool, "L-EH-9", "Karl", "Kollege", "lehrkraft")
		testdaten.LegeOffeneAusleiheAn(t, pool, karl, "eh9")
		if _, antwort := loesche(t, auth.RolleAdmin, true, karl); fmt.Sprint(antwort["geblieben"]) != fmt.Sprintf("[map[grund:offene Ausleihen id:%s]]", karl) {
			t.Errorf("ein aktiver Kollege mit Buch: geblieben = %v", antwort["geblieben"])
		}
		if _, err := pool.Exec(ctx, `UPDATE leser SET ist_abgaenger = true, abgaenger_seit = now() WHERE id = $1`, karl); err != nil {
			t.Fatalf("als ehemalig markieren: %v", err)
		}
		if _, antwort := loesche(t, auth.RolleAdmin, false, karl); fmt.Sprint(antwort["geblieben"]) != fmt.Sprintf("[map[grund:offene Ausleihen id:%s]]", karl) {
			t.Errorf("ohne Häkchen: geblieben = %v", antwort["geblieben"])
		}

		_, antwort := loesche(t, auth.RolleAdmin, true, karl)
		if got := fmt.Sprint(antwort["im_papierkorb"], antwort["geblieben"]); got != fmt.Sprint([]any{karl}, []any{}) {
			t.Errorf("mit Häkchen: Antwort = %s", got)
		}
		if !imPapierkorb(t, karl) || offen(t, karl) != 0 {
			t.Errorf("der Kollege gehört in den Papierkorb, sein Buch ausgebucht")
		}
		if n := zaehle(t, `SELECT count(*) FROM buecher_exemplare WHERE barcode_id = 'EX-eh9' AND ist_ausgesondert AND aussonderung_grund = 'VERLUST'`); n != 1 {
			t.Errorf("%d Exemplare als Verlust ausgesondert, erwartet 1", n)
		}
	})

	t.Run("ohne Häkchen bleibt, wer Bücher hat", func(t *testing.T) {
		ben := testdaten.LegeAbgaengerAn(t, pool, "S-EH-3", "Ben", "07A")
		testdaten.LegeOffeneAusleiheAn(t, pool, ben, "eh3")

		_, antwort := loesche(t, auth.RolleAdmin, false, ben)
		if got := fmt.Sprint(antwort["geblieben"]); got != fmt.Sprintf("[map[grund:offene Ausleihen id:%s]]", ben) {
			t.Errorf("geblieben = %s", got)
		}
		if imPapierkorb(t, ben) || offen(t, ben) != 1 {
			t.Errorf("Ben bleibt mit seinem Buch, wie er war")
		}
	})

	t.Run("ohne „Leser endgültig löschen“ gibt es kein Häkchen", func(t *testing.T) {
		finn := testdaten.LegeAbgaengerAn(t, pool, "S-EH-4", "Finn", "08B")
		testdaten.LegeOffeneAusleiheAn(t, pool, finn, "eh4")

		rec, _ := loesche(t, auth.RolleMitarbeiter, true, finn)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("Status %d, erwartet 403", rec.Code)
		}
		if imPapierkorb(t, finn) || offen(t, finn) != 1 {
			t.Errorf("Finn bleibt mit seinem Buch, wie er war")
		}
	})

	t.Run("ein Aktiver behält sein Buch, auch mit Häkchen", func(t *testing.T) {
		aktiv := testdaten.LegeSchuelerAn(t, pool, "S-EH-5", "Olga", "05A")
		testdaten.LegeOffeneAusleiheAn(t, pool, aktiv, "eh5")

		_, antwort := loesche(t, auth.RolleAdmin, true, aktiv)
		if got := fmt.Sprint(antwort["geblieben"]); got != fmt.Sprintf("[map[grund:offene Ausleihen id:%s]]", aktiv) {
			t.Errorf("geblieben = %s", got)
		}
		if imPapierkorb(t, aktiv) || offen(t, aktiv) != 1 {
			t.Errorf("der Aktive bleibt mit seinem Buch, wie er war")
		}
	})

	t.Run("eine unbezahlte Forderung hält und nimmt die Verluste zurück", func(t *testing.T) {
		jonas := testdaten.LegeAbgaengerAn(t, pool, "S-EH-6", "Jonas", "08B")
		testdaten.LegeOffeneAusleiheAn(t, pool, jonas, "eh6")
		testdaten.LegeOffenenSchadenAn(t, pool, jonas, "eh6")

		_, antwort := loesche(t, auth.RolleAdmin, true, jonas)
		if got := fmt.Sprint(antwort["geblieben"]); got != fmt.Sprintf("[map[grund:unbezahlte Forderung id:%s]]", jonas) {
			t.Errorf("geblieben = %s", got)
		}
		if imPapierkorb(t, jonas) || offen(t, jonas) != 1 {
			t.Errorf("Jonas bleibt mit seinem Buch, wie er war")
		}
		if n := zaehle(t, `SELECT count(*) FROM buecher_exemplare WHERE barcode_id = 'EX-eh6' AND ist_ausgesondert`); n != 0 {
			t.Errorf("das Buch gehört nicht ausgesondert")
		}
	})

	t.Run("Kennungen werden geprüft", func(t *testing.T) {
		zuViele := make([]string, maxLeserJeLoeschen+1)
		for i := range zuViele {
			zuViele[i] = fmt.Sprintf("00000000-0000-0000-0000-%012d", i)
		}
		doppelt := "00000000-0000-0000-0000-000000000001"
		for name, ids := range map[string][]string{
			"keine": {}, "ungültig": {"abc"}, "doppelt": {doppelt, doppelt}, "zu viele": zuViele,
		} {
			if rec, _ := loesche(t, auth.RolleAdmin, false, ids...); rec.Code != http.StatusBadRequest {
				t.Errorf("%s: Status %d, erwartet 400", name, rec.Code)
			}
		}
	})
}
