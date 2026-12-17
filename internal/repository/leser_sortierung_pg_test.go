package repository

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
)

// Die Sortierung der Leserliste am echten Postgres.
//
// Zwei Dinge prüft der Test, und das zweite ist das wichtigere:
//
//  1. Jede erlaubte Spalte ändert die Reihenfolge wirklich, in beide Richtungen.
//  2. Das Kollegium bleibt in der Leserdatei oben, auch wenn nach Namen sortiert wird.
//     Das ist der Schutz gegen die Kappung bei 500 Zeilen: Ohne diesen Schlüssel stünde
//     ein Kollege bei 875 Schülern unter „Z" und wäre lautlos nicht mehr in der Liste.
//     Eine Sortierfunktion, die die Reihenfolge aufhebt, nimmt den Schutz mit.
func TestLeserSortierung(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()

	// Die Namen sind so gewählt, dass Klasse und Name gegenläufig sortieren: Wer nach
	// Klasse sortiert, bekommt eine andere Reihenfolge als wer nach Namen sortiert.
	// Sonst wäre der Test blind gegen eine Sortierung, die immer dasselbe tut.
	legeSuchSchuelerAn(t, pool, "SORT-1", "Anna", "Zeidler") // Klasse 05F1
	legeSuchSchuelerAn(t, pool, "SORT-2", "Bodo", "Ahrens")  // Klasse 05F1
	legeSuchSchuelerAn(t, pool, "SORT-3", "Clara", "Maier")  // Klasse 05F1
	legeSuchLeserAn(t, pool, "SORT-4", "Detlef", "Bauer", "lehrkraft")

	if _, err := pool.Exec(ctx, `
		UPDATE leser SET klasse = CASE barcode_id
			WHEN 'SORT-1' THEN '05F1' WHEN 'SORT-2' THEN '07B' WHEN 'SORT-3' THEN '09G' END
		WHERE barcode_id IN ('SORT-1','SORT-2','SORT-3')`); err != nil {
		t.Fatalf("Klassen setzen: %v", err)
	}

	repo := NewLeserAbfragen(pool)
	namen := func(t *testing.T, sortierung LeserSortierung) []string {
		t.Helper()
		zeilen, err := repo.LadeLeserListe(ctx, nil, "SORT", sortierung)
		if err != nil {
			t.Fatalf("LadeLeserListe: %v", err)
		}
		var out []string
		for _, z := range zeilen {
			out = append(out, z.Nachname)
		}
		return out
	}
	gleich := func(t *testing.T, was string, ist, soll []string) {
		t.Helper()
		if len(ist) != len(soll) {
			t.Fatalf("%s: %v, erwartet %v", was, ist, soll)
		}
		for i := range soll {
			if ist[i] != soll[i] {
				t.Errorf("%s: %v, erwartet %v", was, ist, soll)
				return
			}
		}
	}

	// Kollegium (Bauer) steht in jedem Fall vorn — der Schutz gegen die Kappung, und
	// eine Regel, die der Benutzer sieht. Für die Vorgabe wird nur das geprüft: Welche
	// Reihenfolge der Suchrang innerhalb der Gruppen wählt, ist nicht Sache dieses
	// Tests (die Zeilen hier sind über ihren Barcode gefunden, nicht über den Namen).
	for _, sortierung := range []LeserSortierung{
		{},
		{Spalte: SortiereName},
		{Spalte: SortiereName, Absteigend: true},
		{Spalte: SortiereKlasse},
		{Spalte: SortiereKlasse, Absteigend: true},
		{Spalte: SortiereAusgeliehen},
	} {
		if erste := namen(t, sortierung)[0]; erste != "Bauer" {
			t.Errorf("Sortierung %+v: erste Zeile %q, erwartet die Lehrkraft Bauer — "+
				"das Kollegium muss oben bleiben, sonst fällt es bei 875 Schülern aus "+
				"der gekappten Liste", sortierung, erste)
		}
	}

	gleich(t, "nach Name aufsteigend",
		namen(t, LeserSortierung{Spalte: SortiereName}),
		[]string{"Bauer", "Ahrens", "Maier", "Zeidler"})

	gleich(t, "nach Name absteigend",
		namen(t, LeserSortierung{Spalte: SortiereName, Absteigend: true}),
		[]string{"Bauer", "Zeidler", "Maier", "Ahrens"})

	// Nach Klasse: 05F1 (Zeidler), 07B (Ahrens), 09G (Maier) — gegenläufig zum Namen.
	gleich(t, "nach Klasse aufsteigend",
		namen(t, LeserSortierung{Spalte: SortiereKlasse}),
		[]string{"Bauer", "Zeidler", "Ahrens", "Maier"})

	gleich(t, "nach Klasse absteigend",
		namen(t, LeserSortierung{Spalte: SortiereKlasse, Absteigend: true}),
		[]string{"Bauer", "Maier", "Ahrens", "Zeidler"})

	// Die Spalte „Geliehene Bücher" — ohne Ausleihen sortiert sie nach dem zweiten
	// Schlüssel (Name), und genau das ist die Zusicherung: eine stabile Reihenfolge
	// statt der, die Postgres gerade liefert.
	gleich(t, "nach Ausleihzahl (alle 0 → Name)",
		namen(t, LeserSortierung{Spalte: SortiereAusgeliehen}),
		[]string{"Bauer", "Ahrens", "Maier", "Zeidler"})
}

