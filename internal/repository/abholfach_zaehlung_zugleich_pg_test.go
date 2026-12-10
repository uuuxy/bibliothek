package repository

import (
	"context"
	"testing"

	"bibliothek/internal/db"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Die Türen, die ein Buch aus dem Abholfach nehmen, zählen fürs Live-Signal erst, wenn ihre
// Sperre steht (ARCHITEKTUR 8.8). Jeder Test hier hält eine zweite Transaktion offen, bis die
// geprüfte Tür an ihrer Sperre wartet, und gibt sie dann frei: Gezählt sein muss, was die zweite
// Transaktion geändert hat.

// halteOffen beginnt eine Transaktion, führt die Anweisungen darin aus und lässt sie offen; der
// Test schließt sie mit Commit, sonst verwirft sie das Aufräumen.
func halteOffen(t *testing.T, pool *pgxpool.Pool, anweisungen ...func(tx pgx.Tx) error) pgx.Tx {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("zweite Transaktion beginnen: %v", err)
	}
	t.Cleanup(func() { db.Verwerfe(context.Background(), tx) })
	for _, anweisung := range anweisungen {
		if err := anweisung(tx); err != nil {
			t.Fatalf("zweite Transaktion: %v", err)
		}
	}
	return tx
}

// fuehreAus liefert eine Anweisung für halteOffen.
func fuehreAus(sql string, args ...any) func(tx pgx.Tx) error {
	return func(tx pgx.Tx) error {
		_, err := tx.Exec(context.Background(), sql, args...)
		return err
	}
}

// warteUndGibFrei verlangt, dass tuer an der Sperre von halter wartet, schließt halter dann ab und
// liefert den Fehler der Tür.
func warteUndGibFrei(t *testing.T, pool *pgxpool.Pool, halter pgx.Tx, tuer func() error) error {
	t.Helper()
	fertig := make(chan error, 1)
	go func() { fertig <- tuer() }()
	ueberschneidung(t, pool, halter, fertig)
	if len(fertig) > 0 {
		t.Fatalf("die Tür hat nicht an der Sperre gewartet (Fehler: %v)", <-fertig)
	}
	if err := halter.Commit(context.Background()); err != nil {
		t.Fatalf("zweite Transaktion abschließen: %v", err)
	}
	return <-fertig
}

