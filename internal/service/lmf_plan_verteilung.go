package service

import (
	"context"
	"fmt"
	"time"

	"bibliothek/internal/pkg/lmfplan"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// LMFPlanEntwurf ist ein geprüfter Plan vor dem Rechnen: Rahmen, Zeilen, je Zeile der feste
// Platz (nil, wenn sie fließt) und die ausgelassenen Klassen. Die Tür füllt ihn aus der Anfrage.
type LMFPlanEntwurf struct {
	Plan        repository.LMFPlan
	Zeilen      []repository.LMFPlanZeile
	Fest        []*lmfplan.Platz
	Ausgelassen []string
}

// VerteileLMFPlan rechnet die Plätze der Zeilen über die Schultage, also ohne die freien Tage
// des Plans und die Feiertage und Ferien aus internal/pkg/lmfplan, und nennt die Ausfälle vom ersten Tag
// bis zum letzten Platz. Der Rückgabe-Plan fließt vom Ende her rückwärts; sein Beginn
// (e.Plan.ErsterTag und Startstunde) ist danach der früheste Platz.
func VerteileLMFPlan(entwurf *LMFPlanEntwurf) ([]lmfplan.Platz, []lmfplan.Ausfall, error) {
	rueckwaerts := entwurf.Plan.Art == repository.LMFTerminRueckgabe
	ankerTag := entwurf.Plan.ErsterTag
	if rueckwaerts {
		ankerTag = entwurf.Plan.LetzterTag
	}
	anker, err := schulzeit.Kalendertag(ankerTag)
	if err != nil {
		return nil, nil, err
	}
	frei, err := lmfPlanFreieZeitraeume(entwurf.Plan.FreieTage)
	if err != nil {
		return nil, nil, err
	}
	var plaetze []lmfplan.Platz
	if rueckwaerts {
		ende := lmfplan.Ende{LetzterTag: anker, LetzteStunde: entwurf.Plan.LetzteStunde, StundenJeTag: entwurf.Plan.StundenJeTag}
		plaetze = lmfplan.VerteileRueckwaerts(ende, entwurf.Fest, lmfplan.Schultage(frei))
		if b, ok := lmfplan.Beginn(plaetze); ok {
			entwurf.Plan.ErsterTag, entwurf.Plan.Startstunde = b.Datum.Format(time.DateOnly), b.Stunde
		}
	} else {
		r := lmfplan.Rahmen{ErsterTag: anker, Startstunde: entwurf.Plan.Startstunde, StundenJeTag: entwurf.Plan.StundenJeTag}
		plaetze = lmfplan.VerteileMit(r, entwurf.Fest, lmfplan.Schultage(frei))
	}
	ersterTag, err := schulzeit.Kalendertag(entwurf.Plan.ErsterTag)
	if err != nil {
		return nil, nil, err
	}
	ausfaelle := lmfplan.Ausfaelle(ersterTag, spaetesterPlatz(ersterTag, plaetze), frei)
	// Je Zeile ein Platz: Beide Verteiler liefern einen Platz je Eintrag in e.Fest, und e.Fest
	// hat einen je Zeile, außer bei weniger als einer Stunde je Tag; dann geben beide eine leere
	// Liste zurück. Die Tür verlangt 1 bis 12. Die Zusicherung steht trotzdem hier, weil Vorschau
	// und Speichern mit plaetze[i] zugreifen und ein Indexfehler keine lesbare Meldung ist.
	if len(plaetze) != len(entwurf.Zeilen) {
		return nil, nil, fmt.Errorf("verteilung: %d Plätze für %d Zeilen", len(plaetze), len(entwurf.Zeilen))
	}
	return plaetze, ausfaelle, nil
}

// SchreibeLMFPlan schreibt den gerechneten Entwurf in die Transaktion, die die Sperre des Plans
// hält (repository.LMFAbfragen.SperreNeuestenPlan). Ein Entwurf setzt keine Fristen, das tut erst
// das Veröffentlichen; ein schon veröffentlichter Plan bleibt es, und seine Fristen folgen ihm
// sofort (KoppleLMFPlanFristen). alt sind die Zeilen, die er ersetzt (LadeLMFPlanZeilenVorher).
// Speichern im Planer und der Abgleich nach dem LUSD-Import nehmen diesen einen Weg.
func SchreibeLMFPlan(ctx context.Context, abfragen *repository.LMFAbfragen, tx pgx.Tx, e LMFPlanEntwurf, plaetze []lmfplan.Platz, alt []repository.LMFPlanZeile) (repository.LMFPlanStand, int64, error) {
	stand, err := abfragen.SchreibePlan(ctx, tx, e.Plan, e.Zeilen, plaetze, e.Ausgelassen)
	if err != nil {
		return stand, 0, fmt.Errorf("plan schreiben: %w", err)
	}
	if stand.Plan.VeroeffentlichtAm == nil {
		return stand, 0, nil
	}
	angepasst, err := KoppleLMFPlanFristen(ctx, abfragen, tx, e.Plan.Art, alt, stand.Zeilen)
	if err != nil {
		return stand, 0, fmt.Errorf("fristen koppeln: %w", err)
	}
	return stand, angepasst, nil
}

// lmfPlanFreieZeitraeume macht aus den freien Tagen des Plans eintägige Zeiträume; ohne Grund
// heißt der Tag „freier Tag".
func lmfPlanFreieZeitraeume(tage []repository.LMFFreierTag) ([]lmfplan.Zeitraum, error) {
	frei := []lmfplan.Zeitraum{}
	for _, f := range tage {
		tag, err := schulzeit.Kalendertag(f.Datum)
		if err != nil {
			return nil, err
		}
		grund := f.Grund
		if grund == "" {
			grund = "freier Tag"
		}
		frei = append(frei, lmfplan.Zeitraum{Von: tag, Bis: tag, Name: grund})
	}
	return frei, nil
}

// spaetesterPlatz nennt den spätesten Tag der Plätze, mindestens ab.
func spaetesterPlatz(ab time.Time, plaetze []lmfplan.Platz) time.Time {
	letzter := ab
	for _, p := range plaetze {
		if p.Datum.After(letzter) {
			letzter = p.Datum
		}
	}
	return letzter
}
