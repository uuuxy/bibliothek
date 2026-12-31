package theke

import (
	"context"
	"net/http"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
)

// suchErgebnis sind die Treffer der unscharfen Suche nach Lesern und Titeln. LeserGesamt und
// TitelGesamt nennen die Zahl der Treffer vor der Grenze, damit die Omnibox eine gekürzte
// Liste als gekürzt ausweisen kann.
type suchErgebnis struct {
	Leser       []thekenLeser      `json:"students"`
	Titel       []repository.Titel `json:"books"`
	LeserGesamt int                `json:"students_total"`
	TitelGesamt int                `json:"books_total"`
	// Exemplare sind die Bücher, auf deren Etikett aus der bisherigen Bibliothekssoftware die Eingabe
	// gedruckt ist. Gescannt liefert es eine andere Nummer, getippt kann „1984“ auch ein Titel sein oder in
	// einem Ausweis stehen: Deshalb wählt ein Mensch, bevor die Theke bucht.
	Exemplare []service.ExemplarTreffer `json:"exemplare"`
}

// Suche sucht unscharf nach Lesern und Titeln, ohne Vorsilbe (GET /api/search). Einen Scan
// bucht die Theke über POST /api/action; diese Suche bucht nie.
func (t *Tueren) Suche(leserAbfragen *repository.LeserAbfragen, katalogAbfragen *repository.KatalogAbfragen) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		suchtext := strings.TrimSpace(r.URL.Query().Get("q"))
		if suchtext == "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Bitte einen Suchbegriff eingeben", nil)
			return
		}

		ctx := r.Context()

		grenze := 10

		// Die zwei Abfragen laufen nacheinander: Mit der Grenze ist das gegen die Datenbank
		// des Servers schnell genug und einfacher als Nebenläufigkeit.
		leser, leserGesamt, err := leserAbfragen.FindeUnscharf(ctx, suchtext, grenze)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}

		titel, titelGesamt, err := katalogAbfragen.FindeTitelUnscharf(ctx, suchtext, grenze)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		if titel == nil {
			titel = []repository.Titel{}
		}

		exemplare, err := findeExemplareMitAufdruck(ctx, katalogAbfragen, suchtext)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}

		// Reduktion auf die Theken-Sicht: /api/search hängt an perform_actions
		// (auch Helfer-Rolle) — Adresse, Eltern-Mail und Geburtsdatum gehören
		// nicht in diese Antwort.
		// zuThekenLesern liefert nie nil, damit das JSON ein leeres Array trägt.
		ergebnis := suchErgebnis{
			Leser:       zuThekenLesern(leser),
			Titel:       titel,
			LeserGesamt: leserGesamt,
			TitelGesamt: titelGesamt,
			Exemplare:   exemplare,
		}

		tuer.AntworteJSON(w, http.StatusOK, ergebnis)
	}
}

// findeExemplareMitAufdruck lädt die Exemplare, auf deren altem Etikett die Nummer gedruckt ist; nie nil.
func findeExemplareMitAufdruck(ctx context.Context, katalogAbfragen *repository.KatalogAbfragen, nummer string) ([]service.ExemplarTreffer, error) {
	strichcodes, err := katalogAbfragen.FindeStrichcodesMitAufdruck(ctx, nummer)
	if err != nil {
		return nil, err
	}
	treffer := make([]service.ExemplarTreffer, 0, len(strichcodes))
	for _, strichcode := range strichcodes {
		exemplar, err := service.ErkenneExemplar(ctx, katalogAbfragen, strichcode)
		if err != nil {
			return nil, err
		}
		if exemplar != nil {
			treffer = append(treffer, *exemplar)
		}
	}
	return treffer, nil
}
