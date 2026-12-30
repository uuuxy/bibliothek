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
		dsgvoEintrag(b, a.Gegenstand, dsgvoAusleihZeilen(a)...)
	}
}

func dsgvoAusleihZeilen(a Ausleihe) []string {
	frist := dsgvoDatum(a.RueckgabeFrist)
	if a.IstHandapparat {
		frist += " · Dauerleihe"
	}
	rueck := "offen"
	if a.RueckgabeAm != nil {
		rueck = dsgvoDatum(*a.RueckgabeAm)
	}
	if a.IstFremdrueckgabe {
		rueck += " · von jemand anderem gebracht"
	}
	zeilen := []string{fmt.Sprintf("Barcode: %s · ausgeliehen: %s · Frist: %s · zurückgegeben: %s",
		dsgvoWertOderStrich(a.Barcode), dsgvoDatum(a.AusgeliehenAm), frist, rueck)}
	if a.Verlaengerungen > 0 {
		zeilen = append(zeilen, "verlängert: "+betrag.Ganzzahl(a.Verlaengerungen)+"-mal")
	}
	// Eine übernommene Mahnstufe trägt keinen Tag.
	if a.Mahnstufe > 0 || a.LetztesMahndatum != nil {
		zeilen = append(zeilen, fmt.Sprintf("Mahnstufe: %s · letzte Mahnung: %s",
			betrag.Ganzzahl(a.Mahnstufe), dsgvoDatumOderStrich(a.LetztesMahndatum)))
	}
	if a.GesuchtSeit != nil {
		notiz := ""
		if a.GesuchtGrund != nil {
			notiz = *a.GesuchtGrund
		}
		zeilen = append(zeilen, fmt.Sprintf("gesucht seit: %s · Notiz: %s",
			dsgvoDatum(*a.GesuchtSeit), dsgvoWertOderStrich(notiz)))
	}
	return zeilen
}