// Eine unbekannte Spalte ist nicht erlaubt — die Prüfung sitzt im Typ, nicht erst im SQL.
func TestLeserSortierungIstErlaubt(t *testing.T) {
	for _, f := range []struct {
		spalte LeserSortierspalte
		soll   bool
	}{
		{SortiereKartei, true},
		{SortiereName, true},
		{SortiereKlasse, true},
		{SortiereAusgeliehen, true},
		{SortiereStatus, true},
		{SortiereAbgang, true},
		{SortiereSperre, true},
		{"nachname", false},
		{"s.nachname; DROP TABLE leser", false},
		{"ausgeliehen_anzahl", false},
	} {
		if ist := (LeserSortierung{Spalte: f.spalte}).IstErlaubt(); ist != f.soll {
			t.Errorf("Erlaubt(%q) = %v, erwartet %v", f.spalte, ist, f.soll)
		}
	}
}

// Status und Sperr-Status am echten Postgres. Die Fälle stehen in testdata/leser_status.json,
// und dieselbe Datei prüft die Anzeige (sperrStatus.test.js): So ordnet der Server nach der
// Regel, nach der die Liste den Status zeigt. Das Kollegium bleibt auch hier vorn.
func TestLeserSortierung_NachStatus(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()

	roh, err := os.ReadFile("testdata/leser_status.json")
	if err != nil {
		t.Fatalf("Fälle lesen: %v", err)
	}
	var faelle []struct {
		Fall         string `json:"fall"`
		Art          string `json:"art"`
		IstGesperrt  bool   `json:"ist_gesperrt"`
		VonHand      bool   `json:"is_manually_blocked"`
		Ueberfaellig bool   `json:"ueberfaellig"`
		Status       string `json:"status"`
		Sperre       bool   `json:"sperre"`
	}
	if err := json.Unmarshal(roh, &faelle); err != nil {
		t.Fatalf("Fälle lesen: %v", err)
	}

	rang := map[string]int{"ueberfaellig": 0, "gesperrt": 1, "ok": 2}
	type zeile struct {
		nachname string
		gruppe   int // 0 Kollegium, 1 Schüler
		rang     int // nach Status
		sperre   int // nach Sperre: 0 gesperrt, 1 frei
	}
	exemplare := legeSignaturMitExemplarenAn(t, pool, "STAT-SIG", len(faelle))
	var faelleSoll []zeile
	for i, f := range faelle {
		nachname := fmt.Sprintf("Status%02d", i)
		barcode := fmt.Sprintf("STAT-%02d", i)
		z := zeile{nachname: nachname, gruppe: 1, sperre: 1}
		if f.Sperre {
			z.sperre = 0
		}
		var id string
		if f.Art == "schueler" {
			id = legeSuchSchuelerAn(t, pool, barcode, "Fall", nachname)
		} else {
			id = legeSuchLeserAn(t, pool, barcode, "Fall", nachname, f.Art)
			z.gruppe = 0
		}
		// Eine Sperre braucht einen Grund (chk_schueler_block_reason).
		if _, err := pool.Exec(ctx, `UPDATE leser SET ist_gesperrt = $2, is_manually_blocked = $3,
			block_reason = CASE WHEN $2 OR $3 THEN 'Test' END WHERE id = $1`,
			id, f.IstGesperrt, f.VonHand); err != nil {
			t.Fatalf("%s: Sperre setzen: %v", f.Fall, err)
		}
		if f.Ueberfaellig {
			if _, err := pool.Exec(ctx, `INSERT INTO ausleihen (exemplar_id, schueler_id, rueckgabe_frist)
				VALUES ($1, $2, CURRENT_DATE - 3)`, exemplare[i], id); err != nil {
				t.Fatalf("%s: Ausleihe anlegen: %v", f.Fall, err)
			}
		}
		var ok bool
		if z.rang, ok = rang[f.Status]; !ok {
			t.Fatalf("%s: unbekannter Status %q", f.Fall, f.Status)
		}
		faelleSoll = append(faelleSoll, z)
	}

	repo := NewLeserAbfragen(pool)
	for _, spalte := range []LeserSortierspalte{SortiereStatus, SortiereSperre} {
		for _, absteigend := range []bool{false, true} {
			soll := slices.Clone(faelleSoll)
			slices.SortStableFunc(soll, func(a, b zeile) int {
				ra, rb := a.rang, b.rang
				if spalte == SortiereSperre {
					ra, rb = a.sperre, b.sperre
				}
				if absteigend {
					ra, rb = rb, ra
				}
				return cmp.Or(cmp.Compare(a.gruppe, b.gruppe), cmp.Compare(ra, rb), cmp.Compare(a.nachname, b.nachname))
			})
			zeilen, err := repo.LadeLeserListe(ctx, nil, "STAT", LeserSortierung{Spalte: spalte, Absteigend: absteigend})
			if err != nil {
				t.Fatalf("LadeLeserListe: %v", err)
			}
			var ist, sollNamen []string
			for _, z := range zeilen {
				ist = append(ist, z.Nachname)
			}
			for _, z := range soll {
				sollNamen = append(sollNamen, z.nachname)
			}
			if !slices.Equal(ist, sollNamen) {
				t.Errorf("nach %s, absteigend=%v: %v, erwartet %v", spalte, absteigend, ist, sollNamen)
			}
		}
	}
}

