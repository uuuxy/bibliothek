package service

import (
	"fmt"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/pkg/schulzeit"
)

// TopfwechselMail baut die kurze Mail an den Händler, wenn eine Bestellung in einen anderen Topf
// wechselt: oben derselbe Kasten wie in der Bestellmail mit dem neuen Topf, Nachlass, Menge und
// Kundennummer, darunter der Wechsel in zwei Sätzen und der Vermerk für die Rechnung. vorher ist
// der Topf davor, leer bei einer Bestellung ohne Zuordnung. etiketten sagt, wo die neuen Aufkleber
// liegen; pdf.OhneEtiketten, wenn der Wechsel keinen ändert.
func TopfwechselMail(werte BestellMailWerte, vorher string, etiketten pdf.EtikettenWeg) (betreff, text, html string, err error) {
	texte, err := mitteltopf.TexteFuer(werte.Mittel)
	if err != nil {
		return "", "", "", err
	}
	datum := werte.Bestelldatum.In(schulzeit.Zone()).Format(datumsformatDE)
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
		etikettenAbsatz(etiketten) +
		"Mit freundlichen Grüßen\nSchulbibliothek"

	kasten := kastenFuer(werte, texte)
	html, err = baueHTML(kasten, text, "")
	if err != nil {
		return "", "", "", err
	}
	return betreff, kasten.text() + text, html, nil
}

// etikettenAbsatz sagt dem Händler, welche Aufkleber nach dem Wechsel gelten. Er nennt nur den
// Weg, den die Mail wirklich bietet: Ein Verweis auf eine Anlage, die fehlt, kostet eine Rückfrage.
// Der Link ist der zuletzt verschickte, nicht der in der Bestellmail: „Neuen Link erzeugen" macht
// den dort ungültig.
func etikettenAbsatz(weg pdf.EtikettenWeg) string {
	switch weg {
	case pdf.BogenLiegtBei:
		return "Mit dem Topf ändert sich der Eigentumsvermerk auf den Aufklebern. " +
			"Bitte verwenden Sie die Etiketten im Anhang dieser Mail statt der Etiketten zu unserer Bestellung.\n\n"
	case pdf.BogenHinterLink:
		return "Mit dem Topf ändert sich der Eigentumsvermerk auf den Aufklebern. " +
			"Die neuen Etiketten rufen Sie über den Link zu dieser Bestellung ab, den Sie zuletzt von uns bekommen haben; " +
			"haben Sie dort schon gedruckt, drucken Sie sie bitte neu.\n\n"
	case pdf.OhneEtiketten:
		// Kein Aufkleber ändert sich.
	}
	return ""
}
