package lusd

import (
	"context"
	"sort"

	"bibliothek/internal/db"
	"bibliothek/internal/repository"
)

// „Vielleicht doppelt“ in der Leserdatei: zwei Schüler im Bestand, die dieselbe Person sein
// könnten. Das ist der Fall, den die Umbenennungs-Paarung beim Import fängt, nur später: Ein
// Paar wurde nicht bestätigt, oder ein Kind wurde an der Theke von Hand ein zweites Mal
// angelegt. Es gelten deshalb dieselben Signale und Regeln (bewertePaar), angewandt auf zwei
// Datensätze statt auf eine Exportzeile und einen Datensatz.

// grenzeDoppelte begrenzt die Liste: Mehr Karten liest niemand an einem Stück. Wer eine
// beantwortet, macht Platz für die nächste.
const grenzeDoppelte = 100

// DoppeltPaar ist ein Vorschlag. A ist der ältere Datensatz; er bleibt beim Zusammenführen
// vorbelegt (repository.LadeDoppeltKandidaten).
type DoppeltPaar struct {
	A repository.ZusammenfuehrenKandidat `json:"a"`
	B repository.ZusammenfuehrenKandidat `json:"b"`
}

// doppeltKandidat ist ein Paar vor dem Laden der Angaben, mit dem Gewicht für die Reihenfolge.
type doppeltKandidat struct {
	x, y    *bestandsSchueler
	sicher  bool
	signale int
}

// LadeDoppelte liefert die Vorschläge, stärkste zuerst. ladeBestand liest in einer Transaktion
// wie die Vorschau des Imports; geschrieben wird nichts. Ein Leser, der zwischen den Abfragen
// verschwindet, fehlt in den Angaben, und sein Paar entfällt.
func LadeDoppelte(ctx context.Context, pool db.Pool) ([]DoppeltPaar, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer db.Verwerfe(ctx, tx)
	bestand, err := ladeBestand(ctx, tx)
	if err != nil {
		return nil, err
	}
	nichtDoppelt, err := repository.LadeNichtDoppelt(ctx, tx)
	if err != nil {
		return nil, err
	}
	paare := findeDoppelte(bestand, nichtDoppelt)
	ids := make([]string, 0, 2*len(paare))
	for _, p := range paare {
		ids = append(ids, p.x.ID, p.y.ID)
	}
	kandidaten, err := repository.LadeDoppeltKandidaten(ctx, tx, ids)
	if err != nil {
		return nil, err
	}
	rang := make(map[string]int, len(kandidaten))
	for i, k := range kandidaten {
		rang[k.ID] = i
	}
	out := make([]DoppeltPaar, 0, len(paare))
	for _, p := range paare {
		ra, okA := rang[p.x.ID]
		rb, okB := rang[p.y.ID]
		if !okA || !okB {
			continue
		}
		if rb < ra {
			ra, rb = rb, ra
		}
		out = append(out, DoppeltPaar{A: kandidaten[ra], B: kandidaten[rb]})
	}
	return out, nil
}

// findeDoppelte bildet die Paare, stärkste zuerst und höchstens grenzeDoppelte.
func findeDoppelte(bestand []bestandsSchueler, nichtDoppelt map[string]bool) []doppeltKandidat {
	gesehen := map[string]bool{}
	var paare []doppeltKandidat
	for _, gruppe := range vergleichsGruppen(bestand) {
		for i, x := range gruppe {
			for _, y := range gruppe[i+1:] {
				if k, ok := bewerteNeuesPaar(x, y, gesehen, nichtDoppelt); ok {
					paare = append(paare, k)
				}
			}
		}
	}
	sort.Slice(paare, func(i, j int) bool { return vorDoppelt(paare[i], paare[j]) })
	if len(paare) > grenzeDoppelte {
		paare = paare[:grenzeDoppelte]
	}
	return paare
}

