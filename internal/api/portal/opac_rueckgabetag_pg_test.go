package portal

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/testdaten"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ladeKatalog ruft eine Tür des öffentlichen Katalogs und liest die Titel ihrer Antwort.
func ladeKatalog(t *testing.T, tuer http.HandlerFunc, pfad string) []OPACTitel {
	t.Helper()
	rec := httptest.NewRecorder()
	tuer(rec, httptest.NewRequest(http.MethodGet, pfad, nil))
	var titel []OPACTitel
	if err := json.Unmarshal(rec.Body.Bytes(), &titel); err != nil || rec.Code != http.StatusOK || titel == nil {
		t.Fatalf("GET %s = %d %s (%v), erwartet eine Liste", pfad, rec.Code, rec.Body.String(), err)
	}
	return titel
}

func tuerenMitDatenbank(pool *pgxpool.Pool) *Tueren {
	return &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
}

// Zu einem verliehenen Buch nennt der Katalog den nächsten Tag, bis zu dem ein Exemplar zurück sein
// soll. Steht eins im Regal, fehlt der Tag, ebenso nach seinem Ablauf und wenn das Exemplar danach
// nicht ins Regal geht.
func TestOPACSuche_Rueckgabetag(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	kind := testdaten.LegeSchuelerAn(t, pool, "OR-KIND", "Mia", "07A")
	tag := func(tage int) time.Time { return schulzeit.TagesEnde(schulzeit.Jetzt().AddDate(0, 0, tage)) }
	// ohneTag steht für ein Exemplar im Regal und für einen Treffer ohne Rückgabetag.
	const ohneTag = -99
	type exemplar struct {
		tage    int // von heute bis zur Rückgabe
		aendern string
	}
	const (
		gesperrt     = `UPDATE buecher_exemplare SET ist_ausleihbar = false WHERE id = $1`
		ausgesondert = `UPDATE buecher_exemplare SET ist_ausgesondert = true, aussonderung_grund = 'VERLUST' WHERE id = $1`
		gesucht      = `UPDATE ausleihen SET gesucht_seit = now() WHERE exemplar_id = $1`
		dauerleihe   = `UPDATE ausleihen SET ist_handapparat = true WHERE exemplar_id = $1`
		zurueck      = `UPDATE ausleihen SET rueckgabe_am = now() WHERE exemplar_id = $1`
	)
	for i, fall := range []struct {
		name      string
		exemplare []exemplar
		tage      int
	}{
		{"ein Exemplar verliehen", []exemplar{{tage: 9}}, 9},
		{"heute fällig", []exemplar{{tage: 0}}, 0},
		{"das früheste von dreien", []exemplar{{tage: 20}, {tage: 5}, {tage: 12}}, 5},
		{"eins steht im Regal", []exemplar{{tage: 5}, {tage: ohneTag}}, ohneTag},
		{"überfällig", []exemplar{{tage: -2}}, ohneTag},
		{"überfällig und eins mit Tag", []exemplar{{tage: -2}, {tage: 8}}, 8},
		{"gesucht", []exemplar{{tage: 5, aendern: gesucht}}, ohneTag},
		{"gesperrt", []exemplar{{tage: 5, aendern: gesperrt}}, ohneTag},
		{"ausgesondert und eins mit Tag", []exemplar{{tage: 5, aendern: ausgesondert}, {tage: 30}}, 30},
		{"Dauerleihe", []exemplar{{tage: 5, aendern: dauerleihe}}, ohneTag},
		{"Dauerleihe und eins mit Tag", []exemplar{{tage: 5, aendern: dauerleihe}, {tage: 30}}, 30},
		{"schon zurück", []exemplar{{tage: 5, aendern: zurueck}}, ohneTag},
	} {
		t.Run(fall.name, func(t *testing.T) {
			name := fmt.Sprintf("Rückgabetag %d", i)
			titel := testdaten.LegeTitelAn(t, pool, name)
			for j, ex := range fall.exemplare {
				id := testdaten.LegeExemplarAn(t, pool, titel, fmt.Sprintf("OR-%d-%d", i, j), true, "")
				if ex.tage == ohneTag {
					continue
				}
				if _, err := pool.Exec(t.Context(), `INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist)
					VALUES ($1, $2, now() - interval '30 days', $3)`, id, kind, tag(ex.tage)); err != nil {
					t.Fatalf("Ausleihe anlegen: %v", err)
				}
				if ex.aendern != "" {
					if _, err := pool.Exec(t.Context(), ex.aendern, id); err != nil {
						t.Fatalf("%s: %v", ex.aendern, err)
					}
				}
			}
			erwartet := ""
			if fall.tage != ohneTag {
				erwartet = tag(fall.tage).Format(time.DateOnly)
			}
			treffer := ladeKatalog(t, tuerenMitDatenbank(pool).OPACSuche(), "/api/public/opac/suche?q="+url.QueryEscape(name))
			if len(treffer) != 1 || treffer[0].ZurueckBis != erwartet {
				t.Errorf("Treffer = %+v, erwartet einen mit zurueck_bis %q", treffer, erwartet)
			}
		})
	}
}

