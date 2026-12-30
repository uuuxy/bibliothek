package service

import (
	"context"
	"fmt"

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

// ErkenneExemplar löst einen Wert zu einem Exemplar auf (findeExemplarZumScan); nil, wenn
// keines ihn trägt.
func ErkenneExemplar(ctx context.Context, katalogAbfragen exemplarErkennung, text string) (*ExemplarTreffer, error) {
	exemplar, err := findeExemplarZumScan(ctx, katalogAbfragen, text)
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
	for _, kandidat := range ExemplarKandidaten(text) {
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
	if nummer, istEtikett := DekodiereAltsoftwareEtikett(text); istEtikett {
		kandidaten = append(kandidaten, nummer)
	}
	if kern, hatPruefzeichen := code39.OhnePruefzeichen(text); hatPruefzeichen {
		kandidaten = append(kandidaten, kern)
	}
	return kandidaten
}
