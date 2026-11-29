package bestellung

import (
	"context"
	"errors"
	"net/http"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/pdf"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// bestellungBestaetigenAnfrage ist der Rumpf von PUT /api/bestellungen/{id}/bestaetigen.
type bestellungBestaetigenAnfrage struct {
	// EtikettenGroesse: welche Etikettengröße der Lieferant (laut externer Rückmeldung,
	// z. B. über seinen eigenen Link) letztlich gewählt/gedruckt hat.
	EtikettenGroesse string `json:"etiketten_groesse"`
	// EtikettenFormat: bei 'klein' zusätzlich das Bogenraster (siehe pdf.EtikettFormate).
	// Optional — wer nachträgt, weiß es nicht immer.
	EtikettenFormat string `json:"etiketten_format"`
}

// bestellungImBestaetigungsweg beantwortet für beide Bestätigungs-Türen dieselbe Frage:
// Gehört diese Bestellung überhaupt zum Bestätigungs-Weg?
// Die Abfrage und ihre zwei Wege stehen an repository.IstBestellungImBestaetigungsweg.
func (t *Tueren) bestellungImBestaetigungsweg(ctx context.Context, id string) (bool, error) {
	return repository.IstBestellungImBestaetigungsweg(ctx, t.DB.Pool, id)
}

// BestellungBestaetigen trägt einen rein externen Vorgang nach: Manche
// Lieferanten wählen über ihren eigenen Link die Etikettengröße und bestätigen die
// Bestellung selbst — Bibliosys bekommt davon keine automatische Rückmeldung. Dieser
// Endpunkt lässt jemanden aus der Bibliothek diesen Status manuell nachtragen, damit er
// in der Bestellhistorie sichtbar ist.
func (t *Tueren) BestellungBestaetigen() http.HandlerFunc {
	return t.trageBestaetigungNach
}

// trageBestaetigungNach steht auf der obersten Ebene und nicht als Closure in
// BestellungBestaetigen.
//
// Das ist keine Stilfrage: Für die Cognitive-Complexity-Messung zählt eine Closure als
// eigene Verschachtelungsebene, und dadurch wiegt jedes `if` in diesem Rumpf eins mehr.
// Als Closure kam die Funktion auf 18 und riss die Schwelle von 15 — obwohl sie nichts
// weiter tut als sechs Vorbedingungen der Reihe nach abzuräumen. Verschoben, nicht
// zerschnitten: Die Abfolge bleibt am Stück lesbar (vgl. die übrigen Türen).
func (t *Tueren) trageBestaetigungNach(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die Kennung der Bestellung fehlt", nil)
		return
	}

	var req bestellungBestaetigenAnfrage
	if !tuer.LeseAnfrage(w, r, &req) {
		return
	}
	if req.EtikettenGroesse != "klein" && req.EtikettenGroesse != "gross" {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die Größe der Etiketten muss klein oder groß sein", nil)
		return
	}
	if !pdf.IstBekanntesEtikettFormat(req.EtikettenFormat) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Unbekanntes Format der Etiketten", nil)
		return
	}

	ctx := r.Context()

	imBestaetigungsweg, err := t.bestellungImBestaetigungsweg(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Bestellung nicht gefunden", nil)
			return
		}
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}

	if !imBestaetigungsweg {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Diese Bestellung hat keinen Bestätigungsschritt", nil)
		return
	}

	// 'bibliothek' hält fest, dass hier jemand aus dem Haus nachgetragen hat. Über den
	// Link bestätigt der Lieferant selbst und die Spalte trägt 'lieferant' — dieselbe
	// Statuszeile, aber eine andere Aussage.
	bereits, err := t.bestaetigeBestellung(ctx, id, req.EtikettenGroesse, req.EtikettenFormat, "bibliothek")
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}
	if bereits {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, "Die Bestellung ist bereits bestätigt", nil)
		return
	}

	tuer.AntworteJSON(w, http.StatusOK, map[string]any{
		"status":            "success",
		"etiketten_groesse": req.EtikettenGroesse,
	})
}

// bestaetigeBestellung trägt die Bestätigung ein und meldet über bereits=true, dass sie schon
// vorlag. Der Link und der Nachtrag von Hand laufen beide hier durch: eine Stelle, an der der
// Zustand kippt. Die Anweisung steht an repository.BestaetigeBestellung.
func (t *Tueren) bestaetigeBestellung(ctx context.Context, bestellungID, groesse, format, durch string) (bereits bool, err error) {
	bereits, err = repository.BestaetigeBestellung(ctx, t.DB.Pool, bestellungID, groesse, format, durch)
	if err == nil && !bereits {
		t.meldeBestellstand()
	}
	return bereits, err
}

// meldeBestellstand sagt allen offenen Ansichten, dass sie ihre Bestellungen und den Wareneingang neu
// holen sollen. Das Signal trägt keine Daten: Auf der Leitung hängen auch Sitzungen des Kollegiums, und jede Ansicht
// fragt danach ihren eigenen Endpunkt.
func (t *Tueren) meldeBestellstand() {
	if t.Broker != nil {
		t.Broker.Verteile("bestellstand", "{}")
	}
}
