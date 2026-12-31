package pdf

import (
	"bytes"
	"strings"
	"time"

	"bibliothek/internal/pkg/altetikett"
	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/pkg/schulzeit"

	"github.com/phpdave11/gofpdf"
)

// KontoauszugSchueler ist der Schüler, dessen Konto der Auszug zeigt.
type KontoauszugSchueler struct {
	Vorname  string
	Nachname string
	Klasse   string
}

// KontoauszugBuch ist ein ausgeliehenes Buch auf dem Auszug.
type KontoauszugBuch struct {
	Titel          string
	Barcode        string
	Ausleihdatum   time.Time
	Rueckgabedatum time.Time
	// Dauerleihe hat keine Frist und wird nie überfällig.
	Dauerleihe bool
	// IstGeraet heißt: Die Zeile ist ein verliehenes Gerät; Titel trägt den Modellnamen.
	IstGeraet bool
	// GesuchtSeit ist gesetzt, solange die Bibliothek das Buch sucht: Der Leser hat es nach eigener
	// Angabe zurückgegeben, gemahnt wird es nicht (FACHKONZEPT §3).
	GesuchtSeit *time.Time
}

// KontoauszugEintrag bündelt einen Schüler mit seinen Büchern für den Druck vieler Auszüge,
// etwa den Laufzettel der Abgänger mit Unterschriftszeile.
type KontoauszugEintrag struct {
	Schueler KontoauszugSchueler
	Buecher  []KontoauszugBuch
}

const kontoauszugTitel = "Bibliotheks-Kontoauszug"

// kontoauszugSpalten druckt nur die lesbare Nummer, keinen Strichcode: Der Auszug ist zum Lesen
// da, nicht zum Scannen an der Theke, und ein Bild je Zeile füllte das Blatt ohne Nutzen.
var kontoauszugSpalten = []tabellenSpalte{
	{Breite: 77, Kopf: "Titel", Umbrechen: true}, {Breite: 28, Kopf: "Barcode"},
	{Breite: 22, Kopf: "Ausgeliehen"}, {Breite: 42, Kopf: "Rückgabe", Umbrechen: true},
}

// ErzeugeKontoauszug erzeugt einen Kontoauszug ohne Unterschriftszeile, den Auszug zum Lesen
// aus der Leserakte.
func ErzeugeKontoauszug(schueler KontoauszugSchueler, buecher []KontoauszugBuch, schule SchuleInfo) ([]byte, error) {
	return ErzeugeKontoauszuege([]KontoauszugEintrag{{Schueler: schueler, Buecher: buecher}}, schule, false)
}

