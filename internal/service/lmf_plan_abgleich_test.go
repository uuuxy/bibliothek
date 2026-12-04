package service

import (
	"slices"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pkg/lmfplan"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"

	"github.com/google/go-cmp/cmp"
)

// Der Abgleich nach dem Import: Klassen, die der Import geleert hat, fallen aus den Zeilen, die
// fließen, eine Zeile ohne übrige Klasse fällt mit, eine Zeile ohne Klasse bleibt. Eine feste Zeile
// bleibt, wie sie ist, und ihr Platz bleibt bei ihr. Eine neue Klasse kommt hinter ihren Jahrgang; was draußen steht oder
// die Regel der Art auslässt, kommt nicht in eine Zeile.
func TestGleicheAb_NimmtHerausUndPlantEin(t *testing.T) {
	fest := &lmfplan.Platz{Datum: time.Date(2027, 6, 21, 0, 0, 0, 0, schulzeit.Zone()), Stunde: 2}
	e := LMFPlanEntwurf{
		Zeilen: []repository.LMFPlanZeile{
			{Klassen: []string{"10R1", "10R2"}, Vermerk: "mit Atlas"},
			{Klassen: []string{"09H1"}},
			{Klassen: []string{"08G1", "09H1"}},
			{Klassen: []string{"07G1"}, Fest: true},
			{Klassen: []string{"5a"}},
			{Klassen: []string{}, Vermerk: "Aufräumen"},
		},
		Fest:        []*lmfplan.Platz{nil, nil, nil, fest, nil, nil},
		Ausgelassen: []string{"06F9"},
	}
	klassen := []repository.KlasseImPlan{
		{Name: "10R1", Jahrgang: 10},
		{Name: "08G1", Jahrgang: 8},
		{Name: "05A", Jahrgang: 5},                  // im Plan als „5a“
		{Name: "06F9", Jahrgang: 6},                 // steht draußen
		{Name: "08G2", Jahrgang: 8},                 // neu
		{Name: "Q1", Jahrgang: 99, Oberstufe: true}, // neu, die Rückgabe lässt sie aus
	}
	// Vor dem Import hatten 10R2, 09H1 und 07G1 Schüler; der Import hat sie geleert.
	vorher := append(slices.Clone(klassen), repository.KlasseImPlan{Name: "10R2", Jahrgang: 10},
		repository.KlasseImPlan{Name: "09H1", Jahrgang: 9}, repository.KlasseImPlan{Name: "07G1", Jahrgang: 7})
	eingeplant, herausgenommen := e.gleicheAb(repository.LMFTerminRueckgabe, []int{5}, klassen, vorher)

	if want := []string{"08G2"}; !cmp.Equal(eingeplant, want) {
		t.Errorf("gleicheAb eingeplant = %v, erwartet %v", eingeplant, want)
	}
	// 09H1 steht in zwei Zeilen und wird einmal genannt; 07G1 hat keine Schüler, steht aber fest.
	if want := []string{"10R2", "09H1"}; !cmp.Equal(herausgenommen, want) {
		t.Errorf("gleicheAb herausgenommen = %v, erwartet %v", herausgenommen, want)
	}
	wantZeilen := []repository.LMFPlanZeile{
		{Klassen: []string{"10R1"}, Vermerk: "mit Atlas"},
		{Klassen: []string{"08G1"}},
		{Klassen: []string{"08G2"}},
		{Klassen: []string{"07G1"}, Fest: true},
		{Klassen: []string{"5a"}},
		{Klassen: []string{}, Vermerk: "Aufräumen"},
	}
	if d := cmp.Diff(wantZeilen, e.Zeilen); d != "" {
		t.Errorf("gleicheAb Zeilen (-erwartet +ist):\n%s", d)
	}
	if len(e.Fest) != len(e.Zeilen) {
		t.Fatalf("gleicheAb: %d feste Plätze für %d Zeilen, erwartet je Zeile einer", len(e.Fest), len(e.Zeilen))
	}
	for i, p := range e.Fest {
		if want := i == 3; (p != nil) != want || (want && p != fest) {
			t.Errorf("gleicheAb Fest[%d] = %v, erwartet den festen Platz nur bei 07G1 (Zeile 3)", i, p)
		}
	}
	if want := []string{"06F9", "Q1"}; !cmp.Equal(e.Ausgelassen, want) {
		t.Errorf("gleicheAb ausgelassen = %v, erwartet %v", e.Ausgelassen, want)
	}
}