// Der Katalog öffnet mit denselben Büchern in derselben Reihenfolge wie die Folie „Neu eingetroffen“ des
// Monitors, und ohne neue Bücher mit einer leeren Liste.
func TestOPACNeu_WieAmMonitor(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	tueren := tuerenMitDatenbank(pool)
	if neu := ladeKatalog(t, tueren.OPACNeu(), "/api/public/opac/neu"); len(neu) != 0 {
		t.Errorf("ohne Bücher %+v, erwartet eine leere Liste", neu)
	}

	lege := func(i int) {
		titel := testdaten.LegeTitelMitCoverUndAlterAn(t, pool, fmt.Sprintf("Neues Buch %c", 'L'-i), "Rom", true, i)
		testdaten.LegeExemplarAn(t, pool, titel, fmt.Sprintf("ON-%d", i), true, "")
	}
	vergleiche := func(anzahl int) {
		t.Helper()
		rec := httptest.NewRecorder()
		tueren.MonitorFolien()(rec, httptest.NewRequest(http.MethodGet, "/api/monitor/slides", nil))
		var monitor struct {
			Neu []struct {
				Titel string `json:"titel"`
			} `json:"neu_eingetroffen"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &monitor); err != nil {
			t.Fatalf("Monitor = %d %s: %v", rec.Code, rec.Body.String(), err)
		}
		var amMonitor, imKatalog []string
		for _, b := range monitor.Neu {
			amMonitor = append(amMonitor, b.Titel)
		}
		for _, b := range ladeKatalog(t, tueren.OPACNeu(), "/api/public/opac/neu") {
			if b.Verfuegbar != 1 || b.Gesamt != 1 {
				t.Errorf("%s: %d von %d verfügbar, erwartet 1 von 1", b.Titel, b.Verfuegbar, b.Gesamt)
			}
			imKatalog = append(imKatalog, b.Titel)
		}
		if len(amMonitor) != anzahl {
			t.Fatalf("am Monitor %d Bücher, erwartet %d", len(amMonitor), anzahl)
		}
		if diff := cmp.Diff(amMonitor, imKatalog); diff != "" {
			t.Errorf("Katalog gegen Monitor (-Monitor +Katalog):\n%s", diff)
		}
	}

	// Ohne Cover kommt ein Buch nicht auf den Monitor. Sind es weniger als zehn, füllt es den Katalog nicht auf.
	ohneCover := testdaten.LegeTitelMitCoverUndAlterAn(t, pool, "Buch ohne Cover", "Rom", false, 0)
	testdaten.LegeExemplarAn(t, pool, ohneCover, "ON-OHNE", true, "")
	for i := range 3 {
		lege(i)
	}
	vergleiche(3)
	for i := range 9 {
		lege(3 + i)
	}
	vergleiche(10)
}
