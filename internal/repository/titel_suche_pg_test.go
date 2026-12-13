package repository

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// legeSuchTitelAn legt einen Buchtitel mit Titel, Autor, ISBN und Signatur an.
func legeSuchTitelAn(t *testing.T, pool *pgxpool.Pool, titel, autor, isbn, signatur string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO buecher_titel (titel, autor, isbn, signatur)
		 VALUES ($1, $2, $3, $4) RETURNING id`, titel, autor, isbn, signatur).Scan(&id); err != nil {
		t.Fatalf("Titel %q anlegen: %v", titel, err)
	}
	// Mit Exemplar: Keine Suchtür zeigt einen Titel ohne Exemplar;
	// hier geht es um die Suchgüte, nicht um den Bestand.
	if _, err := pool.Exec(context.Background(),
		`INSERT INTO buecher_exemplare (titel_id, barcode_id) VALUES ($1, 'B-SUCHE-' || $2)`, id, id); err != nil {
		t.Fatalf("Exemplar zu %q anlegen: %v", titel, err)
	}
	return id
}

func titelDerTreffer(treffer []Titel) []string {
	namen := make([]string, 0, len(treffer))
	for _, b := range treffer {
		namen = append(namen, b.Titel)
	}
	return namen
}

// TestFindeTitelUnscharf_TokenUndDiakritika deckt für die Titelsuche dieselben Fälle
// ab wie die Namenssuche: Die Eingabe wird tokenweise geprüft, sodass Autor und
// Titel gemischt getippt werden können, und Diakritika stehen nicht im Weg.
func TestFindeTitelUnscharf_TokenUndDiakritika(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()

	legeSuchTitelAn(t, pool, "Der Vorleser", "Bernhard Schlink", "978-3-257-06065-3", "SIG-A1")
	legeSuchTitelAn(t, pool, "Harry Potter und der Stein der Weisen", "J. K. Rowling", "978-3-551-55741-1", "SIG-B2")
	legeSuchTitelAn(t, pool, "Öl auf Leinwand", "José Saramago", "978-3-499-22222-2", "SIG-C3")
	legeSuchTitelAn(t, pool, "Buddenbrooks in der Straße", "Thomas Mann", "978-3-596-29431-2", "SIG-D4")
	// Autor bereits in Ersatzschreibung erfasst — die Suche mit Umlaut muss ihn finden.
	legeSuchTitelAn(t, pool, "Die Blechtrommel", "Guenter Grass", "978-3-423-11821-5", "SIG-E5")

	repo := NewKatalogAbfragen(pool)

	faelle := []struct {
		name    string
		eingabe string
		erwarte string
	}{
		{"Titelwort", "Vorleser", "Der Vorleser"},
		{"Autor allein", "Schlink", "Der Vorleser"},
		{"Autor und Titel gemischt", "rowling stein", "Harry Potter und der Stein der Weisen"},
		{"Titel vor Autor", "stein rowling", "Harry Potter und der Stein der Weisen"},
		{"Akzent weggelassen", "Jose Saramago", "Öl auf Leinwand"},
		{"Umlaut weggelassen", "Ol Leinwand", "Öl auf Leinwand"},
		{"ss statt ß im Titel", "Buddenbrooks Strasse", "Buddenbrooks in der Straße"},
		{"ß getippt", "Buddenbrooks Straße", "Buddenbrooks in der Straße"},
		{"ue statt ü im Autor", "Guenter Grass", "Die Blechtrommel"},
		{"Umlaut getippt, Ersatzschreibung gespeichert", "Günter Grass", "Die Blechtrommel"},
		{"ISBN mit Bindestrichen", "978-3-257-06065-3", "Der Vorleser"},
		{"ISBN ohne Bindestriche", "9783257060653", "Der Vorleser"},
		{"Signatur", "SIG-B2", "Harry Potter und der Stein der Weisen"},
	}

	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			treffer, _, err := repo.FindeTitelUnscharf(ctx, f.eingabe, 10)
			if err != nil {
				t.Fatalf("Suche %q: %v", f.eingabe, err)
			}
			titel := titelDerTreffer(treffer)
			if !enthaelt(titel, f.erwarte) {
				t.Errorf("Suche %q fand %q nicht — geliefert: %v", f.eingabe, f.erwarte, titel)
			}
		})
	}
}

// TestFindeTitelUnscharf_GesamtzahlTrotzLimit: wie bei der Schülersuche muss die
// Trefferzahl die volle Menge nennen, nicht die Länge der gekürzten Liste.
func TestFindeTitelUnscharf_GesamtzahlTrotzLimit(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()

	for _, n := range []string{"A", "B", "C", "D"} {
		legeSuchTitelAn(t, pool, "Faust Band "+n, "Goethe", "978-0-00-00000"+n, "SIG-F"+n)
	}

	repo := NewKatalogAbfragen(pool)

	treffer, gesamt, err := repo.FindeTitelUnscharf(ctx, "Faust", 2)
	if err != nil {
		t.Fatalf("Suche: %v", err)
	}
	if len(treffer) != 2 {
		t.Errorf("Limit 2 nicht eingehalten: %d Treffer", len(treffer))
	}
	if gesamt != 4 {
		t.Errorf("Gesamtzahl sollte 4 sein, war %d", gesamt)
	}
}

// Ein eingefügter Text von zehntausend Wörtern wird keine Abfrage mit zehntausend Bedingungen,
// und ein Titel, der länger ist als die Obergrenze, findet sich über seinen vollen Text.
func TestFindeTitelUnscharf_SehrLangerText(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)

	woerter := make([]string, 0, 10_000)
	for i := range cap(woerter) {
		woerter = append(woerter, fmt.Sprintf("w%d", i))
	}
	if _, args := sqlTitelTrifft("b", strings.Join(woerter, " "), 1); len(args) > 2*titelSuchwoerterMax {
		t.Errorf("%d Parameter für zehntausend Wörter, erwartet höchstens zwei je Wort bis %d", len(args), titelSuchwoerterMax)
	}

	langerTitel := strings.Join(woerter[:titelSuchwoerterMax+10], " ")
	legeSuchTitelAn(t, pool, langerTitel, "Bernhard Schlink", "978-3-257-06065-3", "SIG-A1")
	legeSuchTitelAn(t, pool, "w1 w2", "Thomas Mann", "978-3-596-29431-2", "SIG-D4")

	treffer, gesamt, err := NewKatalogAbfragen(pool).FindeTitelUnscharf(context.Background(), langerTitel, 10)
	if err != nil {
		t.Fatalf("Suche: %v", err)
	}
	if gesamt != 1 || len(treffer) != 1 || treffer[0].Titel != langerTitel {
		t.Errorf("%d Treffer %v, erwartet nur den langen Titel", gesamt, titelDerTreffer(treffer))
	}
}

// TestFindeTitelUnscharf_LeereEingabe: ohne Token kein Rundumschlag über den Katalog.
func TestFindeTitelUnscharf_LeereEingabe(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()

	legeSuchTitelAn(t, pool, "Der Vorleser", "Bernhard Schlink", "978-3-257-06065-3", "SIG-A1")

	repo := NewKatalogAbfragen(pool)

	for _, eingabe := range []string{"", "   "} {
		treffer, gesamt, err := repo.FindeTitelUnscharf(ctx, eingabe, 10)
		if err != nil {
			t.Fatalf("Suche %q: %v", eingabe, err)
		}
		if len(treffer) != 0 || gesamt != 0 {
			t.Errorf("leere Eingabe %q lieferte %d Treffer (gesamt %d)", eingabe, len(treffer), gesamt)
		}
	}
}
