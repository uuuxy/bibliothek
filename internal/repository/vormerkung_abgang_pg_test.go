package repository

import (
	"context"
	"testing"
	"time"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5/pgxpool"
)

// abholfachFall ist ein Titel mit einem Exemplar, das für mia im Abholfach liegt. Hinter ihr wartet tom,
// hinter ihm ben.
type abholfachFall struct {
	pool            *pgxpool.Pool
	exemplar, titel string
	mia, tom, ben   string
	bearbeiter      string
}

func legeAbholfachFallAn(t *testing.T, klasseMia, klasseTom string) abholfachFall {
	t.Helper()
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	f := abholfachFall{pool: pool, bearbeiter: legeBearbeiterAn(t, pool)}
	f.exemplar = legeSignaturMitExemplarenAn(t, pool, "Abgang", 1)[0]
	f.titel = titelIDVonExemplar(t, pool, f.exemplar)
	f.mia = legeSchuelerAn(t, pool, "AB-1", "Mia", klasseMia)
	f.tom = legeSchuelerAn(t, pool, "AB-2", "Tom", klasseTom)
	f.ben = legeSchuelerAn(t, pool, "AB-3", "Ben", "8a")
	if _, err := pool.Exec(t.Context(), `
		INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis, erstellt_am)
		VALUES ($1, $2, 'abholbereit', $3, now() + interval '3 days', now() - interval '3 days'),
		       ($1, $4, 'wartend', NULL, NULL, now() - interval '2 days'),
		       ($1, $5, 'wartend', NULL, NULL, now() - interval '1 day')`,
		f.titel, f.mia, f.exemplar, f.tom, f.ben); err != nil {
		t.Fatalf("Vormerkungen anlegen: %v", err)
	}
	return f
}

// stand nennt den Stand der Vormerkung eines Schülers: „keine", „wartend" oder „abholbereit", dazu ein „+"
// mit Exemplar und ein „f" mit Abholfrist.
func (f abholfachFall) stand(t *testing.T, schueler string) string {
	t.Helper()
	var stand string
	if err := f.pool.QueryRow(t.Context(), `
		SELECT coalesce((SELECT status || CASE WHEN bereitgestellt_exemplar_id IS NOT NULL THEN '+' ELSE '' END
		                 || CASE WHEN bereitgestellt_bis IS NOT NULL THEN 'f' ELSE '' END
		                 FROM vormerkungen WHERE titel_id = $1 AND schueler_id = $2), 'keine')`,
		f.titel, schueler).Scan(&stand); err != nil {
		t.Fatalf("Vormerkung lesen: %v", err)
	}
	return stand
}

func (f abholfachFall) pruefe(t *testing.T, mia, tom, ben string) {
	t.Helper()
	for _, s := range []struct{ name, id, erwartet string }{{"Mia", f.mia, mia}, {"Tom", f.tom, tom}, {"Ben", f.ben, ben}} {
		if got := f.stand(t, s.id); got != s.erwartet {
			t.Errorf("Vormerkung von %s: %q, erwartet %q", s.name, got, s.erwartet)
		}
	}
}

// namenInDerSchlange liefert die Namen der Warteliste des Titels in ihrer Reihenfolge.
func (f abholfachFall) namenInDerSchlange(t *testing.T) string {
	t.Helper()
	liste, err := NewVormerkungsAbfragen(f.pool).LadeListe(t.Context(), f.titel, "")
	if err != nil {
		t.Fatalf("Warteliste: %v", err)
	}
	namen := ""
	for _, v := range liste {
		namen += v.SchuelerName + " " + v.Status + "; "
	}
	return namen
}

func (f abholfachFall) exemplarGestempelt(t *testing.T) bool {
	t.Helper()
	var gestempelt bool
	if err := f.pool.QueryRow(t.Context(),
		`SELECT letzte_bewegung_am IS NOT NULL FROM buecher_exemplare WHERE id = $1`, f.exemplar).Scan(&gestempelt); err != nil {
		t.Fatalf("Stempel lesen: %v", err)
	}
	return gestempelt
}

