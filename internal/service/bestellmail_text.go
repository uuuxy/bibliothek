package service

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

// Der Text der Bestellmail an den Lieferanten: Vorlage laden, Platzhalter ersetzen und die zwei
// Absätze unterbringen, an denen ein Ablauf hängt. Die Vorlage ist im Vorlagen-Editor frei
// änderbar. Fällt beim Umformulieren der Platzhalter für den Link weg, bestätigt kein Händler
// mehr; fällt der für den Topf weg, fehlt der Vermerk, nach dem der Händler seinen Nachlass
// richtet. LoeseBestellMailAuf ergänzt beide, wenn die Vorlage sie nicht selbst setzt.

// Der Text, der gilt, wenn die Vorlage BESTELLUNG_HAENDLER fehlt oder ein Feld leer ist: Die
// Bestellung bleibt so versandfähig. {{.Mittel}} steht im Betreff, damit der Topf im Postfach
// des Händlers zwischen allen anderen Bestellungen sichtbar ist, und im Text mit der Bitte, ihn
// auf die Rechnung zu übernehmen. {{.Nachlass}} steht im Betreff gleich dahinter. Der Text endet wie
// die festen Mails (pdf.SchuleInfo.MailGruss).
const (
	bestellMailVorgabeBetreff = "Buchbestellung {{.Mittel}}, {{.Nachlass}}, vom {{.Datum}}, Kundennummer {{.Kundennummer}}"
	bestellMailVorgabeText    = "Sehr geehrte Damen und Herren,\n\nanbei erhalten Sie unsere Buchbestellung vom {{.Datum}} zur Kundennummer {{.Kundennummer}}.\n\nDiese Bestellung: {{.Mittel}}. Den Vermerk finden Sie auch im Anschreiben; bitte führen Sie ihn auf der Rechnung.\n\nBestellte Titel: {{.AnzahlTitel}}\nGesamtanzahl Exemplare: {{.AnzahlExemplare}}\n\nMit freundlichen Grüßen\n\nDas Bibliotheksteam\n{{.Schule}}"
)

// LadeBestellMailVorlage lädt Betreff und Text der Bestellmail. Fehlt die gespeicherte Vorlage, ist ein
// Feld leer oder nur Leerraum, oder lässt sie sich nicht lesen, gilt der Text oben; der Mahnbrief
// liest seine Vorlage genauso (ladeMahnVorlageText).
func LadeBestellMailVorlage(ctx context.Context, pool db.Pool) (betreff, text string) {
	betreff, text, err := repository.LadeBestellVorlage(ctx, pool)
	if err != nil || strings.TrimSpace(betreff) == "" || strings.TrimSpace(text) == "" {
		return bestellMailVorgabeBetreff, bestellMailVorgabeText
	}
	return betreff, text
}

// platzhalterMittel steht in der Vorlage für den Topf der Bestellung, platzhalterNachlass für
// ihren Nachlass („12 % Nachlass“).
const (
	platzhalterMittel   = "{{.Mittel}}"
	platzhalterNachlass = "{{.Nachlass}}"
)

// BestellMailWerte sind die Angaben der Bestellung, die die Platzhalter der Vorlage füllen.
type BestellMailWerte struct {
	Kundennummer    string
	AnzahlTitel     int
	AnzahlExemplare int
	// Link ist der Bestätigungs-Link für Lieferanten, die selbst etikettieren. Er ist leer,
	// wenn dieser Lieferant keinen bekommt oder keine öffentliche Adresse hinterlegt ist.
	Link string
	// GueltigBis ist der Ablauf des Links; ohne Link gilt er nicht. Die Mail nennt ihn als Datum:
	// Das kann der Händler in den Kalender schreiben, eine Tageszahl müsste er ausrechnen.
	GueltigBis *time.Time
	// Mittel ist der Topf der Bestellung (mitteltopf.Land, mitteltopf.Schultraeger oder
	// mitteltopf.Spende).
	Mittel string
	// Nachlass ist der Satz der Bestellung in Prozent, nil bei einer Bestellung von vor dem
	// Nachlass.
	Nachlass *int
	// Bestelldatum ist der Tag der Bestellung, den {{.Datum}} nennt: Geht die Mail an einem
	// späteren Tag noch einmal, ist es weiter dieselbe Bestellung.
	Bestelldatum time.Time
	// Schule ist die bestellende Schule; {{.Schule}} nennt ihren Namen.
	Schule pdf.SchuleInfo
	// EtikettenWeg sagt, wie der Händler an die Aufkleber kommt; die Mail nennt nur diesen Weg.
	EtikettenWeg pdf.EtikettenWeg
}

// NachlassText ist der Nachlass, wie er in Betreff, Kasten und Anschreiben steht; leer ohne Satz.
func NachlassText(nachlass *int) string {
	if nachlass == nil {
		return ""
	}
	return fmt.Sprintf("%d %% Nachlass", *nachlass)
}

