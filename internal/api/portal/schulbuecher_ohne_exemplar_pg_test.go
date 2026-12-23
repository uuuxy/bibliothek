package portal

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pdftest"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
)

// Ein Schulbuch ohne Exemplar steht nicht unter „Schulbücher“, wie in jedem Katalog
// (repository.sqlTitelHatExemplar). Bestellt zählt als vorhanden, und ein Buch bleibt, solange eine
// seiner Auflagen ein Exemplar hat. Geprüft an den Türen: Liste, Zahlen je Fach und PDF folgen
// derselben Regel.
func TestSchulbuecher_OhneExemplarStehenNichtDa(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	tueren := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	const (
		werk     = "00000000-0000-0000-0000-0000000b6000"
		leerWerk = "00000000-0000-0000-0000-0000000b6001"
		alt      = "00000000-0000-0000-0000-0000000b6002"
		neu      = "00000000-0000-0000-0000-0000000b6003"
	)

	raeume := func() {
		for _, sql := range []string{
			`DELETE FROM buecher_exemplare WHERE barcode_id LIKE 'OHNEPROBE-%'`,
			`DELETE FROM buecher_titel WHERE titel LIKE 'Ohneprobe%'`,
			`DELETE FROM werke WHERE id IN ('` + werk + `', '` + leerWerk + `')`,
			`DELETE FROM systematik_kategorien WHERE kuerzel LIKE 'OHNEPROBE-%'`,
		} {
			if _, err := pool.Exec(ctx, sql); err != nil {
				t.Errorf("aufräumen: %v", err)
			}
		}
	}
	raeume()
	t.Cleanup(raeume)
	for _, sql := range []string{
		`INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES
			('OHNEPROBE-CH', 'Ohneprobe Chemie'), ('OHNEPROBE-MU', 'Ohneprobe Musik')`,
		`INSERT INTO werke (id) VALUES ('` + werk + `'), ('` + leerWerk + `')`,
		`INSERT INTO buecher_titel (id, titel, subject, ist_lernmittel, auflage, erscheinungsjahr, werk_id) VALUES
			('` + alt + `', 'Ohneprobe Atome', 'Ohneprobe Chemie', true, '1. Aufl.', 2015, '` + werk + `'),
			('` + neu + `', 'Ohneprobe Atome', 'Ohneprobe Chemie', true, '2. Aufl.', 2024, '` + werk + `'),
			(gen_random_uuid(), 'Ohneprobe Basen', 'Ohneprobe Chemie', true, '1. Aufl.', 2015, '` + leerWerk + `'),
			(gen_random_uuid(), 'Ohneprobe Basen', 'Ohneprobe Chemie', true, '2. Aufl.', 2024, '` + leerWerk + `')`,
		`INSERT INTO buecher_titel (titel, subject, ist_lernmittel) VALUES
			('Ohneprobe Zulauf', 'Ohneprobe Chemie', true),
			('Ohneprobe Leer', 'Ohneprobe Chemie', true),
			('Ohneprobe Altpapier', 'Ohneprobe Chemie', true),
			('Ohneprobe Lieder', 'Ohneprobe Musik', true)`,
		`INSERT INTO buecher_exemplare (titel_id, barcode_id) VALUES ('` + alt + `', 'OHNEPROBE-1')`,
		`INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausgesondert, aussonderung_grund)
			SELECT id, 'OHNEPROBE-2', true, 'AUSSORTIERT' FROM buecher_titel WHERE titel = 'Ohneprobe Altpapier'`,
		`INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar, bestellstatus)
			SELECT id, nummer, false, stand FROM buecher_titel,
				(VALUES ('OHNEPROBE-3', 'bestellt'), ('OHNEPROBE-4', 'im_zulauf')) AS z (nummer, stand)
			WHERE titel = 'Ohneprobe Zulauf'`,
	} {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatalf("Probe anlegen (%.50s): %v", sql, err)
		}
	}

	rec := httptest.NewRecorder()
	tueren.Schulbuecher()(rec, httptest.NewRequest(http.MethodGet, "/api/portal/lernmittel?q=Ohneprobe", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("Schulbuecher = %d %s, erwartet 200", rec.Code, rec.Body.String())
	}
	var antwort struct {
		Faecher []repository.FachBestand     `json:"faecher"`
		Titel   []repository.LernmittelTitel `json:"titel"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatal(err)
	}
	namen := make([]string, 0, len(antwort.Titel))
	for _, buch := range antwort.Titel {
		namen = append(namen, buch.Titel)
	}
	if want := []string{"Ohneprobe Atome", "Ohneprobe Zulauf"}; !slices.Equal(namen, want) {
		t.Errorf("Liste = %q, erwartet %q", namen, want)
	}
	// Das Fach Musik hat nur ein Buch ohne Exemplar und fällt damit ganz weg.
	if want := []repository.FachBestand{{Fach: "Ohneprobe Chemie", Titel: 2, Gesamt: 1, Verfuegbar: 1, ImZulauf: 2}}; !slices.Equal(antwort.Faecher, want) {
		t.Errorf("Zahlen je Fach = %+v, erwartet %+v", antwort.Faecher, want)
	}
	for _, buch := range antwort.Titel {
		switch buch.Titel {
		case "Ohneprobe Atome":
			// Die Auflage ohne Exemplar bleibt in der Aufschlüsselung ihres Buchs.
			if len(buch.AuflagenBestand) != 2 || buch.Gesamt != 1 {
				t.Errorf("Buch in zwei Auflagen = %+v, erwartet beide Auflagen und 1 Exemplar", buch)
			}
		case "Ohneprobe Zulauf":
			// Aus diesen Zahlen schreibt die Kachel „2 bestellt“ (bestandSatz in format.js).
			if buch.Gesamt != 0 || buch.ImZulauf != 2 {
				t.Errorf("nur bestelltes Buch: %d gesamt, %d im Zulauf, erwartet 0 und 2", buch.Gesamt, buch.ImZulauf)
			}
		}
	}

	rec = httptest.NewRecorder()
	tueren.SchulbuecherExport()(rec, httptest.NewRequest(http.MethodGet, "/api/portal/lernmittel/export?q=Ohneprobe", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("SchulbuecherExport = %d %s, erwartet 200", rec.Code, rec.Body.String())
	}
	gedruckt := strings.Join(pdftest.Texte(t, rec.Body.Bytes()), "\n")
	for titel, soll := range map[string]bool{
		"Ohneprobe Atome": true, "Ohneprobe Zulauf": true, "Ohneprobe Basen": false,
		"Ohneprobe Leer": false, "Ohneprobe Altpapier": false, "Ohneprobe Lieder": false,
	} {
		if strings.Contains(gedruckt, titel) != soll {
			t.Errorf("PDF mit %q: %t, erwartet %t", titel, !soll, soll)
		}
	}
	if !strings.Contains(gedruckt, "2 bestellt") {
		t.Errorf("PDF ohne „2 bestellt“ beim nur bestellten Buch. Gedruckt: %s", gedruckt)
	}
}
