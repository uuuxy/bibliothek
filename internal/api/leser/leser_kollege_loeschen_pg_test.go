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
	"bibliothek/internal/tuertest"
)

// Einen Kollegen löschen — und mit ihm seinen Zugang.
//
// Festgelegt ist: „wenn ein kollege gelöscht wird dann wird alles gelöscht oder nicht das
// wäre doch das logischste oder nicht." Schriebe der Löschweg (Prüfung, Papierkorb,
// Wiederherstellen, endgültiges Entfernen) gegen die Sicht `schueler`, die nur Schüler
// zeigt, träfe er bei einem Kollegen null Zeilen und antwortete „nicht gefunden".
//
// Das Konto bleibt nicht als abgeschaltete Hülle stehen: Es hielte die Adresse besetzt
// (benutzer_email_unique), und wer die Person danach neu anlegt, bekäme „steht bereits ein
// Zugang" — über einen Eintrag, der im Papierkorb liegt und nirgends zu sehen ist.
func TestKollegeLoeschen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	loesche := func(t *testing.T, id, alsKonto string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodDelete, "/api/schueler/"+id, nil)
		req.SetPathValue("id", id)
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: alsKonto, Rolle: auth.RolleAdmin}))
		rec := httptest.NewRecorder()
		srv.LeserLoeschen(repository.NewLeserAbfragen(pool))(rec, req)
		return rec
	}

	// Ein Kollege mit Konto, wie ihn „Leser anlegen" erzeugt.
	kollegeMitKonto := func(t *testing.T, vorname, nachname, email string) (leserID, kontoID string) {
		t.Helper()
		if err := pool.QueryRow(ctx, `
			INSERT INTO leser (vorname, nachname, art) VALUES ($1, $2, 'lehrkraft') RETURNING id::text`,
			vorname, nachname).Scan(&leserID); err != nil {
			t.Fatalf("Leserzeile anlegen: %v", err)
		}
		if err := pool.QueryRow(ctx, `
			INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv, leser_id)
			VALUES ($1, $2, $3, 'kollegium', true, $4) RETURNING id::text`,
			vorname, nachname, email, leserID).Scan(&kontoID); err != nil {
			t.Fatalf("Konto anlegen: %v", err)
		}
		return leserID, kontoID
	}

	zaehle := func(t *testing.T, sql string, args ...any) int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatalf("zählen: %v", err)
		}
		return n
	}

	// Ein echtes Admin-Konto: `audit_log.bearbeiter_id` trägt einen Fremdschlüssel auf
	// benutzer(id). Eine erfundene UUID ließe den Löschweg mit 500 enden — am Protokoll,
	// nicht an der Sache.
	var admin string
	if err := pool.QueryRow(ctx, `
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Lösch', 'Admin', 'loesch.admin@schule.invalid', 'admin', true)
		RETURNING id::text`).Scan(&admin); err != nil {
		t.Fatalf("Admin anlegen: %v", err)
	}

	t.Run("die Leserzeile wandert in den Papierkorb, das Konto ist weg", func(t *testing.T) {
		leserID, _ := kollegeMitKonto(t, "Karla", "Loeschbar", "karla.loeschbar@schule.invalid")

		if rec := loesche(t, leserID, admin); rec.Code != http.StatusOK {
			t.Fatalf("Antwort %d: %s", rec.Code, rec.Body.String())
		}

		var geloescht bool
		if err := pool.QueryRow(ctx, `SELECT deleted_at IS NOT NULL FROM leser WHERE id = $1`, leserID).Scan(&geloescht); err != nil {
			t.Fatalf("Leserzeile lesen: %v", err)
		}
		if !geloescht {
			t.Error("die Leserzeile liegt nicht im Papierkorb")
		}
		if n := zaehle(t, `SELECT count(*) FROM benutzer WHERE leser_id = $1`, leserID); n != 0 {
			t.Errorf("das Konto steht noch (%d)", n)
		}
		// Die Adresse ist wieder frei — sonst scheiterte die Neuanlage an einem Eintrag,
		// den niemand sieht.
		if n := zaehle(t, `SELECT count(*) FROM benutzer WHERE lower(email) = 'karla.loeschbar@schule.invalid'`); n != 0 {
			t.Errorf("die Adresse ist weiter belegt (%d)", n)
		}
	})

	// Praktikum und Fachbereich haben nie ein Konto (Migration 153, leserart.HatKonto).
	// Gerade Praktikanten gehen nach Wochen wieder; ihr Eintrag muss sich ohne Konto löschen
	// lassen, statt am fehlenden Konto zu scheitern.
	t.Run("ein Praktikum ohne Konto wandert in den Papierkorb", func(t *testing.T) {
		var leserID string
		if err := pool.QueryRow(ctx, `
			INSERT INTO leser (vorname, nachname, art) VALUES ('Pia', 'Praktikum', 'praktikum')
			RETURNING id::text`).Scan(&leserID); err != nil {
			t.Fatalf("Leserzeile anlegen: %v", err)
		}
		if rec := loesche(t, leserID, admin); rec.Code != http.StatusOK {
			t.Fatalf("Antwort %d: %s", rec.Code, rec.Body.String())
		}
		if n := zaehle(t, `SELECT count(*) FROM leser WHERE id = $1 AND deleted_at IS NOT NULL`, leserID); n != 1 {
			t.Error("das Praktikum liegt nicht im Papierkorb")
		}
	})

	t.Run("der gelöschte Kollege steht im Papierkorb", func(t *testing.T) {
		leserID, _ := kollegeMitKonto(t, "Paul", "Papierkorb", "paul.papierkorb@schule.invalid")
		if rec := loesche(t, leserID, admin); rec.Code != http.StatusOK {
			t.Fatalf("löschen: %d %s", rec.Code, rec.Body.String())
		}

		req := httptest.NewRequest(http.MethodGet, "/api/schueler/deleted", nil)
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: admin, Rolle: auth.RolleAdmin}))
		rec := httptest.NewRecorder()
		srv.Papierkorb()(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("Papierkorb: %d %s", rec.Code, rec.Body.String())
		}
		// Ohne die Zeile im Papierkorb wäre das Löschen eine Einbahnstraße: Wer sich
		// vertippt hat, käme an den Eintrag nicht mehr heran.
		if !strings.Contains(rec.Body.String(), "Papierkorb") {
			t.Errorf("der gelöschte Kollege fehlt im Papierkorb: %s", rec.Body.String())
		}
		// Die Art reist mit: Ohne sie stand der Kollege dort als „Klasse unbekannt“.
		if !strings.Contains(rec.Body.String(), `"art":"lehrkraft"`) {
			t.Errorf("die Zeile nennt die Art des Kollegen nicht: %s", rec.Body.String())
		}
	})

	t.Run("wiederhergestellt kommt er ohne Zugang zurück", func(t *testing.T) {
		leserID, _ := kollegeMitKonto(t, "Rita", "Rueckkehr", "rita.rueckkehr@schule.invalid")
		if rec := loesche(t, leserID, admin); rec.Code != http.StatusOK {
			t.Fatalf("löschen: %d %s", rec.Code, rec.Body.String())
		}

		req := httptest.NewRequest(http.MethodPost, "/api/schueler/"+leserID+"/restore", nil)
		req.SetPathValue("id", leserID)
		req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
			&auth.Claims{KontoID: admin, Rolle: auth.RolleAdmin}))
		rec := httptest.NewRecorder()
		srv.LeserWiederherstellen()(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("wiederherstellen: %d %s", rec.Code, rec.Body.String())
		}
		// Im Papierkorb liegt auch das Kollegium: Die Antworten sagen „Leser“, nicht „Schüler“.
		if !strings.Contains(rec.Body.String(), `"message":"Leser wiederhergestellt"`) {
			t.Errorf("LeserWiederherstellen: Antwort %s, erwartet „Leser wiederhergestellt“", rec.Body.String())
		}
		nochmal := httptest.NewRecorder()
		srv.LeserWiederherstellen()(nochmal, req)
		if got, erwartet := tuertest.Fehlermeldung(t, nochmal), "Leser nicht im Papierkorb gefunden"; nochmal.Code != http.StatusNotFound || got != erwartet {
			t.Errorf("zweites Wiederherstellen: %d %q, erwartet 404 %q", nochmal.Code, got, erwartet)
		}

		var imPapierkorb, gesperrt bool
		if err := pool.QueryRow(ctx,
			`SELECT deleted_at IS NOT NULL, ist_gesperrt FROM leser WHERE id = $1`, leserID).Scan(&imPapierkorb, &gesperrt); err != nil {
			t.Fatalf("Leserzeile lesen: %v", err)
		}
		if imPapierkorb {
			t.Error("die Zeile liegt weiter im Papierkorb")
		}
		// Die Lösch-Sperre muss fallen, sonst steht ein Kollege zurück, der nichts ausleihen
		// kann (Zombie-Sperre).
		if gesperrt {
			t.Error("der wiederhergestellte Kollege bleibt gesperrt")
		}
		// Der Zugang kommt nicht von allein zurück — er wird über die Schul-E-Mail in der
		// Akte neu angelegt.
		if n := zaehle(t, `SELECT count(*) FROM benutzer WHERE leser_id = $1`, leserID); n != 0 {
			t.Errorf("ein Konto ist wieder aufgetaucht (%d)", n)
		}
	})

	t.Run("der eigene Eintrag lässt sich nicht löschen", func(t *testing.T) {
		leserID, kontoID := kollegeMitKonto(t, "Selbst", "Schutz", "selbst.schutz@schule.invalid")
		rec := loesche(t, leserID, kontoID)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("Antwort %d (erwartet 403): %s", rec.Code, rec.Body.String())
		}
		if n := zaehle(t, `SELECT count(*) FROM benutzer WHERE leser_id = $1`, leserID); n != 1 {
			t.Errorf("das eigene Konto wurde angetastet (%d)", n)
		}
	})

	t.Run("mit offenen Büchern wird nicht gelöscht", func(t *testing.T) {
		leserID, _ := kollegeMitKonto(t, "Bert", "Buchoffen", "bert.buchoffen@schule.invalid")
		// Selbst angelegt statt im Bestand gesucht: testdaten.LeereBestandsdaten räumt ihn weg,
		// und ein übersprungener Test auf leerer Tabelle wäre grün ohne Aussage.
		var titelID, exemplarID string
		if err := pool.QueryRow(ctx,
			`INSERT INTO buecher_titel (titel) VALUES ('Loesch-Titel') RETURNING id::text`).Scan(&titelID); err != nil {
			t.Fatalf("Titel anlegen: %v", err)
		}
		if err := pool.QueryRow(ctx,
			`INSERT INTO buecher_exemplare (titel_id, barcode_id) VALUES ($1, 'B-LOESCH-1') RETURNING id::text`,
			titelID).Scan(&exemplarID); err != nil {
			t.Fatalf("Exemplar anlegen: %v", err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist)
			VALUES ($1, $2, NOW(), NOW() + INTERVAL '30 days')`, exemplarID, leserID); err != nil {
			t.Fatalf("Ausleihe anlegen: %v", err)
		}

		rec := loesche(t, leserID, admin)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("Antwort %d (erwartet 400): %s", rec.Code, rec.Body.String())
		}
		// Und das Konto steht noch: Eine abgewiesene Löschung darf nichts angefasst haben.
		if n := zaehle(t, `SELECT count(*) FROM benutzer WHERE leser_id = $1`, leserID); n != 1 {
			t.Errorf("das Konto ist trotz Abweisung weg (%d)", n)
		}
	})
}
