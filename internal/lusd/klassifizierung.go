package lusd

import (
	"fmt"
	"regexp"
	"strings"

	"bibliothek/internal/pkg/ordnung"
)

// Zuordnung ist das Ergebnis der Klassifizierung — je CSV-Zeile das Ziel. Die
// Vorschau ist dieselbe Entscheidung, nur für Menschen erzählt.
type Zuordnung struct {
	zielID        map[int]string     // Zeilenindex → schueler.id: Bestand aktualisieren
	ueberspringen map[int]bool       // Zeilenindex → nicht anfassen (ohne ID, mehrdeutig)
	adoptionen    []VorschauAdoption // ID-Modus: LUSD-ID anheften; Name+Geb-Modus: Geburtsdatum nachtragen
	abgaengerIDs  []string
	// unveraendertIDs sind die Bestandsschüler, die der Lauf stehen lässt („nicht im Export",
	// „nicht abgleichbar"). Wie die Abgänger kommen sie als Seite eines Paars in Frage.
	unveraendertIDs []string
	// neuZeilen sind die Zeilenindizes, die als Neuzugang enden würden — die eine Seite der
	// Umbenennungs-Paarung (paarung.go). geburtsdatumSetzen markiert bestätigte
	// Paare: Nur dort schreibt der Bestands-Batch das Geburtsdatum aus dem Export (eine
	// Datumskorrektur der LUSD), sonst bliebe der Schlüssel beim nächsten Lauf falsch.
	neuZeilen          []int
	geburtsdatumSetzen map[int]bool
	// datumNachgetragen: Bestandsschüler ohne Geburtsdatum, die im Name+Geb-Modus über
	// den Namen zugeordnet wurden — sie gehören nicht mehr in „nicht abgleichbar".
	datumNachgetragen map[string]bool
	// klassenSprung sind Namenstreffer, deren Klassen mehr als einen Jahrgang auseinanderliegen
	// (meldeKlassenSprung): Die Zeile wird Neuzugang, das Paar steht zur Entscheidung.
	klassenSprung []paarKandidat
	// klassenleitungen sind die Lehrkräfte, die die Datei nennt, mit ihren Konten.
	klassenleitungen []genannteKlassenleitung
}

var fuehrendeNullen = regexp.MustCompile(`^0+(\d)`)

// KlassenSchluessel spiegelt die SQL-Funktion klassen_normkey (klein,
// ohne Leerzeichen, ohne führende Nullen vor Ziffern). Der BEFORE-Trigger kanonisiert
// jede geschriebene Klasse auf die registrierte Schreibweise — "05A" aus der LUSD wird
// zu "5a", wenn die Schule so schreibt. Vergliche der Import roh, stünde in jeder
// Vorschau ein Klassenwechsel "5a → 05A", der keiner ist. Die Parität zur SQL-Fassung
// hält internal/lusd/klassen_schluessel_pg_test.go.
func KlassenSchluessel(klasse string) string {
	s := strings.ToLower(strings.ReplaceAll(strings.Trim(klasse, " "), " ", ""))
	return fuehrendeNullen.ReplaceAllString(s, "$1")
}

// IstKlasseGleich sagt, ob zwei Schreibweisen dieselbe Klasse meinen ("05A" und "5a").
func IstKlasseGleich(a, b string) bool { return KlassenSchluessel(a) == KlassenSchluessel(b) }

// vorschauAusZeile baut den Vorschau-Eintrag einer CSV-Zeile. id ist der Listenschlüssel der
// Oberfläche: die LUSD-ID (ID-Modus) oder die schueler-UUID — bei Neuzugängen im
// Namensmodus die Zeilennummer, denn sonst gäbe es nichts Stabiles.
func vorschauAusZeile(id string, zeile Zeile, alteKlasse, neueKlasse string) VorschauSchueler {
	return VorschauSchueler{ID: id, Vorname: zeile.Vorname, Nachname: zeile.Nachname, AlteKlasse: alteKlasse, NeueKlasse: neueKlasse}
}

func vorschauAusBestand(s *bestandsSchueler, id string) VorschauSchueler {
	return VorschauSchueler{ID: id, Vorname: s.Vorname, Nachname: s.Nachname, AlteKlasse: s.Klasse}
}

