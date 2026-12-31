package system

// PG-Integrationstests für die Theken-Auskunft (theken_auskunft.go).
//
// Echtes Postgres statt pgxmock, weil die geprüfte Logik in SQL lebt (JSONB-Suche
// in audit_log.details, LEFT JOINs auf gelöschte Personen) — und weil die Ereignisse
// von den echten Schreibern stammen sollen (LegeAusleiheAn und BucheRueckgabeZum mit dem Eintrag
// ins Protokoll wie an der Theke, LoescheVerlusteEndgueltig, AnonymisiereAbgaenger), nicht von
// nachgestellten INSERTs: Nur so prüft der Test den Live-Pfad und nicht die eigene Annahme über
// dessen Format. Ausnahme ist die Übernahme aus der bisherigen Bibliothekssoftware, deren
// Schreiber nur ihr Paket erreicht.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/code39"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// thekenTestWelt legt Bearbeiter, Schüler, Titel und Exemplar an und räumt alles
// wieder ab — inklusive der Audit-Spuren, die die echten Schreiber hinterlassen.
type thekenTestWelt struct {
	adminID, schuelerID, titelID, exemplarID, barcode string
}

func baueThekenWelt(t *testing.T, pool *pgxpool.Pool) thekenTestWelt {
	t.Helper()
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	w := thekenTestWelt{barcode: "TRS-" + suffix}

	if err := pool.QueryRow(ctx, `
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Theo', 'Theke', $1, 'admin', true) RETURNING id
	`, "tresen-"+suffix+"@example.org").Scan(&w.adminID); err != nil {
		t.Fatalf("Bearbeiter anlegen: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
		VALUES ($1, 'Selma', 'Suchspur', '05A', 2030) RETURNING id
	`, "TRSS-"+suffix).Scan(&w.schuelerID); err != nil {
		t.Fatalf("Schüler anlegen: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO buecher_titel (titel, autor, medientyp)
		VALUES ('Theken-Testband', 'Prüfer', 'Buch') RETURNING id
	`).Scan(&w.titelID); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar)
		VALUES ($1, $2, true) RETURNING id
	`, w.titelID, w.barcode).Scan(&w.exemplarID); err != nil {
		t.Fatalf("Exemplar anlegen: %v", err)
	}

	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM audit_log WHERE datensatz_id IN ($1, $2)`, w.exemplarID, w.schuelerID)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM audit_logs WHERE details->>'barcode' = $1`, w.barcode)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM ausleihen WHERE exemplar_id = $1 OR schueler_id = $2`, w.exemplarID, w.schuelerID)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM buecher_exemplare WHERE id = $1`, w.exemplarID)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM buecher_titel WHERE id = $1`, w.titelID)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM schueler WHERE id = $1`, w.schuelerID)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM benutzer WHERE id = $1`, w.adminID)
	})
	return w
}

// bucheAusleihe bucht eine Ausleihe wie der Dienst an der Theke und liefert ihre Kennung.
func bucheAusleihe(t *testing.T, pool *pgxpool.Pool, exemplarID, leserID, bearbeiterID string) string {
	t.Helper()
	var ausleiheID string
	pgtest.InTx(t, pool, func(tx pgx.Tx) error {
		var err error
		ausleiheID, err = bucheAusleiheInTx(context.Background(), tx, pool, exemplarID, leserID, bearbeiterID)
		return err
	})
	return ausleiheID
}

// bucheAusleiheInTx schreibt Ausleihe und Eintrag ins Protokoll in einer Transaktion, wie
// service/ausleihe_faelle.go.
func bucheAusleiheInTx(ctx context.Context, tx pgx.Tx, pool *pgxpool.Pool, exemplarID, leserID, bearbeiterID string) (string, error) {
	ausleihe, err := repository.LegeAusleiheAn(ctx, tx, repository.AusleiheNeu{
		ExemplarID: exemplarID, LeserID: leserID, BearbeiterID: bearbeiterID,
		RueckgabeFrist: time.Now().AddDate(0, 0, 14),
	})
	if err != nil {
		return "", err
	}
	if ausleihe == nil {
		return "", fmt.Errorf("exemplar %s ist schon verliehen", exemplarID)
	}
	return ausleihe.ID, repository.NewProtokollAbfragen(pool).ProtokolliereAusleihe(ctx, tx, exemplarID, leserID, "", bearbeiterID)
}

