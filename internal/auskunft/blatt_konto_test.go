package auskunft

import (
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pdftest"
	"bibliothek/internal/repository"

	"github.com/google/go-cmp/cmp"
)

// Die selbst bearbeiteten Vorgänge stehen je Tag und Handlung in einer Zeile, jede Uhrzeit
// bleibt erhalten — in der Schulzeitzone, damit ein Vorgang kurz nach Mitternacht nicht am
// Vortag steht.
func TestDSGVOVorgaengeJeTag(t *testing.T) {
	zeit := func(s string) *time.Time {
		z, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return &z
	}
	ip := "10.0.0.7"
	vorgaenge := []repository.DSGVOEigenerVorgang{
		{Zeitpunkt: zeit("2026-09-23T22:30:00Z"), Handlung: "Ausleihe gebucht"}, // 00:30 am 24.09. in Berlin
		{Zeitpunkt: zeit("2026-09-23T09:05:00Z"), Handlung: "Protokolleintrag: CHECKOUT (ausleihen)"},
		{Zeitpunkt: zeit("2026-09-23T09:00:00Z"), Handlung: "Ausleihe gebucht"},
		{Zeitpunkt: zeit("2026-09-23T08:00:00Z"), Handlung: "Verwaltungseingriff: OVERRIDE_BLOCK", IPAdresse: &ip},
		{Zeitpunkt: zeit("2026-09-23T07:59:00Z"), Handlung: "Ausleihe gebucht"},
		{Handlung: "Rückgabe gebucht"},
	}
	want := []dsgvoVorgangsZeile{
		{tag: "24.09.2026", handlung: "Ausleihe gebucht", zeiten: []string{"00:30"}},
		{tag: "23.09.2026", handlung: "Protokolleintrag: CHECKOUT (ausleihen)", zeiten: []string{"11:05"}},
		{tag: "23.09.2026", handlung: "Ausleihe gebucht", zeiten: []string{"11:00", "09:59"}},
		{tag: "23.09.2026", handlung: "Verwaltungseingriff: OVERRIDE_BLOCK", zeiten: []string{"10:00 (IP 10.0.0.7)"}},
		{tag: "ohne gespeicherten Zeitpunkt", handlung: "Rückgabe gebucht", zeiten: []string{"–"}},
	}
	if diff := cmp.Diff(want, dsgvoVorgaengeJeTag(vorgaenge), cmp.AllowUnexported(dsgvoVorgangsZeile{})); diff != "" {
		t.Errorf("dsgvoVorgaengeJeTag: Zeilen weichen ab (-erwartet +ist):\n%s", diff)
	}
}

// Eine Lehrkraft reserviert Klassensätze, einzelne Bücher nur ein Schüler. Beides zählt das Blatt getrennt,
// und keine Überschrift sagt „Reservierungen: 0“, während weiter unten welche stehen.
func TestBlatt_KlassensaetzeSindKeineReserviertenBuecher(t *testing.T) {
	a := Antwort{Zugangskonto: &repository.DSGVOZugangskonto{
		Anfragen: []repository.DSGVOAnfrage{{Art: "klassensatz", Titel: "Momo", Klasse: "06B", Anzahl: 28}},
	}}
	roh, err := ErzeugeBlatt(a, pdf.SchuleInfo{Name: "Testschule"})
	if err != nil {
		t.Fatalf("ErzeugeBlatt: %v", err)
	}
	blatt := strings.Join(pdftest.Texte(t, roh), "\n")
	for _, zeile := range []string{
		"5. Reservierte Bücher: 0",
		"Wünsche, Meldungen und Klassensatz-Reservierungen im Kollegiums-Portal: 1",
	} {
		if !strings.Contains(blatt, zeile) {
			t.Errorf("auf dem Blatt fehlt %q", zeile)
		}
	}
	if strings.Contains(blatt, " Reservierungen: ") {
		t.Error("eine Überschrift sagt „Reservierungen“, ohne zu sagen, welche")
	}
}