// Die Vorgabe der Datenbank ordnet nach Bytes: „Öztürk“ hinter „Zimmermann“ und „10a“ vor „5a“.
// Leserliste und Thekensuche ordnen wie die übrigen Listen in der Kollation deutsch.
func TestLeserSortierung_DeutscheReihenfolge(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	legeSuchSchuelerAn(t, pool, "UML-1", "Umlauttest", "Zimmermann")
	legeSuchSchuelerAn(t, pool, "UML-2", "Umlauttest", "Öztürk")
	legeSuchSchuelerAn(t, pool, "UML-3", "Umlauttest", "Otto")
	if _, err := pool.Exec(ctx, `UPDATE leser SET klasse = CASE barcode_id
		WHEN 'UML-1' THEN '5a' WHEN 'UML-2' THEN '10a' WHEN 'UML-3' THEN '10a' END
		WHERE barcode_id LIKE 'UML-%'`); err != nil {
		t.Fatalf("Klassen setzen: %v", err)
	}
	repo := NewLeserAbfragen(pool)
	liste := func(sortierung LeserSortierung) []string {
		t.Helper()
		zeilen, err := repo.LadeLeserListe(ctx, nil, "UML", sortierung)
		if err != nil {
			t.Fatalf("LadeLeserListe: %v", err)
		}
		var out []string
		for _, z := range zeilen {
			out = append(out, z.Nachname)
		}
		return out
	}
	if ist, soll := liste(LeserSortierung{Spalte: SortiereName}), []string{"Otto", "Öztürk", "Zimmermann"}; !slices.Equal(ist, soll) {
		t.Errorf("Leserliste nach Name: %v, erwartet %v", ist, soll)
	}
	if ist, soll := liste(LeserSortierung{Spalte: SortiereKlasse}), []string{"Zimmermann", "Otto", "Öztürk"}; !slices.Equal(ist, soll) {
		t.Errorf("Leserliste nach Klasse: %v, erwartet %v (5a vor 10a)", ist, soll)
	}

	treffer, _, err := repo.FindeUnscharf(ctx, "Umlauttest", 10)
	if err != nil {
		t.Fatalf("FindeUnscharf: %v", err)
	}
	var namen []string
	for _, l := range treffer {
		namen = append(namen, l.Nachname)
	}
	if soll := []string{"Otto", "Öztürk", "Zimmermann"}; !slices.Equal(namen, soll) {
		t.Errorf("Thekensuche: %v, erwartet %v", namen, soll)
	}
}
