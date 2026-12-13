package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
)

// legeVerliehenesLernmittelAn legt ein Lernmittel mit einem verliehenen Exemplar an und liefert die Kennungen
// von Titel, Exemplar und Ausleihe. Die Frist liegt tage voraus, mit einer negativen Zahl zurück.
func legeVerliehenesLernmittelAn(t *testing.T, pool *pgxpool.Pool, leserID, titel string, tage int) (titelID, exemplarID, ausleiheID string) {
	t.Helper()
	titelID = testdaten.LegeLernmittelAn(t, pool, titel)
	exemplarID = testdaten.LegeExemplarAn(t, pool, titelID, "RR-"+titel, true, "")
	if err := pool.QueryRow(t.Context(), `
		INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist)
		VALUES ($1, $2, now() - interval '60 days', now() + make_interval(days => $3)) RETURNING id`,
		exemplarID, leserID, tage).Scan(&ausleiheID); err != nil {
		t.Fatalf("Ausleihe von %q anlegen: %v", titel, err)
	}
	return titelID, exemplarID, ausleiheID
}

// benenneRundrufe kürzt die Meldungen „action" auf Art und Betroffenen; „alle" heißt, sie nennt keinen Leser.
func benenneRundrufe(t *testing.T, rundrufe []string) []string {
	t.Helper()
	namen := []string{}
	for _, r := range rundrufe {
		var e struct {
			Art     string `json:"event"`
			LeserID string `json:"student_id"`
		}
		if err := json.Unmarshal([]byte(r), &e); err != nil {
			t.Fatalf("Meldung %q: %v", r, err)
		}
		if e.LeserID == "" {
			e.LeserID = "alle"
		}
		namen = append(namen, e.Art+" "+e.LeserID)
	}
	return namen
}

