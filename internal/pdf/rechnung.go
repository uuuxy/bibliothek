package pdf

import (
	"bytes"
	"strings"
	"time"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/pkg/schulzeit"

	"github.com/phpdave11/gofpdf"
)

// Schueler ist der Empfänger der Rechnung mit seiner Anschrift für das Fensterkuvert.
// Volljaehrig wählt die Anrede: Einen volljährigen Schüler spricht der Brief selbst an, wie der
// Bescheid (bescheidSnapshotAus).
type Schueler struct {
	Vorname     string
	Nachname    string
	Strasse     string
	Hausnummer  string
	PLZ         string
	Ort         string
	Volljaehrig bool
}

// RechnungsPosition ist eine Zeile der Rechnung: eine offene Forderung.
type RechnungsPosition struct {
	Titel        string
	Barcode      string
	Ausleihdatum time.Time
	Ersatzpreis  betrag.Cent
	// Land sagt, dass die Position ein Buch des Landes betrifft (Eigentum nach
	// repository.ExemplarTopfSQL). Das entscheidet den Zahlungsweg: Bücher des Landes an das
	// Land, alles andere (Bücherei, Geräte) an den Schulträger (zahlungsweg.go). Eine Rechnung
	// kann beides tragen; sie listet alle offenen Forderungen eines Schülers und sucht sie sich
	// nicht aus.
	Land bool
	// Verloren sagt, dass das Medium nicht zurückkam; sonst kam es beschädigt zurück. Danach
	// richtet sich der Betreff.
	Verloren bool
}

// rechnungSpalten zeigt den Barcode als Bild: Kommt das Buch doch noch zurück, liest ihn die Theke
// vom Brief.
var rechnungSpalten = []tabellenSpalte{
	{Breite: 81, Kopf: "Titel", Umbrechen: true}, {Breite: strichcodeBreite, Kopf: "Barcode", Strichcode: true},
	{Breite: 24, Kopf: "Ausgeliehen"}, {Breite: 24, Kopf: "Preis", Rechts: true},
}

// ErzeugeRechnung erzeugt die Rechnung als Brief. zahlung nennt das Konto des Landes (Zahlstelle
// und Bankverbindung aus den Einstellungen); bar in der Bibliothek ist für ein Lernmittel der Weg,
// den die Arbeitshilfe ausdrücklich untersagt.
func ErzeugeRechnung(schueler Schueler, positionen []RechnungsPosition, schule SchuleInfo, zahlung Zahlungsangaben) ([]byte, error) {
	p := newBlatt()
	tr := pdfzeichen.Ersetze
	name := strings.TrimSpace(schueler.Vorname + " " + schueler.Nachname)
	erste := beginneBlattFuer(p, tr, name)

	// Einen minderjährigen Schüler vertreten die Erziehungsberechtigten: Die Zeile über dem Namen
	// ist die des Bescheids, passend zur Anrede.
	kopf, anrede := []string{BescheidAnAnErzieher, name}, "Sehr geehrte Erziehungsberechtigte,"
	if schueler.Volljaehrig {
		kopf, anrede = []string{name}, "Sehr geehrte Damen und Herren,"
	}
	anschrift := briefAnschrift(kopf, StrasseMitNummer(schueler.Strasse, schueler.Hausnummer), schueler.PLZ, schueler.Ort)
	zeichneBriefkopf(p, tr, briefKopf{
		Schule: schule, Datum: schulzeit.Jetzt(), Anschrift: anschrift, Betreff: rechnungBetreff(positionen),
	})
	zeichneBriefText(p, tr, anrede+"\n\nbitte überweisen Sie die Ersatzforderung für folgende Medien:")
	p.Ln(4)

	var land, traeger betrag.Cent
	t := tabelle{spalten: rechnungSpalten}
	t.beginne(p, tr)
	for _, position := range positionen {
		t.zeichneZeile(p, tr, textZellen(position.Titel, position.Barcode,
			position.Ausleihdatum.In(schulzeit.Zone()).Format(datumsformat), position.Ersatzpreis.Euro())...)
		if position.Land {
			land += position.Ersatzpreis
		} else {
			traeger += position.Ersatzpreis
		}
	}
	p.Ln(2)
	zeichneSummenband(p, tr, "Summe", "", (land + traeger).Euro())
	zeichneZahlungswege(p, tr, zahlungswegBloecke(land, traeger, zahlung))
	zeichneBriefGruss(p, tr, briefTeam, briefOhneUnterschrift)
	zeichneBriefFuss(p, tr, erste)

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// zeichneZahlungswege setzt je Topf seinen Zahlungsweg, damit Geld des Landes und Geld des
// Schulträgers nicht in einer Summe auf einem Konto landen (zahlungsweg.go). Ein Block bleibt auf
// einer Seite: Eine Kontonummer ohne den Satz davor ist nicht zuzuordnen.
func zeichneZahlungswege(p *gofpdf.Fpdf, tr func(string) string, bloecke []zahlungswegBlock) {
	for i, block := range bloecke {
		if i > 0 {
			p.Ln(4)
		}
		if p.GetY()+briefZeile*float64(len(block.Zeilen)+1) > tabellenEnde {
			p.AddPage()
		}
		if block.Ueberschrift != "" {
			p.SetFont(pdfzeichen.Schrift, "B", briefSchrift)
			p.CellFormat(blattBreite, briefZeile, tr(block.Ueberschrift), "", 1, "L", false, 0, "")
		}
		zeichneBriefText(p, tr, strings.Join(block.Zeilen, "\n"))
	}
}

// rechnungBetreff nennt, wofür der Brief Ersatz fordert: für verlorene Medien, für beschädigte
// oder für beides.
func rechnungBetreff(positionen []RechnungsPosition) string {
	var verloren, beschaedigt bool
	for _, position := range positionen {
		if position.Verloren {
			verloren = true
		} else {
			beschaedigt = true
		}
	}
	switch {
	case verloren && beschaedigt:
		return "Ersatzforderung für verlorene und beschädigte Medien"
	case beschaedigt:
		return "Ersatzforderung für beschädigte Medien"
	default:
		return "Ersatzforderung für verlorene Medien"
	}
}
