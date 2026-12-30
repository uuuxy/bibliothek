package theke

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bibliothek/internal/repository"

	"github.com/google/uuid"
)

// lies ruft eine Tür unter der Anmeldung auf und liest ihre Antwort nach ziel.
func (w *nachbuchWelt) lies(t *testing.T, tuer http.HandlerFunc, pfad string, ziel any) {
	t.Helper()
	rec := httptest.NewRecorder()
	tuer(rec, w.sitzung(httptest.NewRequest(http.MethodGet, pfad, nil)))
	if err := json.Unmarshal(rec.Body.Bytes(), ziel); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("%s: Status %d, %v (%s)", pfad, rec.Code, err, rec.Body.String())
	}
}

// zuruecklegen liest die Liste „Für Schüler zurücklegen“ und die Zahl am Menüpunkt über ihre Türen.
func (w *nachbuchWelt) zuruecklegen(t *testing.T) (liste []repository.VormerkungImRegal, anzahl int) {
	t.Helper()
	abfragen := repository.NewVormerkungsAbfragen(w.pool)
	var zaehler struct {
		Anzahl *int `json:"anzahl"`
	}
	w.lies(t, w.srv.VormerkungenZuruecklegen(abfragen), "/api/vormerkungen/zuruecklegen", &liste)
	w.lies(t, w.srv.VormerkungenZuruecklegenAnzahl(abfragen), "/api/vormerkungen/zuruecklegen/anzahl", &zaehler)
	if zaehler.Anzahl == nil {
		t.Fatal("die Antwort nennt keine Anzahl")
	}
	return liste, *zaehler.Anzahl
}

// Der ganze Weg an der Theke: Ben merkt vor, sein Buch steht auf der Liste, der Scan ohne Ausweis legt
// es ins Abholfach und nimmt es von der Liste, und mit seinem Ausweis nimmt er es mit.
func TestZuruecklegen_VonDerListeBisZurAusleihe(t *testing.T) {
	w := baueAbholfachWelt(t)
	if liste, anzahl := w.zuruecklegen(t); liste == nil || len(liste) != 0 || anzahl != 0 {
		t.Fatalf("ohne Vormerkung: Liste %v, Zahl %d; erwartet eine leere Liste und 0", liste, anzahl)
	}
	w.merkeVor(t, w.ben, "")

	liste, anzahl := w.zuruecklegen(t)
	if len(liste) != 1 || anzahl != 1 {
		t.Fatalf("nach dem Vormerken: %d Zeilen, Zahl %d; erwartet je 1", len(liste), anzahl)
	}
	if z := liste[0]; z.SchuelerName != "Ben Zweiter" || z.Klasse != "07B" || z.Titel != "Nachbuch-Tür-Band" || z.Verfuegbar != 2 {
		t.Errorf("Zeile = %+v, erwartet Ben Zweiter, 07B, mit zwei Exemplaren zur Wahl", z)
	}

	code, antwort, rumpf := w.scanne(t, w.zweites, uuid.NewString(), "")
	if code != http.StatusOK || antwort.Art != "abholfach" || antwort.VorgemerktFuer != "Ben Zweiter, 07B" ||
		antwort.VormerkungTitel != "Nachbuch-Tür-Band" || antwort.Leser != nil {
		t.Fatalf("Scan = %d %s, erwartet das Abholfach für Ben Zweiter, 07B, ohne Leser", code, rumpf)
	}
	if liste, anzahl := w.zuruecklegen(t); len(liste) != 0 || anzahl != 0 {
		t.Errorf("nach dem Scan: %d Zeilen, Zahl %d; erwartet keine", len(liste), anzahl)
	}
	if code, antwort, rumpf := w.scanne(t, w.zweites, uuid.NewString(), w.ben); code != http.StatusOK || antwort.Art != "ausleihe" {
		t.Errorf("Ben holt ab: %d %s, erwartet die Ausleihe", code, rumpf)
	}
}

// Schickt die Theke denselben Scan ein zweites Mal, weil die Antwort nicht ankam, bekommt sie dieselbe
// Antwort, und niemand bekommt ein zweites Buch.
func TestZuruecklegen_DerselbeScanZweimalGesendet(t *testing.T) {
	w := baueAbholfachWelt(t)
	w.merkeVor(t, w.ben, "")
	w.merkeVor(t, w.anna, "")
	schluessel := uuid.NewString()
	for i := range 2 {
		if code, antwort, rumpf := w.scanne(t, w.code, schluessel, ""); code != http.StatusOK || antwort.VorgemerktFuer != "Ben Zweiter, 07B" {
			t.Fatalf("Sendung %d = %d %s, erwartet Ben Zweiter, 07B", i+1, code, rumpf)
		}
	}
	if liste, _ := w.zuruecklegen(t); len(liste) != 1 || liste[0].SchuelerName != "Anna Erste" {
		t.Errorf("Liste danach %+v, erwartet nur noch Anna", liste)
	}
}

