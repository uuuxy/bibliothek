package altsoftware

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"bibliothek/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Die Altsoftware-Schlagworte kommen mit der Übernahme, über den einen Schreibpfad der Anwendung,
// und das Fach kommt aus ihnen, wo die
// Signatur keins nennt — wie beim Katalogisat-Import. Am echten Postgres: Was der Bericht
// meldet, muss in titel_schlagworte stehen.
func TestSchreibeSchlagworte_AlleWoerterUeberDenSchreibpfad(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)
	ctx := context.Background()

	ab := bestand(titel("1", "Die Republik von Weimar", ""), titel("2", "Regenwald", ""),
		titel("3", "Pflanzen und Umwelt", ""), titel("4", "Biologie heute 7", ""))
	ab.Signaturen["4"] = "LMF Bio 7"
	viele := make([]string, repository.SchlagworteJeTitelMax+1)
	for i := range viele {
		viele[i] = fmt.Sprintf("Pflanze %03d", i)
	}
	ab.Schlagworte = SchlagwortQuelle{JeTitel: map[string][]string{
		"1":  {"Geschichte", " Weimarer   Republik ", ""},
		"2":  {"Brasilien", "brasilien", "Regenwald", strings.Repeat("x", repository.SchlagwortMaxZeichen+1)},
		"3":  viele,
		"4":  {"Geschichte", "Schulbuch"},
		"99": {"Titel fehlt"},
	}}

	bestandBericht, err := s.SchreibeBestand(ctx, ab)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.SchreibeSchlagworte(ctx, ab, bestandBericht)
	if err != nil {
		t.Fatal(err)
	}

	for id, will := range map[string][]string{
		"1": {"Geschichte", "Weimarer Republik"},
		"2": {"Brasilien", "Regenwald"},
		"4": {"Geschichte", "Schulbuch"},
	} {
		if got := schlagworteAm(t, pool, bestandBericht.TitelIDs[id]); !slices.Equal(got, will) {
			t.Errorf("Titel %s trägt %q, erwartet %q", id, got, will)
		}
	}
	if got := len(schlagworteAm(t, pool, bestandBericht.TitelIDs["3"])); got != repository.SchlagworteJeTitelMax {
		t.Errorf("Titel 3 trägt %d Schlagworte, erwartet die Grenze %d", got, repository.SchlagworteJeTitelMax)
	}
	wollZuordnungen := 2 + 2 + repository.SchlagworteJeTitelMax + 2
	if !b.AbgleichOK || b.Zuordnungen != wollZuordnungen || b.IstZuordnungen != wollZuordnungen || b.Titel != 4 {
		t.Errorf("Bericht: Abgleich %v, %d gemeldet / %d gezählt an %d Titeln — erwartet %d an 4",
			b.AbgleichOK, b.Zuordnungen, b.IstZuordnungen, b.Titel, wollZuordnungen)
	}
	// Geschichte, Weimarer Republik, Brasilien, Regenwald, Schulbuch und die 300 Pflanzen.
	if b.IstWoerter != 5+repository.SchlagworteJeTitelMax {
		t.Errorf("%d Wörter angelegt, erwartet %d — „brasilien“ ist dasselbe Wort wie „Brasilien“",
			b.IstWoerter, 5+repository.SchlagworteJeTitelMax)
	}
	if b.Weggelassen != 2 || b.Gekuerzt != 1 || b.OhneTitel != 1 || b.Uebersprungen != 0 {
		t.Errorf("weggelassen %d, gekürzt %d, Titel fehlt %d, Fehler %d — erwartet 2, 1, 1, 0",
			b.Weggelassen, b.Gekuerzt, b.OhneTitel, b.Uebersprungen)
	}
	log := protokoll()
	for _, grund := range []string{"Schlagwort leer – weggelassen", "Schlagwort länger als 80 Zeichen – weggelassen",
		"mehr als 300 Schlagworte – die ersten 300 übernommen"} {
		if !strings.Contains(log, grund) {
			t.Errorf("Protokoll nennt „%s“ nicht:\n%s", grund, log)
		}
	}

	// Das Fach: Titel 1 aus den Schlagworten (Geschichte), Titel 4 aus der Signatur (Biologie),
	// obwohl seine Schlagworte Geschichte nennen; Titel 2 und 3 nennen keins.
	for id, will := range map[string]string{"1": "Geschichte", "2": "", "3": "", "4": "Biologie"} {
		var fach string
		if err := pool.QueryRow(ctx, `SELECT coalesce(subject, '') FROM buecher_titel WHERE id = $1`,
			bestandBericht.TitelIDs[id]).Scan(&fach); err != nil {
			t.Fatal(err)
		}
		if fach != will {
			t.Errorf("Titel %s: Fach %q, erwartet %q", id, fach, will)
		}
	}
	if bestandBericht.FachAusSchlagworten != 1 || bestandBericht.FachAusSignatur != 1 {
		t.Errorf("Fach aus den Schlagworten %d, aus der Signatur %d — erwartet 1 und 1",
			bestandBericht.FachAusSchlagworten, bestandBericht.FachAusSignatur)
	}
}