// bucheRueckgabeInTx bucht die Rückgabe wie der Dienst an der Theke (service/rueckgabe.go).
func bucheRueckgabeInTx(ctx context.Context, tx pgx.Tx, pool *pgxpool.Pool, ausleiheID, exemplarID, leserID, bearbeiterID string) error {
	if err := repository.BucheRueckgabeZum(ctx, tx, ausleiheID, bearbeiterID, false, nil); err != nil {
		return err
	}
	return repository.NewProtokollAbfragen(pool).ProtokolliereRueckgabe(ctx, tx, exemplarID, leserID, "", bearbeiterID)
}

// rufeThekenAuskunft führt die Tür mit Sitzung im Kontext aus (so, wie die
// Middleware sie nach verlangeRecht hinterlegt) und liest die Antwort.
func rufeThekenAuskunft(t *testing.T, srv *Tueren, adminID, barcode string) thekenAuskunft {
	t.Helper()
	// Kodiert wie die Oberfläche (encodeURIComponent): Das Prüfzeichen von Code 39 kann ein
	// Leerzeichen, „+“ oder „%“ sein.
	req := httptest.NewRequest(http.MethodGet, "/api/audit/tresen-auskunft?barcode="+url.QueryEscape(barcode), nil)
	req = req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel,
		&auth.Claims{KontoID: adminID, Rolle: auth.RolleAdmin}))
	rec := httptest.NewRecorder()
	srv.ThekenAuskunft(repository.NewProtokollAbfragen(srv.DB.Pool)).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Status %d, Körper: %s", rec.Code, rec.Body.String())
	}
	var auskunft thekenAuskunft
	if err := json.Unmarshal(rec.Body.Bytes(), &auskunft); err != nil {
		t.Fatalf("Antwort unlesbar: %v", err)
	}
	return auskunft
}

