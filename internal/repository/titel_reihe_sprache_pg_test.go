package repository

import (
	"context"
	"slices"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// reiheUndSprache liest beide Felder, wie sie in der Tabelle stehen; NULL wird leer.
func reiheUndSprache(t *testing.T, pool *pgxpool.Pool, titelID string) (string, string) {
	t.Helper()
	var reihe, sprache string
	if err := pool.QueryRow(context.Background(),
		`SELECT COALESCE(reihe, ''), COALESCE(sprache, '') FROM buecher_titel WHERE id = $1`, titelID).Scan(&reihe, &sprache); err != nil {
		t.Fatalf("Titel lesen: %v", err)
	}
	return reihe, sprache
}

// Die Titelmaske bekommt beide Felder, wie die Datenbank sie ordnet. Die Liste bleibt schlank: Sie trägt
// sie nur in den Suchwörtern, dort ohne Deutsch. Der Einzelabruf nennt dieselben Suchwörter, denn nach dem
// Speichern wird seine Antwort die Zeile der Liste, und ohne sie fände die Suche den Titel nicht.
func TestReiheUndSprache_AnlegenUndLesen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	abfragen := NewTitelAbfragen(pool)

	id, err := abfragen.LegeTitelAn(ctx, KatalogTitel{Titel: "Reihen-Probe", Medientyp: "Buch", Reihe: " EinFach  Deutsch ", Sprache: "deutsch/türkisch"})
	if err != nil {
		t.Fatalf("LegeTitelAn: %v", err)
	}
	testdaten.LegeExemplarAn(t, pool, id, "REIHE-0", true, "") // Die Liste zeigt nur Titel mit einem Exemplar.
	einzeln, err := abfragen.LadeTitelNachIDs(ctx, []string{id})
	if err != nil || len(einzeln) != 1 {
		t.Fatalf("LadeTitelNachIDs: %d Titel, %v", len(einzeln), err)
	}
	if got := einzeln[0]; got.Reihe != "EinFach Deutsch" || got.Sprache != "Deutsch, Türkisch" {
		t.Errorf("einzeln: Reihe %q, Sprache %q", got.Reihe, got.Sprache)
	}
	suchwoerter := []string{"EinFach Deutsch", "Türkisch"}
	if got := einzeln[0].Suchwoerter; !slices.Equal(got, suchwoerter) {
		t.Errorf("einzeln: Suchwörter %q, erwartet %q", got, suchwoerter)
	}
	liste, err := abfragen.LadeTitelListe(ctx, "", "", false)
	if err != nil || len(liste) != 1 {
		t.Fatalf("LadeTitelListe: %d Titel, %v", len(liste), err)
	}
	if got := liste[0]; got.Reihe != "" || got.Sprache != "" || !slices.Equal(got.Suchwoerter, suchwoerter) {
		t.Errorf("Liste: Reihe %q, Sprache %q, Suchwörter %q", got.Reihe, got.Sprache, got.Suchwoerter)
	}
}

// Bestellen über die ISBN legt den Titel mit beiden Feldern an. Gibt es ihn schon, füllt es nur, was leer ist.
func TestReiheUndSprache_AusDenMetadatenZurISBN(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	lege := func(isbn, reihe, sprache string) string {
		t.Helper()
		titel, err := LegeTitelAusMetadatenAn(ctx, pool, TitelMetadaten{Titel: "ISBN-Probe", ISBN: isbn, Reihe: reihe, Sprache: sprache})
		if err != nil {
			t.Fatalf("LegeTitelAusMetadatenAn: %v", err)
		}
		return titel.TitelID
	}

	id := lege("9783551555551", "Musterreihe", "")
	if reihe, sprache := reiheUndSprache(t, pool, id); reihe != "Musterreihe" || sprache != "" {
		t.Errorf("neu: Reihe %q, Sprache %q", reihe, sprache)
	}
	if noch := lege("9783551555551", "Andere Reihe", "Englisch"); noch != id {
		t.Fatalf("dieselbe ISBN legt einen zweiten Titel an: %s und %s", id, noch)
	}
	if reihe, sprache := reiheUndSprache(t, pool, id); reihe != "Musterreihe" || sprache != "Englisch" {
		t.Errorf("schon da: Reihe %q, Sprache %q; erwartet die erfasste Reihe und die neue Sprache", reihe, sprache)
	}
}

// Beim Zusammenführen kommt mit, was am Ziel fehlt; was es trägt, bleibt.
func TestFuehreTitelZusammen_ReiheUndSprache(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	p := legeZusammenfuehrenProbeAn(t, pool)
	if _, err := pool.Exec(ctx, `UPDATE buecher_titel SET sprache = 'Deutsch' WHERE id = $1`, p.gross); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE buecher_titel SET reihe = 'Natur und Technik', sprache = 'Englisch' WHERE id = $1`, p.klein); err != nil {
		t.Fatal(err)
	}
	if _, err := FuehreTitelZusammen(ctx, pool, TitelZusammenfuehrenAuftrag{ZielID: p.gross, QuelleID: p.klein, BearbeiterID: p.bearbeiter}); err != nil {
		t.Fatalf("FuehreTitelZusammen: %v", err)
	}
	if reihe, sprache := reiheUndSprache(t, pool, p.gross); reihe != "Natur und Technik" || sprache != "Deutsch" {
		t.Errorf("Reihe %q, Sprache %q; erwartet die Reihe der Quelle und die eigene Sprache", reihe, sprache)
	}
}

// Der offene Katalog und „Mein Portal“ nennen die Sprache nur, wenn das Buch nicht rein deutsch ist.
func TestFindeImKatalog_ReiheUndSprache(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	for i, titel := range []struct{ name, reihe, sprache string }{
		{"Reihen-Probe A", "EinFach Deutsch", "Deutsch"},
		{"Reihen-Probe B", "", "Deutsch, Türkisch"},
		{"Reihen-Probe C", "", ""},
	} {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO buecher_titel (titel, reihe, sprache) VALUES ($1, $2, $3) RETURNING id::text`,
			titel.name, titel.reihe, titel.sprache).Scan(&id); err != nil {
			t.Fatal(err)
		}
		testdaten.LegeExemplarAn(t, pool, id, "REIHE-"+string(rune('1'+i)), true, "")
	}
	treffer, _, err := FindeImKatalog(ctx, pool, KatalogSuche{Sichtbar: OeffentlichSichtbar("bt"), Suchtext: "Reihen-Probe", Grenze: 10})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, b := range treffer {
		got = append(got, b.Titel+"|"+b.Reihe+"|"+b.Sprache)
	}
	want := []string{"Reihen-Probe A|EinFach Deutsch|", "Reihen-Probe B||Deutsch, Türkisch", "Reihen-Probe C||"}
	if !slices.Equal(got, want) {
		t.Errorf("im Katalog %q, erwartet %q", got, want)
	}
}
