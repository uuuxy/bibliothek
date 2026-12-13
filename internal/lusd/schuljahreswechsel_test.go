package lusd

import (
	"fmt"
	"testing"

	"bibliothek/internal/repository"
)

// An istAufgerueckt hängt, ob der Import die Klassenleitungen versetzt und die Versetzung im
// Programm sperrt. Zu früh ja, und die Mahnlisten gehen mitten im Jahr an die falschen Lehrkräfte;
// zu spät nein, und ein Klick versetzt die Schule ein zweites Mal.
func TestIstAufgerueckt(t *testing.T) {
	type gruppe struct {
		anzahl       int
		alt, neu     string
		unbestaetigt bool
		vomVorjahr   bool
		abgaenger    bool
	}
	alle := func(string) bool { return true }
	faelle := []struct {
		name        string
		gruppen     []gruppe
		gehoertDazu func(string) bool
		soll        bool
	}{
		{"neues Schuljahr, einer wiederholt", []gruppe{{anzahl: 11, alt: "07A", neu: "08A"}, {anzahl: 1, alt: "07A", neu: "07A"}}, alle, true},
		{"zehn Schüler reichen", []gruppe{{anzahl: 10, alt: "07A", neu: "08A"}}, alle, true},
		{"neun sind zu wenig", []gruppe{{anzahl: 9, alt: "07A", neu: "08A"}}, alle, false},
		{"genau die Hälfte ist keine Mehrheit", []gruppe{{anzahl: 6, alt: "07A", neu: "08A"}, {anzahl: 6, alt: "07A", neu: "07A"}}, alle, false},
		{"mitten im Jahr, Wechsel in die Parallelklasse", []gruppe{{anzahl: 12, alt: "07A", neu: "07B"}}, alle, false},
		{"Datei des alten Schuljahrs", []gruppe{{anzahl: 12, alt: "08A", neu: "07A"}}, alle, false},
		{"Klassen aus Altsoftware, von keinem Abgleich bestätigt", []gruppe{{anzahl: 12, alt: "07A", neu: "08A", unbestaetigt: true}}, alle, false},
		{"Klassen aus Altsoftware, seit den Ferien unverändert", []gruppe{{anzahl: 12, alt: "07A", neu: "08A", unbestaetigt: true, vomVorjahr: true}}, alle, true},
		{"Ehemalige zählen nicht", []gruppe{{anzahl: 12, alt: "07A", neu: "08A", abgaenger: true}}, alle, false},
		{"Klassen ohne Jahrgang zählen nicht", []gruppe{{anzahl: 12, alt: "IKL1", neu: "IKL2"}}, alle, false},
		{"von der 10 in die Einführungsphase und weiter in die 12", []gruppe{{anzahl: 6, alt: "10G1", neu: "ET1"}, {anzahl: 6, alt: "ET1", neu: "12T1"}}, alle, true},
		{"nach der Versetzung im Programm: die Schule steht, die Einführungsphase fehlt noch",
			[]gruppe{{anzahl: 60, alt: "08A", neu: "08A"}, {anzahl: 12, alt: "ET1", neu: "12T1"}}, alle, false},
		{"dieselbe Datei, nur die Einführungsphase betrachtet",
			[]gruppe{{anzahl: 60, alt: "08A", neu: "08A"}, {anzahl: 12, alt: "ET1", neu: "12T1"}}, repository.IstEinfuehrungsphase, true},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			var bestand []bestandsSchueler
			datei := Datei{Modus: ModusName}
			z := Zuordnung{zielID: map[int]string{}}
			for _, g := range f.gruppen {
				for range g.anzahl {
					id := fmt.Sprintf("s%d", len(bestand))
					bestand = append(bestand, bestandsSchueler{ID: id, Klasse: g.alt, LUSDBestaetigt: !g.unbestaetigt, KlasseVomVorjahr: g.vomVorjahr, IstAbgaenger: g.abgaenger})
					z.zielID[len(datei.Zeilen)] = id
					datei.Zeilen = append(datei.Zeilen, Zeile{Klasse: g.neu})
				}
			}
			if ist := istAufgerueckt(datei, bestand, z, f.gehoertDazu); ist != f.soll {
				t.Errorf("istAufgerueckt(…) = %v, erwartet %v", ist, f.soll)
			}
		})
	}
}

// Kommt die LUSD-ID zum ersten Mal mit der Datei des neuen Schuljahrs, heftet der Lauf sie allen
// an (adoptionen), statt sie über zielID zu finden. Auch dann ist es der Wechsel.
func TestIstAufgerueckt_LiestDieKlasseAuchAusDenAdoptionen(t *testing.T) {
	var bestand []bestandsSchueler
	var z Zuordnung
	for i := range mindestbestand {
		id := fmt.Sprintf("s%d", i)
		bestand = append(bestand, bestandsSchueler{ID: id, Klasse: "07A", LUSDBestaetigt: true})
		z.adoptionen = append(z.adoptionen, VorschauAdoption{SchuelerID: id, NeueKlasse: "08A"})
	}
	if !istAufgerueckt(Datei{Modus: ModusID}, bestand, z, func(string) bool { return true }) {
		t.Error("istAufgerueckt(…) = false, erwartet true")
	}
}