// vergleichsGruppen ordnet jeden Datensatz unter seinen Nachnamen und sein Geburtsdatum.
// Verglichen wird nur innerhalb einer Gruppe: Jeder mit jedem wären bei 2.000 Schülern samt
// Abgängern Millionen Vergleiche, und eine Namensänderung lässt das Datum stehen, eine
// Datumskorrektur den Namen.
func vergleichsGruppen(bestand []bestandsSchueler) map[string][]*bestandsSchueler {
	gruppen := map[string][]*bestandsSchueler{}
	for i := range bestand {
		s := &bestand[i]
		if s.Anonymisiert {
			continue
		}
		if n := normierterName(s.Nachname); n != "" {
			gruppen["n:"+n] = append(gruppen["n:"+n], s)
		}
		if s.Geburtsdatum != nil {
			g := "g:" + datumText(s.Geburtsdatum)
			gruppen[g] = append(gruppen[g], s)
		}
	}
	return gruppen
}

// bewerteNeuesPaar bewertet ein Paar nur einmal, auch wenn es in zwei Gruppen steht, und
// übergeht, was schon mit „Nicht doppelt“ beantwortet ist. Die kleinere Kennung kommt nach
// vorn, damit die Reihenfolge nicht an der Karte der Gruppen hängt.
func bewerteNeuesPaar(x, y *bestandsSchueler, gesehen, nichtDoppelt map[string]bool) (doppeltKandidat, bool) {
	a, b := repository.NichtDoppeltSchluessel(x.ID, y.ID)
	if gesehen[a+"|"+b] || nichtDoppelt[a+"|"+b] {
		return doppeltKandidat{}, false
	}
	gesehen[a+"|"+b] = true
	if x.ID > y.ID {
		x, y = y, x
	}
	return bewerteDoppelt(x, y)
}

// bewerteDoppelt nimmt die Regeln der Paarung und lässt weg, was die Paarung beim Import nie
// vorfindet: zwei Datensätze, die beide schon gegangen sind (die Anonymisierung tilgt beide), und
// zwei, die die LUSD als zwei Menschen führt, etwa Zwillinge.
//
// Dazu muss ein Namensteil gleich sein. Die Paarung vergleicht eine neue Zeile nur mit Abgängern
// und Unbestätigten; hier steht jeder gegen jeden, und Geburtstag samt Klasse teilen in einer
// Schule Dutzende Kinder mit verschiedenen Namen. Wer umbenannt oder korrigiert wurde, behält
// einen Namensteil.
func bewerteDoppelt(x, y *bestandsSchueler) (doppeltKandidat, bool) {
	if x.IstAbgaenger && y.IstAbgaenger {
		return doppeltKandidat{}, false
	}
	if !x.IstAbgaenger && !y.IstAbgaenger && x.LUSDBestaetigt && y.LUSDBestaetigt {
		return doppeltKandidat{}, false
	}
	if x.LUSDID != "" && y.LUSDID != "" && x.LUSDID != y.LUSDID {
		return doppeltKandidat{}, false
	}
	if p := lesePaarSignale(alsZeile(x), y); !p.vorname && !p.nachname {
		return doppeltKandidat{}, false
	}
	k, ok := bewertePaar(0, alsZeile(x), y)
	if !ok {
		return doppeltKandidat{}, false
	}
	return doppeltKandidat{x: x, y: y, sicher: k.sicher, signale: k.signale}, true
}

// alsZeile stellt einen Datensatz dar wie eine Exportzeile, damit bewertePaar ihn lesen kann.
func alsZeile(s *bestandsSchueler) Zeile {
	return Zeile{
		LUSDID: s.LUSDID, Vorname: s.Vorname, Nachname: s.Nachname, Klasse: s.Klasse,
		Geburtsdatum: s.Geburtsdatum, Strasse: s.Strasse, PLZ: s.PLZ, EintrittAm: s.EintrittAm,
	}
}

// vorDoppelt ordnet: sicher vor vermutlich, mehr Signale vor weniger, dann nach Name und
// Kennung, damit dieselben Daten immer dieselbe Liste ergeben.
func vorDoppelt(p, q doppeltKandidat) bool {
	if p.sicher != q.sicher {
		return p.sicher
	}
	if p.signale != q.signale {
		return p.signale > q.signale
	}
	pn, qn := normierterName(p.x.Nachname+p.x.Vorname), normierterName(q.x.Nachname+q.x.Vorname)
	if pn != qn {
		return pn < qn
	}
	return p.x.ID+p.y.ID < q.x.ID+q.y.ID
}