// Der namensgebende Fall: Exemplar ausgeliehen, zurückgegeben, als Verlust gebucht
// und endgültig gelöscht — die Zeile in buecher_exemplare existiert nicht mehr.
// Die Auskunft muss den Weg über die Angaben im Protokoll finden und den Entleiher nennen.
func TestThekenAuskunftFindetGeloeschtesExemplar(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	w := baueThekenWelt(t, pool)

	auditRepo := repository.NewProtokollAbfragen(pool)
	pgtest.InTx(t, pool, func(tx pgx.Tx) error {
		if err := auditRepo.ProtokolliereAusleihe(ctx, tx, w.exemplarID, w.schuelerID, "", w.adminID); err != nil {
			return err
		}
		return auditRepo.ProtokolliereRueckgabe(ctx, tx, w.exemplarID, w.schuelerID, "", w.adminID)
	})

	// Verlust buchen und über den echten Löschpfad endgültig entfernen; der schreibt den
	// Barcode ins Protokoll, und daran hängt die Auskunft.
	if _, err := pool.Exec(ctx, `
		UPDATE buecher_exemplare
		SET ist_ausgesondert = true, ist_ausleihbar = false, aussonderung_grund = 'VERLUST'
		WHERE id = $1`, w.exemplarID); err != nil {
		t.Fatalf("Verlust buchen: %v", err)
	}
	geloescht, err := repository.NewInventurAbfragen(pool).
		LoescheVerlusteEndgueltig(ctx, []string{w.exemplarID}, w.adminID)
	if err != nil || len(geloescht) != 1 {
		t.Fatalf("endgültig löschen: %v (gelöscht: %v)", err, geloescht)
	}

	auskunft := rufeThekenAuskunft(t, srv, w.adminID, w.barcode)

	if len(auskunft.Exemplare) != 1 {
		t.Fatalf("len(auskunft.Exemplare) = %d, erwartet 1 Exemplar-Treffer: %+v", len(auskunft.Exemplare), auskunft.Exemplare)
	}
	if e := auskunft.Exemplare[0]; e.Status != "geloescht" || e.Titel != "Theken-Testband" {
		t.Errorf("Exemplar-Treffer falsch: %+v", e)
	}
	if len(auskunft.Ereignisse) != 2 {
		t.Fatalf("len(auskunft.Ereignisse) = %d, erwartet 2 Ereignisse (Ausleihe+Rückgabe)", len(auskunft.Ereignisse))
	}
	for _, e := range auskunft.Ereignisse {
		if e.Entleiher != "Selma Suchspur" || e.Klasse != "05A" || e.PersonenbezugGetilgt {
			t.Errorf("Ereignis %s: Entleiher %q / Klasse %q / getilgt %v — erwartet Selma Suchspur, 05A, false",
				e.Aktion, e.Entleiher, e.Klasse, e.PersonenbezugGetilgt)
		}
		if e.Bearbeiter != "Theo Theke" {
			t.Errorf("Bearbeiter %q, erwartet Theo Theke", e.Bearbeiter)
		}
	}

	// Die Zusage „jeder Abruf protokolliert sich selbst": genau ein Eintrag mit
	// Barcode und Trefferzahlen im Verwaltungsprotokoll.
	var protokolle int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM audit_logs
		WHERE aktion = 'TRESEN_AUSKUNFT' AND admin_id = $1 AND details->>'barcode' = $2
	`, w.adminID, w.barcode).Scan(&protokolle); err != nil {
		t.Fatalf("Protokoll zählen: %v", err)
	}
	if protokolle != 1 {
		t.Errorf("protokolle = %d, erwartet genau 1 TRESEN_AUSKUNFT-Protokolleintrag", protokolle)
	}
}

// Das Nachbuchen bucht ein Buch, das noch auf dem vorigen Leser steht, in einem Zug auf den nächsten
// um; Rückgabe und Ausleihe tragen dieselbe Zeit. Oben steht, wer das Buch hat: Mit der Rückgabe
// oben läse sich ein verliehenes Buch als zurückgegeben.
func TestThekenAuskunft_UmbuchungAusleiheStehtOben(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	vorher, nachher := baueThekenWelt(t, pool), baueThekenWelt(t, pool)
	if _, err := pool.Exec(ctx, `UPDATE schueler SET vorname = 'Nora', nachname = 'Nachfolge' WHERE id = $1`, nachher.schuelerID); err != nil {
		t.Fatal(err)
	}

	erste := bucheAusleihe(t, pool, vorher.exemplarID, vorher.schuelerID, vorher.adminID)
	pgtest.InTx(t, pool, func(tx pgx.Tx) error {
		if err := bucheRueckgabeInTx(ctx, tx, pool, erste, vorher.exemplarID, vorher.schuelerID, vorher.adminID); err != nil {
			return err
		}
		_, err := bucheAusleiheInTx(ctx, tx, pool, vorher.exemplarID, nachher.schuelerID, vorher.adminID)
		return err
	})

	ereignisse := rufeThekenAuskunft(t, srv, vorher.adminID, vorher.barcode).Ereignisse
	if len(ereignisse) != 3 {
		t.Fatalf("len(ereignisse) = %d, erwartet die Umbuchung und davor die erste Ausleihe", len(ereignisse))
	}
	if e := ereignisse[0]; e.Aktion != "CHECKOUT" || e.Entleiher != "Nora Nachfolge" {
		t.Errorf("oben steht %s von %s, erwartet die Ausleihe an Nora Nachfolge", e.Aktion, e.Entleiher)
	}
	if e := ereignisse[1]; e.Aktion != "RETURN" || e.Entleiher != "Selma Suchspur" {
		t.Errorf("darunter steht %s von %s, erwartet die Rückgabe von Selma Suchspur", e.Aktion, e.Entleiher)
	}
	if e := ereignisse[2]; e.Aktion != "CHECKOUT" || e.Entleiher != "Selma Suchspur" {
		t.Errorf("unten steht %s von %s, erwartet die erste Ausleihe an Selma Suchspur", e.Aktion, e.Entleiher)
	}
}

// Nach der DSGVO-Tilgung darf auch dieser Leseweg nichts mehr zuordnen — der
// Vorgang bleibt sichtbar (das Exemplar war unterwegs), aber ausdrücklich als
// „Personenbezug getilgt", nicht als leere Zelle. Die Ausleihe hängt danach an einer Leserzeile,
// die keine Person mehr ist (anonymized_at); dem Protokoll fehlt der Bezug (TilgeSchuelerSpuren).
func TestThekenAuskunftZeigtGetilgtenBezug(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	w := baueThekenWelt(t, pool)

	ausleiheID := bucheAusleihe(t, pool, w.exemplarID, w.schuelerID, w.adminID)
	pgtest.InTx(t, pool, func(tx pgx.Tx) error {
		return bucheRueckgabeInTx(ctx, tx, pool, ausleiheID, w.exemplarID, w.schuelerID, w.adminID)
	})
	// Der echte Weg eines Abgängers ohne offene Vorgänge (dieselben Zuweisungen wie der nächtliche
	// Lauf, dieselbe Tilgung wie Purge und Cron), nicht ein nachgebautes UPDATE.
	pgtest.InTx(t, pool, func(tx pgx.Tx) error {
		return repository.AnonymisiereAbgaenger(ctx, tx, w.schuelerID)
	})

	auskunft := rufeThekenAuskunft(t, srv, w.adminID, w.barcode)

	if len(auskunft.Exemplare) != 1 || auskunft.Exemplare[0].Status != "im_bestand" {
		t.Fatalf("auskunft.Exemplare = %+v, erwartet 1 Treffer im Bestand", auskunft.Exemplare)
	}
	if len(auskunft.Ereignisse) != 2 {
		t.Fatalf("len(auskunft.Ereignisse) = %d, erwartet Ausleihe und Rückgabe", len(auskunft.Ereignisse))
	}
	for _, e := range auskunft.Ereignisse {
		if !e.PersonenbezugGetilgt || e.Entleiher != "" || e.Klasse != "" {
			t.Errorf("Eintrag nach Anonymisierung = %+v, erwartet getilgt=true ohne Namen und Klasse", e)
		}
	}
}

// Ein altes Etikett trägt im Strichcode nicht die Nummer des Bestands: die bisherige Bibliothekssoftware eine EAN-13 um
// die Mediennummer, ein Code-39-Etikett ein angehängtes Prüfzeichen. Die Auskunft löst beide
// auf wie die Theke (service.ExemplarKandidaten) und findet auch die Nummer, die auf dem Etikett gedruckt
// ist, solange das Buch da ist und danach im Protokoll.
func TestThekenAuskunftLiestAlteAufdrucke(t *testing.T) {
	pool := pgtest.Pool(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	frage := func(t *testing.T, w thekenTestWelt, scan string) {
		t.Helper()
		t.Cleanup(func() {
			pgtest.RaeumeAuf(t, pool, `DELETE FROM audit_logs WHERE details->>'barcode' = $1`, scan)
		})
		auskunft := rufeThekenAuskunft(t, srv, w.adminID, scan)
		if len(auskunft.Exemplare) != 1 || auskunft.Exemplare[0].Titel != "Theken-Testband" {
			t.Errorf("Auskunft zu %q: Exemplare = %+v, erwartet den Theken-Testband", scan, auskunft.Exemplare)
		}
	}

	t.Run("Code 39 mit Prüfzeichen", func(t *testing.T) {
		w := baueThekenWelt(t, pool)
		zeichen, ok := code39.Pruefzeichen(w.barcode)
		if !ok {
			t.Fatalf("kein Prüfzeichen zu %q", w.barcode)
		}
		frage(t, w, w.barcode+string(zeichen))
	})

	t.Run("Etikett von der bisherigen Bibliothekssoftware", func(t *testing.T) {
		w := baueThekenWelt(t, pool)
		nummer := strconv.FormatInt(1000000+time.Now().UnixNano()%9000000, 10)
		if _, err := pool.Exec(context.Background(),
			`UPDATE buecher_exemplare SET barcode_id = $1 WHERE id = $2`, nummer, w.exemplarID); err != nil {
			t.Fatalf("Mediennummer setzen: %v", err)
		}
		frage(t, w, altsoftwareEtikett(nummer))
	})

	t.Run("die Nummer, die darauf gedruckt ist", func(t *testing.T) {
		w := baueThekenWelt(t, pool)
		ctx := context.Background()
		nummer := strconv.FormatInt(10000+time.Now().UnixNano()%90000, 10)
		// Mehr Strichcodes im selben Bereich, als die Antwort nennt; ihre Stellenzahl 0 trägt kein altes Etikett.
		if _, err := pool.Exec(ctx, `INSERT INTO buecher_exemplare (titel_id, barcode_id)
			SELECT $1, $2 || '000' || lpad(g::text, 3, '0') || '00' FROM generate_series(1, 25) g`, w.titelID, nummer); err != nil {
			t.Fatalf("weitere Exemplare anlegen: %v", err)
		}
		if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET barcode_id = $1 WHERE id = $2`, altsoftwareEtikett(nummer), w.exemplarID); err != nil {
			t.Fatalf("Strichcode setzen: %v", err)
		}
		// Der Strichcode zu 123450 liegt im selben Bereich wie der zu 12345; gemeint ist dieses Buch nicht.
		if _, err := pool.Exec(ctx, `INSERT INTO buecher_exemplare (titel_id, barcode_id) VALUES ($1, $2)`, w.titelID, altsoftwareEtikett(nummer+"0")); err != nil {
			t.Fatalf("zweites Exemplar anlegen: %v", err)
		}
		frage(t, w, nummer)
		if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET ist_ausleihbar = false, ist_ausgesondert = true, aussonderung_grund = 'VERLUST' WHERE id = $1`, w.exemplarID); err != nil {
			t.Fatalf("als Verlust buchen: %v", err)
		}
		if _, err := repository.NewInventurAbfragen(pool).LoescheVerlusteEndgueltig(ctx, []string{w.exemplarID}, w.adminID); err != nil {
			t.Fatalf("endgültig löschen: %v", err)
		}
		frage(t, w, nummer)
	})

	// Das eine Buch steht unter der kurzen Nummer selbst, auf dem Etikett des anderen ist sie gedruckt.
	t.Run("zwei Bücher mit derselben Nummer", func(t *testing.T) {
		w := baueThekenWelt(t, pool)
		ctx := context.Background()
		nummer := strconv.FormatInt(10000+time.Now().UnixNano()%90000, 10)
		if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET barcode_id = $1 WHERE id = $2`, nummer, w.exemplarID); err != nil {
			t.Fatalf("kurze Nummer setzen: %v", err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO buecher_exemplare (titel_id, barcode_id) VALUES ($1, $2)`, w.titelID, altsoftwareEtikett(nummer)); err != nil {
			t.Fatalf("Exemplar mit altem Etikett anlegen: %v", err)
		}
		t.Cleanup(func() {
			pgtest.RaeumeAuf(t, pool, `DELETE FROM audit_logs WHERE details->>'barcode' = $1`, nummer)
		})
		if auskunft := rufeThekenAuskunft(t, srv, w.adminID, nummer); len(auskunft.Exemplare) != 2 {
			t.Errorf("Auskunft zu %q: Exemplare = %+v, erwartet beide Bücher", nummer, auskunft.Exemplare)
		}
	})
}

// altsoftwareEtikett baut den Strichcode, den die bisherige Bibliothekssoftware zu einer Mediennummer druckt: die Nummer mit
// Nullen auf acht Stellen, die Bibliotheksnummer, die Stellenzahl und die Prüfziffer der EAN-13
// (zu 76887: 7688700012351).
func altsoftwareEtikett(nummer string) string {
	daten := nummer + strings.Repeat("0", 8-len(nummer)) + "123" + strconv.Itoa(len(nummer))
	summe := 0
	for i, c := range daten {
		gewicht := 1
		if i%2 == 1 {
			gewicht = 3
		}
		summe += int(c-'0') * gewicht
	}
	return daten + strconv.Itoa((10-summe%10)%10)
}

// Ein nie vergebener Barcode ist eine leere, aber gültige Antwort (200) — und auch
// der ergebnislose Abruf hinterlässt seine Protokollspur.
func TestThekenAuskunftOhneTreffer(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	w := baueThekenWelt(t, pool)

	auskunft := rufeThekenAuskunft(t, srv, w.adminID, "NIE-VERGEBEN-4711")
	if len(auskunft.Exemplare) != 0 || len(auskunft.Ereignisse) != 0 {
		t.Errorf("rufeThekenAuskunft(…) = %+v, erwartet leere Auskunft", auskunft)
	}

	var protokolle int
	if err := pool.QueryRow(ctx, `
		SELECT count(*) FROM audit_logs
		WHERE aktion = 'TRESEN_AUSKUNFT' AND admin_id = $1 AND details->>'barcode' = 'NIE-VERGEBEN-4711'
	`, w.adminID).Scan(&protokolle); err != nil {
		t.Fatalf("Protokoll zählen: %v", err)
	}
	if protokolle != 1 {
		t.Errorf("auch der Abruf ohne Treffer muss protokolliert sein (waren %d)", protokolle)
	}
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM audit_logs WHERE details->>'barcode' = 'NIE-VERGEBEN-4711'`)
	})
}

