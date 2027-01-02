package pdf

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"bibliothek/internal/pdftest"
	"bibliothek/internal/pkg/pdfzeichen"
)

func druckeListe(t *testing.T, l Liste) (roh []byte, seiten []gesetzteSeite) {
	t.Helper()
	roh = mussDrucken(t)(ErzeugeListe(l, testSchule()))
	return roh, leseBlatt(t, roh)
}

// mussStehen sucht einen Text auf der Seite.
func (s gesetzteSeite) mussStehen(t *testing.T, anfang string) gesetzterText {
	t.Helper()
	g, da := s.finde(anfang)
	if !da {
		t.Fatalf("%q steht nicht auf der Seite", anfang)
	}
	return g
}

func TestListe_SetztJedeSpalteNachIhrerArt(t *testing.T) {
	l := Liste{Titel: "Probe", Spalten: []ListenSpalte{{Kopf: "Titel"}, {Kopf: "Anzahl", Art: ListenZahl},
		{Kopf: "Rückgabe", Art: ListenFrist}, {Kopf: "Gefunden", Art: ListenKaestchen}},
		Zeilen: []ListenZeile{{Zellen: []string{"Andorra", "1.204", "30.01.2027"}}, {Zellen: []string{"Momo", "5", "05.02.2027"}}}}
	rot := func(s gesetzteSeite) bool {
		r, g, b := farbeFehler.rgb()
		return s.farben[farbzahl(r)+" "+farbzahl(g)+" "+farbzahl(b)]
	}

	roh, seiten := druckeListe(t, l)
	seite := seiten[0]
	kopf := seite.mussStehen(t, "Anzahl").rechts()
	if a, b := seite.mussStehen(t, "1.204").rechts(), seite.mussStehen(t, "5").rechts(); !fast(a, kopf) || !fast(b, kopf) {
		t.Errorf("die Zahlen enden bei %.1f und %.1f mm, ihr Kopf bei %.1f", a, b, kopf)
	}
	if n := bytes.Count(pdftest.Inhalt(t, roh), []byte(" re S")); n != len(l.Zeilen) {
		t.Errorf("%d Kästchen auf dem Blatt, erwartet je Zeile eins", n)
	}
	if rot(seite) || seite.mussStehen(t, "05.02.2027").schnitt != "" {
		t.Error("eine laufende Frist steht rot oder fett da")
	}

	l.Zeilen[1].Ueberfaellig = true
	_, seiten = druckeListe(t, l)
	seite = seiten[0]
	if !rot(seite) || seite.mussStehen(t, "05.02.2027").schnitt != "B" {
		t.Error("die überfällige Frist steht nicht fett und rot da")
	}
	for _, text := range []string{"30.01.2027", "Momo", "5"} {
		if seite.mussStehen(t, text).schnitt != "" {
			t.Errorf("%q ist fett; hervorgehoben ist nur die überfällige Frist", text)
		}
	}
}

// Eine Zwischenüberschrift am Fuß einer Seite gehörte sonst scheinbar zu nichts.
func TestListe_GruppeStehtBeiIhrerErstenZeile(t *testing.T) {
	for _, erste := range []string{"Tintenherz", "Tintenherz\n1. Auflage\n2. Auflage\n3. Auflage"} {
		umgebrochen := 0
		for davor := range 45 {
			l := Liste{Titel: "Probe", Spalten: []ListenSpalte{{Kopf: "Titel"}}}
			for i := range davor {
				l.Zeilen = append(l.Zeilen, ListenZeile{Zellen: []string{fmt.Sprintf("davor %d", i)}})
			}
			l.Zeilen = append(l.Zeilen, ListenZeile{Gruppe: "Regal Physik"}, ListenZeile{Zellen: []string{erste}})
			_, seiten := druckeListe(t, l)
			letzte := seiten[len(seiten)-1]
			gruppe, da := letzte.finde("Regal Physik")
			if !da || gruppe.y > letzte.mussStehen(t, "Tintenherz").y {
				t.Errorf("nach %d Zeilen steht die Gruppe nicht über ihrer ersten Zeile %q", davor, erste)
			}
			if _, da := letzte.finde("davor "); !da && davor > 0 {
				umgebrochen++
			}
		}
		if umgebrochen == 0 {
			t.Errorf("mit %q stand die Gruppe nie am Fuß einer Seite: Die Probe prüft nichts", erste)
		}
	}
}

