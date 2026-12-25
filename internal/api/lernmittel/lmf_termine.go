package lernmittel

// Der LMF-Plan lesend: Rückgabe- und Ausgabetermine je Klasse. Das Kollegium liest sie im
// Portal, für alle gleich, und als PDF in der Form der früheren Excel-Liste. Lesen verlangt nur
// eine Sitzung (Stufe 0: Daten und Klassen, kein Bezug zu Schülern). Geschrieben wird der Plan
// als Reihenfolge (lmf_plan.go). Sichtbar sind nur veröffentlichte Pläne; den Entwurf als PDF
// für die Schulleitung bekommt nur der Planer (edit_lmf_plan) über eine eigene Route.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"

	"github.com/jackc/pgx/v5"
)

// lmfTermineAntwort ist die Antwort von GET /api/lmf-termine.
type lmfTermineAntwort struct {
	// Termine sind die des nächsten Plans (LMFAbfragen.LadeNaechstenPlan).
	Termine []repository.LMFTermin `json:"termine"`
	// Eingangsjahrgaenge (Einstellung): die Jahrgänge, die nach den Ferien Bücher
	// bekommen — für den erklärenden Satz über der Tabelle.
	Eingangsjahrgaenge []int `json:"eingangsjahrgaenge"`
}

// LMFTermine listet den Plan für das Kollegium: nur den nächsten, damit niemand zwischen
// Büchertausch und Ausgabe suchen muss, welcher gerade gilt.
func (t *Tueren) LMFTermine() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		abfragen := repository.NewLMFAbfragen(t.DB.Pool)
		eingang, err := t.lmfEingangsjahrgaenge(r.Context())
		if err != nil {
			return apierrors.Internal("Einstellungen laden", err)
		}
		termine, err := abfragen.LadeNaechstenPlan(r.Context(), t.Jetzt())
		if err != nil {
			return apierrors.Internal("LMF-Plan laden", err)
		}
		tuer.AntworteJSON(w, http.StatusOK, lmfTermineAntwort{Termine: termine, Eingangsjahrgaenge: eingang})
		return nil
	})
}

// lmfArtTitel ist die Überschrift je Art, dieselben Worte wie ARTEN in lmfplanDienst.js.
// „Rückgabe" und „Ausgabe" allein sagen zu wenig: Vor den Ferien tauschen die Klassen (alte ab,
// neue direkt mit), nach den Ferien bekommen nur die neu gebildeten Klassen ihre Bücher.
func lmfArtTitel(art string) string {
	if art == repository.LMFTerminAusgabe {
		return "Bücherausgabe nach den Sommerferien"
	}
	return "Büchertausch vor den Sommerferien"
}

// lmfArtErklaerung ist der eine Satz unter der Überschrift, mit den Eingangsjahrgängen.
func lmfArtErklaerung(art string, eingang []int) string {
	if art == repository.LMFTerminAusgabe {
		// Ohne bekannte Jahrgänge kein leeres Klammerpaar („(Jahrgang )"): Der Satz nennt dann
		// nur die Regel. Beide Seiten müssen das gleich halten; TestLMFTexte prüft es.
		if len(eingang) == 0 {
			return "Nur die neu gebildeten Klassen bekommen ihre Schulbücher"
		}
		return "Nur die neu gebildeten Klassen in Jahrgang " + jahrgaengeText(eingang) + " bekommen ihre Schulbücher"
	}
	return "Alle Klassen geben die alten Schulbücher ab und bekommen direkt die neuen; „Nur Rückgabe“ " +
		"gilt für Abschlussklassen und für Klassen, die zum neuen Schuljahr neu gebildet werden"
}

// jahrgaengeText: „5 und 7", „5, 7 und 11".
func jahrgaengeText(eingang []int) string {
	teile := make([]string, 0, len(eingang))
	for _, j := range eingang {
		teile = append(teile, fmt.Sprint(j))
	}
	if len(teile) <= 1 {
		return strings.Join(teile, "")
	}
	return strings.Join(teile[:len(teile)-1], ", ") + " und " + teile[len(teile)-1]
}

