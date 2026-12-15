package druck

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/buchetikett"
	"bibliothek/internal/pdf"
	"bibliothek/internal/repository"

	"github.com/phpdave11/gofpdf"
)

// etikettenbogenAnfrage ist ein Druckauftrag aus dem Druck-Center: Format, Startposition, Aufdruck
// und die Etiketten. AlsSignatur druckt statt des Codes die Signatur für den Buchrücken, auf
// denselben Bögen; MitSignatur setzt hinter das Etikett mit dem Code das Signaturetikett desselben
// Exemplars. SignaturSchrift ist die Größe der Signatur in Punkt, 0 heißt die Vorgabe. Merken
// schickt nur der Druck, nicht die Vorschau desselben Bogens: Dann merkt sich der Server das
// nächste freie Feld.
type etikettenbogenAnfrage struct {
	FormatID        string                `json:"formatId"`
	Startposition   int                   `json:"startPosition"`
	AlsQR           bool                  `json:"isQR"`
	AlsSignatur     bool                  `json:"alsSignatur"`
	MitSignatur     bool                  `json:"mitSignatur"`
	SignaturSchrift float64               `json:"signaturSchrift"`
	Merken          bool                  `json:"merken"`
	Etiketten       []buchetikett.Etikett `json:"items"`
}

// MaxBuchEtiketten deckelt einen Druckauftrag. Jedes Etikett kostet ein Strichcode-Bild, und die
// Erzeugung läuft weiter, wenn die Anfrage abgelaufen ist; einige Aufträge mit 150.000 Einträgen
// zugleich legten den Server lahm. 5000 Etiketten sind über 200 Bögen.
const MaxBuchEtiketten = 5000

// Etikettenbogen liefert die Etiketten eines Druckauftrags als Bogen im PDF. Signatur,
// Anschaffungsjahr und Topf trägt der Server nach (buchetikett.ErgaenzeServerfelder), weil der
// Browser nur Barcode, Titel und Autor schickt.
func (t *Tueren) Etikettenbogen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req etikettenbogenAnfrage
		if !tuer.LeseAnfrage(w, r, &req) {
			return
		}
		if fehler := pruefeEtikettenbogenAnfrage(&req); fehler != nil {
			apierrors.AntworteFehler(w, http.StatusBadRequest, fehler)
			return
		}
		t.verarbeiteEtikettenbogen(r.Context(), w, req)
	}
}

// pruefeEtikettenbogenAnfrage prüft Menge und Schriftgröße des Auftrags und setzt für eine
// Schriftgröße 0 die Vorgabe ein.
func pruefeEtikettenbogenAnfrage(req *etikettenbogenAnfrage) error {
	if len(req.Etiketten) == 0 {
		return apierrors.BadRequest("Keine Exemplare angegeben", nil)
	}
	if len(req.Etiketten) > MaxBuchEtiketten {
		return apierrors.BadRequest(fmt.Sprintf("Höchstens %d Etiketten je Druckauftrag, gewählt sind %d",
			MaxBuchEtiketten, len(req.Etiketten)), nil)
	}
	if req.SignaturSchrift == 0 {
		req.SignaturSchrift = pdf.SignaturSchriftVorgabe
	}
	if req.SignaturSchrift < pdf.SignaturSchriftKleinste || req.SignaturSchrift > pdf.SignaturSchriftGroesste {
		return apierrors.BadRequest(fmt.Sprintf("Die Schriftgröße der Signatur liegt zwischen %g und %g pt",
			pdf.SignaturSchriftKleinste, pdf.SignaturSchriftGroesste), nil)
	}
	return nil
}

// verarbeiteEtikettenbogen erzeugt den Bogen eines geprüften Auftrags und schickt ihn; der Druck
// hält vorher fest, wo der nächste auf diesem Bogen beginnt.
func (t *Tueren) verarbeiteEtikettenbogen(ctx context.Context, w http.ResponseWriter, req etikettenbogenAnfrage) {
	buchetikett.ErgaenzeServerfelder(ctx, t.DB.Pool, req.Etiketten)
	if req.FormatID == pdf.LernmittelEtikettFormat && !req.AlsSignatur {
		antworteLernmittelEtiketten(w, req.Etiketten, buchetikett.LadeKopf(ctx, t.DB.Pool))
		return
	}
	// Ein unbekanntes Format druckte sonst still auf den Bogen der Vorgabe, und das fiele erst am
	// verdruckten Bogen auf; dieselbe Prüfung wie bei den Schüler-Etiketten.
	if fehler := pruefeBogenParameter(req.FormatID, &req.Startposition); fehler != nil {
		apierrors.AntworteFehler(w, http.StatusBadRequest, fehler)
		return
	}

	farben, ok := t.ladeEtikettFarben(ctx, w, req)
	if !ok {
		return
	}
	var bogen *gofpdf.Fpdf
	dateiname := "etiketten_custom.pdf"
	if req.AlsSignatur {
		bogen, dateiname = baueSignaturBogen(w, req, farben), "etiketten_signatur.pdf"
	} else {
		bogen = baueBuchBogen(w, req, buchetikett.LadeKopf(ctx, t.DB.Pool), farben)
	}
	if bogen == nil {
		return
	}
	if req.Merken {
		t.schreibeBogenstand(ctx, req.FormatID, req.Startposition, req.belegteFelder(), req.gedruckteSchrift())
	}
	tuer.SetzeDateiKopf(w, tuer.ContentTypePDF, tuer.Zeigen, dateiname)
	if err := bogen.Output(w); err != nil {
		slog.Error("Fehler beim Senden des PDFs", "fehler", err)
	}
}

