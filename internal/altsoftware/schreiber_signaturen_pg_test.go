package altsoftware

import (
	"context"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Systematik_UG mit den Fällen, an denen ein Name verloren ginge oder doppelt stünde: ein Komma und
// Anführungszeichen im Namen, Leerzeichen am Rand, ein Kürzel zweimal, eines in anderer Groß- und
// Kleinschreibung als am Buch, eines ohne Namen, einer ohne Kürzel, eines mit dem Trenner.
const testSystematik = `Buchungsdatum,Buchungsnummer,KurzBez,Untergruppe,Obergruppe
01/02/03,1,Kri,Krimi und Thriller,5
01/02/03,2,LMF Deu 7,"Deutsch, Klasse 7",5
01/02/03,3,Lmf Bsp 5,Beispielfach 5,5
01/02/03,4,Mag,"Magazine ""aktuell""",5
01/02/03,5,Kri,Zweiter Name,5
01/02/03,6,Band,,5
01/02/03,7,,Ohne Kürzel,5
01/02/03,8, Bsp ,  Beispielregal ,5
01/02/03,9,Film / Dok,Mit Trenner,5
01/02/03,10,kri,Klein geschrieben,5
01/02/03,11,Film/Dok,Dokumentarfilm,5
`

func namenDerSignaturen(t *testing.T, pool *pgxpool.Pool) map[string]string {
	t.Helper()
	rows, err := pool.Query(context.Background(), `SELECT signatur, name FROM signatur_namen`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	namen := map[string]string{}
	for rows.Next() {
		var signatur, name string
		if err := rows.Scan(&signatur, &name); err != nil {
			t.Fatal(err)
		}
		namen[signatur] = name
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return namen
}

// Die Übernahme bringt die Namen der Signaturen mit. Wo sie schon lief, liest die Migration 190
// dieselben Angaben aus den Altdaten und kommt auf dasselbe.
func TestSignaturNamen_UebernahmeUndNachtragGleich(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	ctx := context.Background()

	ab := laufAltbestand()
	ab.Signaturen = map[string]string{"1": "Kri / Fit", "2": "LMF Bsp 5 / Abc"}
	ab.quelle = schreibeExport(t, map[string]string{"systematik_ug.csv": testSystematik})
	bericht, err := testLauf(t).FuehreAus(ctx, pool, ab)
	if err != nil || bericht.Abbruch != nil {
		t.Fatalf("Übernahme: %v, Abbruch %v", err, bericht.Abbruch)
	}
	soll := map[string]string{
		"Kri": "Krimi und Thriller", "LMF Deu 7": "Deutsch, Klasse 7", "LMF Bsp 5": "Beispielfach 5",
		"Mag": `Magazine "aktuell"`, "Bsp": "Beispielregal", "Film/Dok": "Dokumentarfilm",
	}
	if diff := cmp.Diff(soll, namenDerSignaturen(t, pool)); diff != "" {
		t.Errorf("nach der Übernahme (-erwartet +ist):\n%s", diff)
	}
	if b := bericht.Signaturen; b.Namen != len(soll) || b.Geschrieben != len(soll) || !b.AbgleichOK {
		t.Errorf("Bilanz %+v, erwartet %d Namen, alle geschrieben", b, len(soll))
	}

	nachtrag, err := os.ReadFile("../../migrations/190_signatur_namen.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM signatur_namen`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(nachtrag)); err != nil {
		t.Fatalf("Migration 190: %v", err)
	}
	if diff := cmp.Diff(soll, namenDerSignaturen(t, pool)); diff != "" {
		t.Errorf("nach dem Nachtrag aus den Altdaten (-erwartet +ist):\n%s", diff)
	}
	// Ein zweiter Lauf der Migration ändert nichts, auch nicht an einem Namen, den jemand geändert hat.
	if _, err := pool.Exec(ctx, `UPDATE signatur_namen SET name = 'Von Hand' WHERE signatur = 'Kri'`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(nachtrag)); err != nil {
		t.Fatalf("Migration 190 zum zweiten Mal: %v", err)
	}
	soll["Kri"] = "Von Hand"
	if diff := cmp.Diff(soll, namenDerSignaturen(t, pool)); diff != "" {
		t.Errorf("nach dem zweiten Nachtrag (-erwartet +ist):\n%s", diff)
	}
}

// Ein Paket ohne die Systematik der bisherigen Bibliothekssoftware bringt keine Namen und hält die Übernahme nicht auf.
func TestSignaturNamen_OhneSystematik(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	bericht, err := testLauf(t).FuehreAus(context.Background(), pool, laufAltbestand())
	if err != nil || bericht.Abbruch != nil || !bericht.IstVollstaendig() {
		t.Fatalf("Übernahme: %v, Abbruch %v, vollständig %v", err, bericht.Abbruch, bericht.IstVollstaendig())
	}
	if namen := namenDerSignaturen(t, pool); len(namen) != 0 {
		t.Errorf("Namen ohne Quelle: %v", namen)
	}
}