// Nach dem endgültigen Löschen ist eine Nummer frei: Auch zu einer, die oft neu vergeben und wieder gelöscht
// wurde, bleibt die Antwort kurz.
func TestThekenAuskunft_NenntHoechstensZwanzigExemplare(t *testing.T) {
	pool := pgtest.Pool(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	w := baueThekenWelt(t, pool)
	const barcode = "OFT-GELOESCHT-4711"
	if _, err := pool.Exec(context.Background(), `
		INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, details)
		SELECT 'buecher_exemplare', 'DELETE', gen_random_uuid(), 'SYSTEM', jsonb_build_object('barcode_id', $1::text) FROM generate_series(1, 25)`, barcode); err != nil {
		t.Fatalf("gelöschte Exemplare anlegen: %v", err)
	}
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM audit_log WHERE details->>'barcode_id' = $1`, barcode)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM audit_logs WHERE details->>'barcode' = $1`, barcode)
	})
	if n := len(rufeThekenAuskunft(t, srv, w.adminID, barcode).Exemplare); n != 20 {
		t.Errorf("%d Exemplare, erwartet 20", n)
	}
}

// Ohne Barcode gibt es keine Suche — 400, bevor irgendetwas die Datenbank berührt
// (deshalb kommt dieser Fall ohne Pool aus).
func TestThekenAuskunftOhneBarcode(t *testing.T) {
	srv := &Tueren{Basis: &tuer.Basis{}}
	req := httptest.NewRequest(http.MethodGet, "/api/audit/tresen-auskunft", nil)
	rec := httptest.NewRecorder()
	srv.ThekenAuskunft(nil).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("rec.Code = %d, erwartet 400 ohne barcode", rec.Code)
	}
}

