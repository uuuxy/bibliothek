package api

import (
	"fmt"
	"net/http"
	"testing"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// legeInsAbholfach legt ein Exemplar des Titels an, das für den Leser im Abholfach liegt, und liefert
// seine Kennung.
func legeInsAbholfach(t *testing.T, pool *pgxpool.Pool, leserID, titelID, barcode string) string {
	t.Helper()
	exemplarID := testdaten.LegeExemplarAn(t, pool, titelID, barcode, true, "")
	if _, err := pool.Exec(t.Context(), `
		INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis, erstellt_am)
		VALUES ($1, $2, 'abholbereit', $3, now() + interval '3 days', now() - interval '2 days')`,
		titelID, leserID, exemplarID); err != nil {
		t.Fatalf("Abholfach für %s: %v", barcode, err)
	}
	return exemplarID
}

// Nimmt eine Tür ein Buch aus dem Abholfach, setzt die Datenbank die Vormerkung still zurück auf
// „wartend" (Migration 112): Die Tür zählt vorher und meldet es allen Arbeitsplätzen, denn die Akte des
// Wartenden ändert sich. Wo kein Buch im Abholfach lag und keine Vormerkung fiel, bleibt es still.
func TestAbholfach_JedeTuerMeldetDenWartenden(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	_, sitzung, anmeldung := tuertest.AdminSitzung(t, pool, "abholfach-rundruf@example.org", "Abel", "Fach")
	broker, rundrufeNach := tuertest.HoereRundrufe(t)
	t.Chdir(t.TempDir()) // Routes legt das Verzeichnis uploads an.
	rufe := tuertest.RouterAufruf(NewServer(&db.Verbindung{Pool: pool}, anmeldung, broker, ServerKonfig{}).Routes(), sitzung)

	anna := testdaten.LegeSchuelerAn(t, pool, "AF-ANNA", "Anna", "8G2")
	ben := testdaten.LegeSchuelerAn(t, pool, "AF-BEN", "Ben", "8G2")
	titel := func(name string) string { return testdaten.LegeTitelAn(t, pool, name) }
	aussondern, sperren, bestand, loeschen := titel("Aussondern"), titel("Sperren"), titel("Bestand"), titel("Löschen")
	frei := titel("Ohne Wartende")
	imRegal := testdaten.LegeExemplarAn(t, pool, aussondern, "AF-REGAL", true, "")
	ohneWartende := testdaten.LegeExemplarAn(t, pool, frei, "AF-OHNE", true, "")
	fachAussondern := legeInsAbholfach(t, pool, anna, aussondern, "AF-FACH-AUS")
	fachSperren := legeInsAbholfach(t, pool, anna, sperren, "AF-FACH-SPERR")
	legeInsAbholfach(t, pool, anna, bestand, "AF-FACH-BESTAND")
	legeInsAbholfach(t, pool, anna, loeschen, "AF-FACH-LOESCH")
	// Nur eine wartende Vormerkung: Fällt der Titel, steht sie nicht mehr in Annas Akte.
	nurVorgemerkt := titel("Nur vorgemerkt")
	if _, err := pool.Exec(t.Context(), `INSERT INTO vormerkungen (titel_id, schueler_id, status, erstellt_am)
		VALUES ($1, $2, 'wartend', now() - interval '1 day')`, nurVorgemerkt, anna); err != nil {
		t.Fatal(err)
	}
	// Ben hat das Buch beschädigt zurückgegeben, bevor es jemand ansah; jetzt liegt es für Anna bereit.
	_, zurueck, bensAusleihe := legeVerliehenesLernmittelAn(t, pool, ben, "Zurück", 10)
	if _, err := pool.Exec(t.Context(), `UPDATE ausleihen SET rueckgabe_am = now() WHERE id = $1`, bensAusleihe); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `
		INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis, erstellt_am)
		SELECT titel_id, $2, 'abholbereit', id, now() + interval '3 days', now() FROM buecher_exemplare WHERE id = $1`,
		zurueck, anna); err != nil {
		t.Fatal(err)
	}

	status := func(ausleihbar bool) string {
		return fmt.Sprintf(`{"ist_ausleihbar":%t,"ist_ausgesondert":false,"zustand_notiz":""}`, ausleihbar)
	}
	loesche := func(titelID string) string {
		return fmt.Sprintf(`{"ids":[%q],"grund":"AUSSORTIERT","verliehene":[]}`, titelID)
	}
	alle, keine := []string{"aenderung alle"}, []string{}
	for _, f := range []rundrufFall{
		{"aus dem Regal aussondern", "DELETE", "/api/buecher/exemplare/" + imRegal, `{"grund":"AUSSORTIERT"}`, http.StatusOK, keine},
		{"aus dem Abholfach aussondern", "DELETE", "/api/buecher/exemplare/" + fachAussondern, `{"grund":"AUSSORTIERT"}`, http.StatusOK, alle},
		{"ohne Wartende sperren", "PUT", "/api/buecher/exemplare/" + ohneWartende + "/status", status(false), http.StatusOK, keine},
		{"ohne Wartende freigeben", "PUT", "/api/buecher/exemplare/" + ohneWartende + "/status", status(true), http.StatusOK, keine},
		{"im Abholfach sperren", "PUT", "/api/buecher/exemplare/" + fachSperren + "/status", status(false), http.StatusOK, alle},
		{"freigeben, Anna wartet", "PUT", "/api/buecher/exemplare/" + fachSperren + "/status", status(true), http.StatusOK, alle},
		{"Bestand erhöhen", "PUT", "/api/books/" + bestand, `{"stock":2,"stockGesehen":1}`, http.StatusOK, keine},
		{"Bestand ohne gesehene Zahl bestätigen", "PUT", "/api/books/" + bestand, `{"stock":2}`, http.StatusOK, keine},
		{"Bestand senken, auch das Abholfach", "PUT", "/api/books/" + bestand, `{"stock":0,"stockGesehen":2}`, http.StatusOK, alle},
		{"Titel ohne Vormerkung löschen", "DELETE", "/api/books", loesche(frei), http.StatusOK, keine},
		{"Titel im Abholfach löschen", "DELETE", "/api/books", loesche(loeschen), http.StatusOK, alle},
		{"vorgemerkten Titel löschen", "DELETE", "/api/books", loesche(nurVorgemerkt), http.StatusOK, alle},
		{"Schaden am Buch im Abholfach", "POST", "/api/damage/report",
			`{"loan_id":"` + bensAusleihe + `","beschreibung":"nass","art":"beschaedigt","betrag":0}`, http.StatusOK, alle},
	} {
		pruefeRundruf(t, rufe, rundrufeNach, f)
	}
}