func schlagworteAm(t *testing.T, pool *pgxpool.Pool, titelID string) []string {
	t.Helper()
	w, err := repository.LadeSchlagworteDesTitels(context.Background(), pool, titelID)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// Die Interessenkreise kommen als Schlagworte mit, hinter den Schlagworten des Titels und über
// denselben Schreibpfad; ein
// gleichlautendes Wort („U plus") zählt einmal. Die Stufe ergibt die Jahrgangsspanne, wo die
// Signatur keine nennt; das Fach kommt nur aus den Schlagworten. Am echten Postgres.
func TestSchreibeSchlagworte_InteressenkreiseKommenMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)
	ctx := context.Background()

	ab := bestand(titel("1", "Die Republik von Weimar", ""), titel("2", "Unterricht planen", ""),
		titel("3", "Biologie heute 7", ""))
	ab.Signaturen["3"] = "LMF Bio 7"
	ab.Schlagworte = SchlagwortQuelle{JeTitel: map[string][]string{
		"1":  {"Geschichte", "U plus"},
		"99": {"Titel fehlt"},
	}}
	ab.Interessenkreise = SchlagwortQuelle{Zuordnungen: 7, JeTitel: map[string][]string{
		"1":  {"Sekundarstufe 2", "Lehrer", "u plus"},
		"2":  {"Referendare", "Sekundarstufe 1"},
		"3":  {"Sekundarstufe 2"},
		"99": {"Lehrer"},
	}}

	bestandBericht, err := s.SchreibeBestand(ctx, ab)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.SchreibeSchlagworte(ctx, ab, bestandBericht)
	if err != nil {
		t.Fatal(err)
	}

	for id, will := range map[string][]string{
		"1": {"Geschichte", "Lehrer", "Sekundarstufe 2", "U plus"},
		"2": {"Referendare", "Sekundarstufe 1"},
		"3": {"Sekundarstufe 2"},
	} {
		if got := schlagworteAm(t, pool, bestandBericht.TitelIDs[id]); !slices.Equal(got, will) {
			t.Errorf("Titel %s trägt %q, erwartet %q", id, got, will)
		}
	}
	if !b.AbgleichOK || b.Zuordnungen != 7 || b.Titel != 3 {
		t.Errorf("Bericht: Abgleich %v, %d Zuordnungen an %d Titeln — erwartet 7 an 3", b.AbgleichOK, b.Zuordnungen, b.Titel)
	}
	if b.KreisQuellTitel != 4 || b.KreisQuellZuordnungen != 7 || b.OhneTitel != 1 {
		t.Errorf("Interessenkreise an %d Titeln, %d Zuordnungen, Titel fehlt %d — erwartet 4, 7 und 1 "+
			"(Titel 99 steht in beiden Listen und zählt einmal)", b.KreisQuellTitel, b.KreisQuellZuordnungen, b.OhneTitel)
	}

	for id, will := range map[string]struct {
		fach     string
		von, bis int
	}{
		"1": {"Geschichte", 11, 13}, // Fach aus den Schlagworten, Spanne aus „Sekundarstufe 2"
		"2": {"", 5, 10},            // Spanne aus „Sekundarstufe 1"; kein Fach aus einem Interessenkreis
		"3": {"Biologie", 7, 7},     // die Signatur geht vor
	} {
		var fach string
		var von, bis int
		if err := pool.QueryRow(ctx, `SELECT coalesce(subject, ''), jahrgang_von, jahrgang_bis FROM buecher_titel WHERE id = $1`,
			bestandBericht.TitelIDs[id]).Scan(&fach, &von, &bis); err != nil {
			t.Fatal(err)
		}
		if fach != will.fach || von != will.von || bis != will.bis {
			t.Errorf("Titel %s: Fach %q, %d–%d — erwartet %q, %d–%d", id, fach, von, bis, will.fach, will.von, will.bis)
		}
	}
}

