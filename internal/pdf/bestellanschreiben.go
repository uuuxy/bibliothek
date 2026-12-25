package pdf

import (
	"bytes"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/pdfzeichen"
	"bibliothek/internal/pkg/schulzeit"
)

// EtikettenWeg sagt, wie der Lieferant an die Aufkleber kommt. Daran hängt ein Satz in Anschreiben
// und Mail, und der darf nichts anderes behaupten als das, was der Lieferant vor sich hat.
type EtikettenWeg int

const (
	// OhneEtiketten gilt, wenn es für die Bestellung keine Vorab-Barcodes gibt; im Brief steht
	// dann keine Klebeanweisung.
	OhneEtiketten EtikettenWeg = iota
	// BogenLiegtBei gilt, wenn der Etikettenbogen als PDF an der Mail hängt.
	BogenLiegtBei
	// BogenHinterLink gilt, wenn die Etiketten hinter dem Link der Mail stehen, wo der Lieferant
	// die Größe wählt; der Mail liegt dann kein Bogen bei.
	BogenHinterLink
)

// BestellPosition ist ein bestellter Titel mit seiner Menge.
type BestellPosition struct {
	Titel string
	Autor string
	ISBN  string
	Menge int
}

// Bestellanschreiben ist die Eingabe des Briefs an den Lieferanten. Betreff und Vermerk nennen
// den Topf, aus dem die Bestellung bezahlt wird; welche Texte zu welchem Topf gehören, weiß
// die Tür.
type Bestellanschreiben struct {
	// Lieferant ist der Empfänger, Kundennummer die der Schule bei ihm für diesen Topf.
	Lieferant    string
	Kundennummer string
	Betreff      string
	Vermerk      string
	Etiketten    EtikettenWeg
	Positionen   []BestellPosition
}

// BarcodebogenSatz weist den Lieferanten an, die Exemplare vorab zu bekleben. Er steht nur dann in
// Brief und Mail, wenn der Bogen der Mail beiliegt.
const BarcodebogenSatz = "Bitte versehen Sie die gelieferten Exemplare vorab mit den Barcode- oder QR-Code-Aufklebern aus dem beigefügten Bogen."

// linkbogenSatz steht an seiner Stelle, wenn der Bogen hinter dem Link der Mail liegt, und
// nennt den Weg dorthin: Ein Verweis auf eine Anlage, die es nicht gibt, kostet eine Rückfrage.
const linkbogenSatz = "Bitte versehen Sie die gelieferten Exemplare vorab mit den Barcode- oder QR-Code-Aufklebern. Den Etikettenbogen rufen Sie über den Link in dieser E-Mail ab; dort wählen Sie zwischen kleinen und großen Etiketten.\n"

// bestellanschreibenText baut den Fließtext über der Tabelle. Der Vermerk des Topfs kehrt auf
// der Rechnung wieder, damit die Schule die Rechnungen den Töpfen zuordnen kann.
func bestellanschreibenText(weg EtikettenWeg, vermerk string) string {
	text := "Sehr geehrte Damen und Herren,\n\n" +
		"hiermit bestellen wir die nachfolgend aufgeführten Buchtitel zur Lieferung.\n" +
		vermerk + "\n"
	switch weg {
	case BogenLiegtBei:
		text += BarcodebogenSatz + "\n"
	case BogenHinterLink:
		text += linkbogenSatz
	case OhneEtiketten:
		// Es gibt nichts zu kleben.
	}
	return text + "Die Rechnung senden Sie bitte an die oben angegebene Anschrift und führen Sie darauf denselben Vermerk.\n\n" +
		"Bestellte Titel:"
}

var anschreibenSpalten = []tabellenSpalte{
	{Breite: 77, Kopf: "Titel", Umbrechen: true}, {Breite: 40, Kopf: "Autor", Umbrechen: true},
	{Breite: 34, Kopf: "ISBN"}, {Breite: 18, Kopf: "Menge", Rechts: true},
}

// ErzeugeBestellanschreiben setzt das Anschreiben an den Lieferanten mit der Tabelle der
// bestellten Titel.
func ErzeugeBestellanschreiben(b Bestellanschreiben, schule SchuleInfo) ([]byte, error) {
	p := newBlatt()
	tr := pdfzeichen.Ersetze
	erste := beginneBlattFuer(p, tr, b.Lieferant)
	zeichneBriefkopf(p, tr, briefKopf{
		Schule: schule, Datum: schulzeit.Jetzt(), Anschrift: []string{b.Lieferant}, Betreff: b.Betreff,
		Angaben: []briefAngabe{{"Kundennummer", b.Kundennummer}},
	})
	zeichneBriefText(p, tr, bestellanschreibenText(b.Etiketten, b.Vermerk))
	p.Ln(4)

	t := tabelle{spalten: anschreibenSpalten}
	t.beginne(p, tr)
	for _, position := range b.Positionen {
		t.zeichneZeile(p, tr, textZellen(position.Titel, position.Autor, position.ISBN, betrag.Ganzzahl(position.Menge))...)
	}
	zeichneBriefGruss(p, tr, briefTeam, briefOhneUnterschrift)
	zeichneBriefFuss(p, tr, erste)

	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
