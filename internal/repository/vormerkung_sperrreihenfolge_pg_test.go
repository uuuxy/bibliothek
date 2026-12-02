package repository

import (
	"context"
	"testing"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
)

// Wer ein Exemplar hält und seine Vormerkung braucht (Buchakte, Theke), trifft auf einen Weg, der
// die Vormerkung freigibt. Der sperrt deshalb erst das Exemplar; sonst warteten beide aufeinander,
// und die Datenbank bräche einen ab (40P01).

// nebenher startet schreibe, während halter das Exemplar hält, wartet, bis der Schreiber ansteht, und
// lässt den Halter dann zur Vormerkung greifen und festschreiben. Beide müssen durchkommen.
func (f abholfachFall) nebenher(t *testing.T, halter pgx.Tx, schreibe func() error, greift func() error) {
	t.Helper()
	fertig := make(chan error, 1)
	go func() { fertig <- schreibe() }()
	ueberschneidung(t, f.pool, halter, fertig)
	if err := greift(); err != nil {
		t.Fatalf("der Halter des Exemplars: %v", err)
	}
	if err := halter.Commit(context.Background()); err != nil {
		t.Fatalf("Halter festschreiben: %v", err)
	}
	if err := wartet(t, fertig); err != nil {
		t.Errorf("der Weg, der die Vormerkung freigibt: %v", err)
	}
}

// sperrtInDerBuchakte hält das Exemplar wie „Status ändern“ und nimmt es dann aus dem Umlauf; dabei
// gibt ein Trigger seine Vormerkung frei.
func (f abholfachFall) sperrtInDerBuchakte(t *testing.T) (pgx.Tx, func() error) {
	t.Helper()
	ctx := context.Background()
	tx := beginne(t, f.pool)
	if _, err := SperreExemplarzeile(ctx, tx, f.exemplar); err != nil {
		t.Fatal(err)
	}
	return tx, func() error {
		_, err := tx.Exec(ctx, `UPDATE buecher_exemplare SET ist_ausleihbar = false WHERE id = $1`, f.exemplar)
		return err
	}
}

func TestLegeLeserInPapierkorb_VerklemmtSichNichtMitDerBuchakte(t *testing.T) {
	f := legeAbholfachFallAn(t, "9a", "9a")
	buchakte, sperrt := f.sperrtInDerBuchakte(t)
	defer db.Verwerfe(context.Background(), buchakte)
	f.nebenher(t, buchakte, func() error {
		return NewLeserAbfragen(f.pool).LegeLeserInPapierkorb(t.Context(), f.mia, f.bearbeiter, "Probe", nil)
	}, sperrt)
	f.pruefe(t, "wartend", "wartend", "wartend")
}

// Mia steht zweimal in der Leserdatei, und für beide liegt ein Exemplar des Titels bereit. Das
// Zusammenführen löscht die jüngere Vormerkung.
func TestFuehreLeserZusammen_VerklemmtSichNichtMitDerBuchakte(t *testing.T) {
	f := legeAbholfachFallAn(t, "9a", "9a")
	ctx := t.Context()
	zwilling := legeSchuelerAn(t, f.pool, "AB-5", "Mia", "9a")
	if _, err := f.pool.Exec(ctx, `
		WITH e AS (INSERT INTO buecher_exemplare (titel_id, barcode_id) VALUES ($1, 'AB-Z2') RETURNING id)
		INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis, erstellt_am)
		SELECT $1, $2, 'abholbereit', id, now() + interval '3 days', now() - interval '9 days' FROM e`,
		f.titel, zwilling); err != nil {
		t.Fatal(err)
	}
	buchakte, sperrt := f.sperrtInDerBuchakte(t)
	defer db.Verwerfe(context.Background(), buchakte)
	f.nebenher(t, buchakte, func() error {
		_, err := FuehreLeserZusammen(ctx, f.pool, ZusammenfuehrenAuftrag{ZielID: zwilling, QuelleID: f.mia, BearbeiterID: f.bearbeiter})
		return err
	}, sperrt)
	f.pruefe(t, "keine", "wartend", "wartend")
}

// Mia wartet auf beide Titel und nimmt ein Exemplar der Quelle aus dem Regal. Das Zusammenführen
// löscht ihre jüngere Vormerkung und hängt danach jedes Exemplar der Quelle um.
func TestFuehreTitelZusammen_VerklemmtSichNichtMitEinerAusleiheAusDemRegal(t *testing.T) {
	f := legeAbholfachFallAn(t, "9a", "9a")
	ctx := t.Context()
	if _, err := f.pool.Exec(ctx, `UPDATE vormerkungen SET status = 'wartend', bereitgestellt_exemplar_id = NULL,
		bereitgestellt_bis = NULL WHERE schueler_id = $1`, f.mia); err != nil {
		t.Fatal(err)
	}
	var zwilling string
	if err := f.pool.QueryRow(ctx, `
		WITH t AS (INSERT INTO buecher_titel (titel) VALUES ('Zwilling') RETURNING id)
		INSERT INTO vormerkungen (titel_id, schueler_id, status, erstellt_am)
		SELECT id, $1, 'wartend', now() - interval '9 days' FROM t RETURNING titel_id::text`, f.mia).Scan(&zwilling); err != nil {
		t.Fatal(err)
	}
	theke := verleiheOhneFestschreiben(t, f.pool, stempelFall{f.exemplar, f.mia, f.bearbeiter})
	defer db.Verwerfe(context.Background(), theke)
	f.nebenher(t, theke, func() error {
		_, err := FuehreTitelZusammen(ctx, f.pool, TitelZusammenfuehrenAuftrag{ZielID: zwilling, QuelleID: f.titel, BearbeiterID: f.bearbeiter})
		return err
	}, func() error {
		_, err := LoescheErfuellteVormerkung(ctx, theke, f.titel, f.mia)
		return err
	})
}

// Die Schadensmeldung sperrt die Ausleihe und danach ihr Exemplar (meldeSchaden). Das Zusammenführen
// hält dieselbe Reihenfolge: Hatte die Quelle ein Exemplar einmal ausgeliehen, das jetzt für das Ziel
// im Abholfach liegt, warteten sonst beide aufeinander.
func TestFuehreLeserZusammen_VerklemmtSichNichtMitDerSchadensmeldung(t *testing.T) {
	f := legeAbholfachFallAn(t, "9a", "9a")
	ctx := t.Context()
	zwilling := legeSchuelerAn(t, f.pool, "AB-5", "Mia", "9a")
	var ausleihe string
	if err := f.pool.QueryRow(ctx, `INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist, rueckgabe_am)
		VALUES ($1, $2, CURRENT_DATE + 14, now()) RETURNING id`, f.exemplar, zwilling).Scan(&ausleihe); err != nil {
		t.Fatalf("zurückgegebene Ausleihe des Zwillings: %v", err)
	}
	schaden := beginne(t, f.pool)
	defer db.Verwerfe(context.Background(), schaden)
	gelesen, err := ladeSchadensAusleihe(ctx, schaden, schadensMeldung{ausleiheID: ausleihe})
	if err != nil {
		t.Fatalf("Ausleihe der Schadensmeldung: %v", err)
	}
	f.nebenher(t, schaden, func() error {
		_, err := FuehreLeserZusammen(ctx, f.pool, ZusammenfuehrenAuftrag{ZielID: f.mia, QuelleID: zwilling, BearbeiterID: f.bearbeiter})
		return err
	}, func() error { return sperreSchadensGegenstand(ctx, schaden, gelesen) })
	f.pruefe(t, "abholbereit+f", "wartend", "wartend")
}
