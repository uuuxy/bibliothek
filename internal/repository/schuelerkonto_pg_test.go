package repository

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5"
)

// Was ein Schüler im Schülerkonto vormerkt, unterliegt den Regeln der Theke und dreien dazu:
// höchstens so viele, wie der Rufer nennt, nur Titel des öffentlichen Katalogs und keiner, dessen
// Exemplare alle gesperrt sind.
func TestLegeEigeneAn_GrenzeUndKatalog(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewVormerkungsAbfragen(pool)
	mia := legeSchuelerAn(t, pool, "SK-1", "Mia", "7a")
	tom := legeSchuelerAn(t, pool, "SK-1B", "Tom", "7b")
	exemplare := legeSignaturMitExemplarenAn(t, pool, "Eigene", 5)
	var titel []string
	for _, ex := range exemplare {
		titel = append(titel, titelIDVonExemplar(t, pool, ex))
	}
	verliehen, zweites, imRegal, lernmittel, gesperrt := titel[0], titel[1], titel[2], titel[3], titel[4]
	for _, ex := range []string{exemplare[0], exemplare[1], exemplare[3]} {
		testdaten.LegeAusleiheVorZweiTagenAn(t, pool, ex, tom)
	}
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET ist_ausleihbar = false WHERE id = $1`, exemplare[4]); err != nil {
		t.Fatalf("Exemplar sperren: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE buecher_titel SET ist_lernmittel = true WHERE id = $1`, lernmittel); err != nil {
		t.Fatalf("Titel zum Lernmittel machen: %v", err)
	}

	merke := func(titelID string, want error) string {
		t.Helper()
		id, err := repo.LegeEigeneAn(ctx, titelID, mia, 2)
		if !errors.Is(err, want) {
			t.Fatalf("LegeEigeneAn(…) = %v, erwartet %v", err, want)
		}
		return id
	}
	merke(lernmittel, ErrTitelNichtGefunden)
	merke("00000000-0000-4000-8000-000000000001", ErrTitelNichtGefunden)
	merke(gesperrt, ErrTitelNichtAusleihbar)
	erste := merke(imRegal, nil)
	merke(imRegal, ErrVormerkungBereitsVorhanden)
	merke(verliehen, nil)
	merke(zweites, ErrZuVieleVormerkungen)
	if _, err := repo.LoescheEigene(ctx, erste, mia); err != nil {
		t.Fatalf("LoescheEigene: %v", err)
	}
	merke(zweites, nil)
}

// Tippt ein Schüler an zwei Geräten zugleich, zählt die zweite Vormerkung die erste mit.
func TestLegeEigeneAn_ZweiZugleichBleibenUnterDerGrenze(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	mia := legeSchuelerAn(t, pool, "SK-2", "Mia", "7a")
	tom := legeSchuelerAn(t, pool, "SK-2B", "Tom", "7b")
	exemplare := legeSignaturMitExemplarenAn(t, pool, "Zwei", 2)
	for _, ex := range exemplare {
		testdaten.LegeAusleiheVorZweiTagenAn(t, pool, ex, tom)
	}

	erste := beginne(t, pool)
	defer db.Verwerfe(ctx, erste)
	if err := SperreLeserzeilen(ctx, erste, []string{mia}); err != nil {
		t.Fatalf("Leser sperren: %v", err)
	}
	if _, err := schreibeVormerkung(ctx, erste, titelIDVonExemplar(t, pool, exemplare[0]), "", mia, time.Now()); err != nil {
		t.Fatalf("erste Vormerkung: %v", err)
	}
	fertig := make(chan error, 1)
	zweiterTitel := titelIDVonExemplar(t, pool, exemplare[1])
	go func() {
		_, err := NewVormerkungsAbfragen(pool).LegeEigeneAn(ctx, zweiterTitel, mia, 1)
		fertig <- err
	}()
	ueberschneidung(t, pool, erste, fertig)
	if err := erste.Commit(ctx); err != nil {
		t.Fatalf("erste Vormerkung festschreiben: %v", err)
	}
	if err := <-fertig; !errors.Is(err, ErrZuVieleVormerkungen) {
		t.Errorf("LegeEigeneAn(…) = %v, erwartet ErrZuVieleVormerkungen", err)
	}
}