// Ein Titel bleibt, weil ein Exemplar verliehen ist; seine Exemplare im Haus sondert das Löschen
// aus. Zugleich bucht die Theke die Rückgabe des zweiten Exemplars und legt es für einen
// Wartenden ins Fach. Das Löschen wartet an der Sperre der Exemplare, sondert das zurückgegebene
// Buch aus und zählt die Vormerkung, die der Trigger zurück auf wartend setzt.
func TestLoescheTitel_ZaehltDasFachEinerGleichzeitigenRueckgabe(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	bearbeiter := legeBearbeiterAn(t, pool)
	titel := testdaten.LegeTitelAn(t, pool, "Faust")
	bleibtDraussen := testdaten.LegeExemplarAn(t, pool, titel, "FAUST-1", true, "")
	kommtZurueck := testdaten.LegeExemplarAn(t, pool, titel, "FAUST-2", true, "")
	legeAusleiheAn(t, pool, bleibtDraussen, testdaten.LegeSchuelerAn(t, pool, "S-FAUST-A", "Anna", "7a"), bearbeiter)
	legeAusleiheAn(t, pool, kommtZurueck, testdaten.LegeSchuelerAn(t, pool, "S-FAUST-B", "Ben", "7a"), bearbeiter)
	wartender := testdaten.LegeSchuelerAn(t, pool, "S-FAUST-C", "Cem", "7a")
	var vormerkung string
	if err := pool.QueryRow(ctx, `INSERT INTO vormerkungen (titel_id, schueler_id, status)
		VALUES ($1, $2, 'wartend') RETURNING id::text`, titel, wartender).Scan(&vormerkung); err != nil {
		t.Fatalf("Vormerkung anlegen: %v", err)
	}

	// Die Rückgabe wie an der Theke: Der Stempel am Exemplar sperrt die Zeile, dann folgen
	// Ausleihe und Zuteilung.
	rueckgabe := halteOffen(t, pool,
		fuehreAus(`UPDATE buecher_exemplare SET letzte_bewegung_am = now() WHERE id = $1`, kommtZurueck),
		fuehreAus(`UPDATE ausleihen SET rueckgabe_am = now() WHERE exemplar_id = $1 AND rueckgabe_am IS NULL`, kommtZurueck),
		fuehreAus(`UPDATE vormerkungen SET status = 'abholbereit', bereitgestellt_exemplar_id = $1,
			bereitgestellt_bis = now() + interval '3 days' WHERE id = $2`, kommtZurueck, vormerkung))
	var ergebnis TitelLoeschergebnis
	err := warteUndGibFrei(t, pool, rueckgabe, func() (err error) {
		ergebnis, err = NewTitelAbfragen(pool).LoescheTitel(ctx, TitelLoeschauftrag{
			TitelIDs: []string{titel}, Grund: "AUSSORTIERT", BearbeiterID: bearbeiter})
		return err
	})
	if err != nil {
		t.Fatalf("Löschen: %v", err)
	}

	if len(ergebnis.Geblieben) != 1 {
		t.Fatalf("Geblieben = %v, erwartet den Titel mit dem verliehenen Buch", ergebnis.Geblieben)
	}
	if ergebnis.Vormerkungen != 1 {
		t.Errorf("Vormerkungen = %d, erwartet 1: die aus dem Fach, deren Akte sich ändert", ergebnis.Vormerkungen)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM vormerkungen WHERE id = $1`, vormerkung).Scan(&status); err != nil {
		t.Fatalf("Vormerkung lesen: %v", err)
	}
	if status != "wartend" {
		t.Errorf("Status der Vormerkung = %q, erwartet wartend: Das Buch im Fach ist ausgesondert", status)
	}
}

// Ein Leser merkt einen Titel vor, während der Titel gelöscht wird. Das Löschen wartet an der
// Sperre des Titels, bis die Vormerkung steht, und zählt sie: Sie fällt mit dem Titel.
func TestLoescheTitel_ZaehltEineGleichzeitigeVormerkung(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	bearbeiter := legeBearbeiterAn(t, pool)
	titel := testdaten.LegeTitelAn(t, pool, "Woyzeck")
	testdaten.LegeExemplarAn(t, pool, titel, "WOYZECK-1", true, "")
	leser := testdaten.LegeSchuelerAn(t, pool, "S-WOYZECK", "Anna", "7a")

	vormerken := halteOffen(t, pool,
		fuehreAus(`INSERT INTO vormerkungen (titel_id, schueler_id, status) VALUES ($1, $2, 'wartend')`, titel, leser))
	var ergebnis TitelLoeschergebnis
	err := warteUndGibFrei(t, pool, vormerken, func() (err error) {
		ergebnis, err = NewTitelAbfragen(pool).LoescheTitel(ctx, TitelLoeschauftrag{
			TitelIDs: []string{titel}, Grund: "AUSSORTIERT", BearbeiterID: bearbeiter})
		return err
	})
	if err != nil {
		t.Fatalf("Löschen: %v", err)
	}

	if len(ergebnis.Geloescht) != 1 {
		t.Fatalf("Geloescht = %v, erwartet den Titel", ergebnis.Geloescht)
	}
	if ergebnis.Vormerkungen != 1 {
		t.Errorf("Vormerkungen = %d, erwartet 1: die gleichzeitige, die mit dem Titel fiel", ergebnis.Vormerkungen)
	}
}

// Die Abholfrist eines Buchs lief vor dem Beginn der Inventur ab; der stündliche Lauf gibt es frei,
// während die Inventur abschließt. Der Abschluss wartet an der Sperre der Exemplare und zählt
// danach: Das Buch ist freigegeben und kein Verlust, und keine Vormerkung kam aus dem Fach.
func TestSchliesseLaufAb_ZaehltDasFachNachEinerGleichzeitigenFreigabe(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	bearbeiter := legeBearbeiterAn(t, pool)
	chemie := "Chemie"
	ex := legeSignaturMitExemplarenAn(t, pool, chemie, 1)
	leser := testdaten.LegeSchuelerAn(t, pool, "S-CHEMIE", "Anna", "7a")
	if _, err := pool.Exec(ctx, `INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis)
		SELECT titel_id, $2, 'abholbereit', id, now() - interval '1 hour' FROM buecher_exemplare WHERE id = $1`,
		ex[0], leser); err != nil {
		t.Fatalf("Vormerkung anlegen: %v", err)
	}
	lauf, err := NewInventurAbfragen(pool).LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &chemie}, "Chemie", "")
	if err != nil {
		t.Fatalf("Lauf anlegen: %v", err)
	}

	// Die Freigabe wie in LasseAbgelaufeneVerfallen: Exemplar sperren, Vormerkung löschen, Exemplar
	// stempeln (stempleFreigabe).
	freigabe := halteOffen(t, pool,
		fuehreAus(`SELECT FROM buecher_exemplare WHERE id = $1 FOR UPDATE`, ex[0]),
		fuehreAus(`DELETE FROM vormerkungen WHERE bereitgestellt_exemplar_id = $1`, ex[0]),
		fuehreAus(`UPDATE buecher_exemplare SET letzte_bewegung_am = now() WHERE id = $1`, ex[0]))
	var verloren, imAbholfach int
	err = warteUndGibFrei(t, pool, freigabe, func() error {
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) (err error) {
			verloren, imAbholfach, err = NewInventurAbfragen(tx).SchliesseLaufAb(ctx, lauf.ID, lauf.Bereich(), bearbeiter)
			return err
		})
	})
	if err != nil {
		t.Fatalf("Abschluss: %v", err)
	}

	if verloren != 0 || imAbholfach != 0 {
		t.Errorf("Abschluss buchte %d Verluste, %d davon aus dem Fach; erwartet keinen: Das Buch ist freigegeben",
			verloren, imAbholfach)
	}
}
