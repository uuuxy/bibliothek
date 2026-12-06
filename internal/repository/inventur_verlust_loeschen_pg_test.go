package repository

import (
	"bibliothek/internal/db"
	"bibliothek/internal/testdaten"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Das endgültige Löschen eines abgeschriebenen Exemplars an dem Zustand, den es in einer
// Schulbibliothek vorfindet: Ein Buch verschwindet gewöhnlich, nachdem es ausgeliehen war, und
// ausleihen.exemplar_id steht auf ON DELETE RESTRICT. Ein Test mit frischen, nie verliehenen
// Exemplaren prüfte den Fall, den es kaum gibt.
func TestLoescheVerlusteEndgueltig_MitAusleihhistorie(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)
	bearbeiter := legeBearbeiterAn(t, pool)

	exemplarID := legeVerlorenesExemplarAn(t, ctx, repo, "Erdkundebuch 7", "VL-HIST", bearbeiter)
	schuelerID := legeSchuelerFuerVerlustAn(t, ctx, pool, "VL-S1")
	ausleiheID := legeZurueckgegebeneAusleiheAn(t, ctx, pool, exemplarID, schuelerID)

	// Eine bezahlte Forderung an derselben Ausleihe ist erledigt: Sie sperrt nicht und geht
	// mit, sonst hielte ihr RESTRICT das Exemplar fest.
	if _, err := pool.Exec(ctx, `
		INSERT INTO schadensfaelle (exemplar_id, ausleihe_id, schueler_id, beschreibung, betrag, ist_bezahlt)
		VALUES ($1, $2, $3, 'Eselsohr', 2.00, true)`, exemplarID, ausleiheID, schuelerID); err != nil {
		t.Fatalf("bezahlte Gebühr: %v", err)
	}

	geloescht, err := repo.LoescheVerlusteEndgueltig(ctx, []string{exemplarID}, bearbeiter)
	if err != nil {
		t.Fatalf("Exemplar mit Ausleihhistorie ließ sich nicht löschen: %v", err)
	}
	if len(geloescht) != 1 || geloescht[0] != exemplarID {
		t.Fatalf("zurückgemeldet %v, erwartet genau %s", geloescht, exemplarID)
	}

	// Der Barcode ist wieder frei: buecher_exemplare.barcode_id ist ohne Teilindex eindeutig.
	// Bliebe die Zeile stehen, wäre der Aufkleber für immer verbraucht.
	titelID := testdaten.LegeTitelAn(t, pool, "Erdkundebuch 7 (neu)")
	if _, err := pool.Exec(ctx,
		`INSERT INTO buecher_exemplare (titel_id, barcode_id) VALUES ($1, 'VL-HIST')`, titelID); err != nil {
		t.Errorf("Barcode wurde nicht freigegeben, Wiedereinpflegen unmöglich: %v", err)
	}

	// Der Fehlbestandsbericht behält die Abschrift (ON DELETE SET NULL); sonst wäre nach dem
	// Aufräumen nicht mehr zu sehen, was abgeschrieben wurde.
	var abschrift int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM inventur_verluste WHERE barcode_id = 'VL-HIST'`).Scan(&abschrift); err != nil {
		t.Fatalf("Abschrift: %v", err)
	}
	if abschrift != 1 {
		t.Errorf("Fehlbestandsbericht hat die Abschrift verloren (%d Zeilen)", abschrift)
	}
}

// Eine unbezahlte Forderung gehört der Schule. Sie mitzulöschen hieße, sie aufzugeben, als
// Nebenwirkung eines Knopfs zum Aufräumen.
func TestLoescheVerlusteEndgueltig_OffeneForderungSperrt(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)
	bearbeiter := legeBearbeiterAn(t, pool)

	frei := legeVerlorenesExemplarAn(t, ctx, repo, "Mathebuch 5", "VL-FREI", bearbeiter)
	gesperrt := legeVerlorenesExemplarAn(t, ctx, repo, "Mathebuch 6", "VL-GEBUEHR", bearbeiter)
	schuelerID := legeSchuelerFuerVerlustAn(t, ctx, pool, "VL-S2")
	ausleiheID := legeZurueckgegebeneAusleiheAn(t, ctx, pool, gesperrt, schuelerID)
	if _, err := pool.Exec(ctx, `
		INSERT INTO schadensfaelle (exemplar_id, ausleihe_id, schueler_id, beschreibung, betrag, ist_bezahlt)
		VALUES ($1, $2, $3, 'Buch verloren', 24.90, false)`, gesperrt, ausleiheID, schuelerID); err != nil {
		t.Fatalf("offene Gebühr: %v", err)
	}
	// Zwei offene Forderungen am selben Exemplar nennen seinen Barcode einmal.
	if _, err := pool.Exec(ctx, `
		INSERT INTO schadensfaelle (exemplar_id, schueler_id, beschreibung, betrag, ist_bezahlt)
		VALUES ($1, $2, 'Zweite Gebühr', 5.00, false)`, gesperrt, schuelerID); err != nil {
		t.Fatalf("zweite Gebühr: %v", err)
	}

	_, err := repo.LoescheVerlusteEndgueltig(ctx, []string{frei, gesperrt}, bearbeiter)
	if err == nil {
		t.Fatal("Stapel mit offener Gebühr durchgelaufen — die Forderung wäre weg")
	}
	// Die Tür macht daraus 409 mit dem Grund im Text; ohne den Fehlerwert würde daraus 500, und
	// der Sanitizer ersetzte die Begründung.
	if !errors.Is(err, ErrVerlustNochGebunden) {
		t.Fatalf("falscher Fehlertyp, wird zur 500 sanitisiert: %v", err)
	}
	// Der Barcode steht in der Meldung; sonst weiß niemand, welches Exemplar den Stapel
	// aufhält.
	if strings.Count(err.Error(), "VL-GEBUEHR") != 1 {
		t.Errorf("Meldung nennt das blockierende Exemplar nicht genau einmal: %v", err)
	}

	// Alles oder nichts: Auch das unbelastete Exemplar bleibt stehen.
	for _, fall := range []struct{ id, name string }{{frei, "VL-FREI"}, {gesperrt, "VL-GEBUEHR"}} {
		var da bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM buecher_exemplare WHERE id = $1)`, fall.id).Scan(&da); err != nil {
			t.Fatal(err)
		}
		if !da {
			t.Errorf("%s wurde trotz abgewiesenem Stapel gelöscht", fall.name)
		}
	}
	var gebuehrDa bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM schadensfaelle WHERE exemplar_id = $1 AND ist_bezahlt = false)`, gesperrt).Scan(&gebuehrDa); err != nil {
		t.Fatal(err)
	}
	if !gebuehrDa {
		t.Error("die offene Forderung wurde gelöscht")
	}
}

func legeSchuelerFuerVerlustAn(t *testing.T, ctx context.Context, pool *pgxpool.Pool, barcode string) string {
	t.Helper()
	id := testdaten.LegeSchuelerMitNamenAn(t, pool, barcode, "Vera", "Lust", "7a", 2030)
	return id
}

// legeZurueckgegebeneAusleiheAn legt eine abgeschlossene Ausleihe an: die Historie, an der ON
// DELETE RESTRICT hängt.
func legeZurueckgegebeneAusleiheAn(t *testing.T, ctx context.Context, pool *pgxpool.Pool, exemplarID, schuelerID string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(ctx, `
		INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
		VALUES ($1, $2, now() - interval '40 days', now() - interval '26 days', now() - interval '20 days')
		RETURNING id`, exemplarID, schuelerID).Scan(&id); err != nil {
		t.Fatalf("Ausleihe: %v", err)
	}
	return id
}

// Das Löschen räumt nur die Ausleihen der gewählten Exemplare ab. Griffe die Bedingung weiter, fiele
// die Ausleihgeschichte des ganzen Bestands.
func TestLoescheVerlusteEndgueltig_LaesstAndereAusleihenStehen(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)
	bearbeiter := legeBearbeiterAn(t, pool)

	exemplarID := legeVerlorenesExemplarAn(t, ctx, repo, "Erdkundebuch 7", "VL-GEWAEHLT", bearbeiter)
	// Erst nach dem Abschluss angelegt, sonst buchte ihn derselbe Lauf mit als Verlust.
	anderes := testdaten.LegeExemplarAn(t, pool, testdaten.LegeTitelAn(t, pool, "Erdkundebuch 8"), "VL-ANDERES", true, "")
	fremde := legeZurueckgegebeneAusleiheAn(t, ctx, pool, anderes, legeSchuelerFuerVerlustAn(t, ctx, pool, "VL-S3"))

	if _, err := repo.LoescheVerlusteEndgueltig(ctx, []string{exemplarID}, bearbeiter); err != nil {
		t.Fatalf("LoescheVerlusteEndgueltig: %v", err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ausleihen WHERE id = $1`, fremde).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Error("die zurückgegebene Ausleihe eines anderen Exemplars ist gelöscht")
	}
}