type klassifizierungsLauf struct {
	modus    Modus
	index    bestandsIndex
	vorschau *Vorschau
	z        *Zuordnung
	// gesehen sind die Schlüssel, die eine Zeile der Datei trägt und deren Schüler deshalb nicht
	// fehlen; ein Klassensprung zählt nicht dazu (meldeKlassenSprung).
	gesehen map[string]bool
	// klassenNachNamen nennt je Namensschlüssel die Klassen seiner Zeilen, in den Namensmodi.
	klassenNachNamen map[string][]string
	// offeneNachNamen nennt davon nur die Zeilen, die über Name und Geburtsdatum niemanden treffen:
	// Eine von ihnen kann ein Schüler ohne Geburtsdatum sein.
	offeneNachNamen map[string][]string
}

// klassifiziere ordnet die CSV-Zeilen (rein klassifizierend, ohne Schreibzugriff)
// ein und füllt Vorschau und Zuordnung in einem Durchgang.
func klassifiziere(datei Datei, index bestandsIndex, vorschau *Vorschau) Zuordnung {
	z := Zuordnung{zielID: map[int]string{}, ueberspringen: map[int]bool{}, datumNachgetragen: map[string]bool{}, geburtsdatumSetzen: map[int]bool{}}
	lauf := klassifizierungsLauf{
		modus:            datei.Modus,
		index:            index,
		vorschau:         vorschau,
		z:                &z,
		gesehen:          map[string]bool{},
		klassenNachNamen: leseKlassenNachNamen(datei, func(Zeile) bool { return true }),
		offeneNachNamen:  leseKlassenNachNamen(datei, func(z Zeile) bool { return !index.kennt(z.schluesselFuer(datei.Modus)) }),
	}
	for i, zeile := range datei.Zeilen {
		switch datei.Modus {
		case ModusID:
			lauf.klassifiziereZeileID(i, zeile)
		case ModusName:
			lauf.klassifiziereZeileName(i, zeile, datei.Modus)
		default:
			// Nur-Name: Derselbe Name zweimal in der Datei sind zwei Menschen, die sich
			// nicht auseinanderhalten lassen — beide melden, keinen anfassen.
			if len(lauf.klassenNachNamen[zeile.namensschluessel()]) > 1 {
				lauf.vorschau.Mehrdeutig = append(lauf.vorschau.Mehrdeutig, vorschauAusZeile(zeile.zeilenKennung(), zeile, "", zeile.Klasse))
				lauf.z.ueberspringen[i] = true
				// Der Name steht im Export, ein bestätigter Bestandsschüler dieses Namens ist also nicht
				// „nicht im Export". Ohne diese Zeile machte sammleAbgaenger ihn zum Abgänger, und das
				// Anwenden anonymisierte ihn.
				lauf.gesehen[zeile.namensschluessel()] = true
				continue
			}
			lauf.klassifiziereZeileName(i, zeile, datei.Modus)
		}
	}
	lauf.sammleAbgaenger()
	return z
}

// leseKlassenNachNamen ordnet die Klassen der Zeilen, die gehoertDazu wählt, ihren Namen zu; im
// ID-Modus zählt kein Name.
func leseKlassenNachNamen(datei Datei, gehoertDazu func(Zeile) bool) map[string][]string {
	klassen := map[string][]string{}
	if datei.Modus == ModusID {
		return klassen
	}
	for _, zeile := range datei.Zeilen {
		if gehoertDazu(zeile) {
			name := zeile.namensschluessel()
			klassen[name] = append(klassen[name], zeile.Klasse)
		}
	}
	return klassen
}