// Ein Schüler löscht nur die eigene Vormerkung; von einer fremden erfährt er nicht, dass es sie
// gibt. Gibt er ein Buch aus dem Abholfach frei, rückt der Nächste nach wie beim Löschen an der
// Theke.
func TestLoescheEigene_NurDieEigene(t *testing.T) {
	f := legeAbholfachFallAn(t, "7a", "7b")
	repo := NewVormerkungsAbfragen(f.pool)
	vonMia := f.vormerkungVonMia(t)

	if _, err := repo.LoescheEigene(t.Context(), vonMia, f.tom); !errors.Is(err, ErrVormerkungNichtGefunden) {
		t.Errorf("LoescheEigene(fremde) = %v, erwartet ErrVormerkungNichtGefunden", err)
	}
	f.pruefe(t, "abholbereit+f", "wartend", "wartend")

	if _, err := repo.LoescheEigene(t.Context(), vonMia, f.mia); err != nil {
		t.Fatalf("LoescheEigene(eigene): %v", err)
	}
	f.pruefe(t, "keine", "abholbereit+f", "wartend")
}

// Gesucht wird der Nachname wie in der Suche, unter Schülern, die an der Schule sind.
func TestAktiveSchueler(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	lege := func(barcode, vorname, nachname, setze string) string {
		t.Helper()
		id := testdaten.LegeSchuelerMitNamenAn(t, pool, barcode, vorname, nachname, "07A", 2031)
		if setze != "" {
			if _, err := pool.Exec(ctx, `UPDATE leser SET `+setze+` WHERE id = $1`, id); err != nil {
				t.Fatalf("%s: %v", vorname, err)
			}
		}
		return id
	}
	mia := lege("AK-1", "Mia", "Al-Sayed", "")
	ben := lege("AK-2", "Ben", "Al Sayed", "")
	lege("AK-3", "Tom", "Sayed", "")
	ehemalig := lege("AK-4", "Eva", "Al-Sayed", `ist_abgaenger = true, ist_gesperrt = true, block_reason = 'Abgang'`)
	lege("AK-5", "Pia", "Al-Sayed", `deleted_at = now(), ist_gesperrt = true, block_reason = 'Systematisch gelöscht'`)
	lege("AK-6", "Ada", "Al-Sayed", `anonymized_at = now(), ist_abgaenger = true`)
	testdaten.LegeLeserAn(t, pool, "AK-7", "Kim", "Al-Sayed", "lehrkraft")

	gefunden, err := FindeAktiveSchueler(ctx, pool, "al sayed")
	if err != nil {
		t.Fatalf("FindeAktiveSchueler: %v", err)
	}
	var ids []string
	for _, s := range gefunden {
		ids = append(ids, s.ID)
	}
	want := []string{mia, ben}
	slices.Sort(ids)
	slices.Sort(want)
	if !slices.Equal(ids, want) {
		t.Errorf("FindeAktiveSchueler(…) = %+v, erwartet Mia und Ben", gefunden)
	}

	got, err := LadeAktivenSchueler(ctx, pool, mia)
	if want := (AktiverSchueler{ID: mia, Vorname: "Mia", Nachname: "Al-Sayed", Klasse: "07A"}); err != nil || got != want {
		t.Errorf("LadeAktivenSchueler(Mia) = %+v, %v, erwartet %+v", got, err, want)
	}
	if _, err := LadeAktivenSchueler(ctx, pool, ehemalig); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("LadeAktivenSchueler(Ehemalige) = %v, erwartet pgx.ErrNoRows", err)
	}
}
