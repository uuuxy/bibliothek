package leser

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/lusd"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/testdaten"

	"github.com/google/go-cmp/cmp"
)

// Nennt die Datei der LUSD die Klassenleitungen, trägt der Import die Adressen ihrer Konten ein. An
// sie gehen die Mahnlisten mit Namen und Büchern der Schüler: Eine falsche Adresse ist schlimmer als
// keine.

// mitKlassenleitungen hängt an die Datei die Spalte des Berichts; leitungen nennt je Klasse, was
// darin steht. Der Bericht schreibt „Nachname, Vorname“ und ein Leerzeichen dahinter.
func mitKlassenleitungen(datei string, leitungen map[string]string) string {
	zeilen := strings.Split(strings.TrimSpace(datei), "\n")
	for i, zeile := range zeilen {
		if i == 0 {
			zeilen[i] += ",Klassen_Klassenleitung"
			continue
		}
		zeilen[i] += fmt.Sprintf(",%q", leitungen[strings.Split(zeile, ",")[2]]+" ")
	}
	return strings.Join(zeilen, "\n")
}

// spieleKlassenleitungenEin schickt die Datei an die Tür und liefert, was sie zu den
// Klassenleitungen antwortet, je Klasse eine Zeile „05F1 Erika Muster“.
func (p schuljahrProbe) spieleKlassenleitungenEin(t *testing.T, pfad, datei string) (geaendert, ohneKonto []string) {
	t.Helper()
	rec := ladeLUSDDateiHoch(p.srv, lusdFormular(t, pfad, datei, map[string]string{"confirm_graduates": "true"}), p.admin)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: Status %d: %s", pfad, rec.Code, rec.Body.String())
	}
	var antwort lusd.Vorschau
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatal(err)
	}
	if antwort.Klassenleitungen == nil {
		t.Fatalf("%s: Die Antwort nennt keine Klassenleitungen: %s", pfad, rec.Body.String())
	}
	zeilen := func(liste []lusd.VorschauKlassenleitung) []string {
		text := []string{}
		for _, k := range liste {
			text = append(text, strings.TrimSpace(k.Klasse+" "+k.Vorname+" "+k.Nachname))
		}
		return text
	}
	return zeilen(antwort.Klassenleitungen.Geaendert), zeilen(antwort.Klassenleitungen.OhneKonto)
}

