package leser

import (
	"context"
	"fmt"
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
	"bibliothek/internal/testdaten"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Die Schule wechselt das Schuljahr mit der Datei aus der LUSD. Danach stimmen neben den Klassen
// der Schüler auch die Klassenleitungen, und die Versetzung im Programm ist gesperrt: Sie setzte
// alle ein zweites Mal hoch.

// Je Gruppe die Klasse im alten und im neuen Schuljahr; leer heißt: steht nicht in der Datei.
var schuljahrGruppen = []struct {
	alt, neu string
	anzahl   int
}{
	{"05F1", "06F1", 3}, {"06F1", "07G1", 2}, {"07G1", "08G1", 3}, {"10G1", "ET1", 2},
	{"ET1", "12T1", 10}, {"12T1", "13T1", 2}, {"13T1", "", 1}, {"09H1", "", 1}, {"", "05F1", 2},
}

// schuljahrDateien baut die Datei des alten und die des neuen Schuljahrs.
func schuljahrDateien() (alt, neu string) {
	alt = "vorname,nachname,klasse,geburtsdatum\n"
	neu, nr := alt, 0
	for _, g := range schuljahrGruppen {
		for range g.anzahl {
			nr++
			if g.alt != "" {
				alt += fmt.Sprintf("Kind,Nummer%02d,%s,2010-01-%02d\n", nr, g.alt, nr)
			}
			if g.neu != "" {
				neu += fmt.Sprintf("Kind,Nummer%02d,%s,2010-01-%02d\n", nr, g.neu, nr)
			}
		}
	}
	return alt, neu
}

type schuljahrProbe struct {
	srv   *Tueren
	pool  *pgxpool.Pool
	admin *auth.Claims
}

// baueSchuljahrProbe spielt die Datei des alten Schuljahrs ein und trägt je Klasse eine Lehrkraft ein.
func baueSchuljahrProbe(t *testing.T) schuljahrProbe {
	t.Helper()
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	p := schuljahrProbe{
		srv:   &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}},
		pool:  pool,
		admin: &auth.Claims{KontoID: testdaten.LegeAdminKontoAn(t, pool, "sj-admin@test.invalid", "Ada", "Admin"), Rolle: auth.RolleAdmin},
	}
	alt, _ := schuljahrDateien()
	p.spieleEin(t, "/api/lusd/import", alt)
	for _, g := range schuljahrGruppen {
		if g.alt != "" {
			testdaten.SetzeKlassenleitung(t, pool, g.alt, strings.ToLower(g.alt)+"@schule.example")
		}
	}
	return p
}

func (p schuljahrProbe) spieleEin(t *testing.T, pfad, datei string) {
	t.Helper()
	rec := ladeLUSDDateiHoch(p.srv, lusdFormular(t, pfad, datei, map[string]string{"confirm_graduates": "true"}), p.admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: Status %d: %s", pfad, rec.Code, rec.Body.String())
	}
}

// versetze drückt „Schuljahr wechseln“ und liefert Status und Antwort.
func (p schuljahrProbe) versetze(t *testing.T) (int, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/students/promote", strings.NewReader(`{"confirm": true}`))
	rec := httptest.NewRecorder()
	p.srv.Schuljahreswechsel()(rec, req.WithContext(context.WithValue(req.Context(), auth.ClaimsSchluessel, p.admin)))
	return rec.Code, rec.Body.String()
}