// Am Netz geht das Buch an Ben, aus dem Regal oder als Fund eines Verlusts, und die Antwort kommt nicht an.
// Beim Nachbuchen ist der Scan damit schon gebucht, nicht „veraltet“, und die Meldung sagt einmal, wohin das
// Buch gehört. Wollte Anna es ausleihen, steht sie dabei: Sie hat es vielleicht mitgenommen, ohne Ausleihe.
func TestNachbuchen_FuerEinenWartendenAmNetzIstSchonGebucht(t *testing.T) {
	for _, f := range []struct{ art, absicht, ergebnis, davor string }{
		{"abholfach", "rueckgabe", repository.NachbuchZurueckgegeben, ""},
		{"abholfach", "ausleihe", repository.NachbuchNichtGebucht, ""},
		{"info", "rueckgabe", repository.NachbuchNurReaktiviert, "Buch reaktiviert. "},
		{"info", "ausleihe", repository.NachbuchNurReaktiviert, "Buch reaktiviert. Ausgeliehen ist es nicht. "},
	} {
		t.Run(f.art+" "+f.absicht, func(t *testing.T) {
			w := baueAbholfachWelt(t)
			w.merkeVor(t, w.ben, "")
			if _, err := w.pool.Exec(t.Context(), `UPDATE buecher_exemplare SET ist_ausleihbar = false
				WHERE id = $1 OR $2`, w.zweiterID, f.art == "info"); err != nil {
				t.Fatal(err)
			}
			k, person := uuid.NewString(), ""
			e := w.eintrag(k, f.absicht, nil, time.Now())
			if f.absicht == "ausleihe" {
				person = w.anna
				e = w.eintrag(k, f.absicht, &w.anna, time.Now())
			}
			if code, r := w.onlineScan(t, k, person); code != http.StatusOK || r.Art != f.art {
				t.Fatalf("Scan am Netz: %d %q, erwartet %q", code, r.Art, f.art)
			}

			for range 2 {
				erg := w.nachbuchen(t, e)[0]
				if erg.Ergebnis != nachbuchBereitsGebucht || erg.Daten == nil || erg.Daten.VorgemerktFuer != "Ben Zweiter, 07B" {
					t.Fatalf("Nachbuchen: %+v, erwartet bereits_gebucht mit der Antwort vom Netz", erg)
				}
			}
			var ergebnis, grund, ausleiher string
			if err := w.pool.QueryRow(t.Context(), `SELECT ergebnis, grund, coalesce(ausleiher_schueler_id::text, '')
				FROM nachbuch_meldungen WHERE idempotency_key = $1`, k).Scan(&ergebnis, &grund, &ausleiher); err != nil {
				t.Fatalf("Meldung lesen: %v", err)
			}
			if want := f.davor + aufgabeAbholfach; ergebnis != f.ergebnis || grund != want || ausleiher != person {
				t.Errorf("Meldung %q, %q, Person %q; erwartet %q, %q, %q", ergebnis, grund, ausleiher, f.ergebnis, want, person)
			}
			if n, _ := w.offen(t); n != 0 {
				t.Errorf("%d offene Ausleihen, erwartet keine", n)
			}
		})
	}
}

// War der Server weg, hat Anna das letzte Buch schon mitgenommen, obwohl Ben es vorgemerkt hat. Das
// Nachbuchen schreibt es ihr zu: Es ist aus dem Haus. Ben bekommt das nächste.
func TestNachbuchen_VerleihtDasLetzteAuchWennJemandWartet(t *testing.T) {
	w := baueNachbuchWelt(t)
	if _, err := w.pool.Exec(t.Context(), `INSERT INTO vormerkungen (titel_id, schueler_id)
		SELECT titel_id, $2 FROM buecher_exemplare WHERE id = $1`, w.exemplarID, w.ben); err != nil {
		t.Fatal(err)
	}
	erg := w.nachbuchen(t, w.eintrag(uuid.NewString(), "ausleihe", &w.anna, time.Now().Add(-time.Minute)))
	if erg[0].Ergebnis != repository.NachbuchAusgeliehen {
		t.Errorf("Nachbuchen = %q (%s), erwartet %q", erg[0].Ergebnis, erg[0].Grund, repository.NachbuchAusgeliehen)
	}
	if n, bei := w.offen(t); n != 1 || bei != w.anna {
		t.Errorf("%d offene Ausleihen, bei %s; erwartet eine bei Anna", n, bei)
	}
	var wartet int
	if err := w.pool.QueryRow(t.Context(), `SELECT count(*) FROM vormerkungen WHERE schueler_id = $1 AND status = 'wartend'`, w.ben).Scan(&wartet); err != nil || wartet != 1 {
		t.Errorf("Bens Vormerkung: %d wartend, %v; erwartet weiter eine", wartet, err)
	}
}