// Der Schuljahreswechsel macht die Abschlussklassen zu Abgängern. Ihre Vormerkungen enden, und was für sie
// im Abholfach liegt, bekommt sofort der Nächste, der bleibt: Über die Sommerferien läge es sonst bis zum
// neuen Schuljahr für jemanden, der nicht mehr kommt.
func TestVersetzeSchueler_AbgaengerGebenIhreVormerkungenFrei(t *testing.T) {
	f := legeAbholfachFallAn(t, "10R", "10R")
	tx, err := f.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(context.Background(), tx)
	versetzt, abgaenger, err := VersetzeSchueler(t.Context(), tx, "Europe/Berlin")
	if err != nil {
		t.Fatalf("VersetzeSchueler: %v", err)
	}
	if versetzt != 1 || abgaenger != 2 {
		t.Fatalf("%d versetzt und %d Abgänger, erwartet 1 und 2", versetzt, abgaenger)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.pruefe(t, "keine", "keine", "abholbereit+f")
	if !f.exemplarGestempelt(t) {
		t.Error("das Exemplar trägt keinen Stempel, obwohl es das Abholfach verlassen hat")
	}
}

// Wer in den Papierkorb kommt, holt nichts ab: Was für ihn im Abholfach liegt, bekommt der Nächste. Sein
// Platz in der Schlange bleibt, denn aus dem Papierkorb kommt man zurück; die Warteliste am Titel nennt
// ihn erst dann wieder.
func TestLegeLeserInPapierkorb_GibtDasAbholfachFrei(t *testing.T) {
	f := legeAbholfachFallAn(t, "9a", "9a")
	// Was für jemand anderen im Abholfach liegt, bleibt liegen, auch wenn davor noch jemand wartet.
	anderes := legeSignaturMitExemplarenAn(t, f.pool, "Abgang 2", 1)[0]
	if _, err := f.pool.Exec(t.Context(), `
		INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis, erstellt_am)
		VALUES ($1, $2, 'abholbereit', $3, now() + interval '3 days', now()),
		       ($1, $4, 'wartend', NULL, NULL, now() - interval '1 day')`,
		titelIDVonExemplar(t, f.pool, anderes), f.ben, anderes, f.tom); err != nil {
		t.Fatal(err)
	}
	if err := NewLeserAbfragen(f.pool).LegeLeserInPapierkorb(t.Context(), f.mia, f.bearbeiter, "Probe", nil); err != nil {
		t.Fatalf("LegeLeserInPapierkorb: %v", err)
	}
	f.pruefe(t, "wartend", "abholbereit+f", "wartend")
	if v, bereit, err := FindeVormerkungAmExemplar(t.Context(), f.pool, anderes); err != nil || !bereit || v.Vorname != "Ben" {
		t.Errorf("das Buch im Abholfach für Ben: %+v, %v, %v; erwartet weiter für ihn", v, bereit, err)
	}
	if !f.exemplarGestempelt(t) {
		t.Error("das Exemplar trägt keinen Stempel, obwohl es das Abholfach verlassen hat")
	}
	if got, erwartet := f.namenInDerSchlange(t), "Tom Test, 09A abholbereit; Ben Test, 08A wartend; "; got != erwartet {
		t.Errorf("Warteliste am Titel: %q, erwartet %q", got, erwartet)
	}

	if n, err := StelleLeserWiederHer(t.Context(), f.pool, f.mia); err != nil || n != 1 {
		t.Fatalf("StelleLeserWiederHer = %d, %v", n, err)
	}
	f.pruefe(t, "wartend", "abholbereit+f", "wartend")
	if got, erwartet := f.namenInDerSchlange(t), "Mia Test, 09A wartend; Tom Test, 09A abholbereit; Ben Test, 08A wartend; "; got != erwartet {
		t.Errorf("Warteliste nach dem Zurückholen: %q, erwartet %q", got, erwartet)
	}
}

// Legt eine Rückgabe im selben Augenblick ein Exemplar für ihn ins Fach, wartet der Papierkorb auf sie und
// gibt es gleich wieder frei. Ohne die Sperre seiner Vormerkungen sähe er sie noch wartend.
func TestLegeLeserInPapierkorb_WartetAufEineRueckgabeZugleich(t *testing.T) {
	f := legeAbholfachFallAn(t, "9a", "9a")
	ctx := t.Context()
	if _, err := f.pool.Exec(ctx, `UPDATE vormerkungen SET status = 'wartend', bereitgestellt_exemplar_id = NULL,
		bereitgestellt_bis = NULL WHERE schueler_id = $1`, f.mia); err != nil {
		t.Fatal(err)
	}
	rueckgabe, err := f.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(context.Background(), rueckgabe)
	wartende, da, err := SperreNaechsteWartendeVormerkung(ctx, rueckgabe, f.titel, nil)
	if err != nil || !da || wartende.Vorname != "Mia" {
		t.Fatalf("SperreNaechsteWartendeVormerkung = %+v, %v, %v; erwartet Mia", wartende, da, err)
	}
	if err := StelleVormerkungBereit(ctx, rueckgabe, wartende.ID, f.exemplar, time.Now().Add(72*time.Hour)); err != nil {
		t.Fatal(err)
	}

	ergebnis := make(chan error, 1)
	go func() {
		ergebnis <- NewLeserAbfragen(f.pool).LegeLeserInPapierkorb(ctx, f.mia, f.bearbeiter, "Probe", nil)
	}()
	frist := time.Now().Add(10 * time.Second)
	for wartend := 0; wartend == 0; time.Sleep(20 * time.Millisecond) {
		select {
		case err := <-ergebnis:
			t.Fatalf("der Papierkorb wartete nicht auf die Rückgabe: %v", err)
		default:
		}
		if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'
			  AND wait_event IN ('transactionid', 'tuple')`).Scan(&wartend); err != nil {
			t.Fatal(err)
		}
		if wartend == 0 && time.Now().After(frist) {
			t.Fatal("der Papierkorb erschien nie als wartend auf die Vormerkung")
		}
	}
	if err := rueckgabe.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-ergebnis:
		if err != nil {
			t.Fatalf("LegeLeserInPapierkorb: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("der Papierkorb kam nach der Rückgabe nicht zurück")
	}
	f.pruefe(t, "wartend", "abholbereit+f", "wartend")
}

// Wartet niemand, geht das Exemplar ins Regal; die Vormerkung bleibt auch dann stehen.
func TestLegeLeserInPapierkorb_OhneWartendenGehtDasExemplarInsRegal(t *testing.T) {
	f := legeAbholfachFallAn(t, "9a", "9a")
	if _, err := f.pool.Exec(t.Context(), `DELETE FROM vormerkungen WHERE schueler_id IN ($1, $2)`, f.tom, f.ben); err != nil {
		t.Fatal(err)
	}
	if err := NewLeserAbfragen(f.pool).LegeLeserInPapierkorb(t.Context(), f.mia, f.bearbeiter, "Probe", nil); err != nil {
		t.Fatalf("LegeLeserInPapierkorb: %v", err)
	}
	f.pruefe(t, "wartend", "keine", "keine")
	if _, bereit, err := FindeVormerkungAmExemplar(t.Context(), f.pool, f.exemplar); err != nil || bereit {
		t.Errorf("FindeVormerkungAmExemplar = %v, %v; erwartet frei für alle", bereit, err)
	}
	if !f.exemplarGestempelt(t) {
		t.Error("das Exemplar trägt keinen Stempel: Eine laufende Inventur suchte es im Regal und buchte es als Verlust")
	}
}
