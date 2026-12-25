package pdf

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/pdfzeichen"

	"github.com/phpdave11/gofpdf"
)

// Der Schadensersatz-Bescheid als PDF nach dem Musteranschreiben, das die Schule vorgelegt hat:
// Wortlaut und Reihenfolge aus der Vorlage, das Aussehen das aller Briefe (brief.go).
//
// Warum wörtlich und fest im Code: Der Brief ist ein Bescheid. Eine frei editierbare
// Vorlage könnte einen Satz verlieren, ohne dass es auffällt, und ein Bescheid ohne seinen
// Schlussabsatz ist fehlerhaft. Deshalb steht der Text an einer Stelle hier; austauschbar ist
// er trotzdem, es ist eine Konstante je Absatz.
//
// Nicht übernommen ist die Ausfüllhilfe unter der Referenznummer („SSANr. (4stellig)+ Jahr
// (4stellig) …"). Sie erklärt dem Ausfüller, wie die Nummer entsteht, nicht dem Empfänger, wie
// er zahlt; im fertigen Brief wäre sie ein Fremdkörper.
//
// Zwei Fallgruppen, wie im Formular: nicht zurückgegeben und so stark beschädigt, dass
// eine Nutzung nicht möglich ist. Gezeigt wird eine Gruppe nur, wenn sie Positionen hat;
// ein leeres Kästchen mit leerer Tabelle wäre ein unausgefülltes Formular, kein Brief.

// Der Wortlaut. Jede Konstante ist ein Absatz der Vorlage.
const (
	bescheidBetreff = "Aushändigung von Lernmaterial im Rahmen des öffentlich-rechtlichen Nutzungsverhältnisses/ " +
		"Schadenersatzforderung entsprechend §§ 823 Abs. 1, 832 Abs. 1 BGB wegen Verletzung von Pflichten " +
		"des öffentlich-rechtlichen Nutzungsverhältnisses"
	bescheidAbsatzEigentum = "die Schule hat Ihnen/Ihrem Kind im Rahmen der Lernmittelfreiheit Lernmittel zur " +
		"Verfügung gestellt. Gemäß § 153 Abs. 2 Hessisches Schulgesetz (HSchG) bleiben die Lernmittel im " +
		"Eigentum des Landes Hessen. Sie sind pfleglich zu behandeln und nach Ablauf der Verwendungszeit " +
		"wieder zurückzugeben."
	bescheidAbsatzHaftung = "Bei Verlust oder Beschädigung haften die Schülerinnen und Schüler oder ihre Eltern, " +
		"§ 153 Abs.2, 3 HSchG i.V.m. § 9 der Verordnung über die Durchführung der Lernmittelfreiheit."
	bescheidEinleitung    = "Sie haben/Ihr Kind hat die Lernmittel"
	bescheidKastenOffen   = "nicht ordnungsgemäß zurückgegeben."
	bescheidKastenSchaden = "so stark beschädigt zurückgegeben, dass eine Nutzung nicht mehr möglich ist."
	bescheidBetroffen     = "Folgende Lernmittel sind betroffen:"
	bescheidBitteOffen    = "Ich bitte um Rückgabe entsprechend § 985 BGB oder soweit Sie oder Ihr Kind nicht mehr " +
		"dazu in der Lage sein sollten, um Ersatzbeschaffung oder Erstattung des Wiederbeschaffungspreises, " +
		"entsprechend § 823 Abs. 1, § 832 BGB bis zum %s."
	bescheidBitteSchaden = "Ich bitte um Ersatzbeschaffung oder Erstattung des Wiederbeschaffungspreises, " +
		"entsprechend §§ 823 Abs. 1, 832 BGB bis zum %s."
	bescheidZahlsatz  = "Der Gesamtbetrag i.H.v. %s ist auf das Konto %s zu zahlen:"
	bescheidReferenz  = "unter Angabe der folgenden Referenz-Nr. "
	bescheidAndrohung = "Sollte bis zum oben genannten Zeitpunkt keine oder nur eine teilweise Rückgabe oder " +
		"Ersatzbeschaffung erfolgt sein oder Schadenersatzpflicht nicht geleistet worden sein, werde ich die " +
		"Angelegenheit dem %s übergeben, das den Schadensersatzanspruch im Wege des " +
		"Verwaltungsvollstreckungsverfahrens gegen Sie verfolgen wird."
	bescheidRechtsTitel = "Rechtsbehelfsbelehrung"
	bescheidRechtsText  = "Gegen diesen Bescheid kann innerhalb eines Monats nach Bekanntgabe Widerspruch erhoben " +
		"werden. Der Widerspruch ist bei der %s schriftlich oder zur Niederschrift einzulegen. Die Frist wird " +
		"auch durch Einlegung bei dem %s als Behörde, die den Widerspruchsbescheid zu erlassen hat, gewahrt."
	// Die Zeile über dem Namen im Anschriftfeld, wenn der Schuldner minderjährig ist.
	BescheidAnAnErzieher = "An die Erziehungsberechtigten des/der Schülers/in"
)

