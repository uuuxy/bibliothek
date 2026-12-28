package system

import (
	"context"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/altsoftware"
	"bibliothek/internal/api/tuer"
	"bibliothek/internal/bereitschaft"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
)

// Der Live-Pfad des Ergebnisses der Übernahme aus der bisherigen Bibliothekssoftware: altsoftware.SchreibeErgebnis → sammleLage →
// Pruefe. Ohne die Verdrahtung in sammleLage stünde der Bereich immer auf „keine Übernahme", und
// der Unit-Test mit fertiger Lage bliebe trotzdem grün. Ebenso erreicht der Schalter
// alarm_warnungen die Lage.
func TestAltsoftwareUebernahmeUndSchalterErreichenDieSelbstpruefung(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	settingsRepo := repository.NewEinstellungsAbfragen(pool)
	mailRepo := repository.NewMailEinstellungsAbfragen(pool)
	zustandRepo := repository.NewBetriebszustandAbfragen(pool)
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(),
			`DELETE FROM system_einstellungen WHERE schluessel IN ($1, 'alarm_warnungen')`, altsoftware.ErgebnisSchluessel); err != nil {
			t.Logf("Aufräumen: %v", err)
		}
	})

	lage := func() bereitschaft.Lage {
		t.Helper()
		return srv.sammleLage(ctx, settingsRepo, mailRepo, zustandRepo)
	}
	befund := func() bereitschaft.Befund {
		t.Helper()
		for _, b := range bereitschaft.Pruefe(lage()) {
			if b.Bereich == "Übernahme aus der bisherigen Bibliothekssoftware" {
				return b
			}
		}
		t.Fatal("Die Selbstprüfung enthält keinen Bereich 'Übernahme aus der bisherigen Bibliothekssoftware'")
		return bereitschaft.Befund{}
	}

	if b := befund(); b.Stufe != bereitschaft.StufeOK || !strings.Contains(b.Befund, "Keine Übernahme aus der bisherigen Bibliothekssoftware") {
		t.Fatalf("ohne Ergebnis: %+v, erwartet ok und „keine Übernahme“", b)
	}
	e := altsoftware.Ergebnis{Zeitpunkt: time.Now(), Fehler: 2, Warnungen: 7, Protokoll: "altsoftware_import.log"}
	if err := altsoftware.SchreibeErgebnis(ctx, pool, e); err != nil {
		t.Fatalf("Ergebnis ablegen: %v", err)
	}
	if b := befund(); b.Stufe != bereitschaft.StufeKritisch || !strings.Contains(b.Befund, "unvollständig; das Protokoll nennt 2 Fehler und 7 Warnungen") {
		t.Errorf("unvollständige Übernahme: %+v, erwartet kritisch mit den Zahlen", b)
	}

	if err := zustandRepo.SchreibeEinstellungswert(ctx, altsoftware.ErgebnisSchluessel, "{"); err != nil {
		t.Fatalf("Unlesbares ablegen: %v", err)
	}
	if b := befund(); b.Stufe != bereitschaft.StufeWarnung || !strings.Contains(b.Befund, "nicht lesbar") {
		t.Errorf("unlesbares Ergebnis: %+v, erwartet eine Warnung", b)
	}

	if lage().AlarmWarnungen {
		t.Fatal("Vorgabe des Schalters: an, erwartet aus")
	}
	an := true
	if err := settingsRepo.Schreibe(ctx, &repository.EinstellungenPatch{AlarmWarnungen: &an}); err != nil {
		t.Fatalf("Schalter setzen: %v", err)
	}
	if !lage().AlarmWarnungen {
		t.Error("Schalter an, die Lage sieht ihn nicht")
	}
}