// Das Buch kommt an der Theke zurück, während im Fehlbestandsbericht „endgültig löschen“ läuft.
// Das Löschen wartet auf die Rückkehr und lässt das Buch danach stehen. Ohne Sperre löschte es
// das gerade zurückgeholte Exemplar mit.
func TestLoescheVerlusteEndgueltig_WartetAufRueckkehr(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	bearbeiter := legeBearbeiterAn(t, pool)
	exemplar := legeVerlorenesExemplarAn(t, ctx, NewInventurAbfragen(pool), "Mathebuch 7", "VL-ZURUECK", bearbeiter)

	rueckkehr := beginne(t, pool)
	defer db.Verwerfe(ctx, rueckkehr)
	if _, err := HoleExemplarZurueck(ctx, rueckkehr, exemplar, bearbeiter, nil); err != nil {
		t.Fatalf("Rückkehr: %v", err)
	}

	var geloescht []string
	fertig := make(chan error, 1)
	go func() {
		tx, err := pool.Begin(ctx)
		if err != nil {
			fertig <- err
			return
		}
		defer db.Verwerfe(ctx, tx)
		if geloescht, err = NewInventurAbfragen(tx).LoescheVerlusteEndgueltig(ctx, []string{exemplar}, bearbeiter); err == nil {
			err = tx.Commit(ctx)
		}
		fertig <- err
	}()
	ueberschneidung(t, pool, rueckkehr, fertig)
	if err := rueckkehr.Commit(ctx); err != nil {
		t.Fatalf("Rückkehr abschließen: %v", err)
	}
	if err := <-fertig; err != nil {
		t.Fatalf("Löschen: %v", err)
	}
	if len(geloescht) != 0 {
		t.Errorf("gelöscht %v, erwartet nichts: Das Buch ist zurück", geloescht)
	}
	var ausleihbar bool
	if err := pool.QueryRow(ctx, `SELECT ist_ausleihbar FROM buecher_exemplare WHERE id = $1`,
		exemplar).Scan(&ausleihbar); err != nil {
		t.Fatalf("das zurückgeholte Exemplar ist weg: %v", err)
	}
	if !ausleihbar {
		t.Error("das zurückgeholte Exemplar ist nicht ausleihbar")
	}
}