// klassifiziereZeileID: Schlüssel LUSD-ID. Reihenfolge: aktiver Bestand → Rückkehrer
// (Abgänger mit dieser ID) → Adoption (ID-loser Schüler gleichen Namens+Geburtsdatums)
// → Neuzugang.
func (l *klassifizierungsLauf) klassifiziereZeileID(i int, zeile Zeile) {
	if zeile.LUSDID == "" {
		l.vorschau.OhneID++ // ohne LUSD-ID gibt es keinen stabilen Schlüssel — sichtbar zählen
		l.z.ueberspringen[i] = true
		return
	}
	l.gesehen[zeile.LUSDID] = true
	if s := l.index.aktiv[zeile.LUSDID]; s != nil {
		l.z.zielID[i] = s.ID
		if !IstKlasseGleich(s.Klasse, zeile.Klasse) {
			l.vorschau.Klassenwechsel = append(l.vorschau.Klassenwechsel, vorschauAusZeile(zeile.LUSDID, zeile, s.Klasse, zeile.Klasse))
		}
		return
	}
	if s := l.index.abgaenger[zeile.LUSDID]; s != nil {
		l.z.zielID[i] = s.ID
		l.vorschau.Rueckkehrer = append(l.vorschau.Rueckkehrer, vorschauAusZeile(zeile.LUSDID, zeile, s.Klasse, zeile.Klasse))
		return
	}
	schluessel := zeile.schluessel()
	if w := l.index.waisen[schluessel]; schluessel != "" && w != nil {
		l.z.adoptionen = append(l.z.adoptionen, VorschauAdoption{
			SchuelerID: w.ID, LUSDID: zeile.LUSDID, Vorname: zeile.Vorname, Nachname: zeile.Nachname,
			Geburtsdatum: zeile.Geburtsdatum.Format("2006-01-02"), AlteKlasse: w.Klasse, NeueKlasse: zeile.Klasse,
		})
		delete(l.index.waisen, schluessel) // konsumiert — zwei CSV-Zeilen beanspruchen nie denselben Waisen
		return
	}
	l.vorschau.Neuzugaenge = append(l.vorschau.Neuzugaenge, vorschauAusZeile(zeile.LUSDID, zeile, "", zeile.Klasse))
	l.z.neuZeilen = append(l.z.neuZeilen, i)
}

// klassifiziereZeileName ordnet eine Zeile über Name + Geburtsdatum oder nur über den Namen
// zu. Mehrdeutige Treffer werden übersprungen und gemeldet: Ein Neuzugang an ihrer Stelle
// liefe am Unique-Index unique_schueler_name_gebdatum auf oder wäre im Nur-Name-Modus geraten.
//
// Im Nur-Name-Modus gilt ein Abgänger mit demselben Namen nicht als Rückkehrer. Es kann
// ebenso ein neuer Fünftklässler sein, der sonst auf dem Datensatz des Abgegangenen landete
// (Sperre, Schulden, Lesehistorie); das Sekretariat entscheidet von Hand.
func (l *klassifizierungsLauf) klassifiziereZeileName(i int, zeile Zeile, modus Modus) {
	// Der Schlüssel kommt aus dem Modus, wie auf der Gegenseite (bestandsSchluessel in
	// bestand.go). Käme er vom Aufrufer, könnte ein Namensschlüssel gegen den Index aus
	// Name und Datum laufen und träfe still niemanden.
	nurName := modus == ModusNurName
	schluessel := zeile.schluesselFuer(modus)
	if l.ordneAktivemZu(i, zeile, schluessel, nurName) || l.ordneAbgaengerZu(i, zeile, schluessel, nurName) {
		return
	}
	if !nurName && l.ordneUeberNamenZu(i, zeile) {
		return
	}
	l.vorschau.Neuzugaenge = append(l.vorschau.Neuzugaenge, vorschauAusZeile(zeile.zeilenKennung(), zeile, "", zeile.Klasse))
	l.z.neuZeilen = append(l.z.neuZeilen, i)
}

// zeilenKennung steht in den Listen der Vorschau, wo eine Zeile noch keinen Datensatz hat. Die
// Oberfläche nimmt damit ein angekreuztes Paar aus den neuen Schülern (lusdPaare.js).
func (z Zeile) zeilenKennung() string {
	return fmt.Sprintf("zeile-%d", z.Nr)
}

// ordneAktivemZu: Der Schlüssel trifft den aktiven Bestand. Ein eindeutiger Treffer wird
// zugeordnet, ein mehrdeutiger gemeldet und übersprungen; false heißt kein Treffer. Im
// Nur-Name-Modus trägt allein der Name; ein Klassensprung geht dort zur Entscheidung.
func (l *klassifizierungsLauf) ordneAktivemZu(i int, zeile Zeile, schluessel string, nurName bool) bool {
	s, ok := l.index.aktiv[schluessel]
	if !ok {
		return false
	}
	if s == nil {
		l.vorschau.Mehrdeutig = append(l.vorschau.Mehrdeutig, vorschauAusZeile(zeile.zeilenKennung(), zeile, "", zeile.Klasse))
		l.z.ueberspringen[i] = true
		l.gesehen[schluessel] = true
		return true
	}
	if nurName && istKlassenSprung(s.Klasse, zeile.Klasse) {
		l.meldeKlassenSprung(i, zeile, s)
		return true
	}
	l.gesehen[schluessel] = true
	l.z.zielID[i] = s.ID
	if !IstKlasseGleich(s.Klasse, zeile.Klasse) {
		l.vorschau.Klassenwechsel = append(l.vorschau.Klassenwechsel, vorschauAusZeile(s.ID, zeile, s.Klasse, zeile.Klasse))
	}
	return true
}

