package pdf

// EtikettFormat beschreibt einen Bogen mit Etiketten: Raster, Maße eines Etiketts und Ränder, alle Maße in mm.
type EtikettFormat struct {
	ID        string
	Name      string
	Spalten   int
	Zeilen    int
	Breite    float64 // eines Etiketts
	Hoehe     float64 // eines Etiketts
	RandOben  float64 // der Seite
	RandLinks float64 // der Seite
	AbstandX  float64 // zwischen zwei Etiketten nebeneinander
	AbstandY  float64 // zwischen zwei Etiketten untereinander
}

// istGross: Ab 30 mm Höhe ist Platz für alle Zeilen und den großen Code, auf dem kleinen Format
// (Avery Zweckform 3650, 21 mm) nicht. Buch- und Leseretikett entscheiden an derselben Grenze.
func (f EtikettFormat) istGross() bool { return f.Hoehe >= 30 }

var etikettFormate = map[string]EtikettFormat{
	// Die Kennung nennt L4760, ein Ordnerrücken-Etikett von 38 × 192 mm. Sie steht in gespeicherten
	// Bestellungen und Einstellungen und bleibt deshalb; der Bogen mit diesem Raster ist L7160.
	"zweckform_l4760": {
		ID:        "zweckform_l4760",
		Name:      "Avery Zweckform L7160",
		Spalten:   3,
		Zeilen:    7,
		Breite:    63.5,
		Hoehe:     38.1,
		RandOben:  15.15, // (297 − 7 × 38,1) / 2, wie HERMAs Stanzvorlage 4677 für dasselbe Raster
		RandLinks: 7.21,  // (210 − 3 × 63,5 − 2 × 2,54) / 2
		AbstandX:  2.54,
		AbstandY:  0.0,
	},
	"avery_3475": {
		ID:        "avery_3475",
		Name:      "Avery Zweckform 3475",
		Spalten:   3,
		Zeilen:    8,
		Breite:    70.0,
		Hoehe:     36.0,
		RandOben:  4.5, // Averys Word-Vorlage zu 3475; unten bleiben ebenso 4,5 mm
		RandLinks: 0.0,
		AbstandX:  0.0,
		AbstandY:  0.0,
	},
	// Avery nennt 48 × 21 mm und 52 je Bogen; seine Zeichnung des Bogens zeigt das Raster mittig, ohne
	// Abstand zwischen den Etiketten. Die Kennung steht in gespeicherten Bestellungen und bleibt.
	"standard_52": {
		ID:        "standard_52",
		Name:      "Avery Zweckform 3650",
		Spalten:   4,
		Zeilen:    13,
		Breite:    48.0,
		Hoehe:     21.0,
		RandOben:  12.0, // (297 − 13 × 21) / 2
		RandLinks: 9.0,  // (210 − 4 × 48) / 2
		AbstandX:  0.0,
		AbstandY:  0.0,
	},
	// Die Maße der HERMA-Bögen stammen aus HERMAs Stanzvorlagen (herma.de, Stanzvorlagen/4610_SV.pdf
	// usw.); die weiteren Nummern im Namen stehen auf derselben Vorlage.
	"herma_4609": {
		ID:        "herma_4609",
		Name:      "HERMA 4609 / 4273 / 5052",
		Spalten:   4,
		Zeilen:    14,
		Breite:    52.5,
		Hoehe:     21.21, // HERMA nennt 21,2 mm; die Schnitte liegen alle 21,21 mm, die letzte Reihe reicht bis 297 mm
		RandOben:  0.0,
		RandLinks: 0.0,
		AbstandX:  0.0,
		AbstandY:  0.0,
	},
	"herma_4610": {
		ID:        "herma_4610",
		Name:      "HERMA 4610 / 4461",
		Spalten:   4,
		Zeilen:    10,
		Breite:    52.5,
		Hoehe:     29.7,
		RandOben:  0.0, // ohne Rand: 4 × 52,5 und 10 × 29,7 mm füllen das Blatt
		RandLinks: 0.0,
		AbstandX:  0.0,
		AbstandY:  0.0,
	},
	"herma_4615": {
		ID:        "herma_4615",
		Name:      "HERMA 4615 / 4464",
		Spalten:   3,
		Zeilen:    8,
		Breite:    70.0,
		Hoehe:     37.125, // HERMA nennt 37 mm; die Stanzvorlage teilt die 297 mm in acht gleiche Reihen
		RandOben:  0.0,
		RandLinks: 0.0,
		AbstandX:  0.0,
		AbstandY:  0.0,
	},
	"herma_4677": {
		ID:        "herma_4677",
		Name:      "HERMA 4677",
		Spalten:   3,
		Zeilen:    7,
		Breite:    63.5,
		Hoehe:     38.1,
		RandOben:  15.15,
		RandLinks: 7.21,
		AbstandX:  2.54,
		AbstandY:  0.0,
	},
}

// EtikettFormatVorgabe gilt, wenn kein brauchbares Format gewählt ist.
const EtikettFormatVorgabe = "zweckform_l4760"

// etikettFormatReihenfolge legt fest, in welcher Reihenfolge die Formate angeboten werden. Eine
// Map in Go hat keine feste Reihenfolge; ohne diese Liste stünden die Formate in jeder Auswahl
// anders, und der Lieferant müsste jedes Mal neu suchen, was er beim letzten Mal genommen hat.
var etikettFormatReihenfolge = []string{
	"zweckform_l4760", "avery_3475", "standard_52", "herma_4609", "herma_4610", "herma_4615", "herma_4677",
}

// FindeEtikettFormat liefert das Format zu id. Gibt es keines, liefert sie das Format der
// Vorgabe und false.
func FindeEtikettFormat(id string) (EtikettFormat, bool) {
	format, ok := etikettFormate[id]
	if !ok {
		return etikettFormate[EtikettFormatVorgabe], false
	}
	return format, true
}

// IstBekanntesEtikettFormat prüft eine freiwillige Angabe des Formats aus einer Anfrage. Leer
// heißt „nicht angegeben" und ist gültig. Ein unbekannter Wert wird abgewiesen statt still auf
// die Vorgabe gedreht, wie es FindeEtikettFormat täte.
func IstBekanntesEtikettFormat(id string) bool {
	if id == "" {
		return true
	}
	_, bekannt := FindeEtikettFormat(id)
	return bekannt
}

// EtikettFormatAuswahl ist ein Format, wie es in einer Auswahlliste erscheint.
type EtikettFormatAuswahl struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	ProSeite int    `json:"pro_seite"`
	Spalten  int    `json:"spalten"`
	Zeilen   int    `json:"zeilen"`
}

// EtikettFormate liefert die Formate, die angeboten werden, in fester Reihenfolge. Die Liste hat
// hier ihre einzige Quelle; eine zweite in der Oberfläche erführe nicht, wenn ein Format
// dazukommt oder einen anderen Namen bekommt.
func EtikettFormate() []EtikettFormatAuswahl {
	auswahl := make([]EtikettFormatAuswahl, 0, len(etikettFormatReihenfolge))
	for _, id := range etikettFormatReihenfolge {
		f, ok := etikettFormate[id]
		if !ok {
			continue
		}
		auswahl = append(auswahl, EtikettFormatAuswahl{
			ID:       f.ID,
			Name:     f.Name,
			ProSeite: f.Spalten * f.Zeilen,
			Spalten:  f.Spalten,
			Zeilen:   f.Zeilen,
		})
	}
	return auswahl
}