// Beim Ausgabe-Plan kommen nur Klassen der Eingangsjahrgänge in eine Zeile; eine andere neue
// Klasse steht danach unter den ausgelassenen und zählt nicht als Änderung.
func TestGleicheAb_AusgabeNurEingangsjahrgaenge(t *testing.T) {
	e := LMFPlanEntwurf{
		Zeilen: []repository.LMFPlanZeile{{Klassen: []string{"05A"}}},
		Fest:   []*lmfplan.Platz{nil},
	}
	klassen := []repository.KlasseImPlan{
		{Name: "05A", Jahrgang: 5},
		{Name: "05B", Jahrgang: 5},
		{Name: "07C", Jahrgang: 7},
	}
	eingeplant, herausgenommen := e.gleicheAb(repository.LMFTerminAusgabe, []int{5}, klassen, klassen)
	if want := []string{"05B"}; !cmp.Equal(eingeplant, want) || len(herausgenommen) != 0 {
		t.Errorf("gleicheAb = %v, %v, erwartet %v und nichts herausgenommen", eingeplant, herausgenommen, want)
	}
	if want := []string{"07C"}; !cmp.Equal(e.Ausgelassen, want) {
		t.Errorf("gleicheAb ausgelassen = %v, erwartet %v", e.Ausgelassen, want)
	}
}

// Stimmt der Plan mit den Klassen überein, ändert der Abgleich nichts und nennt nichts.
func TestGleicheAb_OhneAenderung(t *testing.T) {
	e := LMFPlanEntwurf{
		Zeilen:      []repository.LMFPlanZeile{{Klassen: []string{"6b"}}, {Klassen: []string{}, Vermerk: "Nachzügler"}},
		Fest:        []*lmfplan.Platz{nil, nil},
		Ausgelassen: []string{"E1"},
	}
	klassen := []repository.KlasseImPlan{{Name: "06B", Jahrgang: 6}, {Name: "E1", Jahrgang: 99, Oberstufe: true}}
	vorher := []repository.LMFPlanZeile{{Klassen: []string{"6b"}}, {Klassen: []string{}, Vermerk: "Nachzügler"}}
	eingeplant, herausgenommen := e.gleicheAb(repository.LMFTerminRueckgabe, nil, klassen, klassen)
	if len(eingeplant)+len(herausgenommen) != 0 {
		t.Errorf("gleicheAb = %v, %v, erwartet keine Änderung", eingeplant, herausgenommen)
	}
	if d := cmp.Diff(vorher, e.Zeilen); d != "" {
		t.Errorf("gleicheAb Zeilen (-erwartet +ist):\n%s", d)
	}
}

// Begonnen hat ein Plan an dem Tag seines frühesten Termins, gerechnet in der Zeit der Schule:
// 23:30 Uhr UTC am Vorabend ist dort schon der Tag des Termins.
func TestLMFPlanHatBegonnen(t *testing.T) {
	stand := repository.LMFPlanStand{
		Plan: repository.LMFPlan{ErsterTag: "2027-06-22"},
		Zeilen: []repository.LMFPlanZeile{
			{Datum: "2027-06-24"},
			{Datum: "2027-06-18"},
			{Datum: ""},
		},
	}
	faelle := []struct {
		jetzt time.Time
		want  bool
	}{
		{time.Date(2027, 6, 17, 12, 0, 0, 0, schulzeit.Zone()), false},
		{time.Date(2027, 6, 17, 23, 30, 0, 0, time.UTC), true},
		{time.Date(2027, 6, 18, 8, 0, 0, 0, schulzeit.Zone()), true},
		{time.Date(2027, 6, 25, 8, 0, 0, 0, schulzeit.Zone()), true},
	}
	for _, f := range faelle {
		if got := lmfPlanHatBegonnen(stand, f.jetzt); got != f.want {
			t.Errorf("lmfPlanHatBegonnen(%v) = %v, erwartet %v", f.jetzt, got, f.want)
		}
	}
	ohneZeilen := repository.LMFPlanStand{Plan: repository.LMFPlan{ErsterTag: "2027-08-16"}}
	if lmfPlanHatBegonnen(ohneZeilen, time.Date(2027, 8, 15, 12, 0, 0, 0, schulzeit.Zone())) {
		t.Error("lmfPlanHatBegonnen ohne Zeilen am Vortag des ersten Tags = true, erwartet false")
	}
}

