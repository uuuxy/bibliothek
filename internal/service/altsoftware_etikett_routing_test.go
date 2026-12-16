package service

import (
	"context"
	"testing"

	"bibliothek/internal/repository"
)

// etikettAusleihAttrappe hält fest, mit welchem Exemplar die Ausleih-Logik angesteuert
// wurde — mehr Loan-Verhalten braucht der Routing-Beweis nicht.
type etikettAusleihAttrappe struct {
	ausleihBuchung
	zuletzt *repository.Exemplar
}

func (l *etikettAusleihAttrappe) NimmZurueck(_ context.Context, exemplar *repository.Exemplar, _ string) (*AusleihErgebnis, error) {
	l.zuletzt = exemplar
	return &AusleihErgebnis{Art: "rueckgabe", Exemplar: exemplar}, nil
}

// TestVerarbeiteEingabe_AltsoftwareEtikettWirdRueckgerechnet bildet den Thekenfall ab:
// Der Scanner liefert die EAN-13 vom Etikett aus der bisherigen Bibliothekssoftware (echter Messwert), im
// System steht das Exemplar unter seiner kurzen Mediennummer. Die Auflösung
// muss beim richtigen Buch landen — und eine unbekannte EAN weiterhin in der
// Volltextsuche, nicht in einem falschen Treffer.
func TestVerarbeiteEingabe_AltsoftwareEtikettWirdRueckgerechnet(t *testing.T) {
	exemplar := &repository.Exemplar{ID: "ex1", BarcodeID: "76887", Titel: "Testbuch", IstAusleihbar: true}
	loanSvc := &etikettAusleihAttrappe{}
	svc := &OmniboxDienst{
		katalogAbfragen: &weicheKatalogAttrappe{exemplare: map[string]*repository.Exemplar{"76887": exemplar}},
		leserAbfragen:   &weicheLeserAttrappe{leser: map[string]*repository.Leser{}},
		ausleihe:        loanSvc,
	}

	res, err := svc.VerarbeiteEingabe(context.Background(), OmniboxEingabe{Text: "7688700012351", BearbeiterID: "staff"})
	if err != nil {
		t.Fatalf("VerarbeiteEingabe: %v", err)
	}
	if res.Art != "rueckgabe" || loanSvc.zuletzt == nil || loanSvc.zuletzt.ID != "ex1" {
		t.Fatalf("VerarbeiteEingabe(7688700012351) = Art %q, zuletzt %v, erwartet die Rückgabe von Exemplar 76887 (ex1)", res.Art, loanSvc.zuletzt)
	}
}

// TestVerarbeiteEingabe_UnbekanntesEtikettFaelltAufSuche: Eine formal gültige
// EAN aus der bisherigen Bibliothekssoftware, deren Mediennummer nicht im Bestand ist, darf keine Aktion
// auslösen — sie läuft in die Volltextsuche.
func TestVerarbeiteEingabe_UnbekanntesEtikettFaelltAufSuche(t *testing.T) {
	svc := &OmniboxDienst{
		katalogAbfragen: &weicheKatalogAttrappe{exemplare: map[string]*repository.Exemplar{}},
		leserAbfragen:   &weicheLeserAttrappe{leser: map[string]*repository.Leser{}},
	}

	res, err := svc.VerarbeiteEingabe(context.Background(), OmniboxEingabe{Text: "2345670012365", BearbeiterID: "staff"})
	if err != nil {
		t.Fatalf("VerarbeiteEingabe: %v", err)
	}
	if res.Art != "search_results" {
		t.Fatalf("VerarbeiteEingabe(2345670012365) = Art %q, erwartet die Suche", res.Art)
	}
}
