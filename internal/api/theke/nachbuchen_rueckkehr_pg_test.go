package theke

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/repository"

	"github.com/google/uuid"
)

// schreibeAb meldet das Buch als nicht zurückgegeben und schreibt den Bescheid dazu; mit aufsicht liegt er
// schon bei der Schulaufsicht.
func (w *nachbuchWelt) schreibeAb(t *testing.T, aufsicht bool) (bescheid string) {
	t.Helper()
	ctx := t.Context()
	if _, err := w.pool.Exec(ctx, `UPDATE buecher_titel SET ist_lernmittel = true`); err != nil {
		t.Fatal(err)
	}
	if code, r := w.onlineScan(t, uuid.NewString(), w.anna); code != http.StatusOK || r.Art != "ausleihe" {
		t.Fatalf("Ausleihe an Anna: %d %q", code, r.Art)
	}
	var ausleihe string
	if err := w.pool.QueryRow(ctx, `SELECT id::text FROM ausleihen WHERE exemplar_id = $1 AND rueckgabe_am IS NULL`, w.exemplarID).Scan(&ausleihe); err != nil {
		t.Fatal(err)
	}
	schaden, _, err := repository.NewSchadensAbfragen(w.pool).Melde(ctx, ausleihe, w.bearbeiter, "Nicht zurückgegeben", repository.SchadensArtNichtZurueck, 1200)
	if err != nil {
		t.Fatalf("Verlust melden: %v", err)
	}
	if !aufsicht {
		return ""
	}
	bescheide := repository.NewBescheidAbfragen(w.pool)
	b, err := bescheide.LegeAn(ctx, repository.BescheidEingabe{
		SchuelerID: w.anna, Mittel: "land", Kassenjahr: time.Now().Year(), FristBis: time.Now().AddDate(0, 0, -1),
		Positionen: []repository.BescheidPositionEingabe{{SchadensfallID: schaden, Betrag: 1200}},
		Empfaenger: map[string]string{"name": "Anna Erste"}, ErstelltVon: w.bearbeiter,
		Referenznummer: func(nr int) string { return fmt.Sprintf("NBR-%d-%04d", time.Now().UnixNano(), nr) },
	})
	if err != nil {
		t.Fatalf("Bescheid anlegen: %v", err)
	}
	if _, err := bescheide.Uebergebe(ctx, b.ID); err != nil {
		t.Fatalf("Bescheid übergeben: %v", err)
	}
	return b.ID
}

// Ein abgeschriebenes Buch wird am Netz gescannt und damit zurückgeholt, die Antwort kommt nicht an. Beim
// Nachbuchen ist der Scan damit schon gebucht, nicht „veraltet“, und die Meldung sagt, was die Theke nie
// sah: was mit der Forderung geschah, dass die Aufsicht zu informieren ist, und dass das Buch noch nicht
// ausgeliehen ist, wenn der Scan ausleihen wollte. Die zweite Portion bekommt dieselbe Antwort.
func TestNachbuchen_RueckkehrAmNetzIstSchonGebucht(t *testing.T) {
	const (
		storniert = "Buch reaktiviert. Die Forderung über 12,00 € ist storniert"
		nur       = "Buch reaktiviert"
		fehlt     = "Ausgeliehen ist es nicht"
		aufsicht  = "Die Schulaufsicht ist unverzüglich zu informieren."
	)
	for _, f := range []struct {
		name, absicht  string
		beiDerAufsicht bool
		person         bool
		enthaelt       []string
	}{
		{"Rückgabe", "rueckgabe", false, false, []string{storniert}},
		{"Rückgabe, Bescheid bei der Aufsicht", "rueckgabe", true, false, []string{nur, aufsicht}},
		{"Ausleihe", "ausleihe", false, true, []string{storniert, fehlt}},
		{"Ausleihe, Bescheid bei der Aufsicht", "ausleihe", true, true, []string{nur, fehlt, aufsicht}},
	} {
		t.Run(f.name, func(t *testing.T) {
			w := baueNachbuchWelt(t)
			ctx := t.Context()
			bescheid := w.schreibeAb(t, f.beiDerAufsicht)
			scan := time.Now()
			k, leser := uuid.NewString(), ""
			e := w.eintrag(k, f.absicht, nil, scan)
			if f.person {
				leser = w.ben
				e = w.eintrag(k, f.absicht, &w.ben, scan)
			}
			if code, r := w.onlineScan(t, k, leser); code != http.StatusOK || r.Art != "info" {
				t.Fatalf("Scan am Netz: %d %q", code, r.Art)
			}

			for range 2 {
				erg := w.nachbuchen(t, e)[0]
				if erg.Ergebnis != nachbuchBereitsGebucht || erg.Daten == nil || erg.Daten.Art != "info" {
					t.Fatalf("Nachbuchen: %+v, erwartet bereits_gebucht mit der Antwort vom Netz", erg)
				}
				if strings.Contains(erg.Daten.AufsichtInformieren, aufsicht) != f.beiDerAufsicht {
					t.Errorf("Antwort nennt zur Aufsicht %q", erg.Daten.AufsichtInformieren)
				}
			}
			var ergebnis, grund, ausleiher, exemplar string
			if err := w.pool.QueryRow(ctx, `SELECT ergebnis, grund, coalesce(ausleiher_schueler_id::text, ''), exemplar_id::text
				FROM nachbuch_meldungen WHERE idempotency_key = $1`, k).Scan(&ergebnis, &grund, &ausleiher, &exemplar); err != nil {
				t.Fatalf("Meldung lesen: %v", err)
			}
			if ergebnis != repository.NachbuchNurReaktiviert || exemplar != w.exemplarID || ausleiher != leser {
				t.Errorf("Meldung %q zu %s mit Person %q, erwartet nur_reaktiviert zu %s mit %q", ergebnis, exemplar, ausleiher, w.exemplarID, leser)
			}
			for _, satz := range f.enthaelt {
				if !strings.Contains(grund, satz) {
					t.Errorf("die Meldung nennt %q nicht: %q", satz, grund)
				}
			}
			if strings.Contains(grund, fehlt) != f.person || strings.Contains(grund, aufsicht) != f.beiDerAufsicht {
				t.Errorf("die Meldung sagt zu viel: %q", grund)
			}
			if n, _ := w.offen(t); n != 0 {
				t.Errorf("%d offene Ausleihen, am Netz leiht erst der nächste Scan aus", n)
			}
			if !f.beiDerAufsicht {
				return
			}
			var nachUebergabe bool
			if err := w.pool.QueryRow(ctx, `SELECT rueckgabe_nach_uebergabe FROM schadensersatz_bescheide WHERE id = $1`, bescheid).Scan(&nachUebergabe); err != nil || !nachUebergabe {
				t.Errorf("am Bescheid steht die Rückgabe nach der Übergabe: %v, %v; erwartet ja", nachUebergabe, err)
			}
		})
	}
}
