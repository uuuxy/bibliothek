package repository

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5"
)

// Die Anliegen am echten Postgres: Anlegen, die offene Liste in der Reihenfolge des Eingangs,
// und das Abhaken liefert die Angaben für die Mail genau einmal: Klicken zwei Arbeitsplätze
// zugleich, geht keine zweite Mail hinaus.
func TestAnliegenLebenszyklus(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()

	var lehrkraftID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Wanda', 'Wunsch', 'wanda.wunsch@test.invalid', 'kollegium', true)
		ON CONFLICT (email) DO UPDATE SET vorname = EXCLUDED.vorname
		RETURNING id`).Scan(&lehrkraftID); err != nil {
		t.Fatalf("Lehrkraft: %v", err)
	}

	repo := NewAnliegenAbfragen(pool)
	// Die Zahl am Menüpunkt zählt nur Offenes; andere Tests lassen Anliegen stehen, deshalb
	// zählt hier der Unterschied.
	zaehle := func() int {
		t.Helper()
		n, err := repo.ZaehleOffene(ctx, lehrkraftID, true)
		if err != nil {
			t.Fatalf("ZaehleOffene: %v", err)
		}
		return n
	}
	vorher := zaehle()
	id1, err := repo.LegeAn(ctx, NeuesAnliegen{
		Art: "wunsch", TitelText: "Markl Biologie 2",
		Klasse: "8G3", Kommentar: "bitte zum Halbjahr", AngefordertVon: lehrkraftID,
	})
	if err != nil {
		t.Fatalf("Create Wunsch: %v", err)
	}
	if _, err := repo.LegeAn(ctx, NeuesAnliegen{
		Art: "meldung", TitelText: "8G3 hat falsche Bücher bekommen",
		Klasse: "8G3", AngefordertVon: lehrkraftID,
	}); err != nil {
		t.Fatalf("Create Meldung: %v", err)
	}
	if n := zaehle(); n != vorher+2 {
		t.Errorf("ZaehleOffene = %d nach zwei neuen Anliegen, erwartet %d", n, vorher+2)
	}

	offene, err := repo.LadeOffene(ctx, lehrkraftID, true)
	if err != nil {
		t.Fatalf("ListOffene: %v", err)
	}
	var eigene []Anliegen
	for _, a := range offene {
		if a.Von == "Wanda Wunsch" {
			eigene = append(eigene, a)
		}
	}
	if len(eigene) != 2 || eigene[0].TitelText != "Markl Biologie 2" {
		t.Fatalf("offene Liste falsch (älteste zuerst erwartet): %+v", eigene)
	}

	// Jedes Feld steht in seiner Spalte. Ein Dreher zwischen Klasse und Kommentar ergäbe
	// keinen Fehler des Compilers, sondern eine Anmerkung in der Spalte der Klasse.
	if a := eigene[0]; a.Art != "wunsch" || a.Klasse != "8G3" || a.Kommentar != "bitte zum Halbjahr" {
		t.Errorf("Felder vertauscht: %+v", a)
	}

	// Ohne Buch bleibt titel_id leer. isbn schreibt niemand; die Spalte bleibt. Der INSERT nennt
	// sie nicht: Hier steht, dass die Tabelle das trägt (NOT NULL mit Vorgabe).
	var ohneTitel bool
	var isbn string
	if err := pool.QueryRow(ctx, `SELECT titel_id IS NULL, isbn FROM lehrer_anliegen WHERE id = $1`,
		id1).Scan(&ohneTitel, &isbn); err != nil {
		t.Fatalf("Vorgaben lesen: %v", err)
	}
	if !ohneTitel || isbn != "" {
		t.Errorf("titel_id leer = %v, isbn = %q; erwartet NULL und leer", ohneTitel, isbn)
	}

	// Abhaken: Mail-Daten kommen genau einmal.
	erledigt, err := repo.Erledige(ctx, id1, "bestellt, kommt Anfang September", lehrkraftID)
	if err != nil {
		t.Fatalf("Erledige: %v", err)
	}
	if erledigt == nil || erledigt.AnfragendeMail == nil || *erledigt.AnfragendeMail != "wanda.wunsch@test.invalid" {
		t.Fatalf("Mail-Daten fehlen: %+v", erledigt)
	}
	if erledigt.ErledigtNotiz != "bestellt, kommt Anfang September" {
		t.Errorf("Notiz fehlt in den Mail-Daten: %+v", erledigt)
	}
	if n := zaehle(); n != vorher+1 {
		t.Errorf("ZaehleOffene = %d nach dem Abhaken, erwartet %d", n, vorher+1)
	}

	// Der zweite Arbeitsplatz drückt denselben Haken: nichts, keine zweite Mail.
	nochmal, err := repo.Erledige(ctx, id1, "doppelt", lehrkraftID)
	if err != nil || nochmal != nil {
		t.Fatalf("repo.Erledige(…) beim zweiten Mal = %+v, %v, erwartet nil, nil: Doppel-Abhaken geht leer aus", nochmal, err)
	}

	// Die Lehrkraft sieht ihren Status: 1 erledigt (mit Notiz), 1 offen.
	meine, err := repo.LadeEigene(ctx, lehrkraftID)
	if err != nil {
		t.Fatalf("ListEigene: %v", err)
	}
	if len(meine) != 2 {
		t.Fatalf("eigene Liste: %d statt 2", len(meine))
	}
	var erledigte int
	for _, a := range meine {
		if a.ErledigtAm != nil {
			erledigte++
			if a.ErledigtNotiz == "" {
				t.Error("erledigtes Anliegen ohne Notiz im Portal-Status")
			}
		}
	}
	if erledigte != 1 {
		t.Errorf("erledigte = %d, erwartet genau 1 erledigtes Anliegen", erledigte)
	}
}

// Während eine Lehrkraft meldet, wird der Titel gelöscht (oder in einen anderen geführt): Die
// Meldung wartet auf das Ende und steht danach da, mit dem Buch, wenn es doch blieb, sonst mit
// ihrem Text. Ein Fehler hieße für die Lehrkraft, dass ihre Meldung nicht angenommen ist.
func TestAnliegen_TitelWirdGeradeGeloescht(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	lehrkraftID := testdaten.LegeKollegiumskontoAn(t, pool, "anliegen-loeschung@test.invalid")

	for name, beende := range map[string]func(pgx.Tx) error{
		"die Löschung gilt":           func(tx pgx.Tx) error { return tx.Commit(ctx) },
		"die Löschung wird verworfen": func(tx pgx.Tx) error { return tx.Rollback(ctx) },
	} {
		t.Run(name, func(t *testing.T) {
			titelID := testdaten.LegeTitelAn(t, pool, "Meldung während der Löschung")
			loeschung, err := pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Verwerfe(context.Background(), loeschung)
			if _, err := loeschung.Exec(ctx, `DELETE FROM buecher_titel WHERE id = $1`, titelID); err != nil {
				t.Fatalf("Titel löschen: %v", err)
			}

			var id string
			gemeldet := make(chan error, 1)
			go func() {
				var err error
				id, err = NewAnliegenAbfragen(pool).LegeAn(ctx, NeuesAnliegen{Art: "meldung",
					TitelText: "Markl Biologie 2", TitelID: titelID, Kommentar: "falsche Auflage", AngefordertVon: lehrkraftID})
				gemeldet <- err
			}()

			// Warten, bis die Meldung an der Zeile des Titels hängt. Gezählt werden Sperren von
			// Zeilen, nicht die Sperre, an der die Testpakete einander abwarten.
			frist := time.Now().Add(10 * time.Second)
			for wartend := 0; wartend == 0; {
				select {
				case err := <-gemeldet:
					t.Fatalf("die Meldung wartete nicht auf die Löschung: %v", err)
				default:
				}
				if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
					WHERE datname = current_database() AND wait_event_type = 'Lock'
					  AND wait_event IN ('transactionid', 'tuple')`).Scan(&wartend); err != nil {
					t.Fatalf("wartende Meldung suchen: %v", err)
				}
				if wartend == 0 && time.Now().After(frist) {
					t.Fatal("die Meldung erschien nie als wartend auf den Titel")
				}
				time.Sleep(20 * time.Millisecond)
			}
			if err := beende(loeschung); err != nil {
				t.Fatalf("Löschung beenden: %v", err)
			}
			select {
			case err := <-gemeldet:
				if err != nil {
					t.Fatalf("LegeAn = %v, erwartet eine angenommene Meldung", err)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("die Meldung kam nicht zurück")
			}

			var buch, text string
			var titelDa bool
			if err := pool.QueryRow(ctx, `
				SELECT COALESCE(titel_id::text, ''), titel_text, EXISTS (SELECT 1 FROM buecher_titel WHERE id = $2)
				FROM lehrer_anliegen WHERE id = $1`, id, titelID).Scan(&buch, &text, &titelDa); err != nil {
				t.Fatalf("Meldung lesen: %v", err)
			}
			if text != "Markl Biologie 2" || (buch == titelID) != titelDa || (buch == "") == titelDa {
				t.Errorf("Meldung: Text %q, Buch %q; der Titel ist da: %v", text, buch, titelDa)
			}
		})
	}
}
