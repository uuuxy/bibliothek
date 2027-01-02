package katalog

import (
	"context"
	"net/http"
	"slices"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/bestandsbuch"
	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

// Der Schulbuch-Bestand: was die Schule an Schulbüchern hat und was sie im Halbjahr ausgesondert hat, als
// Nachweis zum 15.3. und 15.9. (Leitfaden Lernmittelfreiheit, 11.3 und 11.5). Zwei Türen auf dieselbe
// Antwort, eine für den Bildschirm und eine für das Blatt, wie beim Zugangs- und beim Abgangsbuch.

// schulbuchbestandName steht über dem Blatt, in seinem Dateinamen und in der Meldung, wenn es misslingt.
const schulbuchbestandName = "Schulbuch-Bestand"

// nachweisAbschnitt ist ein Teil des Nachweises mit Überschrift und Zahl der Exemplare.
type nachweisAbschnitt[T any] struct {
	Titel     string `json:"titel"`
	Exemplare int    `json:"exemplare"`
	Zeilen    []T    `json:"zeilen"`
}

// schulbuchbestandAntwort ist der Nachweis, wie Bildschirm und Blatt ihn lesen.
type schulbuchbestandAntwort struct {
	AnzahlTitel int `json:"anzahl_titel"`
	Exemplare   int `json:"exemplare"`
	Verliehen   int `json:"verliehen"`
	Verfuegbar  int `json:"verfuegbar"`
	// Uebrige sind die Exemplare, die weder verliehen noch verfügbar sind: gesperrt, reserviert oder im
	// Abholfach. Ohne sie ginge die Rechnung auf dem Nachweis nicht auf.
	Uebrige        int                                             `json:"uebrige"`
	Faecher        []nachweisAbschnitt[repository.LernmittelTitel] `json:"faecher"`
	Aussonderungen nachweisAbschnitt[bestandsbuch.Abgang]          `json:"aussonderungen"`
}

// schulbuchbestandAus gliedert die Schulbücher nach Fach; die Abfrage liefert sie nach Fach geordnet. Ein
// Buch, das nur bestellt ist, gehört noch nicht zum Bestand.
func schulbuchbestandAus(titel []repository.LernmittelTitel) schulbuchbestandAntwort {
	a := schulbuchbestandAntwort{Faecher: []nachweisAbschnitt[repository.LernmittelTitel]{}}
	fach := ""
	for _, t := range titel {
		if t.Gesamt == 0 {
			continue
		}
		if len(a.Faecher) == 0 || t.Fach != fach {
			fach = t.Fach
			a.Faecher = append(a.Faecher, nachweisAbschnitt[repository.LernmittelTitel]{Titel: pdf.FachAnzeige(fach)})
		}
		letztes := &a.Faecher[len(a.Faecher)-1]
		letztes.Zeilen = append(letztes.Zeilen, t)
		letztes.Exemplare += t.Gesamt
		a.AnzahlTitel++
		a.Exemplare += t.Gesamt
		a.Verliehen += t.Verliehen
		a.Verfuegbar += t.Verfuegbar
	}
	a.Uebrige = a.Exemplare - a.Verliehen - a.Verfuegbar
	return a
}

// aussonderungenAus sind die Schulbücher unter den Abgängen, nach dem Tag geordnet. Nach Topf teilt
// dieser Nachweis nicht: Ohne ihn stehen gleiche Abgänge in einer Zeile.
func aussonderungenAus(abgaenge []repository.AbgangsZeile, seit time.Time) nachweisAbschnitt[bestandsbuch.Abgang] {
	var schulbuecher []repository.AbgangsZeile
	for _, z := range abgaenge {
		if z.IstLernmittel {
			z.Topf = ""
			schulbuecher = append(schulbuecher, z)
		}
	}
	slices.SortStableFunc(schulbuecher, func(a, b repository.AbgangsZeile) int { return a.Datum.Compare(b.Datum) })
	return nachweisAbschnitt[bestandsbuch.Abgang]{
		Titel:     "Aussonderungen seit dem " + seit.Format("02.01.2006"),
		Exemplare: len(schulbuecher),
		Zeilen:    bestandsbuch.Abgaenge(schulbuecher),
	}
}

func (t *Tueren) ladeSchulbuchbestand(ctx context.Context, heute time.Time) (schulbuchbestandAntwort, error) {
	const meldung = "Der Schulbuch-Bestand konnte nicht gelesen werden"
	titel, err := repository.NewTitelAbfragen(t.DB.Pool).LadeLernmittelTitel(ctx, "", true, repository.LernmittelFilter{})
	if err != nil {
		return schulbuchbestandAntwort{}, apierrors.Internal(meldung, err)
	}
	seit := schulzeit.NachweisBeginn(heute)
	buch, err := repository.LadeAbgangsbuch(ctx, t.DB.Pool, seit, heute)
	if err != nil {
		return schulbuchbestandAntwort{}, apierrors.Internal(meldung, err)
	}
	a := schulbuchbestandAus(titel)
	a.Aussonderungen = aussonderungenAus(buch.Zeilen, seit)
	return a, nil
}

// schulbuchbestandBlatt füllt die Eingabe des Blatts aus der Antwort für den Bildschirm.
func schulbuchbestandBlatt(a schulbuchbestandAntwort, tag time.Time) pdf.Schulbuchbestand {
	blatt := pdf.Schulbuchbestand{
		Tag: tag, AnzahlTitel: a.AnzahlTitel, Exemplare: a.Exemplare, Verliehen: a.Verliehen, Verfuegbar: a.Verfuegbar, Uebrige: a.Uebrige,
		Aussonderungen: abgangsAbschnittBlatt(a.Aussonderungen.Titel, a.Aussonderungen.Exemplare, a.Aussonderungen.Zeilen),
	}
	for _, fach := range a.Faecher {
		blatt.Faecher = append(blatt.Faecher,
			pdf.SchulbuchFach{Titel: fach.Titel, Exemplare: fach.Exemplare, Zeilen: tuer.SchulbuecherAus(fach.Zeilen)})
	}
	return blatt
}

// Schulbuchbestand liefert den Bestand der Schulbücher und die Aussonderungen des Halbjahres.
// GET /api/bestand/schulbuecher
func (t *Tueren) Schulbuchbestand() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		antwort, err := t.ladeSchulbuchbestand(r.Context(), t.Jetzt())
		if err != nil {
			return err
		}
		tuer.AntworteJSON(w, http.StatusOK, antwort)
		return nil
	})
}

// SchulbuchbestandPDF druckt dasselbe als Blatt zum Abheften.
// GET /api/bestand/schulbuecher/pdf
func (t *Tueren) SchulbuchbestandPDF() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		heute := t.Jetzt()
		antwort, err := t.ladeSchulbuchbestand(r.Context(), heute)
		if err != nil {
			return err
		}
		return t.antworteNachweisBlatt(r.Context(), w, schulbuchbestandName, heute.Format(tuer.DatumsformatISO),
			func(schule pdf.SchuleInfo) ([]byte, error) {
				return pdf.ErzeugeSchulbuchbestand(schulbuchbestandBlatt(antwort, heute), schule)
			})
	})
}