// lmfPlanAbschnitte gruppiert die Termine für das PDF: erst der Tausch vor den Ferien, dann
// die Ausgabe danach, je Abschnitt nach Zeitpunkt: Datum, Stunde und bei Gleichstand die
// Position im Plan.
//
// Das ist nicht die Reihenfolge der Zeilen im Planer: Ein fester Platz kann eine Zeile nach
// hinten schieben, ohne ihre Nummer zu ändern; im Planer bleibt sie Zeile 2, im Portal und im
// PDF steht sie dort, wo sie stattfindet. Das Kollegium liest einen Fahrplan, die Bibliothek
// arbeitet eine Reihenfolge ab. Die Position als letztes Kriterium hält die Ausgabe stabil; die
// Kennung einer Zeile ist nach jedem Speichern neu.
//
// „Nur Rückgabe" steht, wo die Bibliothek es hingeschrieben hat: im Vermerk.
func lmfPlanAbschnitte(termine []repository.LMFTermin, eingang []int) ([]pdf.LMFPlanAbschnitt, error) {
	abschnitte := []pdf.LMFPlanAbschnitt{
		{Titel: lmfArtTitel(repository.LMFTerminRueckgabe), Untertitel: lmfArtErklaerung(repository.LMFTerminRueckgabe, eingang)},
		{Titel: lmfArtTitel(repository.LMFTerminAusgabe), Untertitel: lmfArtErklaerung(repository.LMFTerminAusgabe, eingang)},
	}
	for _, t := range termine {
		datum, err := schulzeit.Kalendertag(t.Datum)
		if err != nil {
			return nil, err
		}
		z := pdf.LMFPlanZeile{Datum: datum, Stunde: t.Stunde, Klassen: strings.Join(t.Klassen, "/"), Vermerk: t.Vermerk}
		if t.Art == repository.LMFTerminAusgabe {
			abschnitte[1].Zeilen = append(abschnitte[1].Zeilen, z)
		} else {
			abschnitte[0].Zeilen = append(abschnitte[0].Zeilen, z)
		}
	}
	return abschnitte, nil
}

// LMFPlanPDF liefert den Plan als PDF in der Form der früheren Excel-Liste: für das Kollegium
// denselben Plan wie LMFTermine. mitEntwuerfen = true ist die Planer-Route (edit_lmf_plan): die
// Pläne, die der Planer zeigt, auch als Entwurf, damit die Schulleitung sie abnehmen kann.
func (t *Tueren) LMFPlanPDF(mitEntwuerfen bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		abfragen := repository.NewLMFAbfragen(t.DB.Pool)
		eingang, err := t.lmfEingangsjahrgaenge(r.Context())
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		termine, err := t.lmfPlanFuerPDF(r.Context(), abfragen, mitEntwuerfen)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		if len(termine) == 0 {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Der LMF-Plan ist leer", nil)
			return
		}
		abschnitte, err := lmfPlanAbschnitte(termine, eingang)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		schule, err := tuer.LadeSchule(r.Context(), t.DB.Pool)
		if err != nil {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusInternalServerError, tuer.MeldungEinstellungenUnlesbar, err)
			return
		}
		pdfDaten, err := pdf.ErzeugeLMFPlan(abschnitte, schule)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		tuer.AntworteDatei(w, tuer.ContentTypePDF, tuer.Speichern, "LMF-Plan.pdf", pdfDaten)
	}
}

// lmfPlanFuerPDF liefert die Termine für das Blatt. Im Planer sind das je Art die des neuesten
// Plans, solange er nicht vorbei ist, wie auf dem Bildschirm (ladeLMFPlanStand): Sonst stünde die
// Ausgabe vom letzten August mit auf dem Blatt für die Schulleitung.
func (t *Tueren) lmfPlanFuerPDF(ctx context.Context, abfragen *repository.LMFAbfragen, mitEntwuerfen bool) ([]repository.LMFTermin, error) {
	if !mitEntwuerfen {
		return abfragen.LadeNaechstenPlan(ctx, t.Jetzt())
	}
	var planIDs []string
	for _, art := range []string{repository.LMFTerminRueckgabe, repository.LMFTerminAusgabe} {
		stand, err := abfragen.LadeNeuestenPlan(ctx, art)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !service.IstLMFPlanVorbei(stand, t.Jetzt()) {
			planIDs = append(planIDs, stand.Plan.ID)
		}
	}
	return abfragen.LadeTermine(ctx, planIDs)
}