// Ein Titel, den der Bestand nicht übernahm, trägt in Altsoftware Schlagworte: Sie werden gezählt,
// nicht geschrieben und nicht als gescheitert gemeldet — für ihn gibt es keinen Auftrag. Ein
// Interessenkreis an einem Titel, den der Export nicht kennt, zählt genauso.
func TestSchreibeSchlagworte_NichtUebernommenerTitelWirdGezaehltNichtGeschrieben(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)
	ctx := context.Background()

	ab := bestand(titel("1", "Erster", ""), titel("2", "Kollidiert", ""), titel("3", "Ohne Wort", ""))
	erzwingeZeilenfehler(t, pool, "buecher_titel", "titel", "Kollidiert")
	ab.Schlagworte = SchlagwortQuelle{JeTitel: map[string][]string{
		"1": {"Geschichte"},
		"2": {"Erdkunde", "Atlas"},
	}}
	ab.Interessenkreise = SchlagwortQuelle{JeTitel: map[string][]string{"98": {"Lehrer"}}}

	bestandBericht, err := s.SchreibeBestand(ctx, ab)
	if err != nil {
		t.Fatal(err)
	}
	if _, uebernommen := bestandBericht.TitelIDs["2"]; uebernommen || bestandBericht.Uebersprungen != 1 {
		t.Fatalf("Testaufbau: Titel 2 sollte übersprungen sein, Bericht: %+v", bestandBericht)
	}
	b, err := s.SchreibeSchlagworte(ctx, ab, bestandBericht)
	if err != nil {
		t.Fatal(err)
	}

	if b.OhneTitel != 2 {
		t.Errorf("Titel fehlt: %d, erwartet 2 — der übersprungene Titel 2 und Titel 98, den nur die Interessenkreise nennen", b.OhneTitel)
	}
	if b.Uebersprungen != 0 || b.Titel != 1 || b.Zuordnungen != 1 || !b.AbgleichOK {
		t.Errorf("Bericht: %d gescheitert, %d Zuordnungen an %d Titeln, Abgleich %v — erwartet 0, 1 an 1, true",
			b.Uebersprungen, b.Zuordnungen, b.Titel, b.AbgleichOK)
	}
	if got := schlagworteAm(t, pool, bestandBericht.TitelIDs["1"]); !slices.Equal(got, []string{"Geschichte"}) {
		t.Errorf("Titel 1 trägt %q, erwartet nur Geschichte", got)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM schlagworte`); n != 1 {
		t.Errorf("%d Wörter angelegt, erwartet 1 — die Wörter des übersprungenen Titels entstehen nicht", n)
	}
	if log := protokoll(); strings.Contains(log, "Schlagworte nicht übernommen") {
		t.Errorf("das Protokoll meldet einen gescheiterten Schreibversuch für einen Titel, den es nicht gibt:\n%s", log)
	}
}

// Scheitert die Liste eines Titels, fehlen nur seine Schlagworte: Jeder Titel läuft im eigenen
// Savepoint, die anderen Titel desselben Batches behalten ihre, und auch die Wörter des
// gescheiterten Titels entstehen nicht. Der Bericht zählt ihn als übersprungen, das Protokoll
// nennt ihn.
func TestSchreibeSchlagworte_GescheiterterTitelKostetNurSeineWoerter(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)
	ctx := context.Background()

	ab := bestand(titel("1", "Erster", ""), titel("2", "Scheitert", ""), titel("3", "Dritter", ""))
	ab.Schlagworte = SchlagwortQuelle{JeTitel: map[string][]string{
		"1": {"Geschichte"},
		"2": {"Erdkunde", "Atlas"},
		"3": {"Biologie"},
	}}
	bestandBericht, err := s.SchreibeBestand(ctx, ab)
	if err != nil {
		t.Fatal(err)
	}
	erzwingeZeilenfehler(t, pool, "titel_schlagworte", "titel_id", bestandBericht.TitelIDs["2"])

	b, err := s.SchreibeSchlagworte(ctx, ab, bestandBericht)
	if err != nil {
		t.Fatalf("SchreibeSchlagworte: %v", err)
	}

	for id, will := range map[string][]string{"1": {"Geschichte"}, "2": nil, "3": {"Biologie"}} {
		if got := schlagworteAm(t, pool, bestandBericht.TitelIDs[id]); !slices.Equal(got, will) {
			t.Errorf("Titel %s trägt %q, erwartet %q", id, got, will)
		}
	}
	if b.Uebersprungen != 1 || b.Titel != 2 || b.Zuordnungen != 2 || !b.AbgleichOK {
		t.Errorf("Bericht: %d gescheitert, %d Zuordnungen an %d Titeln, Abgleich %v — erwartet 1, 2 an 2, true",
			b.Uebersprungen, b.Zuordnungen, b.Titel, b.AbgleichOK)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM schlagworte`); n != 2 {
		t.Errorf("%d Wörter angelegt, erwartet 2 — Erdkunde und Atlas fallen mit dem Savepoint", n)
	}
	gemeldet := false
	for _, zeile := range strings.Split(protokoll(), "\n") {
		if strings.Contains(zeile, "Schlagworte nicht übernommen") {
			gemeldet = strings.Contains(zeile, "altsoftware_id=2 ")
		}
	}
	if !gemeldet {
		t.Errorf("das Protokoll nennt den gescheiterten Titel 2 nicht:\n%s", protokoll())
	}
}

