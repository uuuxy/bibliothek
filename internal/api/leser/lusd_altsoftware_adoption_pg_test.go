package leser

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/lusd"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// Ein aus der bisherigen Bibliothekssoftware übernommener Schüler trägt als Herkunftsmarke lusd_id = 'altsoftware:<ID>'
// (internal/altsoftware/schreiber_personen.go). Kommt derselbe Schüler später über den
// LUSD-Export mit seiner echten LUSD-ID, muss er adoptiert werden — genau wie eine
// Handanlage ohne ID. Andernfalls entsteht für jeden Schüler aus der bisherigen Bibliothekssoftware ein Duplikat:
// Die Waisen-Suche fragt `lusd_id IS NULL`, der Schüler aus der bisherigen Bibliothekssoftware fällt durch, die CSV-Zeile
// wird Neuzugang, und der Unique-Index unique_schueler_name_gebdatum greift nicht, weil
// er Zeilen mit gesetzter lusd_id ausnimmt (Migration 074).
func TestLUSDZuordnung_AltsoftwareSchuelerWirdAdoptiert(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	s := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}

	geb := time.Date(2012, 9, 15, 0, 0, 0, 0, time.UTC)

	var altsoftwareID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr, geburtsdatum, lusd_id)
		VALUES ('Lena','Altsoftware','6b','L-4711',2031,$1,'altsoftware:4711') RETURNING id`, geb).Scan(&altsoftwareID); err != nil {
		t.Fatalf("Schüler aus der bisherigen Bibliothekssoftware anlegen: %v", err)
	}

	rec := lusd.Zeile{
		LUSDID: "LUSD-9001", Vorname: "Lena", Nachname: "Altsoftware", Klasse: "7b",
		Geburtsdatum: &geb, Nr: 1,
	}

	prev, err := s.berechneLUSDAenderungen(ctx, []lusd.Zeile{rec}, false, false)
	if err != nil {
		t.Fatalf("Vorschau: %v", err)
	}
	if len(prev.Adoptionen) != 1 || len(prev.Neuzugaenge) != 0 {
		t.Fatalf("berechneLUSDAenderungen(…) = %d Adoptionen, %d Neuzugänge, erwartet 1 und 0", len(prev.Adoptionen), len(prev.Neuzugaenge))
	}

	if _, err := s.berechneLUSDAenderungen(ctx, []lusd.Zeile{rec}, true, true); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	var anzahl int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM schueler WHERE nachname='Altsoftware' AND vorname='Lena' AND deleted_at IS NULL`).Scan(&anzahl); err != nil {
		t.Fatal(err)
	}
	if anzahl != 1 {
		t.Fatalf("anzahl = %d, erwartet 1 Datensatz (adoptiert) — der Schüler aus der bisherigen Bibliothekssoftware wurde dupliziert", anzahl)
	}
	var lusd, klasse string
	if err := pool.QueryRow(ctx,
		`SELECT COALESCE(lusd_id,''), klasse FROM schueler WHERE id=$1`, altsoftwareID).Scan(&lusd, &klasse); err != nil {
		t.Fatal(err)
	}
	if lusd != "LUSD-9001" {
		t.Errorf("LUSD-ID nicht nachgetragen (noch %q)", lusd)
	}
	if klasse != "07B" {
		t.Errorf("Klasse nicht übernommen: %q", klasse)
	}
}