// Aus dem gespeicherten Plan wird der Entwurf, den der Planer schickte: Der Rückgabe-Plan fließt vom
// Ende her, eine feste Zeile trägt ihren Platz, und der Entwurf teilt keine Liste mit dem Stand.
func TestLMFPlanEntwurfAus(t *testing.T) {
	stand := repository.LMFPlanStand{
		Plan: repository.LMFPlan{
			Art: repository.LMFTerminRueckgabe, ErsterTag: "2027-06-14", Startstunde: 1, StundenJeTag: 6,
			LetzterTag: "2027-06-24", LetzteStunde: 4,
			FreieTage: []repository.LMFFreierTag{{Datum: "2027-06-17", Grund: "Wandertag"}},
		},
		Zeilen: []repository.LMFPlanZeile{
			{Position: 1, Datum: "2027-06-15", Stunde: 3, Fest: true, Klassen: []string{"10R1"}},
			{Position: 2, Datum: "2027-06-16", Stunde: 1, Klassen: []string{"09H1"}, Vermerk: "nur Rückgabe"},
		},
		Ausgelassen: []string{"Q1"},
	}
	e, err := lmfPlanEntwurfAus(stand)
	if err != nil {
		t.Fatalf("lmfPlanEntwurfAus: %v", err)
	}
	if e.Plan.ErsterTag != "2027-06-24" || e.Plan.Startstunde != 4 {
		t.Errorf("lmfPlanEntwurfAus Beginn = %s, %d. Stunde, erwartet das Ende 2027-06-24, 4. Stunde", e.Plan.ErsterTag, e.Plan.Startstunde)
	}
	wantZeilen := []repository.LMFPlanZeile{
		{Klassen: []string{"10R1"}, Fest: true},
		{Klassen: []string{"09H1"}, Vermerk: "nur Rückgabe"},
	}
	if d := cmp.Diff(wantZeilen, e.Zeilen); d != "" {
		t.Errorf("lmfPlanEntwurfAus Zeilen (-erwartet +ist):\n%s", d)
	}
	wantFest := time.Date(2027, 6, 15, 0, 0, 0, 0, schulzeit.Zone())
	if len(e.Fest) != 2 || e.Fest[0] == nil || !e.Fest[0].Datum.Equal(wantFest) || e.Fest[0].Stunde != 3 || e.Fest[1] != nil {
		t.Errorf("lmfPlanEntwurfAus Fest = %v, erwartet 2027-06-15, 3. Stunde in der ersten Zeile und nichts in der zweiten", e.Fest)
	}
	e.Zeilen[1].Klassen[0] = "geändert"
	e.Ausgelassen[0] = "geändert"
	e.Plan.FreieTage[0].Grund = "geändert"
	if stand.Zeilen[1].Klassen[0] != "09H1" || stand.Ausgelassen[0] != "Q1" || stand.Plan.FreieTage[0].Grund != "Wandertag" {
		t.Error("lmfPlanEntwurfAus: Eine Änderung am Entwurf ändert den Stand, erwartet eigene Listen")
	}

	kaputt := stand
	kaputt.Zeilen = []repository.LMFPlanZeile{{Position: 7, Fest: true, Datum: "kein Datum"}}
	if _, err := lmfPlanEntwurfAus(kaputt); err == nil || !strings.Contains(err.Error(), "zeile 7") {
		t.Errorf("lmfPlanEntwurfAus mit unlesbarem festem Datum: Fehler %v, erwartet einen, der Zeile 7 nennt", err)
	}
}

