package inventurlauf

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestScanVerbuchen_FremderBereichNichtErfasst: Ein Buch außerhalb des Bereichs (ein
// Mathebuch, während eine Inventur für Deutsch läuft) wird mit 409 abgewiesen und nicht im
// Lauf für Deutsch verbucht. Sonst fehlte es beim Abschluss der Inventur für Mathematik und
// würde als Verlust gebucht, obwohl es im Regal steht.
func TestScanVerbuchen_FremderBereichNichtErfasst(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE inventur_sessions RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("Sessions leeren: %v", err)
	}
	testdaten.LeereBestandsdaten(t, pool)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	barcodeMathe := "B-M-" + suffix
	barcodeDeutsch := "B-D-" + suffix
	sigDeutsch := "INV-Deutsch-" + suffix
	testdaten.LegeExemplarMitSignaturAn(t, pool, sigDeutsch, barcodeDeutsch)
	exMathe := testdaten.LegeExemplarMitSignaturAn(t, pool, "INV-Mathe-"+suffix, barcodeMathe)

	invRepo := repository.NewInventurAbfragen(pool)
	session, err := invRepo.LegeLaufAn(ctx, "signature", repository.InventurBereich{Signatur: &sigDeutsch}, "Deutsch", "")
	if err != nil {
		t.Fatalf("Deutsch-Session anlegen: %v", err)
	}

	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	// Mathebuch im Lauf für Deutsch: 409, nicht erfasst.
	rec := inventurScan(t, srv, session.ID, barcodeMathe)
	if rec.Code != http.StatusConflict {
		t.Fatalf("Fremd-Scope-Scan = %d, erwartet 409: %s", rec.Code, rec.Body.String())
	}
	if n := erfasstFuer(t, pool, session.ID, exMathe); n != 0 {
		t.Errorf("Mathe-Exemplar wurde trotz Fremd-Scope in der Deutsch-Session verbucht (%d Erfassungen) "+
			"— es würde später als Verlust gebucht", n)
	}

	// Die 409-Antwort muss strukturiert sein: echter Titel + Status "ausser_scope" + Warntext,
	// damit die Oberfläche kein "Unbekanntes Buch" anzeigt, sondern eine Warnung.
	var payload scanAntwort
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("409-Body nicht als scanAntwort lesbar: %v (%s)", err, rec.Body.String())
	}
	if payload.Status != "ausser_scope" {
		t.Errorf("Status = %q, erwartet \"ausser_scope\"", payload.Status)
	}
	if payload.Titel == "" {
		t.Error("409-Antwort trägt keinen Buchtitel — das Frontend würde \"Unbekanntes Buch\" zeigen")
	}
	if len(payload.Warnungen) == 0 {
		t.Error("409-Antwort trägt keinen Warntext")
	}
	if payload.LaufStand != nil {
		t.Errorf("409-Antwort nennt einen Stand %+v, obwohl nichts erfasst wurde", *payload.LaufStand)
	}

	// Deutschbuch im Lauf für Deutsch: 200, erfasst (Gegenprobe).
	rec = inventurScan(t, srv, session.ID, barcodeDeutsch)
	if rec.Code != http.StatusOK {
		t.Fatalf("Scope-konformer Scan = %d, erwartet 200: %s", rec.Code, rec.Body.String())
	}
}