func TestLUSDImport_TraegtDieKlassenleitungenDerDateiEin(t *testing.T) {
	t.Setenv("SELBSTANMELDUNG_DOMAIN", "schule.example")
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	p := schuljahrProbe{
		srv:   &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}},
		pool:  pool,
		admin: &auth.Claims{KontoID: testdaten.LegeAdminKontoAn(t, pool, "kl-admin@test.invalid", "Ada", "Admin"), Rolle: auth.RolleAdmin},
	}
	for _, k := range []struct {
		vorname, nachname, email string
		aktiv                    bool
	}{
		{"Erika", "Muster", "muster@schule.example", true},
		{"Max", "Beispiel", "beispiel@schule.example", true},
		{"Jörg", "Mueller", "Mueller@schule.example", true},
		{"Zora", "Wartet", "wartet@schule.example", false},
		{"Ulla", "Land", "ulla.land@land.example", true},
		{"Otto", "Fort", "fort@schule.example", false},
	} {
		testdaten.LegeKontoAn(t, pool, k.vorname, k.nachname, k.email, "kollegium", k.aktiv)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE leser SET ist_abgaenger = true
		WHERE id = (SELECT leser_id FROM benutzer WHERE email = 'fort@schule.example')`); err != nil {
		t.Fatalf("Otto Fort als ehemalig markieren: %v", err)
	}
	datei, nr := "vorname,nachname,klasse,geburtsdatum\n", 0
	for _, klasse := range []string{"05F1", "06F1", "07G1", "08G1", "09H1", "10G1", "10G2", "10R1", "10R2"} {
		for range 2 {
			nr++
			datei += fmt.Sprintf("Kind,Nummer%02d,%s,2010-01-%02d\n", nr, klasse, nr)
		}
	}
	datei = mitKlassenleitungen(datei, map[string]string{
		"05F1": "Muster, Erika Maria", "06F1": "Beispiel, Max", "07G1": "Müller, Jörg",
		"08G1": "Neu, Xaver", "09H1": "Neu, Yvonne", "10G1": "Wartet, Zora", "10G2": "Land, Ulla", "10R1": "",
		"10R2": "Neu, Zita",
	})
	for klasse, email := range map[string]string{
		"06F1": "muster@schule.example",   // von Hand, die LUSD nennt jemand anderen
		"07G1": "mueller@Schule.example",  // dieselbe Adresse, anders geschrieben
		"08G1": "x.neu@schule.example",    // von Hand, zu dieser Adresse gibt es kein Konto
		"09H1": "beispiel@schule.example", // gehört sicher nicht Yvonne Neu
		"10R1": "muster@schule.example",   // die Datei nennt niemanden
		"10R2": "fort@schule.example",     // ehemalig; bliebe die Zeile, bekäme er die Klasse mit „Wieder aktiv setzen“ zurück
		"12T1": "muster@schule.example",   // steht nicht in der Datei
	} {
		testdaten.SetzeKlassenleitung(t, pool, klasse, email)
	}
	vorher := p.klassenleitungen(t)

	wollGeaendert := []string{"05F1 Erika Muster", "06F1 Max Beispiel"}
	wollOhneKonto := []string{"08G1 Xaver Neu", "09H1 Yvonne Neu", "10G1 Zora Wartet", "10G2 Ulla Land", "10R2 Zita Neu"}
	for _, pfad := range []string{"/api/lusd/preview", "/api/lusd/import"} {
		geaendert, ohneKonto := p.spieleKlassenleitungenEin(t, pfad, datei)
		if diff := cmp.Diff(wollGeaendert, geaendert); diff != "" {
			t.Errorf("%s, geändert (-erwartet +ist):\n%s", pfad, diff)
		}
		if diff := cmp.Diff(wollOhneKonto, ohneKonto); diff != "" {
			t.Errorf("%s, ohne Konto (-erwartet +ist):\n%s", pfad, diff)
		}
		if pfad == "/api/lusd/preview" {
			p.erwarteKlassenleitungen(t, "nach der Vorschau", vorher)
		}
	}
	p.erwarteKlassenleitungen(t, "nach dem Import", map[string]string{
		"05F1": "muster", "06F1": "beispiel", "07G1": "mueller", "08G1": "x.neu", "10R1": "muster", "12T1": "muster"})

	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM audit_logs WHERE aktion = 'LUSD_IMPORT'
		AND details->'klassenleitungen_aus_datei' = '["05F1", "06F1"]' AND details->>'klassenleitungen_ohne_konto' = '5'
		AND details->>'klassenleitungen_entfernt' = '2'`); n != 1 {
		t.Errorf("%d Einträge nennen die Klassen 05F1 und 06F1, fünf ohne Konto und zwei entfernte, erwartet 1", n)
	}
	if n := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM audit_logs WHERE aktion = 'LUSD_IMPORT'
		AND (details::text LIKE '%@%' OR details::text ILIKE '%muster%' OR details::text ILIKE '%neu, %')`); n != 0 {
		t.Errorf("%d Einträge im Protokoll nennen eine Lehrkraft, erwartet keinen", n)
	}

	if geaendert, _ := p.spieleKlassenleitungenEin(t, "/api/lusd/import", datei); len(geaendert) != 0 {
		t.Errorf("Dieselbe Datei noch einmal ändert %v, erwartet nichts", geaendert)
	}
}

// Mit der Datei des neuen Schuljahrs rücken die Klassenleitungen auf, danach gelten die Namen der
// Datei. Dieselben Zahlen nennt schon die Vorschau, und eine versehentlich eingespielte alte Datei
// ändert am Ergebnis der nächsten richtigen nichts.
func TestLUSDImport_NeuesSchuljahrMitKlassenleitungenInDerDatei(t *testing.T) {
	t.Setenv("SELBSTANMELDUNG_DOMAIN", "schule.example")
	p := baueSchuljahrProbe(t)
	lehrkraft := func(klasse string) string { return "Nach" + klasse + ", Vor" + klasse }
	leitungenVorjahr := map[string]string{}
	for _, g := range schuljahrGruppen {
		if g.alt != "" {
			testdaten.LegeKontoAn(t, p.pool, "Vor"+g.alt, "Nach"+g.alt, strings.ToLower(g.alt)+"@schule.example", "kollegium", true)
			leitungenVorjahr[g.alt] = lehrkraft(g.alt)
		}
	}
	alt, neu := schuljahrDateien()
	alt = mitKlassenleitungen(alt, leitungenVorjahr)
	neu = mitKlassenleitungen(neu, map[string]string{
		"05F1": lehrkraft("09H1"), "06F1": lehrkraft("05F1"), "07G1": "Neu, Xaver", "08G1": "Neu, Yvonne",
		"ET1": lehrkraft("13T1"), "12T1": lehrkraft("ET1"), "13T1": lehrkraft("12T1"),
	})
	wollGeaendert := []string{"05F1 Vor09H1 Nach09H1", "06F1 Vor05F1 Nach05F1", "12T1 VorET1 NachET1", "13T1 Vor12T1 Nach12T1", "ET1 Vor13T1 Nach13T1"}
	wollOhneKonto := []string{"07G1 Xaver Neu", "08G1 Yvonne Neu"}
	// Auf die 08G1 rückt die Lehrkraft der 07G1 vom Vorjahr; die Datei nennt eine andere.
	leitungen := map[string]string{"05F1": "09h1", "06F1": "05f1", "ET1": "13t1", "12T1": "et1", "13T1": "12t1"}

	for _, pfad := range []string{"/api/lusd/preview", "/api/lusd/import"} {
		geaendert, ohneKonto := p.spieleKlassenleitungenEin(t, pfad, neu)
		if diff := cmp.Diff(wollGeaendert, geaendert); diff != "" {
			t.Errorf("%s, geändert (-erwartet +ist):\n%s", pfad, diff)
		}
		if diff := cmp.Diff(wollOhneKonto, ohneKonto); diff != "" {
			t.Errorf("%s, ohne Konto (-erwartet +ist):\n%s", pfad, diff)
		}
	}
	p.erwarteKlassenleitungen(t, "nach dem Import", leitungen)
	p.erwarteWechselEintraege(t, "nach dem Import", 1)

	p.spieleEin(t, "/api/lusd/import", alt)
	p.erwarteKlassenleitungen(t, "nach der alten Datei", leitungenAlt)
	p.spieleEin(t, "/api/lusd/import", neu)
	// Klassen, die es nur in der alten Datei gibt, behalten ihren Eintrag; dort ist kein Schüler.
	leitungen["09H1"], leitungen["10G1"] = "09h1", "10g1"
	p.erwarteKlassenleitungen(t, "nach der alten und wieder der neuen Datei", leitungen)
}

// Eine Datei ohne die Spalte sagt nichts über Klassenleitungen; die Antwort nennt deshalb keine.
func TestLUSDImport_OhneSpalteKeineKlassenleitungen(t *testing.T) {
	p := baueSchuljahrProbe(t)
	alt, _ := schuljahrDateien()
	rec := ladeLUSDDateiHoch(p.srv, lusdFormular(t, "/api/lusd/preview", alt, nil), p.admin)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"klassenleitungen":null`) {
		t.Errorf("Vorschau ohne Spalte: Status %d, %s, erwartet klassenleitungen null", rec.Code, rec.Body.String())
	}
}
