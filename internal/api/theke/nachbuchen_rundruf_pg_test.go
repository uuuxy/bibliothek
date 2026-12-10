package theke

import (
	"strings"
	"testing"
	"time"

	"bibliothek/internal/tuertest"

	"github.com/google/uuid"
)

// Was die Theke ohne Netz gescannt hat, erfahren die übrigen Arbeitsplätze beim Nachbuchen wie
// eine Buchung an der Theke: Der Rundruf nennt den Leser, dessen Ausleihe beginnt oder endet,
// auch bei einer Rückgabe ohne geöffnete Akte und bei einer fremden Rückgabe. Eine Wiederholung
// mit demselben Schlüssel bucht nichts und ruft nicht.
func TestNachbuchen_RundrufWieAnDerTheke(t *testing.T) {
	w := baueNachbuchWelt(t)
	broker, rundrufeNach := tuertest.HoereRundrufe(t)
	w.srv.Broker = broker

	start := time.Now().Add(-5 * time.Minute)
	ausleihe := w.eintrag(uuid.NewString(), "ausleihe", &w.ben, start)
	for _, f := range []struct {
		name, ergebnis, ereignis string
		eintrag                  map[string]any
	}{
		{"Ausleihe an Ben", "ausgeliehen", "ausleihe", ausleihe},
		{"Rückgabe ohne geöffnete Akte", "zurueckgegeben", "rueckgabe", w.eintrag(uuid.NewString(), "rueckgabe", nil, start.Add(time.Minute))},
		{"zweite Ausleihe an Ben", "ausgeliehen", "ausleihe", w.eintrag(uuid.NewString(), "ausleihe", &w.ben, start.Add(2*time.Minute))},
		{"Rückgabe bei Annas Akte", "zurueckgegeben", "fremdrueckgabe", w.eintrag(uuid.NewString(), "rueckgabe", &w.anna, start.Add(3*time.Minute))},
	} {
		var ergebnis string
		rundrufe := rundrufeNach(func() { ergebnis = w.nachbuchen(t, f.eintrag)[0].Ergebnis })
		if ergebnis != f.ergebnis {
			t.Fatalf("%s: Ergebnis %q, erwartet %q", f.name, ergebnis, f.ergebnis)
		}
		if len(rundrufe) != 1 || !strings.Contains(rundrufe[0], `"event":"`+f.ereignis+`"`) || !strings.Contains(rundrufe[0], `"student_id":"`+w.ben+`"`) {
			t.Errorf("%s: Rundrufe %q — erwartet genau einen mit event %q und Bens Kennung", f.name, rundrufe, f.ereignis)
		}
	}
	if rundrufe := rundrufeNach(func() { w.nachbuchen(t, ausleihe) }); len(rundrufe) != 0 {
		t.Errorf("Wiederholung mit demselben Schlüssel: Rundrufe %q — erwartet keinen", rundrufe)
	}
}

// Lag das Buch bei jemand anderem, ändern sich zwei Akten: die des Vorbesitzers und die des neuen Lesers.
// Scheitert die neue Ausleihe, bleibt die Rücknahme, und der Rundruf nennt den Vorbesitzer.
func TestNachbuchen_RundrufNenntDenVorbesitzer(t *testing.T) {
	w := baueNachbuchWelt(t)
	broker, rundrufeNach := tuertest.HoereRundrufe(t)
	w.srv.Broker = broker

	start := time.Now().Add(-5 * time.Minute)
	ruft := func(rundrufe []string, i int, ereignis, leser string) bool {
		return len(rundrufe) > i && strings.Contains(rundrufe[i], `"event":"`+ereignis+`"`) && strings.Contains(rundrufe[i], `"student_id":"`+leser+`"`)
	}
	rundrufeNach(func() { w.nachbuchen(t, w.eintrag(uuid.NewString(), "ausleihe", &w.anna, start)) })

	var ergebnis string
	rundrufe := rundrufeNach(func() {
		ergebnis = w.nachbuchen(t, w.eintrag(uuid.NewString(), "ausleihe", &w.ben, start.Add(time.Minute)))[0].Ergebnis
	})
	if ergebnis != "umgebucht" || len(rundrufe) != 2 || !ruft(rundrufe, 0, "fremdrueckgabe", w.anna) || !ruft(rundrufe, 1, "ausleihe", w.ben) {
		t.Errorf("Umbuchung: %q mit Rundrufen %q — erwartet die Rückgabe bei Anna und die Ausleihe an Ben", ergebnis, rundrufe)
	}

	if _, err := w.pool.Exec(t.Context(), `UPDATE leser SET ist_gesperrt = true, is_manually_blocked = true, block_reason = 'Probe' WHERE id = $1`, w.anna); err != nil {
		t.Fatal(err)
	}
	rundrufe = rundrufeNach(func() {
		ergebnis = w.nachbuchen(t, w.eintrag(uuid.NewString(), "ausleihe", &w.anna, start.Add(2*time.Minute)))[0].Ergebnis
	})
	if ergebnis != "nicht_gebucht" || len(rundrufe) != 1 || !ruft(rundrufe, 0, "fremdrueckgabe", w.ben) {
		t.Errorf("gesperrte Anna: %q mit Rundrufen %q — erwartet nur die Rückgabe bei Ben", ergebnis, rundrufe)
	}
}

// Geht das zurückgegebene Buch an einen Wartenden ins Abholfach, ändert sich auch dessen Akte: Nach der
// Rückgabe folgt eine Meldung ohne Leser, wie an der Theke.
func TestNachbuchen_RundrufNenntDenWartenden(t *testing.T) {
	w := baueNachbuchWelt(t)
	broker, rundrufeNach := tuertest.HoereRundrufe(t)
	w.srv.Broker = broker

	start := time.Now().Add(-5 * time.Minute)
	rundrufeNach(func() { w.nachbuchen(t, w.eintrag(uuid.NewString(), "ausleihe", &w.ben, start)) })
	if _, err := w.pool.Exec(t.Context(), `INSERT INTO vormerkungen (titel_id, schueler_id, status, erstellt_am)
		SELECT titel_id, $2, 'wartend', now() FROM buecher_exemplare WHERE id = $1`, w.exemplarID, w.anna); err != nil {
		t.Fatal(err)
	}
	var ergebnis string
	rundrufe := rundrufeNach(func() {
		ergebnis = w.nachbuchen(t, w.eintrag(uuid.NewString(), "rueckgabe", nil, start.Add(time.Minute)))[0].Ergebnis
	})
	if ergebnis != "zurueckgegeben" || len(rundrufe) != 2 || !strings.Contains(rundrufe[0], `"event":"rueckgabe"`) ||
		!strings.Contains(rundrufe[1], `"event":"aenderung"`) || strings.Contains(rundrufe[1], "student_id") {
		t.Errorf("Rückgabe ins Abholfach: %q mit Rundrufen %q — erwartet die Rückgabe bei Ben, dann „aenderung“ ohne Leser", ergebnis, rundrufe)
	}
}
