package repository

import (
	"context"
	"testing"

	"bibliothek/internal/pgtest"
)

// Verfügbar ist, was jeder mitnehmen könnte. Ein Exemplar im Abholfach zählt nicht, solange die
// Abholfrist läuft (FindeVormerkungAmExemplar), und eins im Regal nicht, auf das ein Schüler wartet,
// der abholen darf (IstFuerAndereVorgemerkt): Die Theke gibt beide keinem anderen. Katalog, Suche,
// Klassensätze und Lernmittel zählen gleich, und die Buchakte sagt, was von beidem gilt
// (LadeExemplareDesTitels).
func TestVerfuegbar_OhneZurueckgelegteUndVorgemerkte(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	tx := beginne(t, pool)
	defer func() {
		if err := tx.Rollback(ctx); err != nil {
			t.Errorf("zurückrollen: %v", err)
		}
	}()

	legeAn := func(barcode string, istGesperrt bool) (id string) {
		t.Helper()
		if err := tx.QueryRow(ctx, `INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr, ist_gesperrt, block_reason)
			VALUES ($1, 'Vorname', 'Nachname', '06C', 2032, $2, CASE WHEN $2 THEN 'Test' END) RETURNING id::text`,
			barcode, istGesperrt).Scan(&id); err != nil {
			t.Fatalf("Schüler anlegen: %v", err)
		}
		return id
	}
	schueler, gesperrt := legeAn("A-VERF-1", false), legeAn("A-VERF-2", true)
	titelMitExemplar := func(name, leser, status, frist string) string {
		t.Helper()
		var id string
		if err := tx.QueryRow(ctx, `WITH t AS (INSERT INTO buecher_titel (titel) VALUES ($1) RETURNING id),
			     e AS (INSERT INTO buecher_exemplare (titel_id, barcode_id) SELECT id, $2 FROM t RETURNING id, titel_id),
			     v AS (INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis)
			           SELECT titel_id, $3, $4::text, id, now() + $5::interval FROM e WHERE $4::text <> '')
			SELECT titel_id::text FROM e`, "Verfügbar "+name, "VERF-"+name, leser, status, frist).Scan(&id); err != nil {
			t.Fatalf("%s anlegen: %v", name, err)
		}
		return id
	}

	je := []struct {
		name, leser, status, frist string
		verfuegbar                 int
		imAbholfach, vorgemerkt    bool
	}{
		{"im Abholfach", schueler, "abholbereit", "2 days", 0, true, false},
		{"Abholfrist abgelaufen", schueler, "abholbereit", "-1 hour", 1, false, false},
		{"Vormerkung wartet", schueler, "wartend", "2 days", 0, false, true},
		{"Vormerkung eines Gesperrten", gesperrt, "wartend", "2 days", 1, false, false},
		{"ohne Vormerkung", schueler, "", "0", 1, false, false},
	}
	for _, f := range je {
		titelID := titelMitExemplar(f.name, f.leser, f.status, f.frist)
		var jeTitel, gejoint int
		if err := tx.QueryRow(ctx, `SELECT `+SQLBestandVerfuegbar+` FROM buecher_titel b WHERE b.id = $1`, titelID).Scan(&jeTitel); err != nil {
			t.Fatalf("%s: SQLBestandVerfuegbar: %v", f.name, err)
		}
		if err := tx.QueryRow(ctx, `SELECT `+sqlFilterVerfuegbar+`
			FROM buecher_titel b
			LEFT JOIN buecher_exemplare e ON e.titel_id = b.id
			LEFT JOIN ausleihen a ON a.exemplar_id = e.id AND a.rueckgabe_am IS NULL
			WHERE b.id = $1`, titelID).Scan(&gejoint); err != nil {
			t.Fatalf("%s: sqlFilterVerfuegbar: %v", f.name, err)
		}
		if jeTitel != f.verfuegbar || gejoint != f.verfuegbar {
			t.Errorf("%s: verfügbar %d (je Titel) und %d (gejoint), erwartet %d", f.name, jeTitel, gejoint, f.verfuegbar)
		}
		exemplare, err := LadeExemplareDesTitels(ctx, tx, titelID)
		if err != nil || len(exemplare) != 1 {
			t.Fatalf("%s: LadeExemplareDesTitels = %+v, %v; erwartet ein Exemplar", f.name, exemplare, err)
		}
		if ist := exemplare[0]; ist.ImAbholfach != f.imAbholfach || ist.IstVorgemerkt != f.vorgemerkt {
			t.Errorf("%s: Buchakte im Abholfach %v, vorgemerkt %v; erwartet %v, %v",
				f.name, ist.ImAbholfach, ist.IstVorgemerkt, f.imAbholfach, f.vorgemerkt)
		}
	}
}