// BescheidPosition ist eine Zeile der Tabelle: ein Buch mit seinem Betrag.
type BescheidPosition struct {
	SchuelerName string
	Titel        string
	ISBN         string
	Betrag       betrag.Cent
}

// BescheidEmpfaenger ist die Anschrift zum Briefdatum (Snapshot).
type BescheidEmpfaenger struct {
	// Anrede: die Zeile nach dem Betreff, z. B. „Sehr geehrte Erziehungsberechtigte,".
	Anrede string
	// AnZeile: die Zeile über dem Namen im Anschriftfeld; leer bei volljährigen Schuldnern.
	AnZeile string
	Name    string
	Strasse string
	PLZ     string
	Ort     string
}

// BescheidBrief bündelt alles, was auf dem Blatt steht.
type BescheidBrief struct {
	Schule            SchuleInfo
	Empfaenger        BescheidEmpfaenger
	Geschaeftszeichen string
	Bearbeiter        string
	Durchwahl         string
	BriefDatum        time.Time
	FristBis          time.Time
	// Die beiden Fallgruppen des Formulars.
	NichtZurueckgegeben []BescheidPosition
	Beschaedigt         []BescheidPosition
	Gesamtbetrag        betrag.Cent
	Zahlstelle          string
	Bankverbindung      string
	Referenznummer      string
	Aufsicht            string
	Schulleitung        string
}

