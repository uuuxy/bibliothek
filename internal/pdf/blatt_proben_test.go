package pdf

import (
	"fmt"
	"testing"
	"time"
)

// blattProbe ist ein gedrucktes Dokument für die Prüfungen, die für jedes Blatt gelten.
type blattProbe struct {
	name string
	// art sagt, mit welchen Blättern es die Überschrift teilt; ein Brief und ein Zettel tragen eine
	// Seitenzahl erst ab zwei Seiten.
	art string
	// jePerson heißt: Das Dokument trägt je Person ein eigenes Blatt; dessen Folgeseiten nennen sie.
	jePerson bool
	roh      []byte
	seiten   []gesetzteSeite
}

// blattErzeuger druckt je Erzeuger des Pakets seine Blätter, kurz mit einer Zeile und lang mit
// anzahl Zeilen, langen Titeln und mehreren Personen.
var blattErzeuger = map[string]func(t *testing.T, anzahl int) []blattProbe{
	"ErzeugeAbgangsbuch":        probeAbgangsbuch,
	"ErzeugeBescheid":           probeBescheid,
	"ErzeugeBestellanschreiben": probeBestellanschreiben,
	"ErzeugeBestellbericht":     probeBestellbericht,
	"ErzeugeBestellliste":       probeBestellliste,
	"ErzeugeKontoauszug":        probeKontoauszug,
	"ErzeugeKontoauszuege":      probeKontoauszuege,
	"ErzeugeLMFPlan":            probeLMFPlan,
	"ErzeugeListe":              probeListe,
	"ErzeugeMahnbriefe":         probeMahnbriefe,
	"ErzeugeMahnliste":          probeMahnliste,
	"ErzeugeRechnung":           probeRechnung,
	"ErzeugeSchulbuchbestand":   probeSchulbuchbestand,
	"ErzeugeSchulbuecher":       probeSchulbuecher,
	"ErzeugeZettel":             probeZettel,
	"ErzeugeZugangsbuch":        probeZugangsbuch,
	"NewAuskunftBlatt":          probeAuskunft,
}

// blattProben druckt jeden Erzeuger kurz und lang und liest, was auf dem Papier steht.
func blattProben(t *testing.T) []blattProbe {
	t.Helper()
	mahnlisteUmgebung(t)
	var proben []blattProbe
	for name, drucke := range blattErzeuger {
		for _, anzahl := range []int{1, 45} {
			for _, probe := range drucke(t, anzahl) {
				probe.name = fmt.Sprintf("%s %s, %d Zeilen", name, probe.name, anzahl)
				probe.seiten = leseBlatt(t, probe.roh)
				proben = append(proben, probe)
			}
		}
	}
	return proben
}

func mussDrucken(t *testing.T) func(roh []byte, err error) []byte {
	t.Helper()
	return func(roh []byte, err error) []byte {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return roh
	}
}

var probeTag = time.Date(2026, time.September, 3, 10, 0, 0, 0, time.UTC)

// probeTitel wechselt zwischen einem kurzen Titel, einem, der umläuft, und einem Wort, das breiter
// ist als seine Spalte.
func probeTitel(i int) string {
	return []string{"Atlas", umlautText, "Donaudampfschifffahrtsgesellschaftskapitänsmützenabzeichen und andere Wörter"}[i%3]
}

func probeBarcode(i int) string { return fmt.Sprintf("40123456%05d", i) }

func probeAbgangsbuch(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	a := AbgangsAbschnitt{Titel: "Lernmittelfreiheit · Land", Exemplare: anzahl, Zeilen: nil}
	for i := range anzahl {
		a.Zeilen = append(a.Zeilen, AbgangsZeile{Datum: probeTag, Titel: probeTitel(i), Signatur: "Ma 9 Wege", GrundText: "Aussortiert",
			Anzahl: 3, Barcodes: probeBarcode(i) + "\u00a0–\u00a0" + probeBarcode(i+2)})
	}
	buch := Abgangsbuch{Von: probeTag, Bis: probeTag, Abschnitte: []AbgangsAbschnitt{a, a}, Gesamt: 2 * anzahl,
		OhneZeitpunkt: 2, AusKatalogGeloescht: 3}
	return []blattProbe{{roh: mussDrucken(t)(ErzeugeAbgangsbuch(buch, testSchule()))}}
}

func probeZugangsbuch(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	a := ZugangsAbschnitt{Titel: "Lernmittelfreiheit · Land", Exemplare: anzahl, Zeilen: nil}
	for i := range anzahl {
		a.Zeilen = append(a.Zeilen, ZugangsZeile{Datum: probeTag, Titel: probeTitel(i), Anzahl: 3,
			Barcodes: probeBarcode(i) + "\u00a0–\u00a0" + probeBarcode(i+2), Lieferant: "Buchhandlung am Markt"})
	}
	buch := Zugangsbuch{Von: probeTag, Bis: probeTag, Abschnitte: []ZugangsAbschnitt{a, a}, Gesamt: 2 * anzahl, OhneZuordnung: true}
	return []blattProbe{{roh: mussDrucken(t)(ErzeugeZugangsbuch(buch, testSchule()))}}
}

