package druck

import (
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/pdf"
)

// listenAnfrage ist eine Liste, wie die Seite sie gerade zeigt: Auswahl, Reihenfolge und Wortlaut
// kommen von dort, gesetzt wird sie hier wie jedes andere Blatt. Aus der Datenbank kommt nur der Kopf
// der Schule; das Blatt nennt niemandem mehr, als seine Seite ihm schon gezeigt hat.
type listenAnfrage struct {
	Titel      string         `json:"titel" validate:"required"`
	Nebenzeile string         `json:"nebenzeile"`
	Spalten    []listenSpalte `json:"spalten" validate:"min=1,dive"`
	Zeilen     []listenZeile  `json:"zeilen"`
}

type listenSpalte struct {
	Kopf string        `json:"kopf" validate:"required"`
	Art  pdf.ListenArt `json:"art" validate:"omitempty,oneof=einzeilig zahl frist kaestchen"`
}

type listenZeile struct {
	Gruppe       string   `json:"gruppe"`
	Zellen       []string `json:"zellen"`
	Ueberfaellig bool     `json:"ueberfaellig"`
}

// Liste druckt eine Liste vom Bildschirm als PDF.
func (t *Tueren) Liste() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		var anfrage listenAnfrage
		if !tuer.LeseAnfrageStreng(w, r, &anfrage) {
			return nil
		}
		liste := pdf.Liste{Titel: anfrage.Titel, Nebenzeile: anfrage.Nebenzeile,
			Spalten: make([]pdf.ListenSpalte, 0, len(anfrage.Spalten)), Zeilen: make([]pdf.ListenZeile, 0, len(anfrage.Zeilen))}
		for _, s := range anfrage.Spalten {
			liste.Spalten = append(liste.Spalten, pdf.ListenSpalte(s))
		}
		for _, z := range anfrage.Zeilen {
			// Ein Wert ohne Spalte fehlte still auf dem Blatt.
			if len(z.Zellen) > len(liste.Spalten) {
				return apierrors.BadRequest("Eine Zeile der Liste hat mehr Werte als Spalten", nil)
			}
			liste.Zeilen = append(liste.Zeilen, pdf.ListenZeile{Gruppe: z.Gruppe, Zellen: z.Zellen, Ueberfaellig: z.Ueberfaellig})
		}
		return t.antworteBlatt(w, r, "Liste.pdf", func(schule pdf.SchuleInfo) ([]byte, error) {
			return pdf.ErzeugeListe(liste, schule)
		})
	})
}

// zettelAnfrage sind die Zettel für zurückgelegte Stapel, je markiertem Eintrag einer.
type zettelAnfrage struct {
	Zettel []zettelEintrag `json:"zettel" validate:"min=1"`
}

type zettelEintrag struct {
	Fuer   string   `json:"fuer"`
	Titel  string   `json:"titel"`
	Zeilen []string `json:"zeilen"`
}

// Zettel druckt je Eintrag ein Blatt als PDF.
func (t *Tueren) Zettel() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		var anfrage zettelAnfrage
		if !tuer.LeseAnfrageStreng(w, r, &anfrage) {
			return nil
		}
		zettel := make([]pdf.Zettel, 0, len(anfrage.Zettel))
		for _, z := range anfrage.Zettel {
			zettel = append(zettel, pdf.Zettel(z))
		}
		return t.antworteBlatt(w, r, "Zettel.pdf", func(schule pdf.SchuleInfo) ([]byte, error) {
			return pdf.ErzeugeZettel(zettel, schule)
		})
	})
}

// antworteBlatt setzt ein Blatt mit dem Kopf der Schule und schickt es.
func (t *Tueren) antworteBlatt(w http.ResponseWriter, r *http.Request, dateiname string, erzeuge func(pdf.SchuleInfo) ([]byte, error)) error {
	schule, err := tuer.LadeSchule(r.Context(), t.DB.Pool)
	if err != nil {
		return apierrors.Internal(tuer.MeldungEinstellungenUnlesbar, err)
	}
	blatt, err := erzeuge(schule)
	if err != nil {
		return apierrors.Internal("Das Blatt ließ sich nicht drucken", err)
	}
	tuer.AntworteDatei(w, tuer.ContentTypePDF, tuer.Zeigen, dateiname, blatt)
	return nil
}
