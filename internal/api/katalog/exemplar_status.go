package katalog

import (
	"errors"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
)

// exemplarStatusAnfrage ist der neue Status eines Exemplars.
type exemplarStatusAnfrage struct {
	IstAusleihbar   bool   `json:"ist_ausleihbar"`
	IstAusgesondert bool   `json:"ist_ausgesondert"`
	ZustandNotiz    string `json:"zustand_notiz"`
	// ZustandAbwertungProzent ist der Beschädigungsgrad des Exemplars, 0 bis 100. Ein Zeiger,
	// weil das Feld drei Zustände hat: Ein Wert setzt, 0 setzt zurück, und ein fehlendes Feld
	// lässt den Grad unangetastet. Ohne diese Unterscheidung löschte jeder andere Aufruf dieser
	// Tür einen erfassten Wasserschaden.
	//
	// Die Grenzen hält auch die Spalte (chk_zustand_abwertung_bereich); ohne die Prüfung hier
	// käme eine 140 als 500 zurück statt als Auskunft, was erlaubt ist.
	ZustandAbwertungProzent *int `json:"zustand_abwertung_prozent" validate:"omitempty,min=0,max=100"`
	// Hinweis zeigt die Theke, sobald das Exemplar gescannt wird. Ein Zeiger aus demselben Grund: Ein
	// fehlendes Feld lässt ihn stehen, ein leeres nimmt ihn weg.
	Hinweis *string `json:"hinweis"`
	// Bisher ist der Status beim Öffnen des Dialogs (repository.KatalogAbfragen.AendereExemplarStatus).
	// Ein Fenster aus der Zeit vor dem Feld schickt ihn nicht; dann prüft die Tür nicht.
	Bisher *exemplarStatusBisher `json:"bisher"`
}

// exemplarStatusBisher ist der Status, den der Dialog beim Öffnen gezeigt hat.
type exemplarStatusBisher struct {
	IstAusleihbar   bool `json:"ist_ausleihbar"`
	IstAusgesondert bool `json:"ist_ausgesondert"`
}

// ExemplarStatusAendern ändert Ausleihbarkeit, Aussonderung, Zustandsnotiz, Beschädigungsgrad
// und Hinweis eines Exemplars. Die Antwort nennt den neuen Ersatzwert und ob das Exemplar
// zum Bestand zählt.
func (t *Tueren) ExemplarStatusAendern(katalogAbfragen *repository.KatalogAbfragen, bescheidAbfragen *repository.BescheidAbfragen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t.aendereExemplarStatus(w, r, katalogAbfragen, bescheidAbfragen)
	}
}