// Eine Zeile, die auf keine Seite passt, beginnt gleich unter ihrer Zwischenüberschrift.
func TestListe_GruppeVorEinerZeileUeberMehrereSeiten(t *testing.T) {
	_, seiten := druckeListe(t, Liste{Titel: "Probe", Spalten: []ListenSpalte{{Kopf: "Titel"}}, Zeilen: []ListenZeile{
		{Gruppe: "Regal Physik"}, {Zellen: []string{"Tintenherz" + strings.Repeat("\nAuflage", 90)}}}})
	seiten[0].mussStehen(t, "Regal Physik")
	seiten[0].mussStehen(t, "Tintenherz")
}

func TestListe_HebtSummeUndKennzahlHervor(t *testing.T) {
	_, seiten := druckeListe(t, Liste{Titel: "Probe", Spalten: []ListenSpalte{{}, {Kopf: "2026", Art: ListenZahl}},
		Kennzahlen: []Kennzahl{{Beschriftung: "Bestand", Wert: "1.234.567"}, {Beschriftung: "Ausgaben", Wert: "1.234.567,89 €"},
			{Beschriftung: "Ausleihen", Wert: "7.654.321", Haupt: true}},
		Zeilen: []ListenZeile{{Zellen: []string{"Bibliothek", "12"}}, {Zellen: []string{"Zusammen", "34"}, Summe: true}}})
	seite := seiten[0]
	for text, schnitt := range map[string]string{"Bibliothek": "", "12": "", "Zusammen": "B", "34": "B"} {
		if ist := seite.mussStehen(t, text).schnitt; ist != schnitt {
			t.Errorf("%q steht im Schnitt %q, erwartet %q", text, ist, schnitt)
		}
	}

	bestand, ausgaben, ausleihen := seite.mussStehen(t, "1.234.567"), seite.mussStehen(t, "1.234.567,89 €"), seite.mussStehen(t, "7.654.321")
	if ausleihen.groesse <= bestand.groesse || !fast(ausgaben.groesse, bestand.groesse) {
		t.Errorf("die Kacheln tragen %.1f, %.1f und %.1f Punkt; größer ist nur die hervorgehobene", bestand.groesse, ausgaben.groesse, ausleihen.groesse)
	}
	// Zwischen zwei Kacheln liegen 4 mm, der Text beginnt 2 mm hinter dem Rand der Kachel.
	for _, paar := range [][2]gesetzterText{{bestand, ausgaben}, {ausgaben, ausleihen}} {
		if paar[0].rechts() > paar[1].x-6 {
			t.Errorf("%q ragt mit %.1f mm aus seiner Kachel", paar[0].text, paar[0].rechts())
		}
	}
}

func TestListe_OhneZeilenSagtEs(t *testing.T) {
	_, seiten := druckeListe(t, Liste{Titel: "Probe", Spalten: []ListenSpalte{{Kopf: "Barcode"}},
		Zeilen: []ListenZeile{{Gruppe: "Regal Physik"}}})
	seiten[0].mussStehen(t, "Keine Einträge.")
	if _, da := seiten[0].finde("Barcode"); da {
		t.Error("über der leeren Liste stehen Spaltenköpfe")
	}
}

func TestZettel_JeStapelEinBlatt(t *testing.T) {
	roh := mussDrucken(t)(ErzeugeZettel([]Zettel{
		{Fuer: "Klasse 9b", Titel: "Der Vorleser", Zeilen: []string{"28 Exemplare", "", "ab 11.01.2027"}},
		{Fuer: "Klasse 10a", Titel: "Emil und die Detektive"},
	}, testSchule()))
	seiten := leseBlatt(t, roh)
	if len(seiten) != 2 {
		t.Fatalf("%d Seiten, erwartet je Zettel eine", len(seiten))
	}
	fuer, titel := seiten[0].mussStehen(t, "Klasse 9b"), seiten[0].mussStehen(t, "Der Vorleser")
	if fuer.groesse < 2*titel.groesse {
		t.Errorf("die Klasse steht in %.0f pt, der Titel in %.0f: Von Weitem liest man sie nicht", fuer.groesse, titel.groesse)
	}
	seiten[0].mussStehen(t, "ab 11.01.2027")
	seiten[1].mussStehen(t, "Klasse 10a")
}