// Jede Änderung an einer laufenden Ausleihe geht sofort an alle Arbeitsplätze: einmal je Vorgang, mit dem
// Leser, wenn es einen gibt, und ohne Namen und Buch. Wo nichts geschrieben wurde, kommt nichts.
func TestLaufendeAusleihe_JedeAenderungGehtAnAlleArbeitsplaetze(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	testdaten.LeereBescheide(t, pool)
	testdaten.SetzeBescheidAngaben(t, pool)
	_, sitzung, anmeldung := tuertest.AdminSitzung(t, pool, "rundruf@example.org", "Rosa", "Rundruf")
	broker, rundrufeNach := tuertest.HoereRundrufe(t)
	t.Chdir(t.TempDir()) // Routes legt das Verzeichnis uploads an.
	rufe := tuertest.RouterAufruf(NewServer(&db.Verbindung{Pool: pool}, anmeldung, broker, ServerKonfig{}).Routes(), sitzung)

	anna := testdaten.LegeSchuelerAn(t, pool, "RR-ANNA", "Anna", "8G2")
	doppelt := testdaten.LegeSchuelerAn(t, pool, "RR-DOPPELT", "Annadoppelt", "8G2")
	// Vor denen von Anna: Wer den Leser an der falschen Ausleihe liest, nennt dann Annadoppelt.
	legeVerliehenesLernmittelAn(t, pool, doppelt, "Beim Doppel", 10)
	_, _, deutsch := legeVerliehenesLernmittelAn(t, pool, anna, "Deutsch", 10)
	_, _, mathe := legeVerliehenesLernmittelAn(t, pool, anna, "Mathe", 10)
	_, _, physik := legeVerliehenesLernmittelAn(t, pool, anna, "Physik", -20)
	_, _, chemie := legeVerliehenesLernmittelAn(t, pool, anna, "Chemie", -20)
	geloescht, exemplar, _ := legeVerliehenesLernmittelAn(t, pool, anna, "Wird gelöscht", 10)
	bleibt, _, _ := legeVerliehenesLernmittelAn(t, pool, anna, "Bleibt", 10)
	// Eine Ausleihe ohne Leser: Die Meldung nennt keinen und gilt allen.
	_, _, ohneLeser := legeVerliehenesLernmittelAn(t, pool, anna, "Ohne Leser", 10)
	if _, err := pool.Exec(t.Context(), `UPDATE ausleihen SET schueler_id = NULL WHERE id = $1`, ohneLeser); err != nil {
		t.Fatal(err)
	}
	unverliehen := testdaten.LegeTitelAn(t, pool, "Unverliehen")
	testdaten.LegeExemplarAn(t, pool, unverliehen, "RR-FREI", true, "")

	tag := func(tage int) string { return schulzeit.Jetzt().AddDate(0, 0, tage).Format(time.DateOnly) }
	bescheid := fmt.Sprintf(`{"topf":"land","frist_bis":%q,"positionen":[],"ausleihen":[{"ausleihe_id":%q,"betrag":12.00}]}`,
		testdaten.In28Tagen(), chemie)
	loesche := func(titelID, verliehene string) string {
		return fmt.Sprintf(`{"ids":[%q],"grund":"AUSSORTIERT","verliehene":[%s]}`, titelID, verliehene)
	}
	nurAnna, alle, keine := []string{"aenderung " + anna}, []string{"aenderung alle"}, []string{}
	for _, f := range []rundrufFall{
		{"verlängern", "POST", "/api/ausleihen/" + deutsch + "/verlaengern", `{}`, http.StatusOK, nurAnna},
		{"verlängern mit überholter Frist", "POST", "/api/ausleihen/" + deutsch + "/verlaengern",
			`{"frist_bisher":"` + tag(-400) + `"}`, http.StatusConflict, keine},
		{"Frist von Hand", "PATCH", "/api/admin/ausleihen/" + deutsch + "/faelligkeit",
			`{"faellig_am":"` + tag(5) + `"}`, http.StatusOK, nurAnna},
		{"Frist vor der Ausleihe", "PATCH", "/api/admin/ausleihen/" + deutsch + "/faelligkeit",
			`{"faellig_am":"` + tag(-200) + `"}`, http.StatusBadRequest, keine},
		{"verlängern, ohne Leser", "POST", "/api/ausleihen/" + ohneLeser + "/verlaengern", `{}`, http.StatusOK, alle},
		{"Frist von Hand, ohne Leser", "PATCH", "/api/admin/ausleihen/" + ohneLeser + "/faelligkeit",
			`{"faellig_am":"` + tag(5) + `"}`, http.StatusOK, alle},
		{"Schaden melden, ohne Leser", "POST", "/api/damage/report",
			`{"loan_id":"` + ohneLeser + `","beschreibung":"nass","art":"beschaedigt","betrag":0}`, http.StatusConflict, keine},
		{"Klasse verlängern", "POST", "/api/ausleihen/global-extend-lmf",
			`{"klasse":"8G2","neues_rueckgabe_datum":"` + tag(40) + `"}`, http.StatusOK, alle},
		{"Klasse verlängern, nichts zu tun", "POST", "/api/ausleihen/global-extend-lmf",
			`{"klasse":"8G2","neues_rueckgabe_datum":"` + tag(40) + `"}`, http.StatusOK, keine},
		{"Schaden melden", "POST", "/api/damage/report",
			`{"loan_id":"` + mathe + `","beschreibung":"nass","art":"beschaedigt","betrag":5}`, http.StatusOK, nurAnna},
		{"Schaden melden, unbekannte Ausleihe", "POST", "/api/damage/report",
			`{"loan_id":"` + anna + `","beschreibung":"nass","art":"beschaedigt","betrag":5}`, http.StatusConflict, keine},
		{"Titel löschen, verliehenes nicht bestätigt", "DELETE", "/api/books", loesche(bleibt, ""), http.StatusOK, keine},
		{"Titel ohne verliehenes löschen", "DELETE", "/api/books", loesche(unverliehen, ""), http.StatusOK, keine},
		{"Titel mit verliehenem löschen", "DELETE", "/api/books", loesche(geloescht, `"`+exemplar+`"`), http.StatusOK, alle},
		{"Zusammenführen mit sich selbst", "POST", "/api/schueler/" + anna + "/zusammenfuehren",
			`{"quelle_id":"` + anna + `"}`, http.StatusBadRequest, keine},
		{"Zusammenführen", "POST", "/api/schueler/" + anna + "/zusammenfuehren",
			`{"quelle_id":"` + doppelt + `"}`, http.StatusOK, []string{"aenderung " + anna, "aenderung " + doppelt}},
	} {
		pruefeRundruf(t, rufe, rundrufeNach, f)
	}

	// Beide Bücher sind wieder überfällig: „Klasse verlängern" hat ihre Frist nach vorn gerückt.
	if _, err := pool.Exec(t.Context(), `UPDATE ausleihen SET rueckgabe_frist = now() - interval '20 days' WHERE id = ANY($1::uuid[])`,
		[]string{physik, chemie}); err != nil {
		t.Fatal(err)
	}
	mahnung := `{"ausleih_ids":["` + physik + `","` + chemie + `"]}`
	for _, f := range []struct {
		name, pfad, rumpf string
		status            int
		rundrufe          []string
	}{
		{"Mahnbriefe drucken", "/api/admin/mahnungen/bulk-print", mahnung, http.StatusOK, alle},
		{"Mahnbriefe am selben Tag noch einmal", "/api/admin/mahnungen/bulk-print", mahnung, http.StatusOK, keine},
		{"Mahnbrief ohne überfälliges Buch", "/api/admin/mahnungen/bulk-print", `{"ausleih_ids":["` + deutsch + `"]}`, http.StatusNotFound, keine},
		{"Bescheid", "/api/schueler/" + anna + "/bescheide", bescheid, http.StatusCreated, nurAnna},
		{"Bescheid über dasselbe Buch", "/api/schueler/" + anna + "/bescheide", bescheid, http.StatusConflict, keine},
	} {
		pruefeRundruf(t, rufe, rundrufeNach, rundrufFall{f.name, http.MethodPost, f.pfad, f.rumpf, f.status, f.rundrufe})
	}
}

