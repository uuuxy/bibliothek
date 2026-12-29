package system

import (
	"context"
	"slices"
	"testing"

	"bibliothek/internal/bereitschaft"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Ein Lesefehler ist keine Entwarnung: Der Punkt stünde sonst auf der Seite in Ordnung, und sein
// Ignorieren endete, obwohl der Mangel noch da ist. Antwortet die Datenbank nicht, sind nur die
// Punkte in Ordnung, die sie nicht brauchen.
func TestSammleLage_LesefehlerIstKeineEntwarnung(t *testing.T) {
	p := newIgnorierProbe(t)
	einstellungen := repository.NewEinstellungsAbfragen(p.pool)
	inOrdnung := func(ctx context.Context) []string {
		var namen []string
		for _, b := range bereitschaft.Pruefe(p.srv.sammleLage(ctx, einstellungen,
			repository.NewMailEinstellungsAbfragen(p.pool), p.zustand)) {
			if b.Stufe == bereitschaft.StufeOK {
				namen = append(namen, b.Bereich)
			}
		}
		return namen
	}
	if mit := inOrdnung(t.Context()); !slices.Contains(mit, "Demo-Daten") {
		t.Fatalf("mit Datenbank in Ordnung sind %q, ohne „Demo-Daten“ misst der Test nichts", mit)
	}

	ctx, abbrechen := context.WithCancel(t.Context())
	abbrechen()
	brauchenSieNicht := []string{"Auslagerung der Backups", "Geheimnisse", "Anmeldung", "Selbstanmeldung Kollegium",
		"Vertraute Proxys", "Schreibrecht in den Ordnern", bereitschaft.BereichBackup, "Ferientabelle", "Ferien für Leihfristen"}
	for _, bereich := range inOrdnung(ctx) {
		if !slices.Contains(brauchenSieNicht, bereich) {
			t.Errorf("%q ist in Ordnung, obwohl die Datenbank nicht antwortet", bereich)
		}
	}

	// Jede Abfrage kann auch allein scheitern: Dann ist unbekannt, an wen die Alarme gehen.
	geschlossen, err := pgxpool.NewWithConfig(t.Context(), p.pool.Config())
	if err != nil {
		t.Fatal(err)
	}
	geschlossen.Close()
	einstellungen = repository.NewEinstellungsAbfragen(geschlossen)
	if ohne := inOrdnung(t.Context()); slices.Contains(ohne, "Admin-Konten") || !slices.Contains(ohne, "Demo-Daten") {
		t.Errorf("ohne Einstellungen in Ordnung sind %q, erwartet „Demo-Daten“ und nicht „Admin-Konten“", ohne)
	}
}