// ordneAbgaengerZu: Der Schlüssel trifft einen Abgänger. Eindeutig ist er ein Rückkehrer; im
// Nur-Name-Modus und bei mehreren Treffern wird die Zeile gemeldet und übersprungen.
func (l *klassifizierungsLauf) ordneAbgaengerZu(i int, zeile Zeile, schluessel string, nurName bool) bool {
	s, ok := l.index.abgaenger[schluessel]
	if !ok {
		return false
	}
	if s == nil || nurName {
		alteKlasse := ""
		if s != nil {
			alteKlasse = s.Klasse
		}
		l.vorschau.Mehrdeutig = append(l.vorschau.Mehrdeutig, vorschauAusZeile(zeile.zeilenKennung(), zeile, alteKlasse, zeile.Klasse))
		l.z.ueberspringen[i] = true
		return true
	}
	l.z.zielID[i] = s.ID
	l.vorschau.Rueckkehrer = append(l.vorschau.Rueckkehrer, vorschauAusZeile(s.ID, zeile, s.Klasse, zeile.Klasse))
	return true
}

// ordneUeberNamenZu ist die Rückfallstufe im Modus Name + Geburtsdatum: Ein Bestandsschüler
// ohne Geburtsdatum wird über den Namen zugeordnet und bekommt das Datum aus dem Export; bei
// mehreren Treffern wird gemeldet und nichts angelegt, auch wenn zwei Zeilen ihn meinen können:
// Sonst trüge ein Kind Ausweis und Bücher seines Namensvetters. Ohne diese Stufe entstünde nach dem
// Wechsel von der Liste ohne Datum zum Export mit Datum jeder Bestandsschüler doppelt.
func (l *klassifizierungsLauf) ordneUeberNamenZu(i int, zeile Zeile) bool {
	if zeile.Geburtsdatum == nil {
		return false
	}
	namensSchluessel := zeile.namensschluessel()
	w, ok := l.index.ohneDatumNachName[namensSchluessel]
	if !ok {
		return false
	}
	passende := l.zaehlePassendeOffene(w, namensSchluessel)
	sprung := w != nil && istKlassenSprung(w.Klasse, zeile.Klasse)
	switch {
	case sprung && passende > 0:
		return false // ein anderes Kind: Zu seiner Klasse passt eine andere Zeile dieses Namens.
	case sprung:
		delete(l.index.ohneDatumNachName, namensSchluessel)
		l.meldeKlassenSprung(i, zeile, w)
		return true
	case w == nil || passende > 1:
		l.vorschau.Mehrdeutig = append(l.vorschau.Mehrdeutig, vorschauAusZeile(zeile.zeilenKennung(), zeile, "", zeile.Klasse))
		l.z.ueberspringen[i] = true
		return true
	}
	l.z.zielID[i] = w.ID
	l.z.datumNachgetragen[w.ID] = true
	l.z.adoptionen = append(l.z.adoptionen, VorschauAdoption{
		SchuelerID: w.ID, Vorname: zeile.Vorname, Nachname: zeile.Nachname,
		Geburtsdatum: zeile.Geburtsdatum.Format("2006-01-02"), AlteKlasse: w.Klasse, NeueKlasse: zeile.Klasse,
	})
	delete(l.index.ohneDatumNachName, namensSchluessel) // verbraucht: zwei Zeilen beanspruchen nie denselben
	return true
}

// zaehlePassendeOffene zählt die offenen Zeilen dieses Namens, zwischen deren Klasse und der des
// Schülers kein Klassensprung liegt; ohne eindeutigen Schüler keine.
func (l *klassifizierungsLauf) zaehlePassendeOffene(s *bestandsSchueler, namensSchluessel string) int {
	if s == nil {
		return 0
	}
	n := 0
	for _, klasse := range l.offeneNachNamen[namensSchluessel] {
		if !istKlassenSprung(s.Klasse, klasse) {
			n++
		}
	}
	return n
}

