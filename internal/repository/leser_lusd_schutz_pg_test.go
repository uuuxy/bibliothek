package repository_test

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Der LUSD-Abgleich darf einen Kollegen nicht anfassen.
//
// Durch die LUSD kommen ausschließlich Schüler (Absprache mit der Schule: „durch die LUSD kommen
// keine Lehrer!!!!"). Genau deshalb ist ein Kollege in derselben Tabelle in Gefahr: Der
// Abgleich lädt den Bestand und behandelt jede Zeile, die der Export nicht kennt, als
// Abgänger — sperren, Grund setzen, nach der Karenz Name, Adresse und Geburtsdatum
// anonymisieren. Ein Kollegium in dieser Tabelle wäre beim ersten Import Freiwild, und
// gemerkt hätte es niemand, bis jemand einen Namen sucht.
//
// Zwei Schranken, zwei Tests. Die erste ist die Abfrage (art = 'schueler'), die zweite der
// CHECK in der Datenbank. Beide, weil eine Einschränkung in einer Abfrage nur für diese
// gilt: Der nächste Schreibweg, der den Bestand anders liest, kennt das Versprechen nicht.

// leserZeile legt eine Leserzeile ohne Konto an und gibt ihre ID zurück.
func leserZeile(t *testing.T, art, vorname, nachname string) string {
	t.Helper()
	pool := pgtest.Pool(t)
	id := testdaten.LegeLeserAn(t, pool, "", vorname, nachname, art)
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), `DELETE FROM leser WHERE id = $1`, id); err != nil {
			t.Logf("Aufräumen der Leserzeile %s: %v", id, err)
		}
	})
	return id
}

// leserZeileSchueler legt einen Schüler an — mit allem, was für ihn Pflicht ist.
func leserZeileSchueler(t *testing.T, barcode, vorname, nachname, klasse string) string {
	t.Helper()
	pool := pgtest.Pool(t)
	var id string
	if err := pool.QueryRow(context.Background(),
		`INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr, art)
		 VALUES ($1, $2, $3, $4, 2030, 'schueler') RETURNING id`,
		barcode, vorname, nachname, klasse).Scan(&id); err != nil {
		t.Fatalf("Schüler anlegen: %v", err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), `DELETE FROM leser WHERE id = $1`, id); err != nil {
			t.Logf("Aufräumen des Schülers %s: %v", id, err)
		}
	})
	return id
}

// TestLUSDBestandKenntNurSchueler: Die Abfrage, aus der die Abgänger-Erkennung ihren
// Bestand zieht, liefert Kollegen nicht mit. Was sie nicht sieht, kann sie nicht sperren.
func TestLUSDBestandKenntNurSchueler(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	schuelerID := leserZeileSchueler(t, "S-LUSD-1", "Mia", "Muster", "7a")
	kollegeID := leserZeile(t, "lehrkraft", "Petra", "Kollegin")

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	bestand, err := repository.LadeLUSDBestand(ctx, tx)
	if err != nil {
		t.Fatalf("repository.LadeLUSDBestand: %v", err)
	}

	var sahSchueler, sahKollegen bool
	for _, b := range bestand {
		switch b.ID {
		case schuelerID:
			sahSchueler = true
		case kollegeID:
			sahKollegen = true
		}
	}
	if !sahSchueler {
		t.Error("der Schüler fehlt im Bestand — dann erkennt der Abgleich Klassenwechsel " +
			"und Abgänger nicht mehr; die Einschränkung greift zu weit")
	}
	if sahKollegen {
		t.Error("die Lehrkraft steht im LUSD-Bestand — der nächste Import, der sie nicht " +
			"kennt, würde sie zum Abgänger machen und später ihren Namen anonymisieren")
	}
}

