package altsoftware

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/repository"
	"bibliothek/internal/uebernahme"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
)

// laufAltbestand ist ein Export mit allem, was ein Lauf überträgt: zwei Bücher, ein Schüler, eine
// Lehrkraft und je eine Ausleihe.
func laufAltbestand() *Altbestand {
	ab := bestand(titel("1", "Ein Buch", ""), titel("2", "Noch eins", ""))
	ab.Leser = []Leser{leser("S1", "201", "07H1", ArtSchueler), leser("L1", "202", "", ArtLehrkraft)}
	ab.Ausleihen = []Ausleihe{ausleihe("A1", "E1", "S1", 0), ausleihe("A2", "E2", "L1", 1)}
	ab.Verliehen = verlieheneExemplare(ab.Ausleihen)
	return ab
}

func testLauf(t *testing.T) Lauf {
	t.Helper()
	opt := OptionenVorgabe(time.Date(2026, 8, 4, 12, 0, 0, 0, time.UTC))
	opt.BatchGroesse = 3
	return Lauf{
		Protokoll: uebernahme.NewProtokollIn(&bytes.Buffer{}, "altsoftware_id"),
		Optionen:  opt,
		Teile:     Teile{Bestand: true, Personen: true, Ausleihen: true},
	}
}

// zaehleAlles zählt, was ein Lauf schreibt: Titel, Exemplare, Leser, Konten, Ausleihen.
func zaehleAlles(t *testing.T, pool *pgxpool.Pool) [5]int {
	t.Helper()
	var n [5]int
	for i, tabelle := range []string{"buecher_titel", "buecher_exemplare", "leser", "benutzer", "ausleihen"} {
		n[i] = zaehle(t, pool, `SELECT count(*) FROM `+tabelle)
	}
	return n
}

// Der Probelauf durchläuft jeden Schritt und hinterlässt nichts; der echte Lauf danach meldet
// dieselben Zahlen und schreibt sie. Schriebe der Probelauf, stünde der Bestand danach doppelt da.
func TestProbelaufSchreibtNichts(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	ctx := context.Background()

	probe := testLauf(t)
	probe.Probelauf = true
	probeBericht, err := probe.FuehreAus(ctx, pool, laufAltbestand())
	if err != nil || probeBericht.Abbruch != nil {
		t.Fatalf("Probelauf: %v, Abbruch %v", err, probeBericht.Abbruch)
	}
	if n := zaehleAlles(t, pool); n != ([5]int{}) {
		t.Errorf("nach dem Probelauf stehen %v Zeilen in der Datenbank, erwartet keine", n)
	}

	bericht, err := testLauf(t).FuehreAus(ctx, pool, laufAltbestand())
	if err != nil || !bericht.IstVollstaendig() {
		t.Fatalf("Lauf: %v, vollständig %v, Abbruch %v", err, bericht.IstVollstaendig(), bericht.Abbruch)
	}
	if n := zaehleAlles(t, pool); n != ([5]int{2, 2, 2, 1, 2}) {
		t.Errorf("nach dem Lauf stehen %v Zeilen in der Datenbank, erwartet 2, 2, 2, 1, 2", n)
	}
	// Die Kennungen unterscheiden sich, die Zahlen nicht.
	for _, b := range []*Bericht{&probeBericht, &bericht} {
		b.Bestand.TitelIDs, b.Bestand.ExemplarIDs, b.Personen.Zielleser = nil, nil, nil
	}
	if diff := cmp.Diff(bericht, probeBericht); diff != "" {
		t.Errorf("der Probelauf meldet andere Zahlen als der Lauf (-erwartet +ist):\n%s", diff)
	}
}