// rundrufFall ist ein Aufruf einer Route mit dem Status und den Rundrufen, die er auslösen soll.
type rundrufFall struct {
	name, methode, pfad, rumpf string
	status                     int
	rundrufe                   []string
}

// pruefeRundruf ruft eine Route und vergleicht Status und Rundrufe. Keiner nennt einen Namen oder ein Buch:
// Die Leitung geht an jede Sitzung, auch an das Kollegium.
func pruefeRundruf(t *testing.T, rufe func(t *testing.T, methode, pfad, rumpf string) *httptest.ResponseRecorder,
	rundrufeNach func(func()) []string, f rundrufFall,
) {
	t.Helper()
	var antwort *httptest.ResponseRecorder
	rundrufe := rundrufeNach(func() { antwort = rufe(t, f.methode, f.pfad, f.rumpf) })
	if antwort.Code != f.status {
		t.Fatalf("%s: Status %d, erwartet %d: %.300s", f.name, antwort.Code, f.status, antwort.Body.String())
	}
	if diff := cmp.Diff(f.rundrufe, benenneRundrufe(t, rundrufe)); diff != "" {
		t.Errorf("%s: Rundrufe (-erwartet +ist):\n%s", f.name, diff)
	}
	for _, r := range rundrufe {
		for _, angabe := range []string{"Anna", "RR-", "Deutsch", "Mathe", "Chemie", "Physik"} {
			if strings.Contains(r, angabe) {
				t.Errorf("%s: Rundruf %s nennt %q", f.name, r, angabe)
			}
		}
	}
}