// Wer in den Papierkorb geht, verschwindet aus seiner Akte und aus den Listen, und sein Abholfach geht
// an den Nächsten. Fällt beim Zusammenführen eine doppelte Vormerkung, rückt ein Dritter nach. Die
// Meldung gilt allen.
func TestAbholfach_PapierkorbUndZusammenfuehrenGehenAnAlle(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	_, sitzung, anmeldung := tuertest.AdminSitzung(t, pool, "papierkorb-rundruf@example.org", "Paul", "Korb")
	broker, rundrufeNach := tuertest.HoereRundrufe(t)
	t.Chdir(t.TempDir()) // Routes legt das Verzeichnis uploads an.
	rufe := tuertest.RouterAufruf(NewServer(&db.Verbindung{Pool: pool}, anmeldung, broker, ServerKonfig{}).Routes(), sitzung)

	anna := testdaten.LegeSchuelerAn(t, pool, "AF-ANNA", "Anna", "8G2")
	doppelt := testdaten.LegeSchuelerAn(t, pool, "AF-DOPPELT", "Annadoppelt", "8G2")
	dora := testdaten.LegeSchuelerAn(t, pool, "AF-DORA", "Dora", "8G2")
	emil := testdaten.LegeSchuelerAn(t, pool, "AF-EMIL", "Emil", "8G2")
	beide := testdaten.LegeTitelAn(t, pool, "Von beiden vorgemerkt")
	legeInsAbholfach(t, pool, anna, beide, "AF-BEIDE")
	if _, err := pool.Exec(t.Context(), `INSERT INTO vormerkungen (titel_id, schueler_id, status, erstellt_am)
		VALUES ($1, $2, 'wartend', now() - interval '1 day')`, beide, doppelt); err != nil {
		t.Fatal(err)
	}

	alle, keine := []string{"aenderung alle"}, []string{}
	for _, f := range []rundrufFall{
		{"in den Papierkorb", "DELETE", "/api/schueler/" + dora, "", http.StatusOK, alle},
		{"angekreuzt in den Papierkorb", "DELETE", "/api/schueler", `{"ids":["` + emil + `"]}`, http.StatusOK, alle},
		{"angekreuzt, unbekannt", "DELETE", "/api/schueler", `{"ids":["` + uuid.NewString() + `"]}`, http.StatusOK, keine},
		{"zusammenführen, doppelt vorgemerkt", "POST", "/api/schueler/" + anna + "/zusammenfuehren",
			`{"quelle_id":"` + doppelt + `"}`, http.StatusOK, alle},
	} {
		pruefeRundruf(t, rufe, rundrufeNach, f)
	}
}
