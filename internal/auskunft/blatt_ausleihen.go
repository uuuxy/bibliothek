package auskunft

import (
	"fmt"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/betrag"
)

// ausleihUeberschrift nennt die Zahl der Einträge der Ausleihhistorie; bei einem einzigen steht
// die Einzahl.
func ausleihUeberschrift(n int) string {
	if n == 1 {
		return "3. Ausleihhistorie: 1 Eintrag"
	}
	return "3. Ausleihhistorie: " + betrag.Ganzzahl(n) + " Einträge"
}

// dsgvoAusleihAbschnitt nennt jede Ausleihe des Lesers, dazu, was es bei ihr gab: Verlängerungen,
// Mahnungen und eine Suche mit Tag und Notiz.
func dsgvoAusleihAbschnitt(b *pdf.AuskunftBlatt, ausleihen []Ausleihe) {
	b.ZeichneAbschnitt(ausleihUeberschrift(len(ausleihen)))
	if len(ausleihen) == 0 {
		dsgvoLeer(b)
		return
	}
	for _, a := range ausleihen {
		rueck := "offen"
		if a.RueckgabeAm != nil {
			rueck = dsgvoDatum(*a.RueckgabeAm)
		}
		zeilen := []string{fmt.Sprintf("Barcode: %s · ausgeliehen: %s · Frist: %s · zurückgegeben: %s",
			dsgvoWertOderStrich(a.Barcode), dsgvoDatum(a.AusgeliehenAm),
			dsgvoDatum(a.RueckgabeFrist), rueck)}
		if a.Verlaengerungen > 0 {
			zeilen = append(zeilen, "verlängert: "+betrag.Ganzzahl(a.Verlaengerungen)+"-mal")
		}
		if a.LetztesMahndatum != nil {
			zeilen = append(zeilen, fmt.Sprintf("Mahnstufe: %s · letzte Mahnung: %s", betrag.Ganzzahl(a.Mahnstufe), dsgvoDatum(*a.LetztesMahndatum)))
		}
		if a.GesuchtSeit != nil {
			notiz := ""
			if a.GesuchtGrund != nil {
				notiz = *a.GesuchtGrund
			}
			zeilen = append(zeilen, fmt.Sprintf("gesucht seit: %s · Notiz: %s",
				dsgvoDatum(*a.GesuchtSeit), dsgvoWertOderStrich(notiz)))
		}
		dsgvoEintrag(b, a.Gegenstand, zeilen...)
	}
}
