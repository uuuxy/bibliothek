package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/testdaten"
)

// Die Theke bucht ein Exemplar, während es das Abholfach verlässt. Wer es freigibt, wartet auf sie
// und teilt es danach niemandem zu; sonst wäre es verliehen und läge zugleich für jemanden bereit.

// miasFristIstUm rückt die Abholfrist von Mia in die Vergangenheit.
func (f abholfachFall) miasFristIstUm(t *testing.T) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), `UPDATE vormerkungen SET bereitgestellt_bis = now() - interval '10 minutes'
		WHERE schueler_id = $1`, f.mia); err != nil {
		t.Fatal(err)
	}
}

// lauf fährt den stündlichen Lauf und meldet als Fehler, was er anders zählt als erwartet.
func (f abholfachFall) lauf(ctx context.Context, verfallen, neuBereit int) error {
	v, n, err := NewVormerkungsAbfragen(f.pool).LasseAbgelaufeneVerfallen(ctx)
	if err == nil && (v != verfallen || n != neuBereit) {
		err = fmt.Errorf("%d verfallen und %d neu bereit, erwartet %d und %d", v, n, verfallen, neuBereit)
	}
	return err
}

func (f abholfachFall) vormerkungVonMia(t *testing.T) string {
	t.Helper()
	var id string
	if err := f.pool.QueryRow(t.Context(), `SELECT id::text FROM vormerkungen WHERE schueler_id = $1`, f.mia).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// raeumeAbgang löscht Mias Vormerkungen wie der Abgang aus der LUSD, in einer Transaktion.
func (f abholfachFall) raeumeAbgang(ctx context.Context) error {
	tx, err := f.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer db.Verwerfe(ctx, tx)
	if _, err := LoescheVormerkungenUndRueckeNach(ctx, tx, []string{f.mia}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// wartet liefert das Ergebnis des nebenläufigen Schreibers.
func wartet(t *testing.T, fertig chan error) error {
	t.Helper()
	select {
	case err := <-fertig:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("der nebenläufige Schreiber kam nicht zurück")
		return nil
	}
}

// Mias Frist ist um, deshalb bekommt Clara das Buch an der Theke.
func TestAbholfach_WerFreigibtWartetAufDieAusleiheAnDritte(t *testing.T) {
	for name, gibFrei := range map[string]func(ctx context.Context, f abholfachFall, mia string) error{
		"Löschen von Hand": func(ctx context.Context, f abholfachFall, mia string) error {
			_, err := NewVormerkungsAbfragen(f.pool).Loesche(ctx, mia)
			return err
		},
		"Abgang": func(ctx context.Context, f abholfachFall, _ string) error { return f.raeumeAbgang(ctx) },
		"Papierkorb": func(ctx context.Context, f abholfachFall, _ string) error {
			return NewLeserAbfragen(f.pool).LegeLeserInPapierkorb(ctx, f.mia, f.bearbeiter, "Probe", nil)
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := legeAbholfachFallAn(t, "9a", "9a")
			ctx := t.Context()
			clara := legeSchuelerAn(t, f.pool, "AB-4", "Clara", "8b")
			mia := f.vormerkungVonMia(t)

			theke := verleiheOhneFestschreiben(t, f.pool, stempelFall{f.exemplar, clara, f.bearbeiter})
			defer db.Verwerfe(context.Background(), theke)
			fertig := make(chan error, 1)
			go func() { fertig <- gibFrei(ctx, f, mia) }()
			ueberschneidung(t, f.pool, theke, fertig)
			if err := theke.Commit(ctx); err != nil {
				t.Fatalf("Theke festschreiben: %v", err)
			}

			if err := wartet(t, fertig); err != nil {
				t.Fatalf("Freigabe: %v", err)
			}
			if tom, ben := f.stand(t, f.tom), f.stand(t, f.ben); tom != "wartend" || ben != "wartend" {
				t.Errorf("Tom %q und Ben %q, erwartet beide wartend: Das Buch ist verliehen", tom, ben)
			}
		})
	}
}

// Der stündliche Lauf lässt das Exemplar aus und nimmt es beim nächsten Mal.
func TestLasseAbgelaufeneVerfallen_LaesstAusWasDieThekeGeradeBucht(t *testing.T) {
	f := legeAbholfachFallAn(t, "9a", "9a")
	ctx := t.Context()
	clara := legeSchuelerAn(t, f.pool, "AB-4", "Clara", "8b")
	f.miasFristIstUm(t)
	theke := verleiheOhneFestschreiben(t, f.pool, stempelFall{f.exemplar, clara, f.bearbeiter})
	defer db.Verwerfe(context.Background(), theke)

	fertig := make(chan error, 1)
	go func() { fertig <- f.lauf(ctx, 0, 0) }()
	if err := wartet(t, fertig); err != nil {
		t.Fatalf("Lauf neben der Theke: %v", err)
	}
	if err := theke.Commit(ctx); err != nil {
		t.Fatalf("Theke festschreiben: %v", err)
	}

	if err := f.lauf(ctx, 1, 0); err != nil {
		t.Errorf("nächster Lauf: %v", err)
	}
	f.pruefe(t, "keine", "wartend", "wartend")
}

// Eine Vormerkung, deren Exemplar es nicht mehr gibt, verfällt auch neben einer gesperrten.
func TestLasseAbgelaufeneVerfallen_OhneExemplarVerfaelltTrotzdem(t *testing.T) {
	f := legeAbholfachFallAn(t, "9a", "9a")
	f.miasFristIstUm(t)
	if _, err := f.pool.Exec(t.Context(), `UPDATE vormerkungen SET bereitgestellt_exemplar_id = NULL WHERE schueler_id = $1`, f.mia); err != nil {
		t.Fatal(err)
	}
	if err := f.lauf(t.Context(), 1, 0); err != nil {
		t.Errorf("Lauf: %v", err)
	}
	f.pruefe(t, "keine", "wartend", "wartend")
}

// Mia holt ihr Buch, während ihre Vormerkung fällt: Die Theke kommt durch, keine der beiden bricht ab.
func TestAbholfach_AbholungVerklemmtSichNichtMitDerFreigabe(t *testing.T) {
	for name, gibFrei := range map[string]func(ctx context.Context, f abholfachFall, mia string) error{
		"Löschen von Hand": func(ctx context.Context, f abholfachFall, mia string) error {
			_, err := NewVormerkungsAbfragen(f.pool).Loesche(ctx, mia)
			if errors.Is(err, ErrVormerkungNichtGefunden) {
				return nil // die Theke war schneller
			}
			return err
		},
		"Abgang":           func(ctx context.Context, f abholfachFall, _ string) error { return f.raeumeAbgang(ctx) },
		"stündlicher Lauf": func(ctx context.Context, f abholfachFall, _ string) error { return f.lauf(ctx, 0, 0) },
	} {
		t.Run(name, func(t *testing.T) {
			f := legeAbholfachFallAn(t, "9a", "9a")
			ctx := t.Context()
			f.miasFristIstUm(t)
			mia := f.vormerkungVonMia(t)
			theke := verleiheOhneFestschreiben(t, f.pool, stempelFall{f.exemplar, f.mia, f.bearbeiter})
			defer db.Verwerfe(context.Background(), theke)

			fertig := make(chan error, 1)
			go func() { fertig <- gibFrei(ctx, f, mia) }()
			ueberschneidung(t, f.pool, theke, fertig)
			if _, err := LoescheErfuellteVormerkung(ctx, theke, f.titel, f.mia); err != nil {
				t.Fatalf("die Theke räumt Mias Vormerkung ab: %v", err)
			}
			if err := theke.Commit(ctx); err != nil {
				t.Fatalf("Theke festschreiben: %v", err)
			}

			if err := wartet(t, fertig); err != nil {
				t.Errorf("Freigabe: %v", err)
			}
			f.pruefe(t, "keine", "wartend", "wartend")
		})
	}
}

// Mia nimmt ein anderes Exemplar aus dem Regal, während ihre Vormerkung an einem anderen Platz
// gelöscht wird. Die Theke sperrt erst das Exemplar im Abholfach, dann die Vormerkung, wie jeder,
// der das Fach freigibt; umgekehrt verklemmten sich beide, und eine brach mit 40P01 ab. Das
// liegengelassene Exemplar bekommt Tom.
func TestAbholfach_AnderesExemplarVerklemmtSichNichtMitDemLoeschen(t *testing.T) {
	f := legeAbholfachFallAn(t, "9a", "9a")
	ctx := t.Context()
	regal := testdaten.LegeExemplarAn(t, f.pool, f.titel, "AB-REGAL", true, "")
	mia := f.vormerkungVonMia(t)
	theke := verleiheOhneFestschreiben(t, f.pool, stempelFall{regal, f.mia, f.bearbeiter})
	defer db.Verwerfe(context.Background(), theke)
	bereit, err := LoescheErfuellteVormerkung(ctx, theke, f.titel, f.mia)
	if err != nil || bereit == nil || *bereit != f.exemplar {
		t.Fatalf("die Theke räumt Mias Vormerkung ab: Exemplar %v, Fehler %v", bereit, err)
	}

	fertig := make(chan error, 1)
	go func() {
		_, err := NewVormerkungsAbfragen(f.pool).Loesche(ctx, mia)
		if errors.Is(err, ErrVormerkungNichtGefunden) {
			err = nil // die Theke war schneller
		}
		fertig <- err
	}()
	ueberschneidung(t, f.pool, theke, fertig)
	if _, err := RueckeNachMitExemplar(ctx, theke, f.exemplar, f.titel, time.Now()); err != nil {
		t.Fatalf("das liegengelassene Exemplar weitergeben: %v", err)
	}
	if err := theke.Commit(ctx); err != nil {
		t.Fatalf("Theke festschreiben: %v", err)
	}
	if err := wartet(t, fertig); err != nil {
		t.Errorf("Löschen am anderen Platz: %v", err)
	}
	f.pruefe(t, "keine", "abholbereit+f", "wartend")
}

// Mia hat beide Titel vorgemerkt, und für beide liegt ein Exemplar bereit. Das Zusammenführen löscht die
// jüngere Vormerkung, während Mia ihr Exemplar abholt.
func TestFuehreTitelZusammen_VerklemmtSichNichtMitDerAbholung(t *testing.T) {
	f := legeAbholfachFallAn(t, "9a", "9a")
	ctx := t.Context()
	var zwilling string
	if err := f.pool.QueryRow(ctx, `
		WITH t AS (INSERT INTO buecher_titel (titel) VALUES ('Zwilling') RETURNING id),
		     e AS (INSERT INTO buecher_exemplare (titel_id, barcode_id) SELECT id, 'AB-Z' FROM t RETURNING id, titel_id)
		INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis, erstellt_am)
		SELECT titel_id, $1, 'abholbereit', id, now() + interval '3 days', now() - interval '9 days' FROM e
		RETURNING titel_id::text`, f.mia).Scan(&zwilling); err != nil {
		t.Fatal(err)
	}
	theke := verleiheOhneFestschreiben(t, f.pool, stempelFall{f.exemplar, f.mia, f.bearbeiter})
	defer db.Verwerfe(context.Background(), theke)

	fertig := make(chan error, 1)
	go func() {
		_, err := FuehreTitelZusammen(ctx, f.pool, TitelZusammenfuehrenAuftrag{ZielID: zwilling, QuelleID: f.titel, BearbeiterID: f.bearbeiter})
		fertig <- err
	}()
	ueberschneidung(t, f.pool, theke, fertig)
	if _, err := LoescheErfuellteVormerkung(ctx, theke, f.titel, f.mia); err != nil {
		t.Fatalf("die Theke räumt Mias Vormerkung ab: %v", err)
	}
	if err := theke.Commit(ctx); err != nil {
		t.Fatalf("Theke festschreiben: %v", err)
	}
	if err := wartet(t, fertig); err != nil {
		t.Errorf("Zusammenführen: %v", err)
	}
}
