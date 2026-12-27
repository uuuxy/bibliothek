package system

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

const statistikTag = "02.01.2006"

// jahreszahlen sind die Zahlen eines Kalenderjahrs, im laufenden bis heute.
type jahreszahlen struct {
	repository.Jahresstatistik
	von, bis time.Time
	// ausgaben je Topf, wie sie der Bestellbericht nennt.
	ausgaben map[string]betrag.Cent
}

// JahresstatistikPDF druckt Bestand, Zugänge, Abgänge und Ausleihen eines Kalenderjahrs neben denen des
// Jahres davor. Die Ausgaben stehen nur darauf, wenn das Bestellwesen Preise führt und das Konto die
// Bestellungen sehen darf.
//
// Parameter der Query:
//
//	jahr  JJJJ; ohne Angabe das laufende Jahr
func (t *Tueren) JahresstatistikPDF() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		heute := schulzeit.Jetzt()
		jahr, err := leseStatistikJahr(r.URL.Query().Get("jahr"), heute.Year())
		if err != nil {
			return err
		}
		einstellungen, err := repository.NewEinstellungsAbfragen(t.DB.Pool).Lade(r.Context())
		if err != nil {
			return apierrors.Internal(tuer.MeldungEinstellungenUnlesbar, err)
		}
		mitAusgaben := einstellungen.PreiseErfassen && t.HatRecht(r, "view_orders")
		var spalten [2]jahreszahlen
		for i := range spalten {
			if spalten[i], err = t.ladeJahreszahlen(r.Context(), jahr-i, heute, mitAusgaben); err != nil {
				return apierrors.Internal("Die Zahlen des Jahres ließen sich nicht lesen", err)
			}
		}
		blatt, err := pdf.ErzeugeListe(jahresstatistikListe(spalten[0], spalten[1], mitAusgaben), tuer.SchuleAus(einstellungen))
		if err != nil {
			return apierrors.Internal("Die Jahresstatistik ließ sich nicht drucken", err)
		}
		tuer.AntworteDatei(w, tuer.ContentTypePDF, tuer.Zeigen, fmt.Sprintf("Jahresstatistik-%d.pdf", jahr), blatt)
		return nil
	})
}

// leseStatistikJahr liest das Jahr aus der Query. Ein künftiges wäre ein Blatt voller Nullen.
func leseStatistikJahr(wert string, laufendes int) (int, error) {
	if wert == "" {
		return laufendes, nil
	}
	jahr, err := strconv.Atoi(wert)
	if err != nil || jahr < 1000 || jahr > laufendes {
		return 0, apierrors.BadRequest(fmt.Sprintf("Das Jahr muss vier Ziffern haben und darf nicht nach %d liegen", laufendes), err)
	}
	return jahr, nil
}

func (t *Tueren) ladeJahreszahlen(ctx context.Context, jahr int, heute time.Time, mitAusgaben bool) (jahreszahlen, error) {
	loc := schulzeit.Zone()
	heute = heute.In(loc)
	z := jahreszahlen{von: time.Date(jahr, time.January, 1, 0, 0, 0, 0, loc), bis: time.Date(jahr, time.December, 31, 0, 0, 0, 0, loc),
		ausgaben: map[string]betrag.Cent{}}
	if jahr == heute.Year() {
		z.bis = time.Date(jahr, heute.Month(), heute.Day(), 0, 0, 0, 0, loc)
	}
	var err error
	if z.Jahresstatistik, err = repository.LadeJahresstatistik(ctx, t.DB.Pool, z.von, z.bis); err != nil || !mitAusgaben {
		return z, err
	}
	bestellungen, _, err := repository.LadeBerichtBestellungen(ctx, t.DB.Pool, z.von, z.bis.AddDate(0, 0, 1), "", "")
	for _, b := range bestellungen {
		z.ausgaben[b.Mittel] += b.Gesamtbetrag
	}
	return z, err
}

func (z jahreszahlen) summe(wert func(repository.JahresstatistikTeil) int) int {
	return wert(z.Bibliothek) + wert(z.Lernmittel)
}

func (z jahreszahlen) ausgabenGesamt() (summe betrag.Cent) {
	for _, c := range z.ausgaben {
		summe += c
	}
	return summe
}

// anzahlOderStrich schreibt n. Hat das Jahr im Abschnitt keinen einzigen Eintrag, steht ein Strich:
// Dann begann die Aufzeichnung später.
func anzahlOderStrich(n, imAbschnitt int) string {
	if imAbschnitt == 0 {
		return "–"
	}
	return betrag.Ganzzahl(n)
}

// ausgabenOderStrich schreibt c; ohne eine Bestellung im Jahr steht ein Strich.
func (z jahreszahlen) ausgabenOderStrich(c betrag.Cent) string {
	if len(z.ausgaben) == 0 {
		return "–"
	}
	return c.Euro()
}

