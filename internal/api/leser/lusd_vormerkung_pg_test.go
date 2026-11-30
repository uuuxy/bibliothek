package leser

import (
	"context"
	"fmt"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/lusd"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"
)

// Wer die Schule verlässt, holt kein vorgemerktes Buch mehr ab. Der Abgleich löscht deshalb die
// wartenden Vormerkungen der Abgänger; sonst hielten sie den Titel für die anderen besetzt. Die
// Vormerkung eines Schülers, der bleibt, bleibt.
func TestLUSDImport_AbgaengerGibtWartendeVormerkungFrei(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	var titelID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO buecher_titel (titel, autor) VALUES ('Begehrtes Buch', 'Test') RETURNING id`).Scan(&titelID); err != nil {
		t.Fatalf("Titel anlegen: %v", err)
	}
	ids := map[string]string{}
	for i, name := range []string{"geht", "bleibt"} {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr, lusd_id)
			 VALUES ($1, $2, 'Vormerkung', '9a', 2030, $3) RETURNING id`,
			fmt.Sprintf("VM-%d", i), name, "L-VM-"+name).Scan(&id); err != nil {
			t.Fatalf("Schüler %s anlegen: %v", name, err)
		}
		if _, err := pool.Exec(ctx,
			`INSERT INTO vormerkungen (titel_id, schueler_id, status) VALUES ($1, $2, 'wartend')`, titelID, id); err != nil {
			t.Fatalf("Vormerkung von %s anlegen: %v", name, err)
		}
		ids[name] = id
	}

	// Der Export nennt nur noch „bleibt"; „geht" wird Abgänger.
	s := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	res, err := s.berechneLUSDAenderungen(ctx, []lusd.Zeile{
		{LUSDID: "L-VM-bleibt", Vorname: "bleibt", Nachname: "Vormerkung", Klasse: "10a", Nr: 1},
	}, true, true)
	if err != nil {
		t.Fatalf("s.berechneLUSDAenderungen(…) = %v", err)
	}
	if len(res.Abgaenger) != 1 {
		t.Fatalf("Testaufbau: %d Abgänger, erwartet 1 (geht)", len(res.Abgaenger))
	}

	for name, soll := range map[string]int{"geht": 0, "bleibt": 1} {
		if n := pgtest.ZaehleZeilen(t, pool,
			`SELECT count(*) FROM vormerkungen WHERE schueler_id = $1 AND status = 'wartend'`, ids[name]); n != soll {
			t.Errorf("%s: %d wartende Vormerkungen nach dem Abgleich, erwartet %d", name, n, soll)
		}
	}
}

// Liegt für einen Abgänger schon ein Exemplar im Abholfach, bekommt es der Nächste, der bleibt. Mit
// Karenzzeit bleibt der Abgänger noch als gesperrte Zeile stehen; das Buch darf nicht an ihm hängen.
func TestLUSDImport_AbgaengerGibtDasAbholfachFrei(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	titelID := testdaten.LegeTitelAn(t, pool, "Begehrtes Buch")
	exemplarID := testdaten.LegeExemplarAn(t, pool, titelID, "VM-EX-1", true, "")

	ids := map[string]string{}
	for i, f := range []struct{ name, status string }{{"geht", "abholbereit"}, {"gehtauch", "wartend"}, {"bleibt", "wartend"}} {
		var id string
		if err := pool.QueryRow(t.Context(),
			`INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr, lusd_id)
			 VALUES ($1, $2, 'Vormerkung', '9a', 2030, $3) RETURNING id`,
			fmt.Sprintf("VA-%d", i), f.name, "L-VA-"+f.name).Scan(&id); err != nil {
			t.Fatalf("Schüler %s anlegen: %v", f.name, err)
		}
		if _, err := pool.Exec(t.Context(), `
			INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis, erstellt_am)
			VALUES ($1, $2, $3::text, CASE WHEN $3::text = 'abholbereit' THEN $4::uuid END,
			        CASE WHEN $3::text = 'abholbereit' THEN now() + interval '3 days' END, now() - make_interval(days => 3 - $5::int))`,
			titelID, id, f.status, exemplarID, i); err != nil {
			t.Fatalf("Vormerkung von %s anlegen: %v", f.name, err)
		}
		ids[f.name] = id
	}

	s := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	res, err := s.berechneLUSDAenderungen(t.Context(), []lusd.Zeile{
		{LUSDID: "L-VA-bleibt", Vorname: "bleibt", Nachname: "Vormerkung", Klasse: "10a", Nr: 1},
	}, true, true)
	if err != nil {
		t.Fatalf("s.berechneLUSDAenderungen(…) = %v", err)
	}
	if len(res.Abgaenger) != 2 {
		t.Fatalf("Testaufbau: %d Abgänger, erwartet 2", len(res.Abgaenger))
	}
	for name, erwartet := range map[string]string{"geht": "keine", "gehtauch": "keine", "bleibt": "abholbereit " + exemplarID} {
		var stand string
		if err := pool.QueryRow(t.Context(), `
			SELECT coalesce((SELECT status || ' ' || coalesce(bereitgestellt_exemplar_id::text, '')
			                 FROM vormerkungen WHERE schueler_id = $1), 'keine')`, ids[name]).Scan(&stand); err != nil {
			t.Fatal(err)
		}
		if stand != erwartet {
			t.Errorf("%s: Vormerkung %q nach dem Abgleich, erwartet %q", name, stand, erwartet)
		}
	}
}