// TestKollegeIstFuerDenAbgleichUnsichtbar: Die echten Schreibwege des Abgleichs laufen
// über die Sicht `schueler` (UPDATE schueler SET ... WHERE id = ...). Seit Migration 124
// zeigt die Sicht nur Schüler — eine Lehrkraft ist für sie also nicht verboten, sondern
// nicht vorhanden. Die Anweisung trifft null Zeilen und lässt die Zeile unverändert.
//
// Das ist stärker als ein Abbruch: Der Abgleich kann einen Kollegen nicht einmal
// versehentlich adressieren, und der Import läuft für die echten Abgänger weiter. Geprüft
// wird deshalb am Zustand der Zeile, nicht an einem Fehler — ein Test, der hier einen
// Fehler erwartet, würde die Sicht für einen Defekt halten.
func TestKollegeIstFuerDenAbgleichUnsichtbar(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()

	kollegeID := leserZeile(t, "lehrkraft", "Ulf", "Unberuehrt")

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if err := repository.SperreAbgaenger(ctx, tx, kollegeID, "Automatisierte Ehemaligen-Sperre"); err != nil {
		t.Fatalf("repository.SperreAbgaenger: %v", err)
	}
	if err := repository.AnonymisiereAbgaenger(ctx, tx, kollegeID); err != nil {
		t.Fatalf("repository.AnonymisiereAbgaenger: %v", err)
	}

	var abgaenger, gesperrt bool
	var vorname string
	var anonymisiert *string
	if err := tx.QueryRow(ctx,
		`SELECT ist_abgaenger, ist_gesperrt, vorname, anonymized_at::text FROM leser WHERE id = $1`,
		kollegeID).Scan(&abgaenger, &gesperrt, &vorname, &anonymisiert); err != nil {
		t.Fatalf("Zeile lesen: %v", err)
	}
	if abgaenger || gesperrt || anonymisiert != nil || vorname != "Ulf" {
		t.Errorf("die Lehrkraft wurde angefasst: abgaenger=%v gesperrt=%v vorname=%q anonymisiert=%v",
			abgaenger, gesperrt, vorname, anonymisiert)
	}
}

// TestKollegeWirdAuchDirektNichtAnonymisiert: die Schranke dahinter. Die Sicht schützt
// jeden Weg, der über sie läuft — ein Reparaturskript oder eine künftige Abfrage auf
// `leser` läuft nicht über sie. Dann greift der CHECK.
//
// Beide Schranken, weil die eine die andere nicht ersetzt: Die Sicht macht den Kollegen
// unerreichbar, der CHECK macht den Zustand unmöglich. Als ehemalig markiert darf ein Kollege
// sein (SetzeEhemalig); anonymisiert wird er auch dann nicht.
func TestKollegeWirdAuchDirektNichtAnonymisiert(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()

	kollegeID := leserZeile(t, "liv", "Lea", "Liv")
	// Die Gegenprobe läuft mit: Bei einem Schüler geht genau dasselbe UPDATE durch. Ohne sie
	// könnte der CHECK auch aus einem anderen Grund gegriffen haben.
	schuelerID := leserZeileSchueler(t, "S-CHK-1", "Sven", "Schueler", "9b")

	for _, zuweisung := range []string{
		`ist_abgaenger = true, anonymized_at = NOW()`,
		`lusd_id = 'CHK-4711'`,
	} {
		_, err := pool.Exec(ctx, `UPDATE leser SET `+zuweisung+` WHERE id = $1`, kollegeID)
		switch {
		case err == nil:
			t.Errorf("UPDATE leser SET %s ging an einer LiV durch — der CHECK fehlt", zuweisung)
		case !strings.Contains(err.Error(), "chk_leser_lusd_anonymisierung_nur_schueler"):
			t.Errorf("UPDATE leser SET %s: Abbruch kam, aber von anderer Stelle: %v", zuweisung, err)
		}
		if _, err := pool.Exec(ctx, `UPDATE leser SET `+zuweisung+` WHERE id = $1`, schuelerID); err != nil {
			t.Errorf("UPDATE leser SET %s scheitert auch beim Schüler (%v) — der CHECK "+
				"verbietet mehr als die Art", zuweisung, err)
		}
	}
}