// Löscht ein anderer Platz das Buch, während der Scan läuft, gibt es zum Barcode kein Exemplar
// mehr. „Das geht nicht, weil verknüpfte Daten bestehen“ schickte auf die falsche Spur.
func TestScanVerbuchen_ImSelbenAugenblickGeloescht(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE inventur_sessions RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("Sessions leeren: %v", err)
	}
	testdaten.LeereBestandsdaten(t, pool)
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	barcode := "B-W-" + suffix
	exemplar := testdaten.LegeExemplarMitSignaturAn(t, pool, "INV-Weg-"+suffix, barcode)
	lauf, err := repository.NewInventurAbfragen(pool).LegeLaufAn(ctx, "global", repository.InventurBereich{}, "Komplette Bibliothek", "")
	if err != nil {
		t.Fatalf("Lauf anlegen: %v", err)
	}
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Löschung beginnen: %v", err)
	}
	defer db.Verwerfe(ctx, tx)
	var halter int
	if err := tx.QueryRow(ctx, `DELETE FROM buecher_exemplare WHERE id = $1 RETURNING pg_backend_pid()`, exemplar).Scan(&halter); err != nil {
		t.Fatalf("Exemplar löschen: %v", err)
	}
	fertig := make(chan *httptest.ResponseRecorder, 1)
	go func() { fertig <- inventurScan(t, srv, lauf.ID, barcode) }()
	for i := 0; ; i++ {
		var wartet bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (
			SELECT 1 FROM pg_stat_activity WHERE $1 = ANY (pg_blocking_pids(pid)))`, halter).Scan(&wartet); err != nil {
			t.Fatalf("Wartende zählen: %v", err)
		}
		if wartet {
			break
		}
		if i > 500 {
			t.Fatal("Der Scan wartet nicht auf die Löschung, der Test stellt den Augenblick nicht her")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("Löschung abschließen: %v", err)
	}

	rec := <-fertig
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), meldungUnbekannterBarcode) {
		t.Errorf("Antwort = %d %s, erwartet 404 mit %q", rec.Code, rec.Body.String(), meldungUnbekannterBarcode)
	}
}

func inventurScan(t *testing.T, srv *Tueren, laufID, barcode string) *httptest.ResponseRecorder {
	t.Helper()
	body := fmt.Sprintf(`{"session_id":%q,"barcode_id":%q}`, laufID, barcode)
	req := httptest.NewRequest(http.MethodPost, "/api/inventur/scan", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	// Ohne Anmeldung bucht der Scan kein verliehenes Buch zurück; der Dienst bleibt ungenutzt.
	srv.ScanVerbuchen(nil).ServeHTTP(rec, req)
	return rec
}

func erfasstFuer(t *testing.T, pool *pgxpool.Pool, laufID, exemplarID string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM inventur_erfassungen WHERE session_id = $1 AND exemplar_id = $2`,
		laufID, exemplarID).Scan(&n); err != nil {
		t.Fatalf("Erfassung zählen: %v", err)
	}
	return n
}

// Ein unbekannter Barcode bekommt am Scanner einen Satz, den das Personal lesen kann. Der
// Fehlertext der Datenbank gehört ins Log, nicht auf den Bildschirm.
func TestScanVerbuchen_UnbekannterBarcodeNenntKeinenDatenbankfehler(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE inventur_sessions RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("Sessions leeren: %v", err)
	}
	testdaten.LeereBestandsdaten(t, pool)
	session, err := repository.NewInventurAbfragen(pool).
		LegeLaufAn(ctx, "global", repository.InventurBereich{}, "Komplette Bibliothek", "")
	if err != nil {
		t.Fatalf("Inventur anlegen: %v", err)
	}

	rec := inventurScan(t, &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}, session.ID, "GIBT-ES-NICHT")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("Status %d, erwartet 404: %s", rec.Code, rec.Body.String())
	}
	var antwort struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Antwort lesen: %v", err)
	}
	if antwort.Error != "Zu diesem Barcode gibt es kein Exemplar" {
		t.Errorf("Meldung am Scanner: %q", antwort.Error)
	}
}