// aendereExemplarStatus speichert Status und Zustand eines Exemplars und nennt den neuen
// Ersatzwert.
func (t *Tueren) aendereExemplarStatus(w http.ResponseWriter, r *http.Request, katalogAbfragen *repository.KatalogAbfragen, bescheidAbfragen *repository.BescheidAbfragen) {
	id := r.PathValue("id")
	if id == "" {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die Kennung des Exemplars fehlt", nil)
		return
	}

	var req exemplarStatusAnfrage
	if !tuer.LeseAnfrage(w, r, &req) {
		return
	}

	// Wer speichert, steht beim Aussondern im Protokoll.
	claims, ok := auth.ClaimsAusKontext(r.Context())
	if !ok {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusUnauthorized, auth.MeldungNichtAngemeldet, nil)
		return
	}

	ctx := r.Context()

	// Wer ein Exemplar von Hand auf „verfügbar" setzt, nimmt Notiz und Aussonderung zurück. War es
	// schon verfügbar, bleibt die Notiz (AendereExemplarStatus).
	//
	// Der Beschädigungsgrad bleibt dabei stehen: Er ist eine Eigenschaft des Buchs, kein
	// Status. Ein Band mit Wasserrand darf ausleihbar sein und trägt seinen Abschlag weiter;
	// sonst verlangte die Schule beim nächsten Verlust wieder den vollen Zeitwert für ein
	// sichtbar beschädigtes Buch.
	if req.IstAusleihbar {
		req.ZustandNotiz = ""
		req.IstAusgesondert = false
	}

	var bisher *repository.ExemplarStatusStand
	if req.Bisher != nil {
		bisher = &repository.ExemplarStatusStand{IstAusleihbar: req.Bisher.IstAusleihbar, IstAusgesondert: req.Bisher.IstAusgesondert}
	}
	befund, err := katalogAbfragen.AendereExemplarStatus(ctx, id, repository.ExemplarStatusAenderung{
		Bisher:           bisher,
		Neu:              repository.ExemplarStatusStand{IstAusleihbar: req.IstAusleihbar, IstAusgesondert: req.IstAusgesondert},
		ZustandNotiz:     req.ZustandNotiz,
		AbwertungProzent: req.ZustandAbwertungProzent,
		Hinweis:          req.Hinweis,
		BearbeiterID:     claims.KontoID,
	})
	if err != nil {
		antworteStatusFehler(w, err)
		return
	}

	// Die Antwort trägt den neuen Ersatzwert: Wer den Wertverlust gerade eingetragen hat,
	// sieht sofort, was das Buch damit noch wert ist. Gerechnet wird am Server, mit derselben
	// Funktion wie im Dialog zum Melden eines Schadens; die Oberfläche rechnet diese Zahl nie
	// selbst.
	//
	// Scheitert die Nachfrage, bleibt es bei der Erfolgsmeldung: Gespeichert ist
	// gespeichert, und eine fehlende Auskunft darf daraus keinen Fehler machen.
	// Kam ein verlorenes Buch zurück, nennt die Antwort die stornierte Forderung, oder wen
	// jemand anrufen muss, weil der Bescheid schon übergeben ist (wie der Fehlbestandsbericht).
	antwort := map[string]any{"status": "success",
		"stornierte_forderungen": befund.StornierteForderungen, "stornierter_betrag": befund.StornierterBetrag}
	if hinweis := befund.AufsichtHinweis(); hinweis != "" {
		antwort["hinweis"] = hinweis
	}
	// Wartet jemand auf den Titel, gehört das eben freigegebene Exemplar ins Abholfach.
	if befund.AbholfachFuer != "" {
		antwort["abholfach_fuer"] = befund.AbholfachFuer
	}
	if g, groessenErr := bescheidAbfragen.LadeGroessenFuerExemplar(ctx, id); groessenErr == nil {
		v := service.ErsatzwertVorschlagAus(g, service.LadeErsatzwertPreisquelle(ctx, t.DB.Pool))
		antwort["ersatzwert"] = v.Betrag
		antwort["ersatzwert_herleitung"] = v.Herleitung
		antwort["ersatzwert_bekannt"] = v.Bekannt
	}
	// Ob das Exemplar jetzt zum Bestand zählt: Freigeben und Aussondern holen ein bestelltes
	// Exemplar aus dem Zulauf, und die Karte der Buchakte benennt den Zustand danach.
	if imBestand, bestandErr := katalogAbfragen.IstExemplarImBestand(ctx, id); bestandErr == nil {
		antwort["im_bestand"] = imBestand
	}
	t.MeldeBestellstand()
	if befund.HatAktenGeaendert() {
		t.MeldeAusleihAenderung("")
	}
	tuer.AntworteJSON(w, http.StatusOK, antwort)
}

// antworteStatusFehler ordnet den Fehler eines Statuswechsels Status und Satz zu.
func antworteStatusFehler(w http.ResponseWriter, err error) {
	if errors.Is(err, repository.ErrExemplarInzwischenGeaendert) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, meldungExemplarInzwischenGeaendert, err)
		return
	}
	if errors.Is(err, repository.ErrExemplarNochVerliehen) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungExemplarVerliehen, err)
		return
	}
	if errors.Is(err, repository.ErrExemplarNichtGefunden) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungExemplarNichtGefunden, err)
		return
	}
	if errors.Is(err, repository.ErrHinweisUngueltig) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, repository.MitGrund(meldungHinweisNichtGespeichert, err), nil)
		return
	}
	apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
}
