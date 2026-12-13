package repository

import (
	"context"
	"testing"

	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Mit einem Konto fallen die Klassen, deren Leitung seine Adresse ist, über beide Türen: Benutzer
// & Rechte und das Löschen der Leserzeile eines Kollegen. Sonst ginge die Mahnliste der Klasse
// weiter an die Adresse einer gelöschten Person. Die Klasse einer anderen Adresse bleibt.
func TestEntferneKonto_NimmtDieKlassenleitungenMit(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	bearbeiter := legeBearbeiterAn(t, pool)

	testdaten.SetzeKlassenleitung(t, pool, "05B", "bleibt.kl@schule.example")

	t.Run("Benutzer & Rechte", func(t *testing.T) {
		konto, _ := legeZugangsanfrageAn(t, pool, "konto.kl@schule.example")
		testdaten.SetzeKlassenleitung(t, pool, "05A", "Konto.KL@schule.example")
		if _, err := NewKontoAbfragen(pool).LoescheKonto(ctx, konto, bearbeiter); err != nil {
			t.Fatalf("Konto löschen: %v", err)
		}
		pruefeKlassenleitungen(t, pool, "05A", "05B")
	})

	t.Run("Leserzeile eines Kollegen", func(t *testing.T) {
		_, leser := legeZugangsanfrageAn(t, pool, "leser.kl@schule.example")
		testdaten.SetzeKlassenleitung(t, pool, "06A", "leser.kl@schule.example")
		if err := NewLeserAbfragen(pool).LegeLeserInPapierkorb(ctx, leser, bearbeiter, "Test", nil); err != nil {
			t.Fatalf("Leserzeile löschen: %v", err)
		}
		pruefeKlassenleitungen(t, pool, "06A", "05B")
	})
}

// Bekommt ein Konto eine andere Adresse, ziehen die Klassen mit, deren Leitung die bisherige ist, in
// jeder Schreibweise. Sonst ginge die Mahnliste weiter an die alte Adresse, und mit dem Konto fiele
// die Zuordnung später nicht mehr. Ohne neue Adresse und bei einer anderen Adresse bleibt sie.
func TestAendere_NimmtDieKlassenleitungenMit(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	konto, _ := legeZugangsanfrageAn(t, pool, "frueher.kl@schule.example")
	testdaten.SetzeKlassenleitung(t, pool, "05A", "Frueher.KL@schule.example")
	testdaten.SetzeKlassenleitung(t, pool, "05B", "bleibt.kl@schule.example")
	adresse := func(klasse string) string {
		t.Helper()
		adressen, err := LadeKlassenleitungsAdressen(ctx, pool)
		if err != nil {
			t.Fatalf("Klassenleitungen lesen: %v", err)
		}
		return adressen[KlassenSchluessel(klasse)]
	}

	name, neu := "Anders", "spaeter.kl@schule.example"
	if _, err := NewKontoAbfragen(pool).Aendere(ctx, KontoAenderung{ID: konto, Vorname: &name}); err != nil {
		t.Fatalf("Namen ändern: %v", err)
	}
	if got := adresse("05A"); got != "Frueher.KL@schule.example" {
		t.Errorf("nach einem neuen Namen: Klassenleitung der 05A = %q, erwartet unverändert", got)
	}
	if _, err := NewKontoAbfragen(pool).Aendere(ctx, KontoAenderung{ID: konto, Email: &neu}); err != nil {
		t.Fatalf("Adresse ändern: %v", err)
	}
	if got := adresse("05A"); got != neu {
		t.Errorf("nach einer neuen Adresse: Klassenleitung der 05A = %q, erwartet %q", got, neu)
	}
	if got := adresse("05B"); got != "bleibt.kl@schule.example" {
		t.Errorf("Klassenleitung der 05B = %q, erwartet unverändert", got)
	}
}

func pruefeKlassenleitungen(t *testing.T, pool *pgxpool.Pool, weg, bleibt string) {
	t.Helper()
	var wegDa, bleibtDa bool
	if err := pool.QueryRow(context.Background(), `
		SELECT EXISTS (SELECT 1 FROM klassen_lehrer_mapping WHERE klasse = $1),
		       EXISTS (SELECT 1 FROM klassen_lehrer_mapping WHERE klasse = $2)`, weg, bleibt).Scan(&wegDa, &bleibtDa); err != nil {
		t.Fatalf("Klassenleitungen lesen: %v", err)
	}
	if wegDa {
		t.Errorf("die Klasse %s nennt noch die Adresse des gelöschten Kontos als Klassenleitung", weg)
	}
	if !bleibtDa {
		t.Errorf("die Klasse %s einer anderen Adresse hat ihre Klassenleitung verloren", bleibt)
	}
}