// TestScanVerbuchen_Fehlerfaelle prüft die Abweisungen und die Warnung: ein fehlender oder
// unbekannter Lauf, ein unbekanntes oder ausgesondertes Exemplar und ein ausgeliehenes Buch.
func TestScanVerbuchen_Fehlerfaelle(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE inventur_sessions RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("Sessions leeren: %v", err)
	}
	testdaten.LeereBestandsdaten(t, pool)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	sigDeutsch := "INV-Deutsch-" + suffix
	barcodeDeutsch := "B-D-" + suffix
	testdaten.LegeExemplarMitSignaturAn(t, pool, sigDeutsch, barcodeDeutsch)

	// Ausgesondertes Exemplar, direkt in der Zeile gesetzt
	barcodeAusgesondert := "B-A-" + suffix
	exAusgesondert := testdaten.LegeExemplarMitSignaturAn(t, pool, sigDeutsch, barcodeAusgesondert)
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET ist_ausgesondert = true, aussonderung_grund = 'AUSSORTIERT' WHERE id = $1`, exAusgesondert); err != nil {
		t.Fatalf("Exemplar aussondern: %v", err)
	}

	// Ausgeliehenes Exemplar
	barcodeLent := "B-L-" + suffix
	exLent := testdaten.LegeExemplarMitSignaturAn(t, pool, sigDeutsch, barcodeLent)
	var userID string
	// Die Ausleihe hängt an der Leserzeile des Kontos (Migration 125).
	if err := pool.QueryRow(ctx, `INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv) VALUES ('Test', 'User', 'test@example.com', 'admin', true) RETURNING leser_id`).Scan(&userID); err != nil {
		t.Fatalf("User anlegen: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist) VALUES ($1, $2, NOW(), NOW() + interval '14 days')`, exLent, userID); err != nil {
		t.Fatalf("Ausleihe anlegen: %v", err)
	}

	invRepo := repository.NewInventurAbfragen(pool)
	session, err := invRepo.LegeLaufAn(ctx, "signature", repository.InventurBereich{Signatur: &sigDeutsch}, "Deutsch", "")
	if err != nil {
		t.Fatalf("Deutsch-Session anlegen: %v", err)
	}

	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	tests := []struct {
		name       string
		laufID     string
		barcode    string
		wantCode   int
		wantStatus string
	}{
		{"Fehlende Session ID", "", barcodeDeutsch, http.StatusBadRequest, ""},
		{"Unbekannte Session ID", "00000000-0000-0000-0000-000000000000", barcodeDeutsch, http.StatusNotFound, ""},
		{"Unbekannter Barcode", session.ID, "UNKNOWN", http.StatusNotFound, ""},
		{"Ausgesondertes Exemplar", session.ID, barcodeAusgesondert, http.StatusConflict, ""},
		{"Ausgeliehenes Exemplar (Warnung aber OK)", session.ID, barcodeLent, http.StatusOK, "erfasst"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := inventurScan(t, srv, tt.laufID, tt.barcode)
			if rec.Code != tt.wantCode {
				t.Errorf("rec.Code = %d, erwartet %d: %s", rec.Code, tt.wantCode, rec.Body.String())
			}
			if tt.wantStatus != "" {
				var payload scanAntwort
				if err := json.Unmarshal(rec.Body.Bytes(), &payload); err == nil {
					if payload.Status != tt.wantStatus {
						t.Errorf("Status = %q, erwartet %q", payload.Status, tt.wantStatus)
					}
					if tt.name == "Ausgeliehenes Exemplar (Warnung aber OK)" && len(payload.Warnungen) == 0 {
						t.Errorf("Scan eines ausgeliehenen Buchs ohne Warnung")
					}
				}
			}
		})
	}
}