func probeBescheid(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	b := testBescheid()
	b.Schule = testSchule()
	b.Bearbeiter = "Dr. Annegret Musterfrau-Lüdenscheidt"
	b.NichtZurueckgegeben, b.Beschaedigt = nil, nil
	for i := range anzahl {
		position := BescheidPosition{SchuelerName: "Ayşe Demir", Titel: probeTitel(i), ISBN: "978-3-12-733071-6", Betrag: 123456}
		b.NichtZurueckgegeben, b.Beschaedigt = append(b.NichtZurueckgegeben, position), append(b.Beschaedigt, position)
	}
	return []blattProbe{{art: "Brief", jePerson: true, roh: mussDrucken(t)(ErzeugeBescheid(b))}}
}

func probeBestellanschreiben(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	b := Bestellanschreiben{Lieferant: "Buchhandlung am Markt", Kundennummer: "KD-4711",
		Betreff: "Bestellung aus Mitteln des Landes (Lernmittelfreiheit), Nachlass 12 %", Vermerk: "Vermerk für die Rechnung: Land",
		Etiketten: BogenHinterLink, Positionen: nil}
	for i := range anzahl {
		b.Positionen = append(b.Positionen, BestellPosition{Titel: probeTitel(i), Autor: "Lergenmüller", ISBN: "978-3-12-733071-6", Menge: 120})
	}
	return []blattProbe{{art: "Brief", roh: mussDrucken(t)(ErzeugeBestellanschreiben(b, testSchule()))}}
}

func probeBestellbericht(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	nachlass := 12
	o := BestellberichtBestellung{LieferantName: "Buchhandlung am Markt", Kundennummer: "KD-4711", Bestelldatum: probeTag,
		Gesamtbetrag: 1234567, AnzahlExemplare: 30 * anzahl, Nachlass: &nachlass, Positionen: nil}
	for i := range anzahl {
		o.Positionen = append(o.Positionen, BestellberichtPosition{TitelName: probeTitel(i), ISBN: "9783127330716", Menge: 120, Einzelpreis: 12345})
	}
	var proben []blattProbe
	for _, jahr := range []bool{true, false} {
		for _, preise := range []bool{true, false} {
			proben = append(proben, blattProbe{name: fmt.Sprintf("Jahresansicht %v, Preise %v", jahr, preise),
				roh: mussDrucken(t)(ErzeugeBestellbericht(Bestellbericht{Titel: "Ausgaben 2026", Von: probeTag, Bis: probeTag,
					Jahresansicht: jahr, MitPreisen: preise, Toepfe: []BestellberichtTopf{
						{Beschriftung: "Lernmittelfreiheit · Land", Bestellungen: []BestellberichtBestellung{o, o}},
						{Beschriftung: "Schülerbücherei · Schulträger", Bestellungen: []BestellberichtBestellung{o}},
					}}, testSchule()))})
		}
	}
	return proben
}

func probeBestellliste(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	var zeilen []BestelllistenZeile
	for i := range anzahl {
		zeilen = append(zeilen, BestelllistenZeile{Titel: probeTitel(i), Autor: "Lergenmüller", ISBN: "9783127330716", Bedarf: 1200, Bestand: 1096, Menge: 104})
	}
	return []blattProbe{{roh: mussDrucken(t)(ErzeugeBestellliste(zeilen, testSchule()))}}
}

func probeKonten(anzahl int) []KontoauszugEintrag {
	e := KontoauszugEintrag{Schueler: KontoauszugSchueler{Vorname: "Ayşe", Nachname: "Demir", Klasse: "10B"}, Buecher: nil}
	gesucht := probeTag
	for i := range anzahl {
		buch := KontoauszugBuch{Titel: probeTitel(i), Barcode: probeBarcode(i), Ausleihdatum: probeTag, Rueckgabedatum: probeTag}
		if i%3 == 1 {
			buch.GesuchtSeit = &gesucht
		}
		e.Buecher = append(e.Buecher, buch)
	}
	ohneKlasse := e
	ohneKlasse.Schueler.Klasse = ""
	return []KontoauszugEintrag{e, ohneKlasse, {Schueler: e.Schueler, Buecher: nil}}
}

func probeKontoauszug(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	konto := probeKonten(anzahl)[0]
	return []blattProbe{{jePerson: true, roh: mussDrucken(t)(ErzeugeKontoauszug(konto.Schueler, konto.Buecher, testSchule()))}}
}

