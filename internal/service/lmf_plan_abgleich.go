package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/lusd"
	"bibliothek/internal/pkg/lmfplan"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// Nach dem LUSD-Abgleich passt der Server die Pläne selbst an die Klassen an: Eine neue Klasse
// kommt hinter ihren Jahrgang, eine Klasse, die der Import geleert hat, fällt heraus. Eine Klasse,
// die schon vorher keine Schüler hatte, bleibt: „Andere Klasse eintragen“ ist für Klassen, die es
// noch nicht gibt. Das gilt sofort, ohne „Plan speichern", und nimmt denselben Weg
// (SchreibeLMFPlan). Draußen bleibt, was die Regel der Art oder der Plan auslässt. Eine feste Zeile
// bleibt, wie sie ist; die übrigen fließen um sie herum. Ein Plan, dessen erster Termin heute oder
// früher liegt oder durch die Anpassung dorthin rückte, bleibt unangetastet: Eine Klasse mehr
// verschöbe sonst auch Termine, die schon vorbei sind.

// LMFPlanAbgleich nennt, was der Abgleich an einem Plan geändert hat, und wie viele Ausleihen ihre
// Frist dabei bewegt haben.
type LMFPlanAbgleich struct {
	Art              string
	PlanID           string
	Eingeplant       []string
	Herausgenommen   []string
	FristenAngepasst int64
}

// GleicheLMFPlaeneAb passt die Pläne beider Arten an die Klassen mit Schülern an und liefert die,
// die sich geändert haben. vorher sind die Klassen mit Schülern vor dem Import; ohne sie nimmt der
// Abgleich keine Klasse heraus. Jede Art steht in einer eigenen Transaktion; scheitert eine, läuft
// die andere trotzdem, und der Fehler nennt die Art.
func GleicheLMFPlaeneAb(ctx context.Context, pool db.Pool, jetzt time.Time, vorher []repository.KlasseImPlan) ([]LMFPlanAbgleich, error) {
	einstellungen, err := repository.NewEinstellungsAbfragen(pool).Lade(ctx)
	if err != nil {
		return nil, fmt.Errorf("einstellungen laden: %w", err)
	}
	eingang := repository.EingangsjahrgaengeAus(einstellungen.LMFEingangsjahrgaenge)
	var geaendert []LMFPlanAbgleich
	var fehler []error
	for _, art := range []string{repository.LMFTerminRueckgabe, repository.LMFTerminAusgabe} {
		a, err := gleicheLMFPlanAb(ctx, pool, art, eingang, jetzt, vorher)
		if err != nil {
			fehler = append(fehler, fmt.Errorf("lmf-plan %s: %w", art, err))
			continue
		}
		if len(a.Eingeplant)+len(a.Herausgenommen) > 0 {
			geaendert = append(geaendert, a)
		}
	}
	return geaendert, errors.Join(fehler...)
}

// gleicheLMFPlanAb passt den neuesten Plan der Art an. Erst gesperrt, dann gelesen, wie beim
// Verwerfen: Ein Speichern im Planer zugleich ist danach fertig, und der Abgleich baut auf ihm auf.
func gleicheLMFPlanAb(ctx context.Context, pool db.Pool, art string, eingang []int, jetzt time.Time, vorher []repository.KlasseImPlan) (LMFPlanAbgleich, error) {
	a := LMFPlanAbgleich{Art: art}
	abfragen := repository.NewLMFAbfragen(pool)
	tx, err := pool.Begin(ctx)
	if err != nil {
		return a, err
	}
	defer db.Verwerfe(ctx, tx)
	if _, err := abfragen.SperreNeuestenPlan(ctx, tx, art); err != nil {
		return a, fmt.Errorf("plan sperren: %w", err)
	}
	stand, err := abfragen.LadeNeuestenPlan(ctx, art)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, nil
	}
	if err != nil {
		return a, fmt.Errorf("plan laden: %w", err)
	}
	if lmfPlanHatBegonnen(stand, jetzt) {
		return a, nil
	}
	klassen, err := abfragen.LadeKlassenMitSchuelern(ctx)
	if err != nil {
		return a, fmt.Errorf("klassen laden: %w", err)
	}
	e, err := lmfPlanEntwurfAus(stand)
	if err != nil {
		return a, err
	}
	a.Eingeplant, a.Herausgenommen = e.gleicheAb(art, eingang, klassen, vorher)
	if len(a.Eingeplant)+len(a.Herausgenommen) == 0 {
		return a, nil
	}
	plaetze, _, err := VerteileLMFPlan(&e)
	if err != nil {
		return a, fmt.Errorf("verteilung rechnen: %w", err)
	}
	if lmfPlanBegaenneSchon(e, plaetze, jetzt) {
		return LMFPlanAbgleich{Art: art}, nil
	}
	alt, err := LadeLMFPlanZeilenVorher(ctx, abfragen, art, e.Plan.ErsterTag)
	if err != nil {
		return a, fmt.Errorf("alten plan lesen: %w", err)
	}
	neu, angepasst, err := SchreibeLMFPlan(ctx, abfragen, tx, e, plaetze, alt)
	if err != nil {
		return a, err
	}
	if err := tx.Commit(ctx); err != nil {
		return a, err
	}
	a.PlanID, a.FristenAngepasst = neu.Plan.ID, angepasst
	return a, nil
}

