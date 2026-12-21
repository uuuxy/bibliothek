package druck

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/pdf"
	"bibliothek/internal/repository"
)

// MaxSchuelerEtiketten deckelt einen Bogenauftrag.
//
// Jedes Etikett erzeugt ein Barcode-PNG; ohne Grenze legt ein versehentliches „alle
// markieren" über die ganze Schule eine Anfrage lahm, die minutenlang läuft und am Ende
// hunderte Seiten liefert, die niemand druckt. 600 sind mehr als zwei volle Jahrgänge
// und knapp 29 Bögen — darüber ist die Absicht fraglicher als die Grenze.
const MaxSchuelerEtiketten = 600

// schuelerEtikettenAnfrage ist die Eingabe des Etikettenbogens.
//
// Nur IDs, keine Namen: Der Server holt die Angaben selbst. Sonst könnte jeder mit
// view_students einen Bogen mit beliebigen Namen zu echten Barcode-Nummern drucken —
// dieselbe Überlegung wie beim Ausweis, dessen Gültigkeitsdatum auch vom Server kommt
// und nicht aus dem Formular.
type schuelerEtikettenAnfrage struct {
	FormatID      string   `json:"formatId,omitempty"`
	Startposition int      `json:"startPosition,omitempty"`
	SchuelerIDs   []string `json:"schuelerIds,omitempty" validate:"omitempty,dive,required,uuid_oder_leer"`
	// Muster druckt ein Beispiel-Etikett statt echter Schüler — der Testdruck des
	// Ausweis-Designers, mit dem man den Sitz auf dem Klebebogen prüft.
	Muster bool `json:"muster,omitempty"`
}

// SchuelerEtiketten liefert den Klebebogen als PDF.
// POST /api/print/schueler-etiketten
func (t *Tueren) SchuelerEtiketten(leserAbfragen *repository.LeserAbfragen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req schuelerEtikettenAnfrage
		if !tuer.LeseAnfrage(w, r, &req) {
			return
		}

		if fehler := pruefeBogenParameter(req.FormatID, &req.Startposition); fehler != nil {
			apierrors.AntworteFehler(w, http.StatusBadRequest, fehler)
			return
		}

		etiketten, status, fehler := t.etikettenDesBogens(r, leserAbfragen, req)
		if fehler != nil {
			apierrors.AntworteFehler(w, status, fehler)
			return
		}

		bogen, err := pdf.ErzeugeSchuelerEtiketten(req.FormatID, req.Startposition, etiketten)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, fmt.Errorf("etikettenbogen konnte nicht erzeugt werden: %w", err))
			return
		}

		// Ohne Vorschau ist jeder Auftrag ein Druck, außer dem Muster des Ausweis-Designers.
		if !req.Muster {
			t.schreibeBogenstand(r.Context(), req.FormatID, req.Startposition, len(etiketten), 0)
		}
		tuer.SetzeDateiKopf(w, tuer.ContentTypePDF, tuer.Zeigen, "schueler_etiketten.pdf")
		if err := bogen.Output(w); err != nil {
			slog.Error("Fehler beim Senden des Etikettenbogens", "fehler", err)
		}
	}
}

// pruefeBogenParameter prüft Format und Startposition und setzt die Vorgabe ein.
//
// Ein unbekanntes Format wird abgewiesen und nicht still auf die Vorgabe gedreht: Wer
// avery_3475 anfordert und zweckform_l4760 bekommt, merkt es erst am verdruckten Bogen.
// Dieselbe Prüfung gilt für die Bögen der Buch-Etiketten (Etikettenbogen).
func pruefeBogenParameter(formatID string, startposition *int) error {
	if !pdf.IstBekanntesEtikettFormat(formatID) {
		return apierrors.BadRequest(fmt.Sprintf("Das Etikettenformat „%s“ gibt es nicht", formatID), nil)
	}
	format, _ := pdf.FindeEtikettFormat(formatID)

	if *startposition == 0 {
		*startposition = 1
	}
	proSeite := format.Spalten * format.Zeilen
	if *startposition < 1 || *startposition > proSeite {
		return apierrors.BadRequest(fmt.Sprintf("Startposition %d liegt außerhalb des Bogens mit den Plätzen 1 bis %d", *startposition, proSeite), nil)
	}
	return nil
}

// etikettenDesBogens liefert den Inhalt: ein Muster oder die markierten Schüler.
// Zweiter Rückgabewert ist der HTTP-Status zum Fehler — ein Datenbankausfall ist kein
// Eingabefehler und darf nicht als 400 bei der Theke ankommen.
func (t *Tueren) etikettenDesBogens(r *http.Request, leserAbfragen *repository.LeserAbfragen, req schuelerEtikettenAnfrage) ([]pdf.SchuelerEtikett, int, error) {
	if req.Muster {
		return []pdf.SchuelerEtikett{pdf.MusterSchuelerEtikett}, 0, nil
	}

	switch {
	case len(req.SchuelerIDs) == 0:
		return nil, http.StatusBadRequest, apierrors.BadRequest("Keine Schüler markiert", nil)
	case len(req.SchuelerIDs) > MaxSchuelerEtiketten:
		return nil, http.StatusBadRequest, apierrors.BadRequest(fmt.Sprintf("Höchstens %d Schüler je Bogenauftrag, markiert sind %d",
			MaxSchuelerEtiketten, len(req.SchuelerIDs)), nil)
	}

	zeilen, err := leserAbfragen.LadeEtikettZeilen(r.Context(), req.SchuelerIDs)
	if err != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("schülerdaten konnten nicht gelesen werden: %w", err)
	}
	if len(zeilen) == 0 {
		return nil, http.StatusBadRequest, apierrors.BadRequest("Zu den markierten Schülern gibt es keine Daten mehr. Wurden sie inzwischen gelöscht?", nil)
	}
	// Ohne Nummer gibt es kein Strichcodebild, und das Etikett trüge nur Name und Klasse. Die
	// Leserdatei lässt solche Leser vor dem Druck aus; ein Fenster mit älterem Stand nicht.
	var ohneNummer []string
	for _, z := range zeilen {
		if z.BarcodeID == "" {
			ohneNummer = append(ohneNummer, strings.TrimSpace(z.Vorname+" "+z.Nachname))
		}
	}
	if len(ohneNummer) > 0 {
		return nil, http.StatusBadRequest, apierrors.BadRequest(meldungOhneAusweisnummer(ohneNummer), nil).
			SetzeOhnePerson(fmt.Sprintf("%d Leser ohne Ausweisnummer", len(ohneNummer)))
	}

	etiketten := make([]pdf.SchuelerEtikett, 0, len(zeilen))
	for _, z := range zeilen {
		etiketten = append(etiketten, pdf.SchuelerEtikett{
			BarcodeID: z.BarcodeID,
			Vorname:   z.Vorname,
			Nachname:  z.Nachname,
			Klasse:    z.Klasse,
		})
	}
	return etiketten, 0, nil
}

// meldungOhneAusweisnummer nennt die Leser, für die es kein Etikett gibt, und wo ihre Nummer
// eingetragen wird.
func meldungOhneAusweisnummer(namen []string) string {
	return fmt.Sprintf("Ohne Ausweisnummer gibt es kein Etikett: %s. Die Nummer wird in der Akte über „Bearbeiten“ eingetragen.",
		strings.Join(namen, ", "))
}