func probeKontoauszuege(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	return []blattProbe{{jePerson: true, roh: mussDrucken(t)(ErzeugeKontoauszuege(probeKonten(anzahl), testSchule(), true))}}
}

func probeLMFPlan(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	return []blattProbe{{roh: mussDrucken(t)(ErzeugeLMFPlan(lmfTestPlan(anzahl, "Nur Rückgabe"), testSchule()))}}
}

func probeMahnbriefe(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	e := MahnbriefEmpfaenger{Vorname: "Ayşe", Nachname: "Demir", Strasse: "Musterweg", Hausnummer: "12", PLZ: "12347", Ort: "Musterstadt", Buecher: nil}
	for i := range anzahl {
		e.Buecher = append(e.Buecher, MahnbriefBuch{Titel: probeTitel(i), Barcode: probeBarcode(i), AusgeliehenAm: probeTag, Frist: probeTag, TageUeberfaellig: 123})
	}
	vorlage := MahnbriefVorlage{Betreff: "Erinnerung an die Rückgabe",
		Text: "Liebe Eltern von {{.Vorname}} {{.Nachname}},\n\nes fehlen noch:\n\n{{.BuchListe}}\n\nVielen Dank\nIhre Schulbibliothek"}
	langerName := e
	langerName.Vorname, langerName.Nachname = "Maximilian-Alexander", "Freiherr von Schneider-Lüdenscheidt zu Musterstadt"
	langerName.Strasse = "Bürgermeister-Annemarie-Musterfrau-Gedächtnisallee"
	return []blattProbe{{art: "Brief", jePerson: true, roh: mussDrucken(t)(ErzeugeMahnbriefe([]MahnbriefEmpfaenger{e, langerName}, vorlage, testSchule()))}}
}

func probeMahnliste(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	s := MahnlisteSchueler{Name: "Ayşe Demir", Klasse: "10B", Medien: nil}
	cover := schreibeCoverDatei(t, "probe.webp")
	for i := range anzahl {
		s.Medien = append(s.Medien, MahnlisteMedium{Titel: probeTitel(i), Autor: "Lergenmüller", Barcode: probeBarcode(i),
			CoverURL: cover, FaelligAm: "03.09.2026", TageUeberfaellig: 123})
	}
	return []blattProbe{{jePerson: true, roh: mussDrucken(t)(ErzeugeMahnliste([]MahnlisteSchueler{s, s}, testSchule()))}}
}

func probeRechnung(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	s := Schueler{Vorname: "Ayşe", Nachname: "Demir", Strasse: "Musterweg", Hausnummer: "12", PLZ: "12347", Ort: "Musterstadt", Volljaehrig: false}
	var positionen []RechnungsPosition
	for i := range anzahl {
		positionen = append(positionen, RechnungsPosition{Titel: probeTitel(i), Barcode: probeBarcode(i), Ausleihdatum: probeTag,
			Ersatzpreis: 123456, Land: i%2 == 0, Verloren: true})
	}
	return []blattProbe{{art: "Brief", jePerson: true, roh: mussDrucken(t)(ErzeugeRechnung(s, positionen, testSchule(), testZahlung()))}}
}

func probeSchulbuecher(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	var proben []blattProbe
	for _, gezaehlt := range []string{"", "21.12.2026"} {
		var buecher []Schulbuch
		for i := range anzahl {
			buecher = append(buecher, Schulbuch{Titel: probeTitel(i), Autor: "Lergenmüller, Anton", Fach: "Mathematik",
				CoverURL: schreibeCoverDatei(t, "schulbuch.webp"), ISBN: "9783127330716", JahrgangVon: 10, JahrgangBis: 13,
				Zweig: "Hauptschule", Gezaehlt: gezaehlt, Gesamt: 1200, Verliehen: 1096, Verfuegbar: 104, ImZulauf: 30, Auflagen: nil})
		}
		proben = append(proben, blattProbe{name: "gezählt " + gezaehlt,
			roh: mussDrucken(t)(ErzeugeSchulbuecher(buecher, "Mathematik", "Jahrgang 10", testSchule()))})
	}
	return proben
}

