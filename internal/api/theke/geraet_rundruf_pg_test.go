package theke

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"bibliothek/internal/tuertest"

	"github.com/google/uuid"
)

// Kommt ein Gerät zurück, nennt der Rundruf den, bei dem es war, gleich wer an der Theke geöffnet ist: Nur so
// lädt seine Akte an den übrigen Arbeitsplätzen nach. Beim Buch ist es ebenso.
func TestGeraeteRueckgabe_RundrufNenntDenAusleiher(t *testing.T) {
	w := baueNachbuchWelt(t)
	broker, rundrufeNach := tuertest.HoereRundrufe(t)
	w.srv.Broker = broker
	ctx := context.Background()
	for _, f := range []struct{ name, geraet, offen, ereignis string }{
		{"eigene Rückgabe", "G-RUND-1", w.anna, "rueckgabe"},
		{"bei fremder Akte", "G-RUND-2", w.ben, "fremdrueckgabe"},
		{"Schnellrückgabe", "G-RUND-3", "", "rueckgabe"},
	} {
		if _, err := w.pool.Exec(ctx, `INSERT INTO geraete (modellname, barcode_id) VALUES ('Tablet', $1)`, f.geraet); err != nil {
			t.Fatal(err)
		}
		rundrufeNach(func() {
			if code, r, rumpf := w.scanne(t, f.geraet, uuid.NewString(), w.anna); code != http.StatusOK || r.Art != "ausleihe" {
				t.Fatalf("%s: Ausleihe %d %q %s", f.name, code, r.Art, rumpf)
			}
		})
		var antwort string
		rundrufe := rundrufeNach(func() { _, _, antwort = w.scanne(t, f.geraet, uuid.NewString(), f.offen) })
		if len(rundrufe) != 1 || !strings.Contains(rundrufe[0], `"event":"`+f.ereignis+`"`) || !strings.Contains(rundrufe[0], `"student_id":"`+w.anna+`"`) {
			t.Errorf("%s: Rundrufe %q, erwartet einen mit event %q und Annas Kennung (Antwort %.160s)", f.name, rundrufe, f.ereignis, antwort)
		}
	}
}
