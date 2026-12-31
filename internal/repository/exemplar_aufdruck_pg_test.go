package repository

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"

	"bibliothek/internal/testdaten"
)

// Auf einem Etikett aus der bisherigen Bibliothekssoftware steht die kurze Nummer, gespeichert ist der
// ganze Strichcode. Die Nummern sind erfunden, die Bibliotheken heißen 123 und 456.
func TestFindeStrichcodesMitAufdruck(t *testing.T) {
	pool := pgTestPool(t)
	testdaten.LeereBestandsdaten(t, pool)
	titelID := testdaten.LegeTitelAn(t, pool, "Aufdruck")
	for _, barcode := range []string{
		"7688700012351", "7688700045656", // beide 76887
		"7688700012368",          // 768870, ebenso aufgefüllt
		"1984000012340",          // 1984
		"2345670012366", "91524", // falsche Prüfziffer; eine Nummer ohne Etikett
		"B-00100",
	} {
		testdaten.LegeExemplarAn(t, pool, titelID, barcode, true, "")
	}

	for _, f := range []struct {
		nummer string
		want   []string
	}{
		{"76887", []string{"7688700012351", "7688700045656"}},
		{"768870", []string{"7688700012368"}},
		{"1984", []string{"1984000012340"}},
		{"198", nil},
		{"234567", nil},
		{"91524", nil},
		{"076887", nil},
		{"7688700012351", nil},
		{"B-00100", nil},
		{"", nil},
	} {
		strichcodes, err := NewKatalogAbfragen(pool).FindeStrichcodesMitAufdruck(t.Context(), f.nummer)
		if err != nil {
			t.Fatalf("FindeStrichcodesMitAufdruck(%q): %v", f.nummer, err)
		}
		if len(strichcodes)+len(f.want) > 0 && !cmp.Equal(strichcodes, f.want) {
			t.Errorf("FindeStrichcodesMitAufdruck(%q) = %q, erwartet %q", f.nummer, strichcodes, f.want)
		}
	}
}

// Bildschirm und Papier zeigen die gedruckte Nummer, und nach ihr stehen mehrere Bücher eines Titels
// untereinander: 8123 vor 45210, dahinter die Nummern des Programms.
func TestExemplare_StehenNachIhrerGedrucktenNummer(t *testing.T) {
	pool := pgTestPool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx, tag := t.Context(), time.Date(2026, time.May, 4, 0, 0, 0, 0, time.UTC)
	titelID := testdaten.LegeTitelAn(t, pool, "Klassensatz")
	leserID := testdaten.LegeLeserAn(t, pool, "L-AUFDRUCK-1", "Lea", "Lehrkraft", "lehrkraft")
	want := []string{"8123000012346", "4521000012351", "4521100012350", "1012340012369", "B-00100"}
	for _, i := range []int{4, 3, 0, 2, 1} {
		id := testdaten.LegeExemplarAn(t, pool, titelID, want[i], true, "")
		if _, err := pool.Exec(ctx, `INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist) VALUES ($1, $2, $3, $4)`,
			id, leserID, tag, tag.AddDate(1, 0, 0)); err != nil {
			t.Fatalf("Ausleihe anlegen: %v", err)
		}
	}
	pruefe := func(wo string, got []string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", wo, err)
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Errorf("%s (-erwartet +bekommen):\n%s", wo, diff)
		}
	}
	exemplare, err := LadeExemplareDesTitels(ctx, pool, titelID)
	pruefe("Buchakte", barcodes(exemplare, func(e TitelExemplar) string { return e.BarcodeID }), err)
	auszug, err := LadeKontoauszugBuecher(ctx, pool, uuid.MustParse(leserID))
	pruefe("Kontoauszug", barcodes(auszug, func(b KontoauszugBuch) string { return b.Barcode }), err)
	akte, err := LadeLaufendeAusleihen(ctx, pool, leserID)
	pruefe("Leserakte", barcodes(akte, func(a LaufendeAusleihe) string { return a.BarcodeID }), err)
	ausleiher, err := LadeAusleiherDesTitels(ctx, pool, titelID)
	pruefe("Ausleiher in der Buchakte", barcodes(ausleiher, func(a TitelAusleiher) string { return a.ExemplarBarcode }), err)

	// Gemeinsamer Zugang wie nach der Übernahme, und ein Fehlbestand mit allen fünf.
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET zugang_am = $2::date, erstellt_am = $2::date WHERE titel_id = $1`, titelID, tag); err != nil {
		t.Fatalf("Zugang setzen: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		WITH k AS (INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES ('AUFDRUCK', 'Aufdruckfach') ON CONFLICT DO NOTHING)
		UPDATE buecher_titel SET subject = 'Aufdruckfach' WHERE id = $1`, titelID); err != nil {
		t.Fatalf("Fach setzen: %v", err)
	}
	var laufID string
	if err := pool.QueryRow(ctx, `INSERT INTO inventur_sessions (scope_type) VALUES ('global') RETURNING id`).Scan(&laufID); err != nil {
		t.Fatalf("Lauf anlegen: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO inventur_verluste (session_id, exemplar_id, barcode_id, titel, autor, signatur)
		SELECT $1, id, barcode_id, 'Klassensatz', '', '' FROM buecher_exemplare WHERE titel_id = $2`, laufID, titelID); err != nil {
		t.Fatalf("Fehlbestand anlegen: %v", err)
	}
	etiketten, err := LadeEtikettenExemplare(ctx, pool, "alle", EtikettenSuche{}, 10)
	pruefe("Fehlende Etiketten", barcodes(etiketten, func(e EtikettExemplar) string { return e.BarcodeID }), err)
	fach, err := LadeEtikettenDesFachs(ctx, pool, "Aufdruckfach", 10)
	pruefe("Etiketten eines Fachs", barcodes(fach, func(e EtikettExemplar) string { return e.BarcodeID }), err)
	fehlbestand, err := NewInventurAbfragen(pool).LadeVerluste(ctx, laufID)
	pruefe("Fehlbestand", barcodes(fehlbestand, func(v InventurVerlust) string { return v.BarcodeID }), err)
}

func barcodes[T any](zeilen []T, barcode func(T) string) []string {
	liste := make([]string, 0, len(zeilen))
	for _, z := range zeilen {
		liste = append(liste, barcode(z))
	}
	return liste
}