// Trägt der Bestand schon Schlagworte (Katalogisat-Import, Buchformular), zählt der Abgleich nur,
// was dieser Lauf schrieb. Sonst meldete der Bericht „ABGLEICH FEHLGESCHLAGEN", obwohl jede
// Zuordnung angekommen ist.
func TestSchreibeSchlagworte_AbgleichZaehltNurDiesenLauf(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)
	ctx := context.Background()

	var vorhanden string
	if err := pool.QueryRow(ctx,
		`INSERT INTO buecher_titel (titel) VALUES ('Schon im Katalog') RETURNING id`).Scan(&vorhanden); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.SetzeSchlagworte(ctx, pool, vorhanden, []string{"Geschichte", "Lehrer"}); err != nil {
		t.Fatal(err)
	}

	ab := bestand(titel("1", "Die Republik von Weimar", ""))
	ab.Schlagworte = SchlagwortQuelle{JeTitel: map[string][]string{"1": {"Geschichte", "Weimarer Republik"}}}
	bestandBericht, err := s.SchreibeBestand(ctx, ab)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.SchreibeSchlagworte(ctx, ab, bestandBericht)
	if err != nil {
		t.Fatal(err)
	}

	if !b.AbgleichOK || b.Zuordnungen != 2 || b.IstZuordnungen != 2 {
		t.Errorf("Bericht: Abgleich %v, %d gemeldet / %d gezählt — erwartet 2 und 2, die Zuordnungen von vorher zählen nicht mit",
			b.AbgleichOK, b.Zuordnungen, b.IstZuordnungen)
	}
	if b.IstWoerter != 1 {
		t.Errorf("%d Wörter neu gezählt, erwartet 1: Weimarer Republik, Geschichte gab es schon", b.IstWoerter)
	}
}