// klassenleitungen nennt je Klasse, aus welcher Klasse ihre Lehrkraft kommt.
func (p schuljahrProbe) klassenleitungen(t *testing.T) map[string]string {
	t.Helper()
	rows, err := p.pool.Query(t.Context(), `SELECT klasse, split_part(lehrer_email, '@', 1) FROM klassen_lehrer_mapping`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	ist := map[string]string{}
	for rows.Next() {
		var klasse, herkunft string
		if err := rows.Scan(&klasse, &herkunft); err != nil {
			t.Fatal(err)
		}
		ist[klasse] = herkunft
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return ist
}

func (p schuljahrProbe) erwarteKlassenleitungen(t *testing.T, wann string, soll map[string]string) {
	t.Helper()
	if diff := cmp.Diff(soll, p.klassenleitungen(t)); diff != "" {
		t.Errorf("Klassenleitungen %s (-erwartet +ist):\n%s", wann, diff)
	}
}

func (p schuljahrProbe) erwarteWechselEintraege(t *testing.T, wann string, soll int) {
	t.Helper()
	if n := pgtest.ZaehleZeilen(t, p.pool, `SELECT count(*) FROM audit_logs WHERE aktion = 'SCHULJAHRESWECHSEL' AND admin_id = $1`,
		p.admin.KontoID); n != soll {
		t.Errorf("%d Einträge zum Schuljahreswechsel %s, erwartet %d", n, wann, soll)
	}
}

var (
	leitungenAlt = map[string]string{"05F1": "05f1", "06F1": "06f1", "07G1": "07g1", "09H1": "09h1",
		"10G1": "10g1", "ET1": "et1", "12T1": "12t1", "13T1": "13t1"}
	// Die Klassen 5, 7, ET und 12 bildet die Schule neu; dort steht keine Lehrkraft statt der falschen.
	leitungenNeu = map[string]string{"06F1": "05f1", "08G1": "07g1", "13T1": "12t1"}
)

func TestLUSDImport_NeuesSchuljahrNimmtDieKlassenleitungenMit(t *testing.T) {
	p := baueSchuljahrProbe(t)
	_, neu := schuljahrDateien()

	p.spieleEin(t, "/api/lusd/preview", neu)
	p.erwarteKlassenleitungen(t, "nach der Vorschau", leitungenAlt)
	p.erwarteWechselEintraege(t, "nach der Vorschau", 0)

	p.spieleEin(t, "/api/lusd/import", neu)
	p.erwarteKlassenleitungen(t, "nach dem Import", leitungenNeu)
	p.erwarteWechselEintraege(t, "nach dem Import", 1)
	if n := pgtest.ZaehleZeilen(t, p.pool, `SELECT count(*) FROM audit_logs WHERE aktion = 'LUSD_IMPORT'
		AND details->>'klassenleitungen_versetzt' = '3' AND details->>'klassenleitungen_entfernt' = '5'`); n != 1 {
		t.Errorf("%d Einträge zum Import nennen 3 versetzte und 5 entfernte Klassenleitungen, erwartet 1", n)
	}

	if code, antwort := p.versetze(t); code != http.StatusConflict {
		t.Errorf("Versetzung nach dem Import: Status %d, erwartet 409: %s", code, antwort)
	}
	if n := zaehle(t, p.pool, "klasse = '06F1'"); n != 3 {
		t.Errorf("%d Schüler in der 06F1, erwartet 3: Die Versetzung lief ein zweites Mal", n)
	}
}

// Nach dem Wechsel kommt versehentlich noch einmal die alte Datei, danach wieder die neue. Die
// Klassenleitungen sind schon aufgerückt und bleiben es.
func TestLUSDImport_AlteDateiDazwischenVersetztDieKlassenleitungenNichtNochmal(t *testing.T) {
	p := baueSchuljahrProbe(t)
	alt, neu := schuljahrDateien()
	for _, datei := range []string{neu, alt, neu} {
		p.spieleEin(t, "/api/lusd/import", datei)
		p.erwarteKlassenleitungen(t, "nach dem Import", leitungenNeu)
		p.erwarteWechselEintraege(t, "nach dem Import", 1)
	}
}

// Erst die Versetzung im Programm, dann die Datei: Die Versetzung hat die Klassenleitungen schon
// mitgenommen. Offen ist nur die Einführungsphase, die sie stehen lässt.
func TestLUSDImport_NachDerVersetzungBleibenDieKlassenleitungen(t *testing.T) {
	p := baueSchuljahrProbe(t)
	_, neu := schuljahrDateien()
	if code, antwort := p.versetze(t); code != http.StatusOK {
		t.Fatalf("Versetzung: Status %d: %s", code, antwort)
	}
	nachVersetzung := map[string]string{"ET1": "et1"}
	for klasse, herkunft := range leitungenNeu {
		nachVersetzung[klasse] = herkunft
	}
	p.erwarteKlassenleitungen(t, "nach der Versetzung", nachVersetzung)

	p.spieleEin(t, "/api/lusd/import", neu)
	p.erwarteKlassenleitungen(t, "nach dem Import", leitungenNeu)
	p.erwarteWechselEintraege(t, "nach dem Import", 1)
}

// Der ersten Datei des neuen Schuljahrs fehlt die 12, und wer bisher in der Einführungsphase war, wird
// Ehemaliger. Mit der vollständigen Datei kommen sie zurück, in der 12: Ihre frühere Lehrkraft bekäme
// sonst die Mahnliste der neuen ET1.
func TestLUSDImport_FehltDie12ZuerstEntfaelltDieLeitungDerEinfuehrungsphaseMitDerZweitenDatei(t *testing.T) {
	p := baueSchuljahrProbe(t)
	_, neu := schuljahrDateien()
	var ohne12 []string
	for zeile := range strings.Lines(neu) {
		if !strings.Contains(zeile, ",12T1,") {
			ohne12 = append(ohne12, zeile)
		}
	}

	p.spieleEin(t, "/api/lusd/import", strings.Join(ohne12, ""))
	if n := zaehle(t, p.pool, "klasse = 'ET1' AND ist_abgaenger"); n != 10 {
		t.Fatalf("%d Ehemalige aus der ET1 nach der Datei ohne die 12, erwartet 10", n)
	}
	p.spieleEin(t, "/api/lusd/import", neu)
	if n := zaehle(t, p.pool, "klasse = '12T1' AND NOT ist_abgaenger"); n != 10 {
		t.Fatalf("%d Schüler in der 12T1 nach der vollständigen Datei, erwartet 10", n)
	}
	p.erwarteKlassenleitungen(t, "nach der vollständigen Datei", leitungenNeu)
	p.erwarteWechselEintraege(t, "nach der vollständigen Datei", 1)
}

// Alle Schüler kommen aus der bisherigen Bibliothekssoftware, und es ist die erste Datei aus der LUSD. Kommt sie nach den
// Sommerferien, sind die Klassen im Programm die des Vorjahrs: Das ist der Wechsel. Kommt sie im
// Schuljahr der Übernahme, sind die Klassen aus der bisherigen Bibliothekssoftware nur ein Jahr alt, und die Klassenleitungen
// stimmen schon.
func TestLUSDImport_ErsteDateiNachDerUebernahmeAusAltsoftware(t *testing.T) {
	vorDenFerien := schulzeit.SchuljahrBeginn(schulzeit.Jetzt()).Add(-time.Second)
	for _, f := range []struct {
		name       string
		angelegt   time.Time
		leitungen  map[string]string
		eintraege  int
		versetzung int
	}{
		{"nach den Sommerferien", vorDenFerien, leitungenNeu, 1, http.StatusConflict},
		{"im Schuljahr der Übernahme", schulzeit.Jetzt(), leitungenAlt, 0, http.StatusOK},
	} {
		t.Run(f.name, func(t *testing.T) {
			p := baueSchuljahrProbe(t)
			p.machZuAltsoftware(t, f.angelegt)
			_, neu := schuljahrDateien()
			p.spieleEin(t, "/api/lusd/import", neu)
			p.erwarteKlassenleitungen(t, "nach dem Import", f.leitungen)
			p.erwarteWechselEintraege(t, "nach dem Import", f.eintraege)
			if code, antwort := p.versetze(t); code != f.versetzung {
				t.Errorf("Versetzung nach dem Import: Status %d, erwartet %d: %s", code, f.versetzung, antwort)
			}
		})
	}
}

// machZuAltsoftware nimmt den Schülern die Bestätigung durch den Abgleich und legt die Übernahme auf den
// Zeitpunkt angelegt. Geändert sind alle heute, wie nach einer Migration über den ganzen Bestand.
func (p schuljahrProbe) machZuAltsoftware(t *testing.T, angelegt time.Time) {
	t.Helper()
	if _, err := p.pool.Exec(t.Context(), `UPDATE leser SET lusd_bestaetigt_am = NULL, lusd_id = 'altsoftware:' || id, erstellt_am = $1
		WHERE art = 'schueler'`, angelegt); err != nil {
		t.Fatal(err)
	}
}

// Mitten im Schuljahr ändert eine Datei nichts an den Klassenleitungen und sperrt nicht den Wechsel
// im Sommer.
func TestLUSDImport_MittenImJahrBleibenDieKlassenleitungen(t *testing.T) {
	p := baueSchuljahrProbe(t)
	alt, _ := schuljahrDateien()
	p.spieleEin(t, "/api/lusd/import", strings.Replace(alt, "Nummer01,05F1", "Nummer01,06F1", 1))
	p.erwarteKlassenleitungen(t, "nach dem Import", leitungenAlt)
	p.erwarteWechselEintraege(t, "nach dem Import", 0)
}