// ErzeugeBescheid zeichnet den Bescheid.
func ErzeugeBescheid(b BescheidBrief) ([]byte, error) {
	p := newBlatt()
	tr := pdfzeichen.Ersetze
	erste := beginneBlattFuer(p, tr, b.Empfaenger.Name)
	zeichneBriefkopf(p, tr, briefKopf{
		Schule: b.Schule, Datum: b.BriefDatum, Anschrift: bescheidAnschriftZeilen(b.Empfaenger), Betreff: bescheidBetreff,
		Angaben: []briefAngabe{
			{"Geschäftszeichen", b.Geschaeftszeichen}, {"Bearbeiter", b.Bearbeiter}, {"Durchwahl", b.Durchwahl},
		},
	})
	bescheidAbsatz(p, tr, b.Empfaenger.Anrede)
	bescheidAbsatz(p, tr, bescheidAbsatzEigentum)
	bescheidAbsatz(p, tr, bescheidAbsatzHaftung)
	bescheidFallgruppen(p, tr, b)
	bescheidZahlung(p, tr, b)
	bescheidSchluss(p, tr, b)
	zeichneBriefFuss(p, tr, erste)

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// bescheidAnschriftZeilen baut das Anschriftfeld. Fehlt die Anschrift, sagt der Brief
// das an der Stelle, an der sie stehen müsste: Ein Bescheid ohne Empfänger darf nicht aussehen
// wie ein vollständiger (dieselbe Regel wie beim Eltern-Mahnbrief).
func bescheidAnschriftZeilen(e BescheidEmpfaenger) []string {
	kopf := make([]string, 0, 2)
	if e.AnZeile != "" {
		kopf = append(kopf, e.AnZeile)
	}
	return briefAnschrift(append(kopf, e.Name), e.Strasse, e.PLZ, e.Ort)
}

// bescheidSpalten nennt die betroffenen Lernmittel mit den vier Spalten der Vorlage.
var bescheidSpalten = []tabellenSpalte{
	{Breite: 50, Kopf: "Name des/der Schülers/Schülerin", Umbrechen: true}, {Breite: 65, Kopf: "Titel", Umbrechen: true},
	{Breite: 34, Kopf: "ISBN"}, {Breite: 20, Kopf: "Preis", Rechts: true},
}

// bescheidFallgruppen zeichnet die zutreffenden Kästchen samt Tabelle und Fristsatz.
func bescheidFallgruppen(p *gofpdf.Fpdf, tr func(string) string, b BescheidBrief) {
	frist := b.FristBis.Format(datumsformat)
	gruppen := []struct {
		positionen []BescheidPosition
		kasten     string
		bitte      string
	}{
		{b.NichtZurueckgegeben, bescheidKastenOffen, fmt.Sprintf(bescheidBitteOffen, frist)},
		{b.Beschaedigt, bescheidKastenSchaden, fmt.Sprintf(bescheidBitteSchaden, frist)},
	}
	for _, g := range gruppen {
		if len(g.positionen) == 0 {
			continue
		}
		// Einleitung, Kästchen, „Folgende Lernmittel sind betroffen:", Spaltenköpfe und die erste
		// Zeile gehören zusammen, sonst steht die Ankündigung am Fuß der einen und die Tabelle am
		// Kopf der nächsten Seite.
		if p.GetY()+3*(briefZeile+bescheidAbstand)+3*tabellenZeile > tabellenEnde {
			p.AddPage()
		}
		bescheidAbsatz(p, tr, bescheidEinleitung)
		bescheidKaestchen(p, tr, g.kasten)
		bescheidAbsatz(p, tr, bescheidBetroffen)
		t := tabelle{spalten: bescheidSpalten}
		t.beginne(p, tr)
		for _, pos := range g.positionen {
			t.zeichneZeile(p, tr, textZellen(pos.SchuelerName, pos.Titel, pos.ISBN, pos.Betrag.Euro())...)
		}
		p.Ln(bescheidAbstand + 1)
		bescheidAbsatz(p, tr, g.bitte)
	}
}

// bescheidKaestchen setzt ein angekreuztes Kästchen mit Text daneben.
func bescheidKaestchen(p *gofpdf.Fpdf, tr func(string) string, text string) {
	const seite = kaestchenSeite
	x, y := blattRandLinks+p.GetCellMargin(), p.GetY()+0.9
	zeichneKaestchen(p, x, y)
	// Das Kreuz, zwei Linien von Ecke zu Ecke mit einem halben Millimeter Luft.
	p.Line(x+0.5, y+0.5, x+seite-0.5, y+seite-0.5)
	p.Line(x+seite-0.5, y+0.5, x+0.5, y+seite-0.5)
	p.SetFont(pdfzeichen.Schrift, "", briefSchrift)
	p.SetX(x + seite)
	p.MultiCell(blattBreite-seite-p.GetCellMargin(), briefZeile, tr(text), "", "L", false)
	p.Ln(bescheidAbstand)
}

// bescheidZahlung zeichnet Gesamtbetrag, Zahlstelle, Bankverbindung und Referenznummer, zusammen auf
// einer Seite: Wer überweist, braucht alles davon.
func bescheidZahlung(p *gofpdf.Fpdf, tr func(string) string, b BescheidBrief) {
	satz := fmt.Sprintf(bescheidZahlsatz, b.Gesamtbetrag.Euro(), b.Zahlstelle)
	konto := strings.Split(b.Bankverbindung, "\n")
	p.SetFont(pdfzeichen.Schrift, "", briefSchrift)
	linien := len(brichUm(p, tr, satz, blattBreite-2*p.GetCellMargin())) + len(konto) + 1
	if p.GetY()+float64(linien)*briefZeile+2*bescheidAbstand > tabellenEnde {
		p.AddPage()
	}
	bescheidAbsatz(p, tr, satz)
	for _, zeile := range konto {
		zeichneBriefText(p, tr, zeile)
	}
	p.Ln(bescheidAbstand)

	// Die Nummer steht fett: An ihr wird die Zahlung zugeordnet, sie darf nicht im Fließtext
	// untergehen.
	p.SetFont(pdfzeichen.Schrift, "", briefSchrift)
	p.Write(briefZeile, tr(bescheidReferenz))
	p.SetFont(pdfzeichen.Schrift, "B", briefSchrift)
	p.Write(briefZeile, tr(b.Referenznummer))
	p.Ln(briefZeile + bescheidAbstand)
}

// bescheidSchluss zeichnet Androhung, Grußformel, Unterschrift und Rechtsbehelfsbelehrung.
func bescheidSchluss(p *gofpdf.Fpdf, tr func(string) string, b BescheidBrief) {
	zeichneBriefText(p, tr, fmt.Sprintf(bescheidAndrohung, b.Aufsicht))
	zeichneBriefGruss(p, tr, b.Schulleitung, briefMitUnterschrift)
	p.Ln(8)

	belehrung := fmt.Sprintf(bescheidRechtsText, bescheidSchulanschriftEinzeilig(b.Schule), b.Aufsicht)
	p.SetFont(pdfzeichen.Schrift, "", briefSchrift)
	linien := len(brichUm(p, tr, belehrung, blattBreite-2*p.GetCellMargin()))
	if p.GetY()+float64(linien+2)*briefZeile > tabellenEnde {
		p.AddPage()
	}
	p.SetFont(pdfzeichen.Schrift, "B", briefSchrift)
	p.CellFormat(blattBreite, briefZeile, tr(bescheidRechtsTitel), "", 1, "L", false, 0, "")
	p.Ln(1.5)
	zeichneBriefText(p, tr, belehrung)
}

// bescheidSchulanschriftEinzeilig nennt die Schule mit Anschrift in einem Satzteil; dort wird
// der Widerspruch eingelegt.
func bescheidSchulanschriftEinzeilig(s SchuleInfo) string {
	teile := []string{s.Name}
	if s.Strasse != "" {
		teile = append(teile, s.Strasse)
	}
	if ort := strings.TrimSpace(s.PLZ + " " + s.Ort); ort != "" {
		teile = append(teile, ort)
	}
	return strings.Join(teile, ", ")
}

// bescheidAbstand steht unter jedem Absatz.
const bescheidAbstand = 4.0

// bescheidAbsatz setzt einen Absatz mit Abstand darunter; ohne Text fällt er weg.
func bescheidAbsatz(p *gofpdf.Fpdf, tr func(string) string, text string) {
	if text == "" {
		return
	}
	zeichneBriefText(p, tr, text)
	p.Ln(bescheidAbstand)
}