// TestNachtJobFasstKollegenNichtAn: Die nächtliche Anonymisierung hat zwei Zweige. Der eine
// hängt an „ist Abgänger", und ein Kollege ist es, sobald ihn jemand als ehemalig markiert. Der
// andere hängt allein am Papierkorb (deleted_at). Beide fragen nach der Art.
//
// Fragten sie nicht, wäre es doppelt schlimm: Der Job würde den Kollegen anonymisieren wollen,
// der CHECK verbietet es, das UPDATE bricht ab — und damit fällt der ganze Lauf aus. Eine
// einzige Kollegenzeile hätte die Anonymisierung für alle echten Abgänger stillgelegt, Nacht
// für Nacht, mit einer Zeile im Protokoll.
//
// Geprüft wird an der einen Quelle der Frist (repository.PraedikatAnonymisierung) — der
// Bedingung, die auch der Wächter der Selbstprüfung stellt.
func TestNachtJobFasstKollegenNichtAn(t *testing.T) {
	bedingung := repository.PraedikatAnonymisierung(90, 0)
	for _, fall := range []struct{ name, barcode, zuweisung string }{
		{"im Papierkorb", "S-PK-1", `deleted_at = NOW() - interval '400 days'`},
		{"als ehemalig markiert", "S-PK-2", `ist_abgaenger = true, abgaenger_seit = NOW() - interval '400 days'`},
	} {
		t.Run(fall.name, func(t *testing.T) {
			pruefeNachtJobOhneKollegen(t, bedingung, fall.barcode, fall.zuweisung)
		})
	}
}

// pruefeNachtJobOhneKollegen bringt eine Lehrkraft und einen Schüler in denselben Stand, lange
// genug her, dass die Frist abgelaufen ist, und hält die Bedingung des Laufs an beide.
func pruefeNachtJobOhneKollegen(t *testing.T, bedingung repository.Loeschbedingung, barcode, zuweisung string) {
	t.Helper()
	pool := pgtest.Pool(t)
	ctx := context.Background()

	kollegeID := leserZeile(t, "lehrkraft", "Paul", "Papierkorb")
	schuelerID := leserZeileSchueler(t, barcode, "Sina", "Schluss", "10a")
	for _, id := range []string{kollegeID, schuelerID} {
		if _, err := pool.Exec(ctx, `UPDATE leser SET `+zuweisung+` WHERE id = $1`, id); err != nil {
			t.Fatalf("UPDATE leser SET %s: %v", zuweisung, err)
		}
	}

	trifft := func(id string) bool {
		args := append(append([]any{}, bedingung.Args...), id)
		var anzahl int
		// `FROM leser AS schueler` — zwei Gründe. Die Bedingung ist gegen eine Relation
		// namens schueler geschrieben (sie qualifiziert Unterabfragen mit
		// `schueler.id`), und geprüft werden soll ihr eigener Filter: Auf der Sicht
		// `schueler` wäre die Lehrkraft ohnehin unsichtbar, und der Test wäre auch dann
		// grün, wenn die Bedingung selbst nichts einschränkt.
		abfrage := `SELECT count(*) FROM leser AS schueler WHERE id = $` +
			strconv.Itoa(len(args)) + ` AND (` + bedingung.Where + `)`
		if err := pool.QueryRow(ctx, abfrage, args...).Scan(&anzahl); err != nil {
			t.Fatalf("Bedingung prüfen: %v", err)
		}
		return anzahl > 0
	}

	// Gegenprobe zuerst: Trifft die Bedingung überhaupt etwas? Ohne sie könnte dieser
	// Test auch dann grün sein, wenn er gar nichts misst.
	if !trifft(schuelerID) {
		t.Fatal("die Bedingung trifft nicht einmal den Schüler — der Test " +
			"misst nichts, statt etwas zu beweisen")
	}
	if trifft(kollegeID) {
		t.Error("die nächtliche Anonymisierung würde die Lehrkraft erfassen — das UPDATE " +
			"scheitert am CHECK, und damit fällt der ganze Lauf aus")
	}
}