// LoeseBestellMailAuf ersetzt die Platzhalter der Bestellvorlage in Betreff und Text. Setzt die
// Vorlage den Topf, den Nachlass im Betreff oder den Link nicht selbst, ergänzt die Funktion sie:
// Vermerk und Nachlass richten die Rechnung, und ohne den Link bestätigt der Händler nicht. Hängt der
// Etikettenbogen an der Mail, steht darin derselbe Satz wie im Anschreiben.
func LoeseBestellMailAuf(betreff, text string, werte BestellMailWerte) (betreffFertig, textFertig string) {
	// Ohne gültigen Topf bleiben Platzhalter und Vermerk aus. Verschickt wird eine solche Mail
	// nicht: Ihr Anschreiben lehnt den Topf ab.
	texte, err := mitteltopf.TexteFuer(werte.Mittel)
	if err != nil {
		texte = mitteltopf.Texte{}
	}
	if werte.Link == "" {
		werte.GueltigBis = nil
	}
	nachlass := NachlassText(werte.Nachlass)
	paare := []string{
		"{{.Datum}}", werte.Bestelldatum.In(schulzeit.Zone()).Format(datumsformatDE),
		"{{.Kundennummer}}", werte.Kundennummer,
		"{{.AnzahlTitel}}", strconv.Itoa(werte.AnzahlTitel),
		"{{.AnzahlExemplare}}", strconv.Itoa(werte.AnzahlExemplare),
		"{{.BestaetigungsLink}}", werte.Link,
		"{{.LinkGueltigBis}}", linkFrist(werte.GueltigBis),
		"{{.Schule}}", werte.Schule.Kopfname(),
		platzhalterMittel, texte.Kurz,
	}
	if nachlass == "" {
		// Ohne Satz fällt der Platzhalter samt dem Komma davor weg, sonst bliebe „Lernmittelfreiheit,
		// , vom“ stehen. Der Ersetzer nimmt bei gleicher Stelle das erste passende Paar.
		paare = append(paare, ", "+platzhalterNachlass+",", "", ", "+platzhalterNachlass, "")
	}
	ersetzer := strings.NewReplacer(append(paare, platzhalterNachlass, nachlass)...)
	betreffFertig, textFertig = ergaenzeMittelVermerk(ersetzer.Replace(betreff), ersetzer.Replace(text), betreff, text, texte)
	if nachlass != "" && !strings.Contains(betreff, platzhalterNachlass) {
		betreffFertig += " · " + nachlass
	}
	if werte.EtikettenWeg == pdf.BogenLiegtBei {
		textFertig = vorDenGruss(textFertig, pdf.BarcodebogenSatz)
	}
	return betreffFertig, ergaenzeLinkAbsatz(textFertig, text, werte)
}

// vorDenGruss setzt einen Absatz vor den Gruß am Ende des Texts, denn unter der Unterschrift liest
// ihn niemand mehr; ohne Gruß kommt er ans Ende.
func vorDenGruss(text, absatz string) string {
	schluss := ""
	if i := strings.LastIndex(text, "\n"+pdf.Gruss); i >= 0 {
		text, schluss = strings.TrimRight(text[:i], "\n"), "\n\n"+text[i+1:]
	}
	return text + "\n\n" + absatz + schluss
}

// ergaenzeMittelVermerk ergänzt den Topf, wo die Vorlage {{.Mittel}} nicht selbst setzt: im
// Betreff als Zusatz, im Text als eigenen Absatz. Geprüft wird die rohe Vorlage, wie
// in ergaenzeLinkAbsatz. Ohne Topf bleibt alles unverändert.
func ergaenzeMittelVermerk(betreff, text, rohBetreff, rohText string, texte mitteltopf.Texte) (string, string) {
	if texte.Kurz == "" {
		return betreff, text
	}
	if !strings.Contains(rohBetreff, platzhalterMittel) {
		betreff += " · " + texte.Kurz
	}
	if !strings.Contains(rohText, platzhalterMittel) {
		text = vorDenGruss(text, texte.Vermerk+" Bitte führen Sie diesen Vermerk auch auf der Rechnung.")
	}
	return betreff, text
}

// linkAbsatz trägt den Link, wenn die Vorlage ihn nicht selbst setzt. Vorn steht, was die Seite
// dahinter bietet.
const linkAbsatz = "%s:\n%s\n\nDer Link ist bis zum %s gültig und gehört nur zu dieser Bestellung."

// linkFrist nennt den Ablauf für Mail und Platzhalter {{.LinkGueltigBis}} als Kalendertag der
// Schule. Der Wert kommt als TIMESTAMPTZ aus der Datenbank und trägt die Zone des Servers, im
// Container UTC: Ohne die Umrechnung stünde ein Ablauf kurz nach Mitternacht mit dem Vortag in
// der Mail, und der Händler hielte den Link einen Tag zu früh für abgelaufen.
func linkFrist(gueltigBis *time.Time) string {
	if gueltigBis == nil {
		return ""
	}
	return gueltigBis.In(schulzeit.Zone()).Format(datumsformatDE)
}

// ergaenzeLinkAbsatz setzt den Link dazu, falls die Vorlage keinen Platzhalter dafür hat. Geprüft
// wird die rohe Vorlage: Nach dem Ersetzen ist nicht mehr zu sehen, ob der Platzhalter je da
// war.
func ergaenzeLinkAbsatz(aufgeloest, rohText string, werte BestellMailWerte) string {
	if werte.Link == "" || strings.Contains(rohText, "{{.BestaetigungsLink}}") {
		return aufgeloest
	}
	frist := linkFrist(werte.GueltigBis)
	if frist == "" {
		frist = "Ablauf laut Bestellhistorie"
	}
	aufgabe := "Bestellung bestätigen"
	if werte.EtikettenWeg == pdf.BogenHinterLink {
		aufgabe = "Etiketten wählen, drucken und Bestellung bestätigen"
	}
	return vorDenGruss(aufgeloest, fmt.Sprintf(linkAbsatz, aufgabe, werte.Link, frist))
}

// datumsformatDE ist die Schreibweise eines Datums in Mail und Zulauf (TT.MM.JJJJ).
const (
	datumsformatDE = "02.01.2006"
)
