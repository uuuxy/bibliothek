package repository_test

import (
	"context"
	"testing"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/testweg"
)

// Eine Hausnummer gehört zu ihrer Straße. Viele Berichte der LUSD führen beide in einem Feld, und in
// der Akte stehen sie getrennt: Blieb die alte Nummer hinter der neuen Straße stehen, ging der Brief an
// „Musterweg 12 12“ oder nach einem Umzug an das falsche Haus.
func TestAnschrift_HausnummerFolgtDerStrasse(t *testing.T) {
	type anschrift struct{ strasse, nummer string }
	faelle := []struct {
		name     string
		alt, neu anschrift
		brief    string
	}{
		{"Bericht mit der Nummer in der Straße", anschrift{"Musterweg", "12"}, anschrift{"Musterweg 12", ""}, "Musterweg 12"},
		{"Umzug", anschrift{"Musterweg", "12"}, anschrift{"Neue Straße 7", ""}, "Neue Straße 7"},
		{"beide getrennt", anschrift{"Musterweg", "12"}, anschrift{"Neue Straße", "7"}, "Neue Straße 7"},
		{"dieselbe Straße ohne Nummer", anschrift{"Musterweg", "12"}, anschrift{"Musterweg", ""}, "Musterweg 12"},
		{"nur die Nummer ist neu", anschrift{"Musterweg", "12"}, anschrift{"Musterweg", "14"}, "Musterweg 14"},
		{"Bericht ohne Anschrift", anschrift{"Musterweg", "12"}, anschrift{"", ""}, "Musterweg 12"},
	}
	pool := pgtest.Pool(t)
	ctx := context.Background()
	setze := func(id string, a anschrift) {
		t.Helper()
		if _, err := pool.Exec(ctx, `UPDATE schueler SET strasse = NULLIF($2, ''), hausnummer = NULLIF($3, '') WHERE id = $1`,
			id, a.strasse, a.nummer); err != nil {
			t.Fatal(err)
		}
	}
	zeile := func(id string) string {
		t.Helper()
		var a anschrift
		if err := pool.QueryRow(ctx, `SELECT coalesce(strasse, ''), coalesce(hausnummer, '') FROM schueler WHERE id = $1`, id).
			Scan(&a.strasse, &a.nummer); err != nil {
			t.Fatal(err)
		}
		return pdf.StrasseMitNummer(a.strasse, a.nummer)
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			testdaten.LeereBestandsdaten(t, pool)
			id := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Kim", Nachname: "Weg", Klasse: "07A", Barcode: "HN-1"})
			setze(id, f.alt)
			fuehreAktualisierungAus(t, pool, repository.LUSDAktualisierung{Vorname: "Kim", Nachname: "Weg", Klasse: "07A",
				Strasse: f.neu.strasse, Hausnummer: f.neu.nummer}, id)
			if ist := zeile(id); ist != f.brief {
				t.Errorf("nach dem LUSD-Import: %q, erwartet %q", ist, f.brief)
			}

			// Beim Zusammenführen führt die Seite, die der letzte Import bestätigt hat.
			setze(id, f.neu)
			andere := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Kim", Nachname: "Weg", Klasse: "07A", Barcode: "HN-2"})
			setze(andere, f.alt)
			if _, err := pool.Exec(ctx, `UPDATE schueler SET lusd_bestaetigt_am = now() - interval '1 year' WHERE id = $1`, andere); err != nil {
				t.Fatal(err)
			}
			if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: id, QuelleID: andere}); err != nil {
				t.Fatalf("Zusammenführen: %v", err)
			}
			if ist := zeile(id); ist != f.brief {
				t.Errorf("nach dem Zusammenführen: %q, erwartet %q", ist, f.brief)
			}
		})
	}
}