// istHandanlage sagt, ob der Schüler nur im Programm angelegt ist: Weder ein Export noch die bisherige Bibliothekssoftware
// hat ihn je geführt. Dass er in der Datei fehlt, heißt dann nicht, dass er gegangen ist.
func istHandanlage(s *bestandsSchueler) bool { return !s.LUSDBestaetigt && !s.AusAltsoftware }

// sammleAbgaenger: Wer aktiv ist und in der Datei fehlt, geht ab — im ID-Modus jeder mit echter
// LUSD-ID, in den Namensmodi jeder außer den Handanlagen. Sie bleiben stehen und werden als
// „nicht im Export" gemeldet.
func (l *klassifizierungsLauf) sammleAbgaenger() {
	for schluessel, s := range l.index.aktiv {
		if s != nil && !l.gesehen[schluessel] {
			l.meldeFehlenden(s)
		}
	}
	for i := range l.index.mehrdeutigAktiv {
		s := &l.index.mehrdeutigAktiv[i]
		if l.gesehen[bestandsSchluessel(s, l.modus)] {
			l.vorschau.Mehrdeutig = append(l.vorschau.Mehrdeutig, vorschauAusBestand(s, s.ID))
			continue
		}
		l.meldeFehlenden(s)
	}
	for i := range l.index.ohneSchluessel {
		s := &l.index.ohneSchluessel[i]
		switch {
		case l.z.datumNachgetragen[s.ID]: // über den Namen zugeordnet
		case istHandanlage(s) || !l.fehltDemNamenNach(s):
			l.vorschau.NichtAbgleichbar = append(l.vorschau.NichtAbgleichbar, vorschauAusBestand(s, s.ID))
			l.z.unveraendertIDs = append(l.z.unveraendertIDs, s.ID)
		default:
			l.meldeFehlenden(s)
		}
	}
	for _, liste := range [][]VorschauSchueler{l.vorschau.Abgaenger, l.vorschau.NichtImExport, l.vorschau.NichtAbgleichbar} {
		ordneNachKlasse(liste)
	}
}

// ordneNachKlasse ordnet eine Liste aus dem Bestand nach Klasse und Name. Gesammelt wird aus einer
// Karte ohne feste Reihenfolge; geordnet zeigt die Vorschau, wenn eine ganze Klasse fehlt.
func ordneNachKlasse(liste []VorschauSchueler) {
	ordnung.Sortiere(liste, func(s VorschauSchueler) string { return s.Nachname + " " + s.Vorname + " " + s.ID })
	ordnung.Sortiere(liste, func(s VorschauSchueler) string { return s.AlteKlasse })
}

// meldeFehlenden führt einen Schüler, der in der Datei fehlt, als Abgänger oder als „nicht im Export".
func (l *klassifizierungsLauf) meldeFehlenden(s *bestandsSchueler) {
	if l.modus != ModusID && istHandanlage(s) {
		l.vorschau.NichtImExport = append(l.vorschau.NichtImExport, vorschauAusBestand(s, s.ID))
		l.z.unveraendertIDs = append(l.z.unveraendertIDs, s.ID)
		return
	}
	listenID := s.ID
	if l.modus == ModusID {
		listenID = s.LUSDID
	}
	l.vorschau.Abgaenger = append(l.vorschau.Abgaenger, vorschauAusBestand(s, listenID))
	l.z.abgaengerIDs = append(l.z.abgaengerIDs, s.ID)
}

// fehltDemNamenNach entscheidet für einen Schüler ohne Geburtsdatum: Er fehlt, wenn keine Zeile
// seinen Namen trägt oder nur solche, zwischen deren Klasse und seiner ein Klassensprung liegt.
// Sonst kann eine Zeile ihn meinen, die einem anderen gleichen Namens zugeordnet ist.
func (l *klassifizierungsLauf) fehltDemNamenNach(s *bestandsSchueler) bool {
	for _, klasse := range l.klassenNachNamen[s.Namensschluessel] {
		if !istKlassenSprung(s.Klasse, klasse) {
			return false
		}
	}
	return true
}
