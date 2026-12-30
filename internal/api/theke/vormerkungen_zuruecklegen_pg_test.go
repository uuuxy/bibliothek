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

// zuruecklegen liest die Liste „Für Schüler zurücklegen“ und die Zahl am Menüpunkt über ihre Türen.
func (w *nachbuchWelt) zuruecklegen(t *testing.T) (liste []repository.VormerkungImRegal, anzahl int) {
	t.Helper()
	abfragen := repository.NewVormerkungsAbfragen(w.pool)
	lies := func(tuer http.HandlerFunc, pfad string, ziel any) {
		t.Helper()
		rec := httptest.NewRecorder()
		tuer(rec, w.sitzung(httptest.NewRequest(http.MethodGet, pfad, nil)))
		if err := json.Unmarshal(rec.Body.Bytes(), ziel); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("%s: Status %d, %v (%s)", pfad, rec.Code, err, rec.Body.String())
		}
	}
	var zaehler struct {
		Anzahl *int `json:"anzahl"`
	}
	lies(w.srv.VormerkungenZuruecklegen(abfragen), "/api/vormerkungen/zuruecklegen", &liste)
	lies(w.srv.VormerkungenZuruecklegenAnzahl(abfragen), "/api/vormerkungen/zuruecklegen/anzahl", &zaehler)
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