func probeSchulbuchbestand(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	b := Schulbuchbestand{Tag: probeTag, AnzahlTitel: anzahl, Exemplare: 1234567, Verliehen: 1234567, Verfuegbar: 1234567, Uebrige: 1234}
	for i := range anzahl {
		if i%4 == 0 {
			b.Faecher = append(b.Faecher, SchulbuchFach{Titel: umlautText + " " + umlautText, Exemplare: 1234567})
		}
		fach := &b.Faecher[len(b.Faecher)-1]
		fach.Zeilen = append(fach.Zeilen, Schulbuch{Titel: probeTitel(i), ISBN: "9783127330716", JahrgangVon: 10, JahrgangBis: 13,
			Gesamt: 1200, Verliehen: 1096, Verfuegbar: 104, Auflagen: []SchulbuchAuflage{{Auflage: "12. Auflage", Erscheinungsjahr: 2024, Gesamt: 1100},
				{Auflage: "11. Auflage", Erscheinungsjahr: 2018, Gesamt: 100}}})
		b.Aussonderungen.Zeilen = append(b.Aussonderungen.Zeilen, AbgangsZeile{Datum: probeTag, Titel: probeTitel(i), Signatur: "Ma 9 Wege",
			GrundText: "Aussortiert", Anzahl: 3, Barcodes: probeBarcode(i)})
	}
	b.Aussonderungen.Titel = "Aussonderungen seit dem 16.03.2026"
	ohne := b
	ohne.Aussonderungen.Zeilen = nil
	return []blattProbe{{roh: mussDrucken(t)(ErzeugeSchulbuchbestand(b, testSchule()))},
		{name: "ohne Aussonderung", roh: mussDrucken(t)(ErzeugeSchulbuchbestand(ohne, testSchule()))}}
}

func probeListe(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	l := Liste{Titel: "Meldungen der Lehrkräfte und gesuchte Bücher aus allen Klassen der Schule", Nebenzeile: umlautText + " · " + umlautText,
		Spalten: []ListenSpalte{{Kopf: "Titel", Art: ListenText}, {Kopf: "ISBN", Art: ListenEinzeilig}, {Kopf: "Frist", Art: ListenFrist},
			{Kopf: "Meldung", Art: ListenText}, {Kopf: "Exemplare", Art: ListenZahl}, {Kopf: "Erledigt", Art: ListenKaestchen}}, Zeilen: nil}
	for i := range anzahl {
		if i%4 == 0 {
			l.Zeilen = append(l.Zeilen, ListenZeile{Gruppe: umlautText + " " + umlautText})
		}
		l.Zeilen = append(l.Zeilen, ListenZeile{Ueberfaellig: i%2 == 0,
			Zellen: []string{probeTitel(i), "9783127330716", "03.09.2026", probeTitel(i + 1), "1.234"}})
	}
	l.Zeilen = append(l.Zeilen, ListenZeile{Zellen: []string{umlautText, "", "", "", "1.234.567"}, Summe: true})
	l.Kennzahlen = []Kennzahl{{Beschriftung: "Exemplare im Bestand", Wert: "1.234.567"}, {Beschriftung: "Ausgaben", Wert: "1.234.567,89 €"},
		{Beschriftung: "Ausleihen", Wert: "1.234.567", Haupt: true}}
	leer := l
	leer.Zeilen = nil
	return []blattProbe{{roh: mussDrucken(t)(ErzeugeListe(l, testSchule()))},
		{name: "ohne Zeilen", roh: mussDrucken(t)(ErzeugeListe(leer, testSchule()))}}
}

func probeZettel(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	z := Zettel{Fuer: "Klasse 10BG1", Titel: umlautText, Zeilen: []string{"30 Exemplare", ""}}
	for range anzahl {
		z.Zeilen = append(z.Zeilen, umlautText+" "+umlautText)
	}
	ohneBuch := Zettel{Fuer: "Donaudampfschifffahrtsgesellschaft Müller-Lüdenscheidt", Titel: "", Zeilen: nil}
	return []blattProbe{{art: "Zettel", jePerson: true, roh: mussDrucken(t)(ErzeugeZettel([]Zettel{z, ohneBuch, z}, testSchule()))}}
}

func probeAuskunft(t *testing.T, anzahl int) []blattProbe {
	t.Helper()
	b := NewAuskunftBlatt(testSchule(), "Auskunft nach Art. 15 DSGVO", "Stand: 03.09.2026, 10:00 Uhr", "Ayşe Demir", "10B")
	b.ZeichneHinweis("Dieses Blatt nennt alle gespeicherten Angaben.")
	for i := range anzahl {
		b.ZeichneAbschnitt(fmt.Sprintf("%d. Abschnitt mit einer Überschrift, die in einer Zeile keinen Platz findet und deshalb endet", i+1))
		b.ZeichneUnterabschnitt("Aus der Schülerakte")
		b.ZeichneAngabe("Zeitpunkt der letzten Änderung an den Stammdaten durch die Verwaltung", umlautText)
		b.ZeichneEintrag(probeTitel(i), "Barcode "+probeBarcode(i)+" · ausgeliehen am 03.09.2026, 10:15 Uhr", umlautText+" "+umlautText)
	}
	return []blattProbe{{jePerson: true, roh: mussDrucken(t)(b.Bytes())}}
}
