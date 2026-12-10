package katalog

import (
	"errors"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/repository"
)

// ExemplarAussondern ist „Exemplar löschen" in der Buchakte: Es sondert ein Exemplar mit dem Grund
// aus dem Körper ({"grund": "AUSSORTIERT"}) aus. Die Zeile bleibt und steht im Abgangsbuch, weil
// Ausleihen und Schadensfälle an ihr hängen (KatalogAbfragen.SondereExemplarAus). Ein verliehenes
// Exemplar lehnt die Tür mit 400 ab.
func (t *Tueren) ExemplarAussondern(katalogAbfragen *repository.KatalogAbfragen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := auth.ClaimsAusKontext(r.Context())
		if !ok {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusUnauthorized, auth.MeldungNichtAngemeldet, nil)
			return
		}

		id := r.PathValue("id")
		if id == "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die Kennung des Exemplars fehlt", nil)
			return
		}

		grund, ok := leseGrund(w, r)
		if !ok {
			return
		}

		ctx := r.Context()

		abholfachGeraeumt, err := katalogAbfragen.SondereExemplarAus(ctx, id, grund, claims.KontoID)
		if err != nil {
			antworteAussonderungsFehler(w, err)
			return
		}

		// Aussondern holt ein bestelltes Exemplar aus dem Zulauf. Lag es für einen Wartenden im
		// Abholfach, zeigt dessen Akte jetzt wieder „wartet“.
		t.MeldeBestellstand()
		if abholfachGeraeumt {
			t.MeldeAusleihAenderung("")
		}
		tuer.AntworteErfolg(w)
	}
}

// antworteAussonderungsFehler ordnet den Fehler eines Aussonderns Status und Satz zu, am
// Fehlerwert und nicht am Text der Meldung: Eine umformulierte Meldung machte aus der Auskunft sonst
// einen Serverfehler.
func antworteAussonderungsFehler(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrExemplarNochVerliehen):
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungExemplarVerliehen, err)
	case errors.Is(err, repository.ErrExemplarNichtGefunden):
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungExemplarNichtGefunden, err)
	default:
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
	}
}

// leseGrund liest den Grund einer Aussonderung aus dem Körper {"grund": "AUSSORTIERT"}. Ist der
// Körper nicht lesbar, zu groß oder der Grund keiner der vier, ist die Antwort geschrieben und ok
// false.
func leseGrund(w http.ResponseWriter, r *http.Request) (grund string, ok bool) {
	var eingabe struct {
		Grund string `json:"grund"`
	}
	if !tuer.LeseAnfrage(w, r, &eingabe) {
		return "", false
	}
	if !repository.IstAussonderungsgrund(eingabe.Grund) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, meldungGrundFehlt, nil)
		return "", false
	}
	return eingabe.Grund, true
}
