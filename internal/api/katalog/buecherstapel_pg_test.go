package katalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Der Bücherstapel im Medienkatalog: Bücher verschiedener Titel nacheinander scannen und zusammen
// umstellen. Die Türen sind die der Katalogsuche und der Buchakte; hier steht, was der Stapel dazu
// braucht: die ganze Zeile zum Scan, bei „Signatur ändern“ je Buch sein Kürzel, und nach einer Änderung
// die neuen Werte.

// stapel sind zwei Titel mit je einem Exemplar; das zweite steht unter einer eigenen Signatur und im Magazin.
type stapel struct {
	srv        *Tueren
	pool       *pgxpool.Pool
	pferd      string
	insel      string
	inselTitel string
}

func legeStapelAn(t *testing.T) stapel {
	t.Helper()
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	pferdTitel := testdaten.LegeTitelMitSignaturAn(t, pool, "Das Pferd am Deich", "Tie / Bei")
	inselTitel := testdaten.LegeTitelMitSignaturAn(t, pool, "Die Insel der Vögel", " Nat / Mus ")
	s := stapel{
		srv: &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}, pool: pool,
		pferd:      testdaten.LegeExemplarAn(t, pool, pferdTitel, "B-40004", true, ""),
		insel:      testdaten.LegeExemplarAn(t, pool, inselTitel, "B-40013", true, ""),
		inselTitel: inselTitel,
	}
	if _, err := pool.Exec(t.Context(), `UPDATE buecher_titel SET autor = 'Muster, Mara', isbn = '9783060158423', cover_url = '/uploads/insel.jpg' WHERE id = $1`, inselTitel); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE buecher_exemplare SET signatur = 'KS 11 / Mus', standort = 'Magazin' WHERE id = $1`, s.insel); err != nil {
		t.Fatal(err)
	}
	return s
}

// stellenAus liest die Antwort einer der beiden Türen, je Kennung die Stelle.
func stellenAus(t *testing.T, rec *httptest.ResponseRecorder) (int, map[string]repository.ExemplarStelle) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("Status %d: %s", rec.Code, rec.Body.String())
	}
	var antwort repository.ExemplarStellen
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatal(err)
	}
	je := map[string]repository.ExemplarStelle{}
	for _, s := range antwort.Exemplare {
		je[s.ID] = s
	}
	return antwort.Geaendert, je
}

// erkenne scannt eine Nummer und liefert die Zeile dazu.
func (s stapel) erkenne(t *testing.T, code string) *service.ExemplarTreffer {
	t.Helper()
	rec := httptest.NewRecorder()
	s.srv.ExemplarErkennen(repository.NewKatalogAbfragen(s.pool))(rec,
		httptest.NewRequest(http.MethodGet, "/api/buecher/exemplare/erkennen?code="+code, nil))
	var antwort exemplarErkennenAntwort
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("Status %d: %v", rec.Code, err)
	}
	return antwort.Treffer
}

func TestBuecherstapel_ScanBringtDieGanzeZeile(t *testing.T) {
	s := legeStapelAn(t)
	// Die Signatur ist die des Exemplars; die des Titels steht daneben, für „Signatur des Titels nehmen“.
	soll := &service.ExemplarTreffer{ID: s.insel, TitelID: s.inselTitel, Barcode: "B-40013", Titel: "Die Insel der Vögel",
		Autor: "Muster, Mara", ISBN: "9783060158423", CoverURL: "/uploads/insel.jpg",
		Signatur: "KS 11 / Mus", TitelSignatur: "Nat / Mus", Standort: "Magazin", ImBestand: true}
	if abweichung := cmp.Diff(soll, s.erkenne(t, "B-40013")); abweichung != "" {
		t.Errorf("Zeile zum Scan (-soll +ist):\n%s", abweichung)
	}
}

// Das Etikett klebt schon, die Lieferung ist noch nicht verbucht: Das Löschfenster sagt dann nicht
// „kommt ins Abgangsbuch“, denn dort steht nur, was im Bestand war.
func TestBuecherstapel_BestelltesIstNichtImBestand(t *testing.T) {
	s := legeStapelAn(t)
	if _, err := s.pool.Exec(t.Context(), `UPDATE buecher_exemplare SET bestellstatus = 'bestellt', ist_ausleihbar = false WHERE id = $1`, s.pferd); err != nil {
		t.Fatal(err)
	}
	if treffer := s.erkenne(t, "B-40004"); treffer == nil || treffer.ImBestand || treffer.Ausgesondert {
		t.Errorf("bestelltes Exemplar: %+v, erwartet weder im Bestand noch ausgesondert", treffer)
	}
}

func TestBuecherstapel_JedesBuchBehaeltSeinKuerzel(t *testing.T) {
	s := legeStapelAn(t)
	stelle := func(id, signatur, standort string) repository.ExemplarStelle {
		return repository.ExemplarStelle{ID: id, Signatur: signatur, Standort: standort}
	}
	beide := `"exemplar_ids": ["` + s.pferd + `", "` + s.insel + `"]`
	schritte := []struct {
		name, rumpf  string
		geaendert    int
		pferd, insel string
	}{
		{"ein Regal, je Buch sein Kürzel", `{` + beide + `, "signatur": " Abe ", "kuerzel": {"` + s.pferd + `": "Bei", "` + s.insel + `": " Mus "}}`,
			2, "Abe / Bei", "Abe / Mus"},
		{"noch einmal dasselbe", `{` + beide + `, "signatur": "Abe", "kuerzel": {"` + s.pferd + `": "Bei", "` + s.insel + `": "Mus"}}`,
			0, "Abe / Bei", "Abe / Mus"},
		{"ohne Kürzel eines Buchs steht dort nur das Regal", `{` + beide + `, "signatur": "KS 11", "kuerzel": {"` + s.insel + `": "Mus", "` + s.pferd + `": " "}}`,
			2, "KS 11", "KS 11 / Mus"},
		{"zurück ins eigene Regal", `{"exemplar_ids": ["` + s.pferd + `"], "signatur": "Tie", "kuerzel": {"` + s.pferd + `": "Bei"}}`,
			1, "Tie / Bei", ""},
		{"die Signatur des Titels, auch wenn Kürzel dabeistehen", `{` + beide + `, "signatur": "", "kuerzel": {"` + s.insel + `": "Mus"}}`,
			1, "Tie / Bei", "Nat / Mus"},
	}
	for _, f := range schritte {
		geaendert, je := stellenAus(t, signaturRumpf(t, s.srv, s.pool, f.rumpf))
		if geaendert != f.geaendert {
			t.Errorf("%s: %d geändert, erwartet %d", f.name, geaendert, f.geaendert)
		}
		soll := map[string]repository.ExemplarStelle{s.pferd: stelle(s.pferd, f.pferd, "")}
		if f.insel != "" {
			soll[s.insel] = stelle(s.insel, f.insel, "Magazin")
		}
		if abweichung := cmp.Diff(soll, je); abweichung != "" {
			t.Errorf("%s: Antwort (-soll +ist):\n%s", f.name, abweichung)
		}
	}
	// Steht das Exemplar wieder unter der Signatur seines Titels, trägt es keine eigene.
	if n := pgtest.ZaehleZeilen(t, s.pool, `SELECT count(*) FROM buecher_exemplare WHERE signatur IS NOT NULL`); n != 0 {
		t.Errorf("%d Exemplare tragen noch eine eigene Signatur", n)
	}
	if n := pgtest.ZaehleZeilen(t, s.pool, `SELECT count(*) FROM audit_log WHERE kontext = 'Signatur geändert' AND details->>'signatur_neu' = 'Abe / Mus'`); n != 1 {
		t.Errorf("Protokoll zu „Abe / Mus“: %d Einträge, erwartet 1", n)
	}
}

// Die Länge zählt mit dem Kürzel: 253 Zeichen und „ / Bei“ passen nicht in die Spalte. Abgewiesen wird
// vor dem Schreiben, auch für das Buch, dessen Aufschrift passte.
func TestBuecherstapel_ZuLangeAufschriftAendertNichts(t *testing.T) {
	s := legeStapelAn(t)
	rumpf := `{"exemplar_ids": ["` + s.insel + `", "` + s.pferd + `"], "signatur": "` + strings.Repeat("ä", 253) + `", "kuerzel": {"` + s.pferd + `": "Bei"}}`
	rec := signaturRumpf(t, s.srv, s.pool, rumpf)
	if rec.Code != http.StatusBadRequest || tuertest.Fehlermeldung(t, rec) != "Signatur nicht geändert: höchstens 255 Zeichen" {
		t.Errorf("Status %d: %s", rec.Code, rec.Body.String())
	}
	if n := pgtest.ZaehleZeilen(t, s.pool, `SELECT count(*) FROM buecher_exemplare WHERE signatur = 'KS 11 / Mus'`); n != 1 {
		t.Error("die abgewiesene Änderung hat geschrieben")
	}
}

func TestBuecherstapel_StandortAntwortetMitDenNeuenWerten(t *testing.T) {
	s := legeStapelAn(t)
	geaendert, je := stellenAus(t, standortSetzen(t, s.srv, s.pool, []string{s.pferd, s.insel}, " Magazin "))
	soll := map[string]repository.ExemplarStelle{
		s.pferd: {ID: s.pferd, Signatur: "Tie / Bei", Standort: "Magazin"},
		s.insel: {ID: s.insel, Signatur: "KS 11 / Mus", Standort: "Magazin"},
	}
	if abweichung := cmp.Diff(soll, je); geaendert != 1 || abweichung != "" {
		t.Errorf("Magazin: %d geändert, erwartet 1; Antwort (-soll +ist):\n%s", geaendert, abweichung)
	}
	_, je = stellenAus(t, standortSetzen(t, s.srv, s.pool, []string{s.insel}, ""))
	if je[s.insel].Standort != "" {
		t.Errorf("entfernt: Standort %q", je[s.insel].Standort)
	}
}
