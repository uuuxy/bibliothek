package service

import (
	"context"
	"fmt"

	"bibliothek/internal/pkg/altetikett"
	"bibliothek/internal/pkg/code39"
	"bibliothek/internal/repository"
)

// ExemplarTreffer ist das Exemplar zu einem gescannten oder getippten Wert, ohne Wirkung. Die
// Suche im Medienkatalog zeigt damit den Titel, der Bücherstapel eine Zeile seiner Tabelle; gebucht
// wird nur an der Theke.
type ExemplarTreffer struct {
	ID      string `json:"id"`
	TitelID string `json:"titel_id"`
	Barcode string `json:"barcode"`
	// Ausgesondert: Der Katalog führt einen Titel nur mit einem Exemplar im Bestand. Ohne die
	// Angabe hieße ein ausgesondertes Exemplar dort „keins gefunden".
	Ausgesondert bool   `json:"ausgesondert,omitempty"`
	Titel        string `json:"titel"`
	Autor        string `json:"autor"`
	ISBN         string `json:"isbn"`
	CoverURL     string `json:"cover_url"`
	// Signatur ist die des Exemplars, TitelSignatur die, zu der es ohne eigene zurückkehrt.
	Signatur      string `json:"signatur"`
	TitelSignatur string `json:"titel_signatur"`
	Standort      string `json:"standort"`
	// ImBestand ist falsch bei einem bestellten Exemplar, das noch nicht eingetroffen ist, und bei
	// einem ausgesonderten, wie in der Exemplarliste des Titels.
	ImBestand bool `json:"im_bestand"`
}

// ErkenneExemplar löst einen gescannten oder getippten Wert zu einem Exemplar auf
// (KandidatenZurNummer); nil, wenn keines ihn trägt.
func ErkenneExemplar(ctx context.Context, katalogAbfragen nummernErkennung, text string) (*ExemplarTreffer, error) {
	kandidaten, err := KandidatenZurNummer(ctx, katalogAbfragen, text)
	if err != nil {
		return nil, fmt.Errorf("exemplar auflösen: %w", err)
	}
	exemplar, err := findeErstes(ctx, katalogAbfragen, kandidaten)
	if err != nil {
		return nil, fmt.Errorf("exemplar auflösen: %w", err)
	}
	if exemplar == nil {
		return nil, nil
	}
	return &ExemplarTreffer{
		ID: exemplar.ID, TitelID: exemplar.TitelID, Barcode: exemplar.BarcodeID,
		Ausgesondert: exemplar.IstAusgesondert,
		Titel:        exemplar.Titel, Autor: exemplar.Autor, ISBN: exemplar.ISBN, CoverURL: exemplar.CoverURL,
		Signatur: exemplar.Signatur, TitelSignatur: exemplar.TitelSignatur, Standort: exemplar.Standort,
		ImBestand: exemplar.ImBestand,
	}, nil
}

// findeExemplarZumScan liefert das Exemplar zum ersten der ExemplarKandidaten, der eines trägt;
// FindeExemplar liest je Wert auch ein altes LMF-Etikett. nil, wenn keiner eines trägt.
func findeExemplarZumScan(ctx context.Context, katalogAbfragen exemplarErkennung, text string) (*repository.Exemplar, error) {
	return findeErstes(ctx, katalogAbfragen, ExemplarKandidaten(text))
}

func findeErstes(ctx context.Context, katalogAbfragen exemplarErkennung, kandidaten []string) (*repository.Exemplar, error) {
	for _, kandidat := range kandidaten {
		exemplar, err := katalogAbfragen.FindeExemplar(ctx, kandidat)
		if err != nil || exemplar != nil {
			return exemplar, err
		}
	}
	return nil, nil
}

// ExemplarKandidaten sind die Werte, unter denen ein gescanntes Buch im Bestand stehen kann, in
// der Reihenfolge der Theke: der Scan selbst, beim Etikett von der bisherigen Bibliothekssoftware die zurückgerechnete
// Mediennummer, zuletzt der Scan ohne ein Prüfzeichen von Code 39 (code39.OhnePruefzeichen, nur
// als späterer Versuch). Wer zu einem Scan ein Buch sucht, nimmt die Liste von hier, damit jeder
// alte Aufdruck überall gilt.
func ExemplarKandidaten(text string) []string {
	kandidaten := []string{text}
	if nummer, istEtikett := altetikett.Dekodiere(text); istEtikett {
		kandidaten = append(kandidaten, nummer)
	}
	if kern, hatPruefzeichen := code39.OhnePruefzeichen(text); hatPruefzeichen {
		kandidaten = append(kandidaten, kern)
	}
	return kandidaten
}

// KandidatenZurNummer sind die ExemplarKandidaten und als letzter der Barcode des Exemplars, auf dessen
// altem Etikett der Text gedruckt ist; tragen ihn mehrere, bleibt er weg. Nur für Türen, an denen eine
// Nummer immer ein Buch meint: An der Theke kann „1984“ ein Titel sein, dort wählt ein Mensch.
func KandidatenZurNummer(ctx context.Context, katalogAbfragen aufdruckSuche, text string) ([]string, error) {
	kandidaten := ExemplarKandidaten(text)
	strichcodes, err := katalogAbfragen.FindeStrichcodesMitAufdruck(ctx, text)
	if err != nil {
		return nil, err
	}
	if len(strichcodes) == 1 {
		kandidaten = append(kandidaten, strichcodes[0])
	}
	return kandidaten, nil
}
