package auskunft

import (
	"fmt"

	"github.com/phpdave11/gofpdf"
)

// ausleihUeberschrift nennt die Zahl der Einträge der Ausleihhistorie; bei einem einzigen steht
// die Einzahl.
func ausleihUeberschrift(n int) string {
	if n == 1 {
		return "3. Ausleihhistorie: 1 Eintrag"
	}
	return fmt.Sprintf("3. Ausleihhistorie: %d Einträge", n)
}

// dsgvoAusleihAbschnitt nennt jede Ausleihe des Lesers, eine gesuchte mit dem Tag und der Notiz
// der Suche.
func dsgvoAusleihAbschnitt(p *gofpdf.Fpdf, tr func(string) string, ausleihen []Ausleihe) {
	dsgvoAbschnitt(p, tr, ausleihUeberschrift(len(ausleihen)))
	if len(ausleihen) == 0 {
		dsgvoLeer(p, tr)
		return
	}
	for _, a := range ausleihen {
		rueck := "offen"
		if a.RueckgabeAm != nil {
			rueck = dsgvoDatum(*a.RueckgabeAm)
		}
		dsgvoEintragTitel(p, tr, a.Gegenstand)
		dsgvoEintragZeile(p, tr, fmt.Sprintf("Barcode: %s · ausgeliehen: %s · Frist: %s · zurückgegeben: %s",
			dsgvoWertOderStrich(a.Barcode), dsgvoDatum(a.AusgeliehenAm),
			dsgvoDatum(a.RueckgabeFrist), rueck))
		if a.GesuchtSeit != nil {
			notiz := ""
			if a.GesuchtGrund != nil {
				notiz = *a.GesuchtGrund
			}
			dsgvoEintragZeile(p, tr, fmt.Sprintf("gesucht seit: %s · Notiz: %s",
				dsgvoDatum(*a.GesuchtSeit), dsgvoWertOderStrich(notiz)))
		}
	}
}
