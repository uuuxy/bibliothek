package leser

import (
	"context"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/lusd"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// legeGesperrtenAbgaengerAn legt einen als Abgänger gesperrten, nicht soft-gelöschten Schüler
// mit lusd_id an und liefert dessen ID.
func legeGesperrtenAbgaengerAn(t *testing.T, pool *pgxpool.Pool, barcode, lusdID string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(), `
		INSERT INTO schueler
			(barcode_id, vorname, nachname, klasse, abgaenger_jahr, lusd_id,
			 ist_abgaenger, ist_gesperrt, block_reason)
		VALUES ($1, 'Max', 'Muster', 'ABG', 2025, $2,
			 true, true, 'Automatisierte Ehemaligen-Sperre wegen offener Vorgänge')
		RETURNING id`, barcode, lusdID).Scan(&id); err != nil {
		t.Fatalf("Abgänger anlegen: %v", err)
	}
	return id
}

// TestLUSDImport_ReturningBlockedAbgaenger fährt die echte Import-Pipeline
// (berechneLUSDAenderungen → lusd.WendeAenderungenAn) mit einem zurückkehrenden, als Abgänger
// gesperrten Schüler. Ein Unit-Test, der nur die Aktualisierung des Bestandsschülers prüft,
// sieht nicht, ob dieser Weg erreichbar ist: Ließe das Laden des Bestands
// (repository.LadeLUSDBestand) Abgänger weg, käme der Rückkehrer als Neuzugang an den
// partiellen Unique-Index (lusd_id), und der gesamte Import scheiterte. Dieser Test sichert
// die Weiterleitung von vorn bis hinten ab.
func TestLUSDImport_ReturningBlockedAbgaenger(t *testing.T) {
	pool := pgtest.Pool(t)

	t.Run("beglichener Rückkehrer wird reaktiviert und entsperrt", func(t *testing.T) {
		testdaten.LeereBestandsdaten(t, pool)
		ctx := context.Background()
		id := legeGesperrtenAbgaengerAn(t, pool, "OLD-1", "L-RETURN")

		s := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
		if _, err := s.berechneLUSDAenderungen(ctx, []lusd.Zeile{
			{LUSDID: "L-RETURN", Vorname: "Max", Nachname: "Muster", Klasse: "E1"},
		}, true, true); err != nil {
			t.Fatalf("Import eines Rückkehrers darf nicht fehlschlagen: %v", err)
		}

		// Genau eine aktive Zeile für die lusd_id (kein Duplikat, kein Crash).
		var count int
		if err := pool.QueryRow(ctx,
			`SELECT count(*) FROM schueler WHERE lusd_id = 'L-RETURN' AND deleted_at IS NULL`).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Errorf("count = %d, erwartet genau 1 aktive Zeile für L-RETURN", count)
		}

		gesperrt, abgaenger, reason, _ := testdaten.LadeSchuelerStatus(t, pool, id)
		if gesperrt {
			t.Error("beglichener Rückkehrer bleibt gesperrt (Ghost-Block) — Pipeline reaktiviert nicht")
		}
		if abgaenger {
			t.Error("ist_abgaenger wurde beim Rückkehrer nicht zurückgesetzt")
		}
		if reason != nil {
			t.Errorf("block_reason wurde nicht geräumt: %q", *reason)
		}
		var klasse string
		if err := pool.QueryRow(ctx, `SELECT klasse FROM schueler WHERE id = $1`, id).Scan(&klasse); err != nil {
			t.Fatal(err)
		}
		if klasse != "E1" {
			t.Errorf("Klasse aus dem Export nicht übernommen: %q", klasse)
		}
	})

	// Mit offenen Büchern fällt die automatische Sperre ebenso: Wer wieder im Export steht, ist an
	// der Schule, und für seine Bücher gelten dieselben Fristen wie für alle.
	t.Run("Rückkehrer mit offener Ausleihe ist frei und behält sie", func(t *testing.T) {
		testdaten.LeereBestandsdaten(t, pool)
		ctx := context.Background()
		id := legeGesperrtenAbgaengerAn(t, pool, "OLD-2", "L-DEBT")
		testdaten.LegeOffeneAusleiheAn(t, pool, id, "DEBT")

		s := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
		if _, err := s.berechneLUSDAenderungen(ctx, []lusd.Zeile{
			{LUSDID: "L-DEBT", Vorname: "Max", Nachname: "Muster", Klasse: "E1"},
		}, true, true); err != nil {
			t.Fatalf("Import darf nicht fehlschlagen: %v", err)
		}

		gesperrt, abgaenger, reason, _ := testdaten.LadeSchuelerStatus(t, pool, id)
		if gesperrt || abgaenger || reason != nil {
			t.Errorf("Rückkehrer: gesperrt=%v abgaenger=%v Grund=%v, erwartet aktiv und frei", gesperrt, abgaenger, reason)
		}
		var offen int
		if err := pool.QueryRow(ctx,
			`SELECT count(*) FROM ausleihen WHERE schueler_id = $1 AND rueckgabe_am IS NULL`, id).Scan(&offen); err != nil {
			t.Fatal(err)
		}
		if offen != 1 {
			t.Errorf("offene Ausleihen = %d, erwartet weiterhin 1", offen)
		}
	})
}
