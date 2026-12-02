package theke

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Verlängern und Frist von Hand im selben Augenblick wie eine Sperre am Leser: Die Sperre hält
// schon die Zeile des Lesers, als die Tür die Ausleihe noch ungesperrt vor sich hat. Danach
// bleibt die Frist stehen, denn geprüft wird der Stand unter der Sperre der Zeile, wie beim
// Ausleihen (service.SperreAktivenLeser).

// fristSperrFaelle halten jede Ausleihe an, auch die eines Schulbuchs.
var fristSperrFaelle = []struct{ name, sql string }{
	{"von Hand gesperrt", `UPDATE leser SET is_manually_blocked = true, block_reason = 'Probe' WHERE id = $1`},
	{"anonymisiert", `UPDATE leser SET anonymized_at = now(), block_reason = 'Anonymisiert (DSGVO)' WHERE id = $1`},
	{"in den Papierkorb gelegt", `UPDATE leser SET deleted_at = now() WHERE id = $1`},
}

// fristWege schieben die Frist einer offenen Ausleihe hinaus; die Frist von Hand auf ein Datum
// in einem Jahr, denn nur ein späteres Datum fragt nach der Sperre.
var fristWege = []struct {
	name    string
	anfrage func(ausleiheID string) *http.Request
}{
	{"Einzelverlängerung", func(ausleiheID string) *http.Request {
		return httptest.NewRequest(http.MethodPost, "/api/ausleihen/"+ausleiheID+"/verlaengern", nil)
	}},
	{"Frist von Hand", func(ausleiheID string) *http.Request {
		req := httptest.NewRequest(http.MethodPatch, "/api/admin/ausleihen/"+ausleiheID+"/faelligkeit",
			strings.NewReader(`{"faellig_am":"`+time.Now().AddDate(1, 0, 0).Format("2006-01-02")+`"}`))
		return req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel, &auth.Claims{Rolle: auth.RolleAdmin}))
	}},
}

func TestFristDerAusleihe_EbenGesperrterLeser(t *testing.T) {
	pool := pgtest.Pool(t)
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	mux := http.NewServeMux()
	mux.Handle("POST /api/ausleihen/{ausleihe_id}/verlaengern", srv.AusleiheVerlaengern(&tuertest.EinstellungenAttrappe{
		Einstellungen: &repository.SystemEinstellungen{FristBuchTage: 28},
	}))
	mux.Handle("PATCH /api/admin/ausleihen/{id}/faelligkeit", srv.AusleihFristSetzen(repository.NewProtokollAbfragen(pool)))
	inEinerWoche := time.Now().In(schulzeit.Zone()).AddDate(0, 0, 7)
	alteFrist := testdaten.FristEnde(inEinerWoche.Year(), inEinerWoche.Month(), inEinerWoche.Day())

	for _, weg := range fristWege {
		for _, fall := range fristSperrFaelle {
			t.Run(weg.name+", "+fall.name, func(t *testing.T) {
				testdaten.LeereBestandsdaten(t, pool)
				leser := testdaten.LegeSchuelerAn(t, pool, "S-FGS-1", "Zugleich", "7a")
				ausleihe := testdaten.LegeAusleiheMitFristAn(t, pool, leser, "LMF Deutsch 7 Zugleich", alteFrist)
				sperren := haeltLeserzeile(t, pool, leser, fall.sql)
				defer db.Verwerfe(context.Background(), sperren)

				rec := nachDerSperre(t, pool, sperren, mux, weg.anfrage(ausleihe))
				if rec.Code != http.StatusForbidden {
					t.Errorf("Status %d, erwartet %d: %s", rec.Code, http.StatusForbidden, rec.Body.String())
				}
				if frist := testdaten.LadeFrist(t, pool, ausleihe); !frist.Equal(alteFrist) {
					t.Errorf("Frist %s, erwartet unverändert %s", frist.In(schulzeit.Zone()), alteFrist)
				}
			})
		}
	}
}

// haeltLeserzeile sperrt die Zeile des Lesers und schreibt sql, ohne festzuschreiben: erst die
// Sperre der Zeile, dann die Änderung, wie Sperre von Hand, Anonymisierung und Papierkorb.
func haeltLeserzeile(t *testing.T, pool *pgxpool.Pool, leserID, sql string) pgx.Tx {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{`SELECT id FROM leser WHERE id = $1 FOR UPDATE`, sql} {
		if _, err := tx.Exec(ctx, s, leserID); err != nil {
			db.Verwerfe(ctx, tx)
			t.Fatalf("Leserzeile halten: %v", err)
		}
	}
	return tx
}

// nachDerSperre schickt req, während sperren die Zeile des Lesers hält, und schreibt die Sperre
// fest, sobald die Anfrage auf sie wartet. Wird die Anfrage vorher fertig, hat sie am Stand vor
// der Sperre geschrieben; dann gilt ihre Antwort, und die Sperre folgt ihr. Gefragt wird nach
// genau diesem Sperrer: pgtest hält eine Sitzungssperre, auf die andere Testpakete warten.
func nachDerSperre(t *testing.T, pool *pgxpool.Pool, sperren pgx.Tx, mux http.Handler, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()
	ctx := context.Background()
	var pid int
	if err := sperren.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	fertig := make(chan struct{})
	go func() {
		defer close(fertig)
		mux.ServeHTTP(rec, req)
	}()
	for frist := time.Now().Add(10 * time.Second); !fertigOderWartend(t, pool, pid, fertig); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(frist) {
			t.Fatal("die Anfrage wartet nicht auf die Zeile des Lesers und wird nicht fertig")
		}
	}
	if err := sperren.Commit(ctx); err != nil {
		t.Fatalf("Sperre festschreiben: %v", err)
	}
	<-fertig
	return rec
}

// fertigOderWartend sagt, ob die Anfrage fertig ist oder eine Sitzung auf die Sitzung pid wartet.
func fertigOderWartend(t *testing.T, pool *pgxpool.Pool, pid int, fertig <-chan struct{}) bool {
	t.Helper()
	select {
	case <-fertig:
		return true
	default:
	}
	var wartende int
	if err := pool.QueryRow(context.Background(), `SELECT count(*)::int FROM pg_stat_activity
		WHERE $1 = ANY (pg_blocking_pids(pid))`, pid).Scan(&wartende); err != nil {
		t.Fatal(err)
	}
	return wartende > 0
}