// lmfPlanHatBegonnen sagt, ob der früheste Termin des Plans heute oder früher liegt.
func lmfPlanHatBegonnen(stand repository.LMFPlanStand, jetzt time.Time) bool {
	erster := stand.Plan.ErsterTag
	for _, z := range stand.Zeilen {
		if z.Datum != "" && z.Datum < erster {
			erster = z.Datum
		}
	}
	return istHeuteOderFrueher(erster, jetzt)
}

// lmfPlanBegaenneSchon sagt, ob der angepasste Plan heute oder früher begänne. Beim Rückgabe-Plan
// rechnet die Verteilung vom Ende rückwärts, und eine Klasse mehr rückt den Beginn nach vorn; käme
// er auf heute, stünde ein Termin womöglich schon in der Vergangenheit. Der Plan bleibt dann wie ein
// begonnener; neue Klassen setzt der Planer beim Öffnen ein.
func lmfPlanBegaenneSchon(e LMFPlanEntwurf, plaetze []lmfplan.Platz, jetzt time.Time) bool {
	erster := e.Plan.ErsterTag
	if b, ok := lmfplan.Beginn(plaetze); ok && b.Datum.Format(time.DateOnly) < erster {
		erster = b.Datum.Format(time.DateOnly)
	}
	return istHeuteOderFrueher(erster, jetzt)
}

// istHeuteOderFrueher vergleicht einen Kalendertag mit dem heutigen in der Zeit der Schule.
func istHeuteOderFrueher(tag string, jetzt time.Time) bool {
	return tag <= jetzt.In(schulzeit.Zone()).Format(time.DateOnly)
}

// lmfPlanEntwurfAus macht aus dem gespeicherten Plan wieder den Entwurf, den der Planer beim
// Speichern schickt (entwurfAus in lmfplanDienst.js): Rahmen, Zeilen mit ihren festen Plätzen und
// die ausgelassenen Klassen. Den Beginn des Rückgabe-Plans rechnet die Verteilung neu; bis dahin
// steht das Ende auch als Beginn, wie an der Tür (pruefeLMFAnker).
func lmfPlanEntwurfAus(stand repository.LMFPlanStand) (LMFPlanEntwurf, error) {
	p := stand.Plan
	e := LMFPlanEntwurf{
		Plan: repository.LMFPlan{Art: p.Art, ErsterTag: p.ErsterTag, Startstunde: p.Startstunde,
			StundenJeTag: p.StundenJeTag, LetzterTag: p.LetzterTag, LetzteStunde: p.LetzteStunde,
			FreieTage: append([]repository.LMFFreierTag{}, p.FreieTage...)},
		Zeilen:      make([]repository.LMFPlanZeile, 0, len(stand.Zeilen)),
		Fest:        make([]*lmfplan.Platz, 0, len(stand.Zeilen)),
		Ausgelassen: append([]string{}, stand.Ausgelassen...),
	}
	if p.Art == repository.LMFTerminRueckgabe {
		e.Plan.ErsterTag, e.Plan.Startstunde = p.LetzterTag, p.LetzteStunde
	}
	for _, z := range stand.Zeilen {
		var fest *lmfplan.Platz
		if z.Fest {
			tag, err := schulzeit.Kalendertag(z.Datum)
			if err != nil {
				return e, fmt.Errorf("fester platz in zeile %d: %w", z.Position, err)
			}
			fest = &lmfplan.Platz{Datum: tag, Stunde: z.Stunde}
		}
		e.Zeilen = append(e.Zeilen, repository.LMFPlanZeile{Klassen: append([]string{}, z.Klassen...), Vermerk: z.Vermerk, Fest: z.Fest})
		e.Fest = append(e.Fest, fest)
	}
	return e, nil
}

// gleicheAb nimmt die Klassen, die der Import geleert hat, aus den Zeilen, die fließen, und setzt
// jede Klasse mit Schülern, die weder im Plan steht noch draußen bleibt, in eine eigene Zeile hinter
// ihren Jahrgang (lmfPlanNachbarZeile). vorher sind die Klassen mit Schülern vor dem Import. Eine
// Klasse, die die Regel der Art auslässt, kommt zu den ausgelassenen, wie beim Speichern im Planer.
// Verglichen wird wie im Planer (normKey in lmfplanDienst.js) über lusd.KlassenSchluessel: „05A" und
// „5a" sind dieselbe Klasse.
func (e *LMFPlanEntwurf) gleicheAb(art string, eingang []int, klassen, vorher []repository.KlasseImPlan) (eingeplant, herausgenommen []string) {
	herausgenommen = e.nimmGeleerteKlassenHeraus(lmfPlanKlassenMitSchuelern(vorher), lmfPlanKlassenMitSchuelern(klassen))
	return e.planeKlassenEin(art, eingang, klassen), herausgenommen
}

