package lusd

import (
	"fmt"
	"testing"
	"time"
)

// Die Regeln von „Vielleicht doppelt“ ohne Datenbank: welche Paare die Erkennung bildet, welche
// sie übergeht und in welcher Reihenfolge sie sie nennt.

func doppeltGeb(j int, m time.Month, t int) *time.Time {
	d := time.Date(j, m, t, 0, 0, 0, 0, time.UTC)
	return &d
}

// doppeltSchueler ist ein Datensatz im Bestand; Abgänger heißt: vom Import nicht mehr gefunden.
func doppeltSchueler(id, vorname, nachname, klasse string, geb *time.Time) bestandsSchueler {
	return bestandsSchueler{ID: id, Vorname: vorname, Nachname: nachname, Klasse: klasse, Geburtsdatum: geb}
}

func doppeltIDs(paare []doppeltKandidat) []string {
	out := make([]string, len(paare))
	for i, p := range paare {
		out[i] = p.x.ID + "|" + p.y.ID
	}
	return out
}

func TestFindeDoppelte_NamensaenderungUndHandanlage(t *testing.T) {
	alt := doppeltSchueler("a1", "Lena", "Schmidt", "07B", doppeltGeb(2013, 3, 14))
	alt.IstAbgaenger, alt.LUSDBestaetigt = true, true
	neu := doppeltSchueler("a2", "Lena", "Schmitt", "07B", doppeltGeb(2013, 3, 14))
	neu.LUSDBestaetigt = true
	// Von Hand an der Theke angelegt, nie von der LUSD bestätigt; dasselbe Kind wie „Jonas Becker“.
	hand := doppeltSchueler("b2", "Jonas", "Becker", "09A", nil)
	importiert := doppeltSchueler("b1", "Jonas", "Becker", "09A", doppeltGeb(2011, 11, 2))
	importiert.LUSDBestaetigt = true
	fremd := doppeltSchueler("c1", "Mia", "Krüger", "05A", doppeltGeb(2015, 1, 1))
	// Gleicher Nachname und gleiches Geburtsdatum: Das Paar steht in zwei Vergleichsgruppen und
	// trotzdem nur einmal in der Liste, bei gleicher Stärke nach dem Nachnamen geordnet.
	lang := doppeltSchueler("d1", "Lea Marie", "Koch", "06A", doppeltGeb(2014, 5, 5))
	lang.LUSDBestaetigt = true
	kurz := doppeltSchueler("d2", "Lea", "Koch", "06A", doppeltGeb(2014, 5, 5))

	got := doppeltIDs(findeDoppelte([]bestandsSchueler{alt, neu, hand, importiert, fremd, lang, kurz}, map[string]bool{}))
	if fmt.Sprint(got) != "[d1|d2 a1|a2 b1|b2]" {
		t.Errorf("Paare = %v, erwartet [d1|d2 a1|a2 b1|b2]", got)
	}
}

func TestFindeDoppelte_UebergehtWasZweiMenschenSind(t *testing.T) {
	// Zwillinge: beide aktiv und beide von der LUSD bestätigt.
	z1 := doppeltSchueler("z1", "Ida", "Berg", "08A", doppeltGeb(2012, 6, 1))
	z2 := doppeltSchueler("z2", "Ole", "Berg", "08A", doppeltGeb(2012, 6, 1))
	z1.LUSDBestaetigt, z2.LUSDBestaetigt = true, true
	// Zwei Abgänger: Beide sind gegangen, die Anonymisierung tilgt beide.
	g1 := doppeltSchueler("g1", "Tom", "Graf", "10A", doppeltGeb(2010, 2, 3))
	g2 := doppeltSchueler("g2", "Tom", "Graf", "10B", doppeltGeb(2010, 2, 3))
	g1.IstAbgaenger, g2.IstAbgaenger = true, true
	// Zwei verschiedene LUSD-IDs: Die LUSD führt zwei Menschen.
	l1 := doppeltSchueler("l1", "Eva", "Lang", "06A", doppeltGeb(2014, 4, 5))
	l2 := doppeltSchueler("l2", "Eva", "Lang", "06A", doppeltGeb(2014, 4, 5))
	l1.LUSDID, l2.LUSDID, l1.IstAbgaenger = "111", "222", true
	// Ein Anonymisierter trägt keine Person mehr.
	n1 := doppeltSchueler("n1", "Max", "Ort", "07A", doppeltGeb(2013, 7, 8))
	n2 := doppeltSchueler("n2", "Max", "Ort", "07A", doppeltGeb(2013, 7, 8))
	n2.Anonymisiert = true
	// Schon mit „Nicht doppelt“ beantwortet.
	v1 := doppeltSchueler("v1", "Pia", "Roth", "05B", doppeltGeb(2015, 9, 10))
	v2 := doppeltSchueler("v2", "Pia", "Roth", "05B", doppeltGeb(2015, 9, 10))
	// Geburtstagskinder: gleicher Tag, gleiche Klasse, andere Namen, einer nie bestätigt.
	k1 := doppeltSchueler("k1", "Ben", "Ahrens", "07C", doppeltGeb(2013, 11, 12))
	k2 := doppeltSchueler("k2", "Lia", "Yildiz", "07C", doppeltGeb(2013, 11, 12))
	k1.LUSDBestaetigt = true
	// Derselbe Nachname wie k1, sonst nichts.
	h1 := doppeltSchueler("h1", "Eva", "Ahrens", "10A", doppeltGeb(2010, 5, 6))

	bestand := []bestandsSchueler{z1, z2, g1, g2, l1, l2, n1, n2, v1, v2, k1, k2, h1}
	if got := doppeltIDs(findeDoppelte(bestand, map[string]bool{"v1|v2": true})); len(got) != 0 {
		t.Errorf("Paare = %v, erwartet keins", got)
	}
}

func TestFindeDoppelte_SicherZuerstUndBegrenzt(t *testing.T) {
	var bestand []bestandsSchueler
	// Gleicher Schuleintritt und gleicher Name machen ein Paar „sicher“. Es steht vor allen
	// anderen, obwohl es weniger Signale hat (andere Klasse, kein Geburtsdatum) und sein Name im
	// Alphabet hinten steht.
	eintritt := doppeltGeb(2019, 8, 1)
	s1 := doppeltSchueler("s1", "Zoe", "Zander", "07A", doppeltGeb(2013, 2, 2))
	s2 := doppeltSchueler("s2", "Zoe", "Zander", "10C", nil)
	s1.EintrittAm, s2.EintrittAm = eintritt, eintritt
	bestand = append(bestand, s1, s2)
	for i := range grenzeDoppelte + 5 {
		geb := doppeltGeb(2010, 1, 1).AddDate(0, 0, i)
		bestand = append(bestand,
			doppeltSchueler(fmt.Sprintf("p%03da", i), "Kim", fmt.Sprintf("Name%03d", i), "08A", &geb),
			doppeltSchueler(fmt.Sprintf("p%03db", i), "Kim", fmt.Sprintf("Name%03dx", i), "08A", &geb))
	}
	got := doppeltIDs(findeDoppelte(bestand, map[string]bool{}))
	if len(got) != grenzeDoppelte {
		t.Fatalf("%d Paare, erwartet die Grenze %d", len(got), grenzeDoppelte)
	}
	if got[0] != "s1|s2" || got[1] != "p000a|p000b" {
		t.Errorf("Anfang = %v, erwartet s1|s2, dann p000a|p000b", got[:2])
	}
}