// Auf einem Buch aus der bisherigen Bibliothekssoftware steht die kurze Nummer. Getippt zählt sie das Buch
// wie sein Scan, und eine Ablehnung nennt sie.
func TestScanVerbuchen_NummerVomAltenEtikett(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE inventur_sessions RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("Sessions leeren: %v", err)
	}
	testdaten.LeereBestandsdaten(t, pool)
	getippt := testdaten.LegeExemplarMitSignaturAn(t, pool, "INV-Alt", "7688700012351")
	gescannt := testdaten.LegeExemplarMitSignaturAn(t, pool, "INV-Alt", "1984000012340")
	weg := testdaten.LegeExemplarMitSignaturAn(t, pool, "INV-Alt", "9152400012358")
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET ist_ausgesondert = true, aussonderung_grund = 'AUSSORTIERT' WHERE id = $1`, weg); err != nil {
		t.Fatalf("Exemplar aussondern: %v", err)
	}
	lauf, err := repository.NewInventurAbfragen(pool).LegeLaufAn(ctx, "global", repository.InventurBereich{}, "Komplette Bibliothek", "")
	if err != nil {
		t.Fatalf("Lauf anlegen: %v", err)
	}
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	for nummer, exemplar := range map[string]string{"76887": getippt, "1984000012340": gescannt} {
		if rec := inventurScan(t, srv, lauf.ID, nummer); rec.Code != http.StatusOK || erfasstFuer(t, pool, lauf.ID, exemplar) != 1 {
			t.Errorf("%s: Status %d, %d-mal erfasst, erwartet 200 und einmal: %s", nummer, rec.Code, erfasstFuer(t, pool, lauf.ID, exemplar), rec.Body.String())
		}
	}
	if rec := inventurScan(t, srv, lauf.ID, "9152400012358"); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Das Exemplar 91524 ist bereits ausgesondert") {
		t.Errorf("ausgesondertes Buch: Status %d, erwartet 409 mit der kurzen Nummer: %s", rec.Code, rec.Body.String())
	}
	if rec := inventurScan(t, srv, lauf.ID, "768870"); rec.Code != http.StatusNotFound {
		t.Errorf("768870 trägt kein Buch: Status %d, erwartet 404: %s", rec.Code, rec.Body.String())
	}
}

// TestScanVerbuchen_ZweiterScanZaehltEinmal: Die Antwort nennt den Stand des Laufs, erwartet und
// fehlend, auch eine 0. Ein zweiter Scan desselben Buchs ändert ihn nicht, ein gesperrtes Buch im
// Regal auch nicht: Der Abschluss erwartet es nicht. Die Oberfläche zählte jede Antwort mit; die
// Rückfrage vor dem Abschluss nannte dann zu wenige Verluste. Gelesen wird die Antwort als Map,
// damit der Test auch gegen den Stand ohne die Felder übersetzt.
func TestScanVerbuchen_ZweiterScanZaehltEinmal(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `TRUNCATE inventur_sessions RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("Sessions leeren: %v", err)
	}
	testdaten.LeereBestandsdaten(t, pool)

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	signatur := "INV-Zweimal-" + suffix
	erstes, zweites, gesperrt := "B-Z1-"+suffix, "B-Z2-"+suffix, "B-ZG-"+suffix
	testdaten.LegeExemplarMitSignaturAn(t, pool, signatur, erstes)
	testdaten.LegeExemplarMitSignaturAn(t, pool, signatur, zweites)
	gesperrtID := testdaten.LegeExemplarMitSignaturAn(t, pool, signatur, gesperrt)
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET ist_ausleihbar = false WHERE id = $1`, gesperrtID); err != nil {
		t.Fatalf("Exemplar sperren: %v", err)
	}
	lauf, err := repository.NewInventurAbfragen(pool).
		LegeLaufAn(ctx, "signature", repository.InventurBereich{Signatur: &signatur}, "Zweimal", "")
	if err != nil {
		t.Fatalf("Inventur anlegen: %v", err)
	}
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	for i, schritt := range []struct {
		barcode  string
		fehlend  float64
		erwartet float64
	}{{erstes, 1, 2}, {erstes, 1, 2}, {gesperrt, 1, 2}, {zweites, 0, 2}} {
		rec := inventurScan(t, srv, lauf.ID, schritt.barcode)
		if rec.Code != http.StatusOK {
			t.Fatalf("Scan %d: Status %d: %s", i+1, rec.Code, rec.Body.String())
		}
		var antwort map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
			t.Fatalf("Scan %d: Antwort lesen: %v", i+1, err)
		}
		if antwort["fehlend"] != schritt.fehlend || antwort["erwartet"] != schritt.erwartet {
			t.Errorf("Scan %d (%s): fehlend = %v, erwartet = %v; verlangt %v und %v", i+1, schritt.barcode,
				antwort["fehlend"], antwort["erwartet"], schritt.fehlend, schritt.erwartet)
		}
	}
}
