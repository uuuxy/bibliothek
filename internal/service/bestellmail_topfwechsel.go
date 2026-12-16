package service

import (
	"fmt"
	"time"

	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/pkg/schulzeit"
)

// TopfwechselMail baut die kurze Mail an den Händler, wenn eine Bestellung in einen anderen Topf
// wechselt: oben derselbe Kasten wie in der Bestellmail mit dem neuen Topf, Nachlass, Menge und
// Kundennummer, darunter der Wechsel in zwei Sätzen und der Vermerk für die Rechnung. vorher ist
// der Topf davor, leer bei einer Bestellung ohne Zuordnung.
func TopfwechselMail(werte BestellMailWerte, vorher string, bestelldatum time.Time) (betreff, text, html string, err error) {
	texte, err := mitteltopf.TexteFuer(werte.Mittel)
	if err != nil {
		return "", "", "", err
	}
	datum := bestelldatum.In(schulzeit.Zone()).Format(datumsformatDE)
	nachlass := NachlassText(werte.Nachlass)

	betreff = "Änderung zur Buchbestellung vom " + datum + ": " + texte.Kurz
	rechnung := "Kundennummer " + werte.Kundennummer
	if nachlass != "" {
		betreff += ", " + nachlass
		rechnung += ", " + nachlass
	}
	betreff += ", Kundennummer " + werte.Kundennummer

	wechsel := fmt.Sprintf("unsere Buchbestellung vom %s gehört zur %s.", datum, texte.Kurz)
	if alt, err := mitteltopf.TexteFuer(vorher); err == nil {
		wechsel = fmt.Sprintf("unsere Buchbestellung vom %s gehört nicht zur %s, sondern zur %s.", datum, alt.Kurz, texte.Kurz)
	}
	text = "Sehr geehrte Damen und Herren,\n\n" + wechsel + " " + texte.Vermerk + "\n\n" +
		"Bitte stellen Sie die Rechnung mit diesem Vermerk aus: " + rechnung + ".\n\n" +
		"Mit freundlichen Grüßen\nSchulbibliothek"

	kasten := kastenFuer(werte, texte)
	html, err = baueHTML(kasten, text, "")
	if err != nil {
		return "", "", "", err
	}
	return betreff, kasten.text() + text, html, nil
}
