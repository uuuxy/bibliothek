package bestellung

import (
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

// BestellbedarfPDF exportiert den Bestellbedarf als PDF — dieselbe Auswahl und
// Reihenfolge wie die Ansicht (Vorgabe LMF, knappste zuerst, siehe Bestellbedarf).
func (t *Tueren) BestellbedarfPDF() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bedarf, _, err := t.bestellbedarfMitEinstellungen(r.Context(), schulzeit.Jetzt())
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		schule, err := tuer.LadeSchule(r.Context(), t.DB.Pool)
		if err != nil {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusInternalServerError, tuer.MeldungEinstellungenUnlesbar, err)
			return
		}

		pdfDaten, err := pdf.ErzeugeBestellliste(bestelllistenZeilen(bedarf), schule)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		tuer.AntworteDatei(w, tuer.ContentTypePDF, tuer.Speichern, "bestellliste.pdf", pdfDaten)
	}
}

// bestelllistenZeilen übernimmt den Bedarf in die Zeilen der Liste. Die Menge ist das Fehlen
// der Zeile, dieselbe Zahl, die der Warenkorb übernimmt.
func bestelllistenZeilen(bedarf []repository.Bestellbedarf) []pdf.BestelllistenZeile {
	zeilen := make([]pdf.BestelllistenZeile, 0, len(bedarf))
	for _, b := range bedarf {
		zeilen = append(zeilen, pdf.BestelllistenZeile{
			Titel: b.Titel, Autor: b.Autor, ISBN: b.ISBN,
			Bedarf: b.Bedarf, Bestand: b.GesamtBestand, Menge: b.Fehlen,
		})
	}
	return zeilen
}
