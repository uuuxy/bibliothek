package druck

import (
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
// Exemplars. SignaturSchrift ist die Größe der Signatur in Punkt, 0 heißt die Vorgabe.
type etikettenbogenAnfrage struct {
	FormatID        string                `json:"formatId"`
	Startposition   int                   `json:"startPosition"`
	AlsQR           bool                  `json:"isQR"`
	AlsSignatur     bool                  `json:"alsSignatur"`
	MitSignatur     bool                  `json:"mitSignatur"`
	SignaturSchrift float64               `json:"signaturSchrift"`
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

		if len(req.Etiketten) == 0 {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Keine Exemplare angegeben", nil)
			return
		}
		if len(req.Etiketten) > MaxBuchEtiketten {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, fmt.Sprintf("Höchstens %d Etiketten je Druckauftrag, gewählt sind %d",
				MaxBuchEtiketten, len(req.Etiketten)), nil)
			return
		}

		if req.SignaturSchrift == 0 {
			req.SignaturSchrift = pdf.SignaturSchriftVorgabe
		}
		if req.SignaturSchrift < pdf.SignaturSchriftKleinste || req.SignaturSchrift > pdf.SignaturSchriftGroesste {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, fmt.Sprintf("Die Schriftgröße der Signatur liegt zwischen %g und %g pt",
				pdf.SignaturSchriftKleinste, pdf.SignaturSchriftGroesste), nil)
			return
		}

		ctx := r.Context()
		buchetikett.ErgaenzeServerfelder(ctx, t.DB.Pool, req.Etiketten)
		if req.AlsSignatur {
			antworteSignaturEtiketten(w, req)
			return
		}
		kopf := buchetikett.LadeKopf(ctx, t.DB.Pool)

		if req.FormatID == pdf.LernmittelEtikettFormat {
			antworteLernmittelEtiketten(w, req.Etiketten, kopf)
			return
		}

		antworteBuchEtiketten(w, req, kopf)
	}
}

// antworteBuchEtiketten setzt die Etiketten auf einen der Bögen aus pdf.etikettFormate. Ein
// unbekanntes Format druckte sonst still auf den Bogen der Vorgabe, und das fiele erst am
// verdruckten Bogen auf; dieselbe Prüfung wie bei den Schüler-Etiketten.
func antworteBuchEtiketten(w http.ResponseWriter, req etikettenbogenAnfrage, kopf buchetikett.Kopf) {
	if fehler := pruefeBogenParameter(req.FormatID, &req.Startposition); fehler != nil {
		apierrors.AntworteFehler(w, http.StatusBadRequest, fehler)
		return
	}
	etiketten := buchetikett.PDFEtiketten(req.Etiketten, kopf)
	var bogen *gofpdf.Fpdf
	if req.MitSignatur {
		signaturen, ok := signaturEtiketten(w, req.Etiketten)
		if !ok {
			return
		}
		bogen = pdf.ErzeugeBuchEtikettenMitSignatur(req.FormatID, req.Startposition, req.AlsQR, req.SignaturSchrift, etiketten, signaturen)
	} else {
		var err error
		bogen, err = pdf.ErzeugeBuchEtiketten(req.FormatID, req.Startposition, req.AlsQR, etiketten)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, fmt.Errorf("fehler bei der pdf generierung: %w", err))
			return
		}
	}

	tuer.SetzeDateiKopf(w, tuer.ContentTypePDF, tuer.Zeigen, "etiketten_custom.pdf")

	if err := bogen.Output(w); err != nil {
		slog.Error("Fehler beim Senden des PDFs", "fehler", err)
	}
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

// antworteSignaturEtiketten liefert die Signaturetiketten für den Buchrücken auf dem Bogen des
// Auftrags.
func antworteSignaturEtiketten(w http.ResponseWriter, req etikettenbogenAnfrage) {
	if fehler := pruefeBogenParameter(req.FormatID, &req.Startposition); fehler != nil {
		apierrors.AntworteFehler(w, http.StatusBadRequest, fehler)
		return
	}
	signaturen, ok := signaturEtiketten(w, req.Etiketten)
	if !ok {
		return
	}

	bogen := pdf.ErzeugeSignaturEtiketten(req.FormatID, req.Startposition, req.SignaturSchrift, signaturen)
	tuer.SetzeDateiKopf(w, tuer.ContentTypePDF, tuer.Zeigen, "etiketten_signatur.pdf")
	if err := bogen.Output(w); err != nil {
		slog.Error("Fehler beim Senden des PDFs", "fehler", err)
	}
}

// signaturEtiketten liefert je Etikett sein Signaturetikett. Die Signatur kommt vom Exemplar oder
// seinem Titel (buchetikett.ErgaenzeServerfelder); ohne sie bliebe das Etikett leer. Dann lehnt die
// Tür den ganzen Auftrag ab und nennt die Barcodes, statt sie still auszulassen; ok ist false, die
// Antwort ist geschrieben.
func signaturEtiketten(w http.ResponseWriter, etiketten []buchetikett.Etikett) (signaturen []pdf.SignaturEtikett, ok bool) {
	var ohne []string
	signaturen = make([]pdf.SignaturEtikett, 0, len(etiketten))
	for _, e := range etiketten {
		if strings.TrimSpace(e.Signatur) == "" {
			ohne = append(ohne, e.BarcodeID)
		}
		signaturen = append(signaturen, pdf.SignaturEtikett{Zeilen: repository.SignaturZeilen(e.Signatur)})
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
