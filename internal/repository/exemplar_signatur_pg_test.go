package repository_test

import (
	"context"
	"os"
	"testing"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Die eigene Signatur eines Exemplars gilt überall, wo das Programm nach Signatur sucht, sortiert,
// zählt oder druckt (repository.sqlExemplarSignatur): Fünf von dreißig „Andorra“ im Klassensatz-Regal
// stehen dort auf dem Etikett, in der Signaturen-Liste, in der Regalansicht, in der Suche und in der
// Inventur nach Regal, die übrigen weiter unter der Signatur des Titels.

// signaturDerTheke liest die Signatur, die die Theke zu einem Barcode nennt.
func signaturDerTheke(t *testing.T, pool *pgxpool.Pool, barcode string) string {
	t.Helper()
	e, err := repository.NewKatalogAbfragen(pool).FindeExemplar(context.Background(), barcode)
	if err != nil {
		t.Fatalf("FindeExemplar %s: %v", barcode, err)
	}
	return e.Signatur
}

// setzeSignatur gibt Exemplaren eine Signatur über den Weg der Buchakte und liefert die Zahl der
// geänderten.
func setzeSignatur(t *testing.T, pool *pgxpool.Pool, signatur string, ids ...string) int {
	t.Helper()
	n, err := repository.SetzeExemplarSignatur(context.Background(), pool, repository.SignaturAenderung{
		ExemplarIDs: ids, Signatur: signatur, BearbeiterID: testdaten.LegeBearbeiterAn(t, pool)})
	if err != nil {
		t.Fatalf("SetzeExemplarSignatur %q: %v", signatur, err)
	}
	return n
}

func TestExemplarSignatur_GiltUeberall(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	andorra := testdaten.LegeTitelMitSignaturAn(t, pool, "Andorra", "Pa / Fri")
	physiker := testdaten.LegeTitelMitSignaturAn(t, pool, "Die Physiker", "Pa / Dür")
	for _, b := range []string{"SIG-A1", "SIG-A2", "SIG-A3"} {
		testdaten.LegeExemplarAn(t, pool, andorra, b, true, "")
	}
	k1 := testdaten.LegeExemplarAn(t, pool, andorra, "SIG-K1", true, "")
	k2 := testdaten.LegeExemplarAn(t, pool, andorra, "SIG-K2", true, "")
	testdaten.LegeExemplarAn(t, pool, physiker, "SIG-P1", true, "")

	if n := setzeSignatur(t, pool, "  KS 11 / Fri ", k1, k2); n != 2 {
		t.Fatalf("Signatur ändern: %d geändert, erwartet 2", n)
	}

	// Etikett und Theke nennen die des Exemplars, die übrigen die des Titels.
	felder, err := repository.LadeEtikettServerfelderZuBarcodes(ctx, pool, []string{"SIG-K1", "SIG-A1"})
	if err != nil {
		t.Fatal(err)
	}
	if felder["SIG-K1"].Signatur != "KS 11 / Fri" || felder["SIG-A1"].Signatur != "Pa / Fri" {
		t.Errorf("Etikett: K1 %q, A1 %q, erwartet „KS 11 / Fri“ und „Pa / Fri“", felder["SIG-K1"].Signatur, felder["SIG-A1"].Signatur)
	}
	if got := signaturDerTheke(t, pool, "SIG-K2"); got != "KS 11 / Fri" {
		t.Errorf("Theke: K2 trägt %q, erwartet „KS 11 / Fri“", got)
	}

	// Die Signaturen-Liste zählt jedes Exemplar unter seiner, den Titel unter beiden.
	gruppen, err := repository.LadeSignaturGruppen(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	jeSignatur := map[string]repository.SignaturGruppe{}
	for _, g := range gruppen {
		jeSignatur[g.Signatur] = g
	}
	if g := jeSignatur["KS 11"]; g.Titel != 1 || g.Exemplare != 2 {
		t.Errorf("Liste „KS 11“: %d Titel, %d Exemplare, erwartet 1 und 2", g.Titel, g.Exemplare)
	}
	if g := jeSignatur["Pa"]; g.Titel != 2 || g.Exemplare != 4 {
		t.Errorf("Liste „Pa“: %d Titel, %d Exemplare, erwartet 2 und 4", g.Titel, g.Exemplare)
	}

	// Die Regalansicht zeigt „Andorra“ unter beiden Adressen mit den Exemplaren dort.
	pruefeRegal(t, pool, "KS 11", map[string]int{"KS 11 / Fri": 2})
	pruefeRegal(t, pool, "Pa", map[string]int{"Pa / Fri": 3, "Pa / Dür": 1})

	// Die Suche findet den Titel über die Signatur seiner Exemplare.
	treffer, err := repository.NewKatalogAbfragen(pool).FindeTitel(ctx, "KS 11")
	if err != nil {
		t.Fatal(err)
	}
	if len(treffer) != 1 || treffer[0].ID != andorra {
		t.Errorf("Suche „KS 11“: %d Treffer, erwartet „Andorra“", len(treffer))
	}

	// Die Katalogliste nennt die eigenen Signaturen mit ihren Zahlen und Standorten (Bücherliste, Suche
	// im Browser). Ein Standort zählt beim Titel und bei der Signatur seines Exemplars.
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET standort = 'Lehrerschrank' WHERE id = $1`, k1); err != nil {
		t.Fatal(err)
	}
	liste, err := repository.NewTitelAbfragen(pool).LadeTitelNachIDs(ctx, []string{andorra, physiker})
	if err != nil {
		t.Fatal(err)
	}
	for _, titel := range liste {
		var want []repository.SignaturBestand
		if titel.ID == andorra {
			want = []repository.SignaturBestand{{Signatur: "KS 11 / Fri", Gesamt: 2, Verfuegbar: 2,
				Standorte: []repository.StandortZahl{{Standort: "Lehrerschrank", Anzahl: 1}}}}
		}
		if diff := cmp.Diff(want, titel.Signaturen); diff != "" {
			t.Errorf("%s: eigene Signaturen in der Katalogliste (-erwartet +ist):\n%s", titel.Titel, diff)
		}
	}
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET standort = NULL WHERE id = $1`, k1); err != nil {
		t.Fatal(err)
	}

	// Die Inventur nach Regal erwartet die Exemplare an ihrem Platz.
	pruefeInventur(t, pool, "KS 11", 2)
	pruefeInventur(t, pool, "Pa", 4)

	// Ändert sich die Signatur des Titels, behalten die beiden ihre.
	if _, err := repository.SetzeTitelSignatur(ctx, pool, andorra, "Pa / Frisch"); err != nil {
		t.Fatal(err)
	}
	if k, a := signaturDerTheke(t, pool, "SIG-K1"), signaturDerTheke(t, pool, "SIG-A1"); k != "KS 11 / Fri" || a != "Pa / Frisch" {
		t.Errorf("nach der Änderung am Titel: K1 %q, A1 %q, erwartet „KS 11 / Fri“ und „Pa / Frisch“", k, a)
	}

	// Leer, oder gleich der des Titels, nimmt die eigene weg: Das Exemplar folgt wieder dem Titel.
	if n := setzeSignatur(t, pool, "", k1); n != 1 {
		t.Errorf("leer: %d geändert, erwartet 1", n)
	}
	if n := setzeSignatur(t, pool, "Pa / Frisch", k1, k2); n != 1 {
		t.Errorf("gleich der des Titels: %d geändert, erwartet 1 (K1 trug schon keine)", n)
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM buecher_exemplare WHERE signatur IS NOT NULL`); n != 0 {
		t.Errorf("%d Exemplare tragen noch eine eigene Signatur, erwartet 0", n)
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM audit_log WHERE kontext = 'Signatur geändert'`); n != 4 {
		t.Errorf("Protokoll: %d Einträge, erwartet 4", n)
	}
}

// Ein ausgesondertes Exemplar trägt keine Signatur mehr, wie es keinen Standort mehr vorschlägt: Seine
// eigene stand sonst als leere Zeile in Liste und Regal und hielt das Löschen ihres Namens auf.
func TestExemplarSignatur_AusgesondertesTraegtKeine(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	andorra := testdaten.LegeTitelMitSignaturAn(t, pool, "Andorra", "Pa / Fri")
	testdaten.LegeExemplarAn(t, pool, andorra, "AUS-A1", true, "")
	k1 := testdaten.LegeExemplarAn(t, pool, andorra, "AUS-K1", true, "")
	setzeSignatur(t, pool, "KS 99 / Fri", k1)
	if err := repository.BenenneSignatur(ctx, pool, "KS 99", "Klassensatz"); err != nil {
		t.Fatalf("eine Signatur am Exemplar benennen: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare
		SET ist_ausgesondert = true, ist_ausleihbar = false, aussonderung_grund = 'AUSSORTIERT' WHERE id = $1`, k1); err != nil {
		t.Fatal(err)
	}

	gruppen, err := repository.LadeSignaturGruppen(ctx, pool)
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range gruppen {
		if g.Signatur == "KS 99" && (g.Titel != 0 || g.Exemplare != 0) {
			t.Errorf("Liste „KS 99“: %d Titel, %d Exemplare, erwartet nur den Namen", g.Titel, g.Exemplare)
		}
	}
	pruefeRegal(t, pool, "KS 99", map[string]int{})
	if err := repository.LoescheSignatur(ctx, pool, "KS 99"); err != nil {
		t.Errorf("den Namen einer Signatur löschen, die nur ein ausgesondertes Exemplar trägt: %v", err)
	}
	if err := repository.LegeSignaturAn(ctx, pool, "KS 99", "Neu"); err != nil {
		t.Errorf("dieselbe Signatur neu anlegen: %v", err)
	}
	if err := repository.LoescheSignatur(ctx, pool, "KS 99"); err != nil {
		t.Fatal(err)
	}
}

// pruefeRegal vergleicht die Regalansicht einer Adresse: je Aufschrift die Zahl der Exemplare.
func pruefeRegal(t *testing.T, pool *pgxpool.Pool, adresse string, soll map[string]int) {
	t.Helper()
	zeilen, err := repository.LadeTitelUnterSignatur(context.Background(), pool, adresse, 50, false)
	if err != nil {
		t.Fatal(err)
	}
	ist := map[string]int{}
	for _, z := range zeilen {
		ist[z.Signatur] = z.Exemplare
	}
	if len(ist) != len(soll) {
		t.Errorf("Regal %q: %v, erwartet %v", adresse, ist, soll)
	}
	for s, n := range soll {
		if ist[s] != n {
			t.Errorf("Regal %q: %q mit %d Exemplaren, erwartet %d", adresse, s, ist[s], n)
		}
	}
}

// pruefeInventur legt einen Lauf über eine Signatur an, zählt, was er erwartet, und schließt ihn
// wieder, damit der nächste nicht überlappt.
func pruefeInventur(t *testing.T, pool *pgxpool.Pool, signatur string, erwartet int) {
	t.Helper()
	ctx := context.Background()
	inventur := repository.NewInventurAbfragen(pool)
	lauf, err := inventur.LegeLaufAn(ctx, "signature", repository.InventurBereich{Signatur: &signatur, Genau: true}, "", "")
	if err != nil {
		t.Fatalf("Lauf %q anlegen: %v", signatur, err)
	}
	stand, err := inventur.ZaehleStand(ctx, lauf.ID, lauf.Bereich())
	if err != nil {
		t.Fatal(err)
	}
	if stand.Erwartet != erwartet {
		t.Errorf("Inventur %q erwartet %d Exemplare, erwartet %d", signatur, stand.Erwartet, erwartet)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM inventur_sessions WHERE id = $1`, lauf.ID); err != nil {
		t.Fatal(err)
	}
}

// Migration 204 gibt den Exemplaren ihre Signatur aus der bisherigen Bibliothekssoftware zurück, wo sie weder die häufigste ihres
// Titels noch die heutige des Titels ist. Die mit der häufigsten folgen weiter dem Titel, auch wenn
// er von Hand eine andere bekam; bei Gleichstand gilt die kleinere als die häufigste.
func TestExemplarSignatur_Migration204(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	exemplar := func(titel, barcode, altsoftware string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO buecher_exemplare (titel_id, barcode_id, erweiterte_eigenschaften)
			VALUES ($1, $2, jsonb_build_object('altsoftware_signatur', $3::text)) RETURNING id`, titel, barcode, altsoftware).Scan(&id); err != nil {
			t.Fatalf("Exemplar %s: %v", barcode, err)
		}
		return id
	}
	andorra := testdaten.LegeTitelMitSignaturAn(t, pool, "Andorra", "Pa / Fri")
	mehrheit := []string{exemplar(andorra, "M-A1", "Pa / Fri"), exemplar(andorra, "M-A2", "Pa / Fri"), exemplar(andorra, "M-A3", "Pa / Fri")}
	klassensatz := exemplar(andorra, "M-K1", " KS 11 / Fri ")
	// Von Hand umbenannt: Die häufigste folgt dem Titel, die seltene kommt zurück.
	umbenannt := testdaten.LegeTitelMitSignaturAn(t, pool, "Homo faber", "Neu / Fri")
	alt := []string{exemplar(umbenannt, "M-U1", "Alt / Fri"), exemplar(umbenannt, "M-U2", "Alt / Fri")}
	selten := exemplar(umbenannt, "M-U3", "KS 2 / Fri")
	// Gleichstand: „A“ ist die kleinere; „B“ kommt zurück. Gleicht eine seltene der des Titels, bleibt sie weg.
	gleich := testdaten.LegeTitelMitSignaturAn(t, pool, "Stiller", "B")
	gleichA, gleichB := exemplar(gleich, "M-G1", "A"), exemplar(gleich, "M-G2", "B")
	// Wer schon eine eigene trägt, behält sie; ein Exemplar ohne Angabe aus der bisherigen Bibliothekssoftware bleibt ohne.
	eigene := exemplar(andorra, "M-E1", "Ga / Fri")
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET signatur = 'Hand / Fri' WHERE id = $1`, eigene); err != nil {
		t.Fatal(err)
	}
	ohne := testdaten.LegeExemplarAn(t, pool, andorra, "M-O1", true, "")

	migration, err := os.ReadFile("../../migrations/204_signatur_je_exemplar.sql")
	if err != nil {
		t.Fatal(err)
	}
	for lauf := 1; lauf <= 2; lauf++ { // idempotent
		if _, err := pool.Exec(ctx, string(migration)); err != nil {
			t.Fatalf("Migration, Lauf %d: %v", lauf, err)
		}
	}

	soll := map[string]string{klassensatz: "KS 11 / Fri", selten: "KS 2 / Fri", gleichA: "", gleichB: "", eigene: "Hand / Fri", ohne: ""}
	for _, id := range append(mehrheit, alt...) {
		soll[id] = ""
	}
	for id, want := range soll {
		var got, barcode string
		if err := pool.QueryRow(ctx, `SELECT coalesce(signatur, ''), barcode_id FROM buecher_exemplare WHERE id = $1`, id).
			Scan(&got, &barcode); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: eigene Signatur %q, erwartet %q", barcode, got, want)
		}
	}
}
