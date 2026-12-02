package bestellung

import (
	"errors"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/kennung"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
)

// Der Warenkorb der Bücherei ist einer für alle, die bestellen dürfen, mit einer Zeile je Titel
// (repository/warenkorb.go). Jede Tür antwortet mit dem ganzen Warenkorb danach, damit das Fenster
// den Stand des Servers zeigt; die übrigen Fenster holen ihn auf das Signal „warenkorb“ neu.

const (
	meldungWarenkorbKennung    = "Die Kennung des Titels fehlt oder ist ungültig"
	meldungWarenkorbOhneZeile  = "Der Titel liegt nicht mehr im Warenkorb. Die Liste ist neu geladen."
	meldungWarenkorbMengeSumme = "Im Warenkorb stehen höchstens 200 Exemplare je Titel"
)

// warenkorbPositionAnlegenAnfrage legt einen Titel in den Warenkorb.
type warenkorbPositionAnlegenAnfrage struct {
	TitelID        string      `json:"titel_id" validate:"required,uuid_oder_leer"`
	Menge          int         `json:"menge"`
	PreisVorschlag betrag.Cent `json:"preis_vorschlag"`
	MitEtiketten   bool        `json:"generate_barcodes"`
	Mittel         string      `json:"mittel"`
}

// warenkorbPositionAendernAnfrage ändert nur die genannten Felder einer Zeile.
type warenkorbPositionAendernAnfrage struct {
	Menge          *int         `json:"menge"`
	Preis          *betrag.Cent `json:"preis"`
	MitEtiketten   *bool        `json:"generate_barcodes"`
	Mittel         *string      `json:"mittel"`
	PreisVorschlag *betrag.Cent `json:"preis_vorschlag"`
}

// Warenkorb liefert den Warenkorb der Bücherei.
func (t *Tueren) Warenkorb() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t.antworteMitWarenkorb(w, r)
	}
}

// WarenkorbPositionAnlegen legt einen Titel in den Warenkorb; liegt er schon darin, kommt die
// Menge dazu, und Topf und getippter Preis bleiben.
func (t *Tueren) WarenkorbPositionAnlegen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var anfrage warenkorbPositionAnlegenAnfrage
		if !tuer.LeseAnfrageStreng(w, r, &anfrage) {
			return
		}
		if satz := pruefeWarenkorbWerte(&anfrage.Menge, nil, &anfrage.PreisVorschlag, &anfrage.Mittel); satz != "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, satz, nil)
			return
		}
		err := repository.LegeInWarenkorb(r.Context(), t.DB.Pool, repository.WarenkorbZugang{
			TitelID: anfrage.TitelID, Menge: anfrage.Menge, PreisVorschlag: anfrage.PreisVorschlag,
			MitEtiketten: anfrage.MitEtiketten, Mittel: anfrage.Mittel,
		})
		switch {
		case errors.Is(err, repository.ErrWarenkorbTitelUnbekannt):
			apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, tuer.MeldungTitelNichtGefunden, err)
			return
		case errors.Is(err, repository.ErrWarenkorbMengeZuGross):
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungWarenkorbMengeSumme, err)
			return
		case err != nil:
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		t.MeldeWarenkorb()
		t.antworteMitWarenkorb(w, r)
	}
}

// WarenkorbPositionAendern ändert Menge, Preis, Etiketten oder Topf einer Zeile; was die Anfrage
// nicht nennt, bleibt. Einen DNB-Vorschlag übernimmt sie nur, solange die Zeile keinen Preis trägt.
func (t *Tueren) WarenkorbPositionAendern() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		titelID := r.PathValue("id")
		if !kennung.IstUUID(titelID) {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungWarenkorbKennung, nil)
			return
		}
		var anfrage warenkorbPositionAendernAnfrage
		if !tuer.LeseAnfrageStreng(w, r, &anfrage) {
			return
		}
		if satz := pruefeWarenkorbWerte(anfrage.Menge, anfrage.Preis, anfrage.PreisVorschlag, anfrage.Mittel); satz != "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, satz, nil)
			return
		}
		gefunden, err := repository.AendereWarenkorbPosition(r.Context(), t.DB.Pool, titelID, repository.WarenkorbAenderung{
			Menge: anfrage.Menge, Preis: anfrage.Preis, MitEtiketten: anfrage.MitEtiketten,
			Mittel: anfrage.Mittel, PreisVorschlag: anfrage.PreisVorschlag,
		})
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		if !gefunden {
			// Inzwischen bestellt oder entfernt, etwa an einem anderen Arbeitsplatz.
			apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungWarenkorbOhneZeile, nil)
			return
		}
		t.MeldeWarenkorb()
		t.antworteMitWarenkorb(w, r)
	}
}

// WarenkorbPositionLoeschen nimmt einen Titel aus dem Warenkorb. Liegt er nicht (mehr) darin, ist
// das Ziel schon erreicht, und kein Signal geht hinaus.
func (t *Tueren) WarenkorbPositionLoeschen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		titelID := r.PathValue("id")
		if !kennung.IstUUID(titelID) {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungWarenkorbKennung, nil)
			return
		}
		geloescht, err := repository.LoescheAusWarenkorb(r.Context(), t.DB.Pool, titelID)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		if geloescht > 0 {
			t.MeldeWarenkorb()
		}
		t.antworteMitWarenkorb(w, r)
	}
}

func (t *Tueren) antworteMitWarenkorb(w http.ResponseWriter, r *http.Request) {
	positionen, err := repository.LadeWarenkorb(r.Context(), t.DB.Pool)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}
	tuer.AntworteJSON(w, http.StatusOK, positionen)
}

// pruefeWarenkorbWerte prüft die genannten Werte mit den Grenzen der Bestellung
// (service.pruefePositionen); nil heißt nicht genannt. Leer heißt: alles gültig.
func pruefeWarenkorbWerte(menge *int, preis, vorschlag *betrag.Cent, mittel *string) string {
	if menge != nil && (*menge < 1 || *menge > repository.HoechsteMengeJePosition) {
		return meldungMengeUngueltig
	}
	for _, betragDerZeile := range []*betrag.Cent{preis, vorschlag} {
		if betragDerZeile != nil && (*betragDerZeile < 0 || *betragDerZeile > service.HoechsterEinzelpreis) {
			return meldungPreisUngueltig
		}
	}
	if mittel != nil && !mitteltopf.IstGueltig(*mittel) {
		return mitteltopf.MeldungUngueltig
	}
	return ""
}
