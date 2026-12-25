package tuer

import (
	"context"
	"testing"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/testweg"
)

func TestSchuleAus(t *testing.T) {
	e := &repository.SystemEinstellungen{
		SchuleName: "Gesamtschule am Park", SchuleStrasse: "Parkweg 3", SchulePLZ: "35390", SchuleOrt: "Gießen",
	}
	want := pdf.SchuleInfo{Name: "Gesamtschule am Park", Strasse: "Parkweg 3", PLZ: "35390", Ort: "Gießen"}
	if got := SchuleAus(e); got != want {
		t.Errorf("SchuleAus(…) = %+v, erwartet %+v", got, want)
	}
}

// Sind die Einstellungen nicht lesbar, liefert LadeSchule den Fehler: Mit den Vorgaben trüge das
// Blatt „Schulbibliothek“ statt des Namens, und niemand erführe, warum.
func TestLadeSchule_LesefehlerIstEinFehler(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.SetzeBescheidAngaben(t, pool)

	schule, err := LadeSchule(context.Background(), pool)
	if err != nil || schule.Name != "Testschule" || schule.Ort != "Musterstadt" {
		t.Errorf("LadeSchule = %+v, %v; erwartet die Angaben aus den Einstellungen", schule, err)
	}
	gestoert := testweg.PoolMitLesefehler{Pool: pool, Muster: testweg.SQLEinstellungen}
	if schule, err := LadeSchule(context.Background(), gestoert); err == nil {
		t.Errorf("LadeSchule mit Lesefehler = %+v ohne Fehler", schule)
	}
}