// Der Punkt trennt zwei Angaben in einer Zeile; am Umbruch trennt sie die Zeile.
func TestBrichUm_TrennpunktEntfaelltAmUmbruch(t *testing.T) {
	p := newBlatt()
	p.SetFont(pdfzeichen.Schrift, "", tabellenSchrift)
	const text = "Klasse 7b · Suche: gr · 14 Kinder"
	for _, fall := range []struct{ breiteVon, want string }{
		{text, text},
		{"Klasse 7b · Suche: gr · 14", "Klasse 7b · Suche: gr · 14|Kinder"},
		{"Klasse 7b · Suche: gr ·", "Klasse 7b · Suche: gr|14 Kinder"},
		{"Klasse 7b · Suche: gr", "Klasse 7b · Suche: gr|14 Kinder"},
	} {
		linien := brichUm(p, pdfzeichen.Ersetze, text, p.GetStringWidth(fall.breiteVon)+0.1)
		if got := strings.Join(linien, "|"); got != fall.want {
			t.Errorf("in der Breite von %q: %q, erwartet %q", fall.breiteVon, got, fall.want)
		}
	}
}

// Lehrkräfte schreiben Notizen in ein mehrzeiliges Feld. Ein Umbruch darin stünde sonst als leeres
// Kästchen auf dem Blatt.
func TestListe_NotizMitZeilenumbruch(t *testing.T) {
	const kopf, laengste = "Notiz", "Bitte in den Raum B 104 bringen."
	_, seiten := druckeListe(t, Liste{Titel: "Probe", Spalten: []ListenSpalte{{Kopf: kopf}, {Kopf: "Von", Art: ListenEinzeilig}},
		Zeilen: []ListenZeile{{Zellen: []string{laengste + "\r\n\r\nDanke!\tGruß", "Frau\nBeispiel"}}}})
	seite := seiten[0]
	oben, unten := seite.mussStehen(t, laengste), seite.mussStehen(t, "Danke! Gruß")
	if !fast(oben.x, unten.x) || !fast(unten.y-oben.y, tabellenLinie) {
		t.Errorf("die zweite Linie der Notiz steht %.1f mm darunter und %.1f daneben, erwartet %.1f und 0", unten.y-oben.y, unten.x-oben.x, tabellenLinie)
	}
	if von := seite.mussStehen(t, "Frau"); von.text != "Frau Beispiel" {
		t.Errorf("in der einzeiligen Spalte steht %q, erwartet „Frau Beispiel“", von.text)
	}
	for _, g := range seite.texte {
		if strings.ContainsAny(g.text, "\r\n\t") {
			t.Errorf("%q druckt ein Steuerzeichen", g.text)
		}
	}
}

// Eine Notiz in kurzen Zeilen braucht nur die Breite der längsten; der Rest bleibt dem Titel.
func TestListe_NotizInKurzenZeilenLaesstDemTitelPlatz(t *testing.T) {
	const titel = "Deutschbuch 7: Sprach- und Lesebuch, Differenzierende Ausgabe Hessen, Schülerband mit Medien"
	_, seiten := druckeListe(t, Liste{Titel: "Probe", Spalten: []ListenSpalte{{Kopf: "Titel"}, {Kopf: "Notiz"}},
		Zeilen: []ListenZeile{{Zellen: []string{titel, strings.Repeat("Raum B 104\n", 12)}}}})
	if g := seiten[0].mussStehen(t, "Deutschbuch 7"); g.text != titel {
		t.Errorf("der Titel läuft um: %q", g.text)
	}
}