// belegteFelder zählt die Felder, die der Auftrag auf dem Bogen belegt: mit der Signatur hinter dem
// Code zwei je Exemplar.
func (req etikettenbogenAnfrage) belegteFelder() int {
	if req.MitSignatur && !req.AlsSignatur {
		return 2 * len(req.Etiketten)
	}
	return len(req.Etiketten)
}

// gedruckteSchrift ist die Schriftgröße der Signatur, wenn der Auftrag eine druckt, sonst 0.
func (req etikettenbogenAnfrage) gedruckteSchrift() float64 {
	if req.AlsSignatur || req.MitSignatur {
		return req.SignaturSchrift
	}
	return 0
}

// baueBuchBogen setzt die Etiketten auf einen der Bögen aus pdf.etikettFormate, mit MitSignatur je
// Exemplar das Signaturetikett dahinter. Bei nil ist die Fehlerantwort geschrieben.
func baueBuchBogen(w http.ResponseWriter, req etikettenbogenAnfrage, kopf buchetikett.Kopf, farben map[string]string) *gofpdf.Fpdf {
	etiketten := buchetikett.PDFEtiketten(req.Etiketten, kopf)
	if req.MitSignatur {
		signaturen, ok := signaturEtiketten(w, req.Etiketten, farben)
		if !ok {
			return nil
		}
		return pdf.ErzeugeBuchEtikettenMitSignatur(req.FormatID, req.Startposition, req.AlsQR, req.SignaturSchrift, etiketten, signaturen)
	}
	bogen, err := pdf.ErzeugeBuchEtiketten(req.FormatID, req.Startposition, req.AlsQR, etiketten)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, fmt.Errorf("fehler bei der pdf generierung: %w", err))
		return nil
	}
	return bogen
}

// antworteLernmittelEtiketten liefert das große Lernmittel-Etikett mit demselben Erzeuger wie die
// Seite des Lieferanten, für ein Buch aus jedem Topf: Wer druckt, wählt die Größe. Den
// Eigentumsvermerk wählt der Kopf je Exemplar nach dem Topf.
func antworteLernmittelEtiketten(w http.ResponseWriter, etiketten []buchetikett.Etikett, kopf buchetikett.Kopf) {
	daten, err := pdf.ErzeugeLernmittelEtiketten(buchetikett.PDFEtiketten(etiketten, kopf))
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}
	tuer.AntworteDatei(w, tuer.ContentTypePDF, tuer.Zeigen, "etiketten_gross.pdf", daten)
}

// ladeEtikettFarben lädt die Farben der Fächer, wenn der Auftrag Signaturetiketten druckt. Bei false
// ist die Fehlerantwort geschrieben: Ohne die Farben kämen die Etiketten weiß aus dem Drucker.
func (t *Tueren) ladeEtikettFarben(ctx context.Context, w http.ResponseWriter, req etikettenbogenAnfrage) (map[string]string, bool) {
	if !req.AlsSignatur && !req.MitSignatur {
		return nil, true
	}
	barcodes := make([]string, 0, len(req.Etiketten))
	for _, e := range req.Etiketten {
		barcodes = append(barcodes, e.BarcodeID)
	}
	farben, err := repository.LadeEtikettFarben(ctx, t.DB.Pool, barcodes)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, fmt.Errorf("farben der fächer laden: %w", err))
		return nil, false
	}
	return farben, true
}

// baueSignaturBogen setzt die Signaturetiketten für den Buchrücken auf den Bogen des Auftrags. Bei
// nil ist die Fehlerantwort geschrieben.
func baueSignaturBogen(w http.ResponseWriter, req etikettenbogenAnfrage, farben map[string]string) *gofpdf.Fpdf {
	signaturen, ok := signaturEtiketten(w, req.Etiketten, farben)
	if !ok {
		return nil
	}
	return pdf.ErzeugeSignaturEtiketten(req.FormatID, req.Startposition, req.SignaturSchrift, signaturen)
}

// signaturEtiketten liefert je Etikett sein Signaturetikett in der Farbe seines Fachs. Die Signatur
// kommt vom Exemplar oder seinem Titel (buchetikett.ErgaenzeServerfelder); ohne sie bliebe das
// Etikett leer. Dann lehnt die Tür den ganzen Auftrag ab und nennt die Barcodes, statt sie still
// auszulassen; ok ist false, die Antwort ist geschrieben.
func signaturEtiketten(w http.ResponseWriter, etiketten []buchetikett.Etikett, farben map[string]string) (signaturen []pdf.SignaturEtikett, ok bool) {
	var ohne []string
	signaturen = make([]pdf.SignaturEtikett, 0, len(etiketten))
	for _, e := range etiketten {
		if strings.TrimSpace(e.Signatur) == "" {
			ohne = append(ohne, e.BarcodeID)
		}
		signaturen = append(signaturen, pdf.SignaturEtikett{
			Zeilen: repository.SignaturZeilen(e.Signatur),
			Farbe:  farben[e.BarcodeID],
		})
	}
	if len(ohne) > 0 {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest,
			"Ohne Signatur am Titel gibt es kein Signatur-Etikett: "+barcodeAufzaehlung(ohne), nil)
		return nil, false
	}
	return signaturen, true
}

// barcodeAufzaehlung nennt höchstens drei Barcodes und den Rest als Zahl, damit die Meldung in
// die Zeile unter der Vorschau passt.
func barcodeAufzaehlung(barcodes []string) string {
	const hoechstens = 3
	if len(barcodes) <= hoechstens {
		return strings.Join(barcodes, ", ")
	}
	return fmt.Sprintf("%s und %d weitere", strings.Join(barcodes[:hoechstens], ", "), len(barcodes)-hoechstens)
}
