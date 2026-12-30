package theke

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/repository"

	"github.com/google/uuid"
)

// Anna hat das Buch verloren gemeldet, danach steht Ben mit ihm an der Theke. Die Meldung sagt der
// Bibliothek, was mit Annas Forderung geschah; in Bens Auskunft läse sie sich wie seine eigene.
func TestNachbuchen_AuskunftNenntKeineForderungEinesAnderen(t *testing.T) {
	for _, f := range []struct {
		name, absicht          string
		beiDerAufsicht, amNetz bool
		bleibt                 string
	}{
		{"Ausleihe, Bescheid bei der Aufsicht", "ausleihe", true, false, ""},
		{"Rückgabe, storniert", "rueckgabe", false, false, "Buch war abgeschrieben"},
		{"Rückgabe, Bescheid bei der Aufsicht", "rueckgabe", true, false, ""},
		{"am Netz gescannt, storniert", "ausleihe", false, true, "Buch reaktiviert. Ausgeliehen ist es nicht."},
		{"am Netz gescannt, Bescheid bei der Aufsicht", "ausleihe", true, true, "Buch reaktiviert. Ausgeliehen ist es nicht."},
	} {
		t.Run(f.name, func(t *testing.T) {
			w := baueNachbuchWelt(t)
			w.schreibeAb(t, f.beiDerAufsicht)
			k, scan := uuid.NewString(), time.Now()
			if f.amNetz {
				if code, r := w.onlineScan(t, k, w.ben); code != http.StatusOK || r.Art != "info" {
					t.Fatalf("Scan am Netz: %d %q", code, r.Art)
				}
			}
			w.nachbuchen(t, w.eintrag(k, f.absicht, &w.ben, scan))

			var fuerDieBibliothek string
			if err := w.pool.QueryRow(t.Context(), `SELECT coalesce(max(grund), '') FROM nachbuch_meldungen WHERE idempotency_key = $1`, k).Scan(&fuerDieBibliothek); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(fuerDieBibliothek, "Forderung") {
				t.Fatalf("die Meldung der Bibliothek nennt die Forderung nicht: %q", fuerDieBibliothek)
			}
			meldungen, err := repository.LadeDSGVONachbuchMeldungen(t.Context(), w.pool, w.ben)
			if err != nil || len(meldungen) != 1 {
				t.Fatalf("Bens Auskunft: %d Meldungen, %v; erwartet eine", len(meldungen), err)
			}
			grund := ""
			if meldungen[0].Grund != nil {
				grund = *meldungen[0].Grund
			}
			if grund != f.bleibt {
				t.Errorf("in Bens Auskunft steht als Grund %q, erwartet %q", grund, f.bleibt)
			}
		})
	}
}