// jahresstatistikListe setzt die Zahlen in Zeilen: links das Jahr, rechts das davor. Die Kacheln
// darüber sagen dasselbe wie die Zeilen „Zusammen“.
func jahresstatistikListe(jahr, davor jahreszahlen, mitAusgaben bool) pdf.Liste {
	bestand := func(t repository.JahresstatistikTeil) int { return t.Bestand }
	ausleihen := func(t repository.JahresstatistikTeil) int { return t.Ausleihen }
	abgaenge := func(t repository.JahresstatistikTeil) int { return t.Abgaenge }

	l := pdf.Liste{
		Titel: fmt.Sprintf("Jahresstatistik %d", jahr.von.Year()),
		Nebenzeile: fmt.Sprintf("Zeitraum: %s bis %s · zum Vergleich das ganze Jahr %d",
			jahr.von.Format(statistikTag), jahr.bis.Format(statistikTag), davor.von.Year()),
		Kennzahlen: []pdf.Kennzahl{{Beschriftung: "Exemplare im Bestand", Wert: anzahlOderStrich(jahr.summe(bestand), jahr.summe(bestand))}},
		Spalten: []pdf.ListenSpalte{{}, {Kopf: strconv.Itoa(jahr.von.Year()), Art: pdf.ListenZahl},
			{Kopf: strconv.Itoa(davor.von.Year()), Art: pdf.ListenZahl}},
	}
	zeile := func(name string, wert func(jahreszahlen) string, summe bool) {
		l.Zeilen = append(l.Zeilen, pdf.ListenZeile{Zellen: []string{name, wert(jahr), wert(davor)}, Summe: summe})
	}
	abschnitt := func(ueberschrift string, zaehle func(repository.JahresstatistikTeil) int) {
		oderStrich := func(n func(jahreszahlen) int) func(jahreszahlen) string {
			return func(z jahreszahlen) string { return anzahlOderStrich(n(z), z.summe(zaehle)) }
		}
		l.Zeilen = append(l.Zeilen, pdf.ListenZeile{Gruppe: ueberschrift})
		zeile("Bibliothek", oderStrich(func(z jahreszahlen) int { return zaehle(z.Bibliothek) }), false)
		zeile("Lernmittel", oderStrich(func(z jahreszahlen) int { return zaehle(z.Lernmittel) }), false)
		zeile("Zusammen", oderStrich(func(z jahreszahlen) int { return z.summe(zaehle) }), true)
	}

	abschnitt(fmt.Sprintf("Exemplare im Bestand am %s und am %s", jahr.bis.Format(statistikTag), davor.bis.Format(statistikTag)), bestand)
	abschnitt("Zugänge", func(t repository.JahresstatistikTeil) int { return t.Zugaenge })
	abschnitt("Abgänge", abgaenge)
	zeile("davon verloren oder beschädigt", func(z jahreszahlen) string {
		return anzahlOderStrich(z.summe(func(t repository.JahresstatistikTeil) int { return t.Verluste }), z.summe(abgaenge))
	}, false)
	abschnitt("Ausleihen", ausleihen)
	if mitAusgaben {
		l.Kennzahlen = append(l.Kennzahlen, pdf.Kennzahl{Beschriftung: "Ausgaben", Wert: jahr.ausgabenOderStrich(jahr.ausgabenGesamt())})
		l.Zeilen = append(l.Zeilen, ausgabenZeilen(jahr, davor)...)
	}
	l.Kennzahlen = append(l.Kennzahlen, pdf.Kennzahl{Beschriftung: "Ausleihen", Wert: anzahlOderStrich(jahr.summe(ausleihen), jahr.summe(ausleihen)), Haupt: true})
	return l
}

// ausgabenZeilen nennt die Beträge der Bestellungen je Topf; ein Topf ohne Bestellung in beiden Jahren
// bekommt keine Zeile.
func ausgabenZeilen(jahr, davor jahreszahlen) []pdf.ListenZeile {
	euro := jahreszahlen.ausgabenOderStrich
	zeilen := []pdf.ListenZeile{{Gruppe: "Ausgaben laut Bestellungen"}}
	for _, topf := range mitteltopf.Reihenfolge() {
		if jahr.ausgaben[topf] != 0 || davor.ausgaben[topf] != 0 {
			zeilen = append(zeilen, pdf.ListenZeile{Zellen: []string{mitteltopf.Beschriftung(topf), euro(jahr, jahr.ausgaben[topf]), euro(davor, davor.ausgaben[topf])}})
		}
	}
	return append(zeilen, pdf.ListenZeile{Zellen: []string{"Zusammen", euro(jahr, jahr.ausgabenGesamt()), euro(davor, davor.ausgabenGesamt())}, Summe: true})
}
