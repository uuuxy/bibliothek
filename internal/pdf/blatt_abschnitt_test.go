package pdf

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// Eine Überschrift am Fuß einer Seite, deren Tabelle erst auf der nächsten beginnt, gehört scheinbar zu
// nichts. In den Büchern trägt die erste Zeile viele Barcodes, wie ein ausgesonderter Klassensatz.
func TestBlaetter_UeberschriftStehtBeiIhrerErstenZeile(t *testing.T) {
	const kopf, zeile = "Zweiter Abschnitt", "Erste Zeile"
	tag := time.Date(2027, time.March, 15, 9, 0, 0, 0, time.UTC)
	barcodes := strings.Repeat("B-1\n", 11) + "B-1"
	abgang := AbgangsAbschnitt{Titel: kopf, Zeilen: []AbgangsZeile{{Datum: tag, Titel: zeile, Barcodes: barcodes}}}
	bestellung := func(lieferant, titel string, positionen int) BestellberichtBestellung {
		return BestellberichtBestellung{LieferantName: lieferant, Bestelldatum: tag,
			Positionen: slices.Repeat([]BestellberichtPosition{{TitelName: titel}}, positionen)}
	}
	bericht := func(toepfe ...BestellberichtTopf) ([]byte, error) {
		return ErzeugeBestellbericht(Bestellbericht{Titel: "Bestellbericht", Von: tag, Bis: tag,
			Jahresansicht: false, MitPreisen: false, Toepfe: toepfe}, SchuleInfo{})
	}
	auskunft := func(davor int, ueberschrift func(*AuskunftBlatt, string)) ([]byte, error) {
		b := NewAuskunftBlatt(SchuleInfo{}, "Auskunft", "", "Momo", "")
		for range davor {
			b.ZeichneEintrag("davor")
		}
		ueberschrift(b, kopf)
		b.ZeichneEintrag(zeile, "Barcode", "Mahnstufe", "gesucht")
		return b.Bytes()
	}
	for _, blatt := range []struct {
		name   string
		drucke func(davor int) ([]byte, error)
	}{
		{"Abgangsbuch", func(davor int) ([]byte, error) {
			erster := AbgangsAbschnitt{Titel: "Erster Abschnitt", Zeilen: slices.Repeat([]AbgangsZeile{{Datum: tag, Titel: "davor"}}, davor)}
			return ErzeugeAbgangsbuch(Abgangsbuch{Abschnitte: []AbgangsAbschnitt{erster, abgang}}, SchuleInfo{})
		}},
		{"Zugangsbuch", func(davor int) ([]byte, error) {
			erster := ZugangsAbschnitt{Titel: "Erster Abschnitt", Zeilen: slices.Repeat([]ZugangsZeile{{Datum: tag, Titel: "davor"}}, davor)}
			zweiter := ZugangsAbschnitt{Titel: kopf, Zeilen: []ZugangsZeile{{Datum: tag, Titel: zeile, Barcodes: barcodes}}}
			return ErzeugeZugangsbuch(Zugangsbuch{Abschnitte: []ZugangsAbschnitt{erster, zweiter}}, SchuleInfo{})
		}},
		{"Schulbuch-Bestand", func(davor int) ([]byte, error) {
			fach := SchulbuchFach{Titel: "Deutsch", Zeilen: slices.Repeat([]Schulbuch{{Titel: "davor"}}, davor)}
			return ErzeugeSchulbuchbestand(Schulbuchbestand{Tag: tag, Faecher: []SchulbuchFach{fach}, Aussonderungen: abgang}, SchuleInfo{})
		}},
		{"Bestellbericht, Topf", func(davor int) ([]byte, error) {
			erster := BestellberichtTopf{Beschriftung: "Erster Abschnitt", Bestellungen: []BestellberichtBestellung{bestellung("A", "davor", davor)}}
			zweiter := BestellberichtTopf{Beschriftung: kopf, Bestellungen: []BestellberichtBestellung{bestellung("B", zeile, 1)}}
			return bericht(erster, zweiter)
		}},
		{"Bestellbericht, Bestellung", func(davor int) ([]byte, error) {
			return bericht(BestellberichtTopf{Bestellungen: []BestellberichtBestellung{bestellung("A", "davor", davor), bestellung(kopf, zeile, 1)}})
		}},
		{"Datenauskunft, Abschnitt", func(davor int) ([]byte, error) { return auskunft(davor, (*AuskunftBlatt).ZeichneAbschnitt) }},
		{"Datenauskunft, Unterabschnitt", func(davor int) ([]byte, error) { return auskunft(davor, (*AuskunftBlatt).ZeichneUnterabschnitt) }},
	} {
		t.Run(blatt.name, func(t *testing.T) {
			obenAufDerSeite := 0
			for davor := range 42 {
				for _, seite := range leseBlatt(t, mussDrucken(t)(blatt.drucke(davor))) {
					erste, da := seite.finde(zeile)
					if !da {
						continue
					}
					ueberschrift, da := seite.finde(kopf)
					if !da || ueberschrift.y > erste.y {
						t.Errorf("nach %d Zeilen steht %q nicht über der ersten Zeile", davor, kopf)
					} else if ueberschrift.y < 30 {
						obenAufDerSeite++
					}
				}
			}
			if obenAufDerSeite == 0 {
				t.Error("die Überschrift stand nie am Fuß einer Seite: Die Probe prüft nichts")
			}
		})
	}
}

// Über hundert einzelne Nummern eines Titels, etwa ein ausgesonderter Jahrgangssatz, füllen eine Seite fast
// ganz: Ohne Überschrift passt ihre Zeile darauf, mit ihr nicht mehr. Dann beginnt sie unter der Überschrift
// und geht auf der nächsten Seite weiter.
func TestZugangsbuch_UeberschriftStehtBeiEinerSeitenhohenZeile(t *testing.T) {
	const kopf, zeile = "Zweiter Abschnitt", "Erste Zeile"
	tag := time.Date(2027, time.March, 15, 9, 0, 0, 0, time.UTC)
	geteilt := 0
	for linien := 50; linien <= 64; linien++ {
		barcodes := strings.Repeat("B-1\n", linien-1) + "B-1"
		erster := ZugangsAbschnitt{Titel: "Erster Abschnitt", Zeilen: slices.Repeat([]ZugangsZeile{{Datum: tag, Titel: "davor"}}, 10)}
		zweiter := ZugangsAbschnitt{Titel: kopf, Zeilen: []ZugangsZeile{{Datum: tag, Titel: zeile, Barcodes: barcodes}}}
		seiten := leseBlatt(t, mussDrucken(t)(ErzeugeZugangsbuch(Zugangsbuch{Abschnitte: []ZugangsAbschnitt{erster, zweiter}}, SchuleInfo{})))
		mitZeile := 0
		for _, seite := range seiten {
			_, daKopf := seite.finde(kopf)
			_, daZeile := seite.finde(zeile)
			if daKopf && !daZeile {
				t.Errorf("%d Linien: Die Überschrift steht ohne ihre Zeile auf einer Seite", linien)
			}
			if daZeile {
				mitZeile++
			}
		}
		if mitZeile > 1 {
			geteilt++
		}
	}
	if geteilt == 0 || geteilt == 15 {
		t.Errorf("%d von 15 Zeilen sind geteilt: Die Probe trifft die Grenze nicht", geteilt)
	}
}