// nimmGeleerteKlassenHeraus nimmt aus jeder Zeile, die fließt, die Klassen, die vorher Schüler hatten
// und jetzt keine, und nennt jede herausgenommene Klasse einmal. Eine Klasse, die schon vorher keine
// hatte, bleibt: Sie steht von Hand im Plan.
func (e *LMFPlanEntwurf) nimmGeleerteKlassenHeraus(vorher, jetzt map[string]bool) []string {
	bleiben := lmfPlanBleibendeKlassen(e.Zeilen, vorher, jetzt)
	heraus := []string{}
	genannt := map[string]bool{}
	zeilen, fest := e.Zeilen[:0:0], e.Fest[:0:0]
	for i, z := range e.Zeilen {
		bleibt := true
		if !z.Fest {
			var ohne []string
			z, ohne, bleibt = behalteKlassen(z, bleiben)
			for _, k := range ohne {
				if s := lusd.KlassenSchluessel(k); !genannt[s] {
					genannt[s] = true
					heraus = append(heraus, k)
				}
			}
		}
		if bleibt {
			zeilen, fest = append(zeilen, z), append(fest, e.Fest[i])
		}
	}
	e.Zeilen, e.Fest = zeilen, fest
	return heraus
}

// lmfPlanBleibendeKlassen ist die Menge der Klassen in den Zeilen, die der Abgleich stehen lässt:
// die mit Schülern und die, die schon vor dem Import keine hatten. Schlüssel ist
// lusd.KlassenSchluessel.
func lmfPlanBleibendeKlassen(zeilen []repository.LMFPlanZeile, vorher, jetzt map[string]bool) map[string]bool {
	bleiben := map[string]bool{}
	for _, z := range zeilen {
		for _, k := range z.Klassen {
			s := lusd.KlassenSchluessel(k)
			bleiben[s] = jetzt[s] || !vorher[s]
		}
	}
	return bleiben
}

// planeKlassenEin gibt jeder Klasse mit Schülern, die weder in einer Zeile noch unter den
// ausgelassenen steht, eine eigene Zeile hinter ihrem Jahrgang und nennt sie.
func (e *LMFPlanEntwurf) planeKlassenEin(art string, eingang []int, klassen []repository.KlasseImPlan) []string {
	bekannt := map[string]bool{}
	for _, k := range e.Ausgelassen {
		bekannt[lusd.KlassenSchluessel(k)] = true
	}
	for _, z := range e.Zeilen {
		for _, k := range z.Klassen {
			bekannt[lusd.KlassenSchluessel(k)] = true
		}
	}
	eingeplant := []string{}
	for _, k := range klassen {
		schluessel := lusd.KlassenSchluessel(k.Name)
		if bekannt[schluessel] {
			continue
		}
		bekannt[schluessel] = true
		if IstAusgelassenImLMFPlan(art, eingang, k) {
			e.Ausgelassen = append(e.Ausgelassen, k.Name)
			continue
		}
		i := lmfPlanNachbarZeile(e.Zeilen, k.Name) + 1
		e.Zeilen = slices.Insert(e.Zeilen, i, repository.LMFPlanZeile{Klassen: []string{k.Name}})
		e.Fest = slices.Insert(e.Fest, i, nil)
		eingeplant = append(eingeplant, k.Name)
	}
	return eingeplant
}

// lmfPlanKlassenMitSchuelern ist die Menge der Klassen mit Schülern, nach Klassenschlüssel.
func lmfPlanKlassenMitSchuelern(klassen []repository.KlasseImPlan) map[string]bool {
	mit := make(map[string]bool, len(klassen))
	for _, k := range klassen {
		mit[lusd.KlassenSchluessel(k.Name)] = true
	}
	return mit
}

// behalteKlassen ist die Zeile mit den Klassen, deren Schlüssel in bleiben steht; ohne nennt die
// übrigen. bleibt ist falsch, wenn die Zeile Klassen hatte und keine behält: Dann fällt sie mit
// heraus. Eine Zeile ohne Klasse („Nachzügler", „Aufräumen") bleibt. Der Vorschlag fürs nächste Jahr
// behält die Klassen mit Schülern, der Abgleich nach dem Import alle außer den geleerten.
func behalteKlassen(z repository.LMFPlanZeile, bleiben map[string]bool) (zeile repository.LMFPlanZeile, ohne []string, bleibt bool) {
	mit := make([]string, 0, len(z.Klassen))
	for _, k := range z.Klassen {
		if bleiben[lusd.KlassenSchluessel(k)] {
			mit = append(mit, k)
		} else {
			ohne = append(ohne, k)
		}
	}
	bleibt = len(z.Klassen) == 0 || len(mit) > 0
	z.Klassen = mit
	return z, ohne, bleibt
}