// Bricht der Lauf bei den Ausleihen ab, ist auch der Bestand nicht geschrieben. Ein halber Bestand
// ließe sich nicht noch einmal übernehmen, und die Bücher stünden ohne ihre Ausleihen als
// verfügbar im Regal.
func TestLaufKommtGanzOderGarNicht(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `
		CREATE FUNCTION test_lauf_bricht_ab() RETURNS trigger LANGUAGE plpgsql AS $$
		BEGIN RAISE EXCEPTION 'abbruch im test' USING ERRCODE = '57014'; END $$;
		CREATE TRIGGER test_lauf_bricht_ab BEFORE INSERT ON ausleihen
		FOR EACH ROW EXECUTE FUNCTION test_lauf_bricht_ab();`); err != nil {
		t.Fatalf("Abbruch vorbereiten: %v", err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `DROP TRIGGER test_lauf_bricht_ab ON ausleihen;
			DROP FUNCTION test_lauf_bricht_ab();`); err != nil {
			t.Errorf("aufräumen: %v", err)
		}
	})

	bericht, err := testLauf(t).FuehreAus(ctx, pool, laufAltbestand())
	if err != nil {
		t.Fatalf("FuehreAus: %v", err)
	}
	if bericht.Abbruch == nil || bericht.IstVollstaendig() {
		t.Fatalf("der Lauf meldet Abbruch %v, vollständig %v, erwartet einen Abbruch", bericht.Abbruch, bericht.IstVollstaendig())
	}
	if n := zaehleAlles(t, pool); n != ([5]int{}) {
		t.Errorf("nach dem Abbruch stehen %v Zeilen in der Datenbank, erwartet keine", n)
	}
}

// Zwei Läufe zugleich sähen beide eine leere Datenbank; der zweite hält an.
func TestZweiterLaufZugleichHaeltAn(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	ctx := context.Background()

	erster, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Transaktion: %v", err)
	}
	defer db.Verwerfe(ctx, erster)
	if err := sperreUebernahme(ctx, erster); err != nil {
		t.Fatalf("sperreUebernahme: %v", err)
	}
	if _, err := testLauf(t).FuehreAus(ctx, pool, laufAltbestand()); !errors.Is(err, ErrUebernahmeLaeuft) {
		t.Errorf("FuehreAus während eines anderen Laufs = %v, erwartet ErrUebernahmeLaeuft", err)
	}
	if n := zaehleAlles(t, pool); n != ([5]int{}) {
		t.Errorf("der zweite Lauf hat %v Zeilen geschrieben, erwartet keine", n)
	}
}

// Hält die Prüfung den Lauf an, hat er nichts geschrieben.
func TestPruefungHaeltDenLaufAn(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	ctx := context.Background()

	lauf := testLauf(t)
	angehalten := errors.New("nicht in diese datenbank")
	lauf.Pruefe = func(context.Context, repository.Datenbank) error { return angehalten }
	if _, err := lauf.FuehreAus(ctx, pool, laufAltbestand()); !errors.Is(err, angehalten) {
		t.Errorf("FuehreAus = %v, erwartet den Fehler der Prüfung", err)
	}
	if n := zaehleAlles(t, pool); n != ([5]int{}) {
		t.Errorf("der angehaltene Lauf hat %v Zeilen geschrieben, erwartet keine", n)
	}
}

// Während des Laufs sucht die Datenbank jede Zeile über einen Index, auch wenn sie die Tabellen nach dem
// Probelauf für leer hält. Danach plant die Verbindung wieder wie vorher.
func TestLaufPlantUeberIndexe(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	ctx := context.Background()
	var waehrend, danach string
	lauf := testLauf(t)
	lauf.Pruefe = func(ctx context.Context, q repository.Datenbank) error {
		return q.QueryRow(ctx, `SHOW enable_seqscan`).Scan(&waehrend)
	}
	if bericht, err := lauf.FuehreAus(ctx, pool, laufAltbestand()); err != nil || !bericht.IstVollstaendig() {
		t.Fatalf("Lauf: %v, vollständig %v", err, bericht.IstVollstaendig())
	}
	if err := pool.QueryRow(ctx, `SHOW enable_seqscan`).Scan(&danach); err != nil {
		t.Fatal(err)
	}
	if waehrend != "off" || danach != "on" {
		t.Errorf("enable_seqscan während des Laufs %s, danach %s; erwartet off, on", waehrend, danach)
	}
}