// Ein Kollege leiht wie jeder Leser (Migration 125): ProtokolliereAusleihe bekommt seine
// Leser-Id als schuelerID, benutzerID bleibt leer (alle acht Aufrufer). Löste die Auskunft den
// Namen über die Sicht `schueler` auf, fände sie für einen Kollegen nichts und meldete
// „Personenbezug getilgt", obwohl Person und Bezug da sind.
func TestThekenAuskunftNenntDenKollegen(t *testing.T) {
	pool := pgtest.Pool(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	w := baueThekenWelt(t, pool)

	kollegeID := testdaten.LegeLeserAn(t, pool, "TRSK-"+w.barcode, "Kim", "Kollegin", "liv")
	t.Cleanup(func() {
		pgtest.RaeumeAuf(t, pool, `DELETE FROM audit_log WHERE datensatz_id = $1`, kollegeID)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM ausleihen WHERE schueler_id = $1`, kollegeID)
		pgtest.RaeumeAuf(t, pool, `DELETE FROM leser WHERE id = $1`, kollegeID)
	})

	bucheAusleihe(t, pool, w.exemplarID, kollegeID, w.adminID)

	auskunft := rufeThekenAuskunft(t, srv, w.adminID, w.barcode)
	if len(auskunft.Ereignisse) != 1 {
		t.Fatalf("len(auskunft.Ereignisse) = %d, erwartet 1 Ereignis", len(auskunft.Ereignisse))
	}
	e := auskunft.Ereignisse[0]
	if e.PersonenbezugGetilgt || e.Entleiher != "Kim Kollegin" || e.Klasse != "LiV" {
		t.Errorf("Kollege als Entleiher = %+v, erwartet Kim Kollegin / LiV ohne Tilgung", e)
	}
}

// Ein bestelltes Exemplar hat seine Nummer schon, im Bestand steht es noch nicht: Die Auskunft
// nennt es wie die Buchakte „bestellt“ (SQLExemplarImBestand).
func TestThekenAuskunftNenntBestelltesExemplar(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	w := baueThekenWelt(t, pool)
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET bestellstatus = 'bestellt', ist_ausleihbar = false WHERE id = $1`, w.exemplarID); err != nil {
		t.Fatalf("Exemplar auf bestellt setzen: %v", err)
	}

	auskunft := rufeThekenAuskunft(t, srv, w.adminID, w.barcode)

	if len(auskunft.Exemplare) != 1 || auskunft.Exemplare[0].Status != "bestellt" {
		t.Fatalf("auskunft.Exemplare = %+v, erwartet 1 bestelltes Exemplar", auskunft.Exemplare)
	}
}