// ErzeugeKontoauszuege erzeugt je Schüler ein Blatt. mitUnterschrift hängt eine Zeile für
// Freigabe und Unterschrift an; so dient derselbe Auszug beim Schulabgang als Laufzettel, und
// wer die Unterschrift nicht braucht, lässt die Zeile leer.
func ErzeugeKontoauszuege(eintraege []KontoauszugEintrag, schule SchuleInfo, mitUnterschrift bool) ([]byte, error) {
	p := newBlatt()
	tr := pdfzeichen.Ersetze
	// Ein Zeitpunkt für das ganze Dokument: Der Stand oben und das „überfällig" in der Liste
	// sagen dasselbe.
	jetzt := schulzeit.Jetzt()
	for _, e := range eintraege {
		name := strings.TrimSpace(e.Schueler.Vorname + " " + e.Schueler.Nachname)
		erste := beginneBlattFuer(p, tr, nameMitKlasse(name, e.Schueler.Klasse))
		zeichneBlattKopf(p, tr, schule, kontoauszugTitel, "Stand: "+jetzt.Format("15:04 Uhr"))
		zeichneLeserKacheln(p, tr, name, "Klasse", e.Schueler.Klasse)
		hinweis := zeichneKontoauszugBuecher(p, tr, e.Buecher, jetzt)
		if mitUnterschrift {
			zeichneFreigabe(p, tr)
		} else if hinweis != "" {
			zeichneHinweis(p, tr, hinweis)
		}
		zeichneBlattFuss(p, tr, erste, fussMitTag(kontoauszugTitel))
	}

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// zeichneKontoauszugBuecher setzt die offenen Ausleihen und liefert den Satz, der darunter gehört.
// Er spricht von Fristen und Mahnungen; eine Dauerleihe hat keine Frist, und ein gesuchtes Buch
// wird nicht gemahnt. Ohne Ausleihe mit Frist ist er leer.
func zeichneKontoauszugBuecher(p *gofpdf.Fpdf, tr func(string) string, buecher []KontoauszugBuch, jetzt time.Time) (hinweis string) {
	if len(buecher) == 0 {
		zeichneLeerSatz(p, tr, "Keine offenen Ausleihen.")
		return ""
	}
	t := tabelle{spalten: kontoauszugSpalten}
	t.beginne(p, tr)
	ueberfaelligeBuecher, ueberfaelligeGeraete, mitFrist := 0, 0, 0
	for _, buch := range buecher {
		rueckgabe, ueberfaellig := kontoauszugRueckgabe(buch, jetzt)
		if ueberfaellig && buch.IstGeraet {
			ueberfaelligeGeraete++
		} else if ueberfaellig {
			ueberfaelligeBuecher++
		}
		if !buch.Dauerleihe && buch.GesuchtSeit == nil {
			mitFrist++
		}
		zellen := textZellen(buch.Titel, altetikett.Aufdruck(buch.Barcode), buch.Ausleihdatum.In(schulzeit.Zone()).Format(datumsformat), rueckgabe)
		zellen[len(zellen)-1].Warnung = ueberfaellig
		t.zeichneZeile(p, tr, zellen...)
	}
	if mitFrist == 0 {
		return ""
	}
	return kontoauszugHinweis(ueberfaelligeBuecher, ueberfaelligeGeraete)
}

// zeichneFreigabe setzt die Zeile für Datum und Unterschrift.
func zeichneFreigabe(p *gofpdf.Fpdf, tr func(string) string) {
	const platz = 24.0
	if p.GetY()+platz+5 > tabellenEnde {
		p.AddPage()
	}
	p.Ln(platz)
	links, _ := satzspiegel(p)
	links += p.GetCellMargin()
	p.SetDrawColor(farbeOnSurface.rgb())
	p.SetLineWidth(0.2)
	p.Line(links, p.GetY(), links+100, p.GetY())
	p.Ln(1)
	p.SetFont(pdfzeichen.Schrift, "", 8.5)
	setzeTinte(p, farbeOnSurfaceVariant)
	p.CellFormat(blattBreite, 5, tr("Freigabe zum Schulabgang: Datum und Unterschrift des Bibliotheksteams"), "", 1, "L", false, 0, "")
	setzeTinte(p, farbeOnSurface)
}

// kontoauszugRueckgabe ist der Text der Spalte „Rückgabe“ und ob die Ausleihe überfällig ist. Eine
// Dauerleihe hat keine Frist; ein gesuchtes Buch heißt nicht überfällig, weil der Leser es nach
// eigener Angabe zurückgegeben hat.
func kontoauszugRueckgabe(buch KontoauszugBuch, jetzt time.Time) (text string, ueberfaellig bool) {
	frist := buch.Rueckgabedatum.In(schulzeit.Zone()).Format(datumsformat)
	if buch.Dauerleihe {
		frist = "ohne Frist"
	}
	switch {
	case buch.GesuchtSeit != nil:
		return frist + ", gesucht seit\u00a0" + buch.GesuchtSeit.In(schulzeit.Zone()).Format(datumsformat), false
	case !buch.Dauerleihe && buch.Rueckgabedatum.Before(jetzt):
		return frist + " überfällig", true
	}
	return frist, false
}

// kontoauszugHinweis ist der Satz unter der Liste. Ist etwas überfällig, bittet er um die
// Rückgabe, statt vor Mahnungen zu warnen, die schon fällig sind. Bücher und Geräte nennt er
// getrennt: Ein Tablet ist kein Buch, und wer nur Bücher hat, liest denselben Satz wie bisher.
func kontoauszugHinweis(buecher, geraete int) string {
	switch {
	case buecher == 0 && geraete == 0:
		return "Bitte beachte die Rückgabefristen, um Mahnungen zu vermeiden."
	case buecher == 1 && geraete == 0:
		return "Ein Buch ist überfällig. Bitte gib es so bald wie möglich zurück."
	case buecher == 0 && geraete == 1:
		return "Ein Gerät ist überfällig. Bitte gib es so bald wie möglich zurück."
	}
	var teile []string
	if buecher > 0 {
		teile = append(teile, anzahlText(buecher, "Buch", "Bücher"))
	}
	if geraete > 0 {
		teile = append(teile, anzahlText(geraete, "Gerät", "Geräte"))
	}
	return strings.Join(teile, " und ") + " sind überfällig. Bitte gib sie so bald wie möglich zurück."
}