// „Andere Klasse eintragen“ ist für eine Klasse, die es noch nicht gibt: Sie hat vor dem Import keine
// Schüler und danach auch nicht. Der Abgleich nimmt nur heraus, was der Import geleert hat, auch wenn
// die Zeile die Klasse anders schreibt („6b“ für „06B“).
func TestGleicheAb_NimmtNurGeleerteKlassenHeraus(t *testing.T) {
	e := LMFPlanEntwurf{
		Zeilen: []repository.LMFPlanZeile{
			{Klassen: []string{"07G1"}},
			{Klassen: []string{"07G9"}, Vermerk: "neue Klasse"},
			{Klassen: []string{"6b", "06C"}},
		},
		Fest: []*lmfplan.Platz{nil, nil, nil},
	}
	vorher := []repository.KlasseImPlan{{Name: "07G1", Jahrgang: 7}, {Name: "06B", Jahrgang: 6}, {Name: "06C", Jahrgang: 6}}
	klassen := []repository.KlasseImPlan{{Name: "07G1", Jahrgang: 7}, {Name: "06C", Jahrgang: 6}}
	eingeplant, herausgenommen := e.gleicheAb(repository.LMFTerminRueckgabe, nil, klassen, vorher)
	if len(eingeplant) != 0 || !cmp.Equal(herausgenommen, []string{"6b"}) {
		t.Errorf("gleicheAb = %v, %v, erwartet nichts eingeplant und 6b herausgenommen", eingeplant, herausgenommen)
	}
	want := []repository.LMFPlanZeile{
		{Klassen: []string{"07G1"}},
		{Klassen: []string{"07G9"}, Vermerk: "neue Klasse"},
		{Klassen: []string{"06C"}},
	}
	if d := cmp.Diff(want, e.Zeilen); d != "" {
		t.Errorf("gleicheAb Zeilen (-erwartet +ist):\n%s", d)
	}

	// Ohne die Klassen vor dem Import (Lesefehler) nimmt der Abgleich keine heraus.
	e.Zeilen, e.Fest = append(e.Zeilen, repository.LMFPlanZeile{Klassen: []string{"05X"}}), append(e.Fest, nil)
	if _, heraus := e.gleicheAb(repository.LMFTerminRueckgabe, nil, klassen, nil); len(heraus) != 0 {
		t.Errorf("ohne die Klassen vor dem Import herausgenommen: %v", heraus)
	}
}

// Rückt die Anpassung den Beginn auf heute oder früher, gilt der Plan als begonnen; maßgeblich ist der
// Kalendertag in der Zeit der Schule, auch für den frühesten Platz der Verteilung.
func TestLMFPlanBegaenneSchon(t *testing.T) {
	e := LMFPlanEntwurf{Plan: repository.LMFPlan{ErsterTag: "2027-06-24"}}
	plaetze := []lmfplan.Platz{
		{Datum: time.Date(2027, 6, 24, 0, 0, 0, 0, schulzeit.Zone()), Stunde: 1},
		{Datum: time.Date(2027, 6, 23, 0, 0, 0, 0, schulzeit.Zone()), Stunde: 6},
	}
	faelle := []struct {
		jetzt time.Time
		want  bool
	}{
		{time.Date(2027, 6, 22, 12, 0, 0, 0, schulzeit.Zone()), false},
		{time.Date(2027, 6, 23, 14, 0, 0, 0, schulzeit.Zone()), true},
		// 22:30 Uhr UTC am 22. Juni ist in der Schule schon der 23.
		{time.Date(2027, 6, 22, 22, 30, 0, 0, time.UTC), true},
	}
	for _, f := range faelle {
		if got := lmfPlanBegaenneSchon(e, plaetze, f.jetzt); got != f.want {
			t.Errorf("lmfPlanBegaenneSchon(%v) = %v, erwartet %v", f.jetzt, got, f.want)
		}
	}
	if lmfPlanBegaenneSchon(e, plaetze[:1], time.Date(2027, 6, 23, 14, 0, 0, 0, schulzeit.Zone())) {
		t.Error("Beginn am 24., heute der 23.: lmfPlanBegaenneSchon = true, erwartet false")
	}
}
