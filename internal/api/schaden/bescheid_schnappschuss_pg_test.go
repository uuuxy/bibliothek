package schaden

import (
	"context"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Eine Hausnummer ohne Straße ist keine Anschrift; sie stünde sonst allein im Anschriftfeld.
func TestBescheidSchnappschussStrasse(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	sid := testdaten.LegeSchuelerAn(t, pool, "S-STRASSE", "Strassenkind", "08G2")

	for _, f := range []struct{ strasse, hausnummer, want string }{
		{"Altweg", "1", "Altweg 1"},
		{"Altweg", "", "Altweg"},
		{"", "1", ""},
	} {
		if _, err := pool.Exec(ctx, `UPDATE schueler SET strasse = $2, hausnummer = $3 WHERE id = $1`,
			sid, f.strasse, f.hausnummer); err != nil {
			t.Fatal(err)
		}
		snapshot, err := bescheidSnapshotAus(ctx, repository.NewBescheidAbfragen(pool), sid)
		if err != nil {
			t.Fatal(err)
		}
		if got := snapshot["strasse"]; got != f.want {
			t.Errorf("Straße %q, Nummer %q: im Brief %q, erwartet %q", f.strasse, f.hausnummer, got, f.want)
		}
	}
}
