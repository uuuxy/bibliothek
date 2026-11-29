package altsoftwareexcel

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// probetabellen ist ein Modell mit jeder Art von Spalte, die der Leser kennt. Die Zeilen liegen im
// Modell in anderer Reihenfolge als in der Datenbank; __XL_RowNumber nennt die richtige.
func probetabellen() map[string][]probespalte {
	zeilen, zeilenAbschnitt := nummern([]uint32{5, 3, 4}, 2)
	id, idAbschnitt := nummern([]uint32{3, 4, 5}, 0)
	titel, titelAbschnitt := nummern([]uint32{4, 3, 2}, 2)
	datum, datumAbschnitt := nummern([]uint32{3, 2, 4}, 3)
	preis, preisAbschnitt := nummern([]uint32{3, 3, 4}, 0)
	ja, jaAbschnitt := nummern([]uint32{4, 3, 3}, 1)
	leer, leerAbschnitt := nummern([]uint32{2, 2, 2}, 0)
	gehasht := "XMHashDataDictionary&lt;XM_String&gt;"
	return map[string][]probespalte{
		"Titel": {
			{name: zeilenspalte, typ: "20", werte: zeilen, abschnitte: zeilenAbschnitt,
				buchKlasse: "XMValueDataDictionary&lt;XM_Long&gt;", buchEigenschaft: "<BaseId>-3</BaseId><Magnitude>1</Magnitude>"},
			{name: "Buchungsnummer", typ: "20", werte: id, abschnitte: idAbschnitt,
				buchKlasse: "XMHashDataDictionary&lt;XM_Long&gt;", woerterbuchDatei: "id.dictionary", buch: zahlenbuch(buchGanzzahl, 4, 7, 9, 12)},
			{name: "Haupttitel", typ: "130", werte: titel, abschnitte: titelAbschnitt, buchKlasse: gehasht,
				woerterbuchDatei: "titel.dictionary", buch: textbuch(probeseite{art: "klar", texte: []string{"Über „Öl“", `Das "Buch", neu`}})},
			{name: "Zugangsdatum", typ: "7", werte: datum, abschnitte: datumAbschnitt, buchKlasse: "XMHashDataDictionary&lt;XM_Real&gt;",
				woerterbuchDatei: "datum.dictionary", buch: zahlenbuch(buchKomma, 8, math.Float64bits(46356.5), math.Float64bits(35000+43200.9999/86400))},
			{name: "Preis", typ: "5", werte: preis, abschnitte: preisAbschnitt, buchKlasse: "XMValueDataDictionary&lt;XM_Real&gt;",
				buchEigenschaft: "<BaseId>792</BaseId><Magnitude>100</Magnitude>"},
			{name: "Neu", typ: "11", werte: ja, abschnitte: jaAbschnitt, buchKlasse: "XMHashDataDictionary&lt;XM_Long&gt;",
				woerterbuchDatei: "neu.dictionary", buch: zahlenbuch(buchGanzzahl, 8, 0, 1)},
			{name: "Bemerkung", typ: "130", werte: leer, abschnitte: leerAbschnitt, buchKlasse: gehasht},
		},
		"Leser_UG": {},
	}
}

const probeCSV = `Buchungsnummer,Haupttitel,Zugangsdatum,Preis,Neu,Bemerkung
9,"Über „Öl“",,7.95,0,
12,,10/28/95 12:00:01,7.96,0,
7,"Das ""Buch"", neu",11/30/26 12:00:00,7.95,1,
`

func oeffneProbe(t *testing.T, datei []byte) (*Mappe, error) {
	t.Helper()
	return Oeffne(bytes.NewReader(datei), int64(len(datei)))
}

func TestMappeLiestEineTabelle(t *testing.T) {
	m, err := oeffneProbe(t, baueMappe(t, baueModell(probetabellen())))
	if err != nil {
		t.Fatalf("Oeffne: %v", err)
	}
	if !m.HatTabelle("Titel") || m.HatTabelle("H$Titel") || m.HatTabelle("Verleih") {
		t.Errorf("HatTabelle = Titel %v, H$Titel %v, Verleih %v, erwartet nur Titel",
			m.HatTabelle("Titel"), m.HatTabelle("H$Titel"), m.HatTabelle("Verleih"))
	}
	tabelle, err := m.Lese("Titel")
	if err != nil {
		t.Fatalf("Lese: %v", err)
	}
	var csv strings.Builder
	if err := tabelle.SchreibeCSV(&csv); err != nil {
		t.Fatalf("SchreibeCSV: %v", err)
	}
	// Der Zeitpunkt der zweiten Zeile liegt knapp vor der vollen Sekunde: Gerundet wird, nicht gekappt.
	if diff := cmp.Diff(probeCSV, csv.String()); diff != "" {
		t.Errorf("SchreibeCSV (-erwartet +ist):\n%s", diff)
	}
	if tabelle.Zeilen() != 3 || tabelle.Text(2, "Buchungsnummer") != "7" || tabelle.Text(1, "Haupttitel") != "" ||
		tabelle.Text(0, "Haupttitel") != "Über „Öl“" || tabelle.Text(0, "Gibtesnicht") != "" {
		t.Errorf("Text und Zeilen lesen andere Felder als SchreibeCSV")
	}

	// Eine Spalte, die nicht mitkommen soll, fehlt in der Kopfzeile und in jeder Zeile, auch die erste.
	csv.Reset()
	if err := tabelle.SchreibeCSV(&csv, "Buchungsnummer", "Haupttitel", "Gibtesnicht"); err != nil {
		t.Fatalf("SchreibeCSV ohne zwei Spalten: %v", err)
	}
	want := "Zugangsdatum,Preis,Neu,Bemerkung\n,7.95,0,\n10/28/95 12:00:01,7.96,0,\n11/30/26 12:00:00,7.95,1,\n"
	if diff := cmp.Diff(want, csv.String()); diff != "" {
		t.Errorf("SchreibeCSV ohne zwei Spalten (-erwartet +ist):\n%s", diff)
	}
	if namen := m.Tabellen(); !slices.Equal(namen, []string{"Leser_UG", "Titel"}) {
		t.Errorf("Tabellen = %q, erwartet Leser_UG und Titel", namen)
	}
}

func TestMappeNenntFehlendes(t *testing.T) {
	m, err := oeffneProbe(t, baueMappe(t, baueModell(probetabellen())))
	if err != nil {
		t.Fatalf("Oeffne: %v", err)
	}
	for _, name := range []string{"Verleih", "Leser_UG"} { // fehlt; hat keine Spalte
		if _, err := m.Lese(name); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("Lese(%q) = %v, erwartet einen Fehler mit dem Namen der Tabelle", name, err)
		}
	}
	for was, datei := range map[string][]byte{
		"keine Excel-Datei": []byte("Buchungsnummer,Titel\n1,2\n"),
		"leer":              nil,
	} {
		if _, err := oeffneProbe(t, datei); !errors.Is(err, errOhneDatenmodell) {
			t.Errorf("Oeffne(%s) = %v, erwartet errOhneDatenmodell", was, err)
		}
	}
	for _, laenge := range []int{0, 100, kopfLaenge, kopfLaenge + 50} {
		if _, err := oeffneProbe(t, baueMappe(t, baueModell(probetabellen())[:laenge])); err == nil {
			t.Errorf("Oeffne eines Modells, das nach %d Byte endet, = nil, erwartet einen Fehler", laenge)
		}
	}
}

// Eine beschädigte Datei ergibt einen Fehler oder andere Werte, nie einen Absturz.
func TestBeschaedigtesModellStuerztNichtAb(t *testing.T) {
	modell := baueModell(probetabellen())
	zufall := rand.New(rand.NewPCG(28, 11))
	for range 3000 {
		kaputt := slices.Clone(modell)
		for range 1 + zufall.IntN(3) {
			kaputt[zufall.IntN(len(kaputt))] ^= byte(1 + zufall.IntN(255))
		}
		m, err := oeffneModell(kaputt)
		if err != nil || !m.HatTabelle("Titel") {
			continue
		}
		if tabelle, err := m.Lese("Titel"); err == nil {
			_ = tabelle.SchreibeCSV(&bytes.Buffer{}) //nolint:errcheck // nur ohne Absturz
		}
	}
}

// Ein Verweis hat fünf Längenstufen, und ein Block, den das Packen nicht kürzt, steht ungepackt da.
func TestEntpacke(t *testing.T) {
	zufall := rand.New(rand.NewPCG(1, 2))
	rauschen := make([]byte, 70_000)
	for i := range rauschen {
		rauschen[i] = byte(zufall.Uint32())
	}
	faelle := map[string][]byte{
		"leer":                  {},
		"ohne Wiederholung":     []byte("abcdefghijklmnopqrstuvwxyz"),
		"kurzer Verweis":        []byte("abcdabcd-abcabcabc"),
		"über sich selbst":      bytes.Repeat([]byte("a"), 12),
		"halbe Bytes":           append(bytes.Repeat([]byte("ab"), 10), bytes.Repeat([]byte("cd"), 12)...),
		"ganzes Byte":           bytes.Repeat([]byte("abc"), 60),
		"zwei Byte":             bytes.Repeat([]byte("abcd"), 4000),
		"mehrere Blöcke":        bytes.Repeat([]byte("Buchungsnummer;"), 9000),
		"ungepackt":             rauschen,
		"ganzer Block":          bytes.Repeat([]byte{7}, blockHoechstens),
		"gemischt":              append(slices.Clone(rauschen[:500]), bytes.Repeat(rauschen[:40], 30)...),
		"Grenze des Nibbles 24": append([]byte("xyz"), append(bytes.Repeat([]byte("q"), 25), []byte("xyz")...)...),
	}
	for name, klar := range faelle {
		got, err := entpacke(append(packe(klar), 0, 0, 0, 0), len(klar))
		if err != nil || !bytes.Equal(got, klar) {
			t.Errorf("entpacke(%s) = %d Byte, %v, erwartet %d Byte wie gepackt", name, len(got), err, len(klar))
		}
	}
	gepackt := packe(faelle["zwei Byte"])
	for laenge := range gepackt {
		if _, err := entpacke(gepackt[:laenge], len(faelle["zwei Byte"])); err == nil {
			t.Fatalf("entpacke der ersten %d von %d Byte = nil, erwartet einen Fehler", laenge, len(gepackt))
		}
	}
	// Ein Verweis vor den Anfang.
	if _, err := entpacke([]byte{9, 0, 8, 0, 0, 0, 0, 0xFF, 0x20, 0, 0x20, 0}, 9); err == nil {
		t.Error("entpacke mit einem Verweis vor den Anfang = nil, erwartet einen Fehler")
	}
}

func TestLeseNummern(t *testing.T) {
	werte := []uint32{9, 9, 3, 4, 70, 70, 70, 5, 2}
	for _, breite := range []uint{0, 7, 8, 12, 21, 32} {
		daten, _ := nummern(werte, breite)
		sg := segment{zeilen: len(werte), bits: breite}
		if breite > 0 {
			sg.minimum = 2
		}
		got, err := leseNummern(daten, []segment{sg})
		if err != nil || !slices.Equal(got, werte) {
			t.Errorf("leseNummern mit Breite %d = %v, %v, erwartet %v", breite, got, err, werte)
		}
		for laenge := range daten {
			if _, err := leseNummern(daten[:laenge], []segment{sg}); err == nil {
				t.Errorf("leseNummern der ersten %d von %d Byte = nil, erwartet einen Fehler", laenge, len(daten))
			}
		}
		if _, err := leseNummern(append(slices.Clone(daten), 0), []segment{sg}); err == nil {
			t.Error("leseNummern mit einem Byte zu viel = nil, erwartet einen Fehler")
		}
	}

	// Zwei Abschnitte; im zweiten wechseln Wiederholung und gepackter Teil, und die Stelle im
	// gepackten Teil zählt weiter.
	daten, _ := fortlaufend(3, 4)
	var zweiter []byte
	zweiter = binary.LittleEndian.AppendUint64(zweiter, 3)
	for _, w := range [][2]uint32{{ausGepacktem, 2}, {8, 2}, {ausGepacktem - 2, 1}} {
		zweiter = binary.LittleEndian.AppendUint32(zweiter, w[0])
		zweiter = binary.LittleEndian.AppendUint32(zweiter, w[1])
	}
	zweiter = binary.LittleEndian.AppendUint64(zweiter, 1)
	zweiter = binary.LittleEndian.AppendUint64(zweiter, 1|2<<4|3<<8)
	got, err := leseNummern(append(daten, zweiter...), []segment{
		{zeilen: 3, minimum: 4, fortlaufen: true}, {zeilen: 5, minimum: 10, bits: 4}})
	if want := []uint32{4, 5, 6, 11, 12, 8, 8, 13}; err != nil || !slices.Equal(got, want) {
		t.Errorf("leseNummern über zwei Abschnitte = %v, %v, erwartet %v", got, err, want)
	}
}

func TestLeseWoerterbuch(t *testing.T) {
	texte := func(t *testing.T, buch []byte) []string {
		t.Helper()
		werte, err := leseWoerterbuch(buch)
		if err != nil {
			t.Fatalf("leseWoerterbuch: %v", err)
		}
		var got []string
		for _, w := range werte {
			got = append(got, w.text)
		}
		return got
	}
	deutsch := []string{"eine Henne", "", "Straße", "nennen", "Ärger über Öl"}
	russisch := []string{"книга", "небо"}
	buch := textbuch(
		probeseite{art: "ein Byte", texte: deutsch},
		probeseite{art: "ein Byte", oben: 4, texte: russisch},
		probeseite{art: "UTF-16", texte: []string{"Henne – книга", "e"}},
		probeseite{art: "klar", texte: []string{"klar", "Ende"}},
	)
	want := slices.Concat(deutsch, russisch, []string{"Henne – книга", "e", "klar", "Ende"})
	if diff := cmp.Diff(want, texte(t, buch)); diff != "" {
		t.Errorf("leseWoerterbuch (-erwartet +ist):\n%s", diff)
	}
	for laenge := range buch {
		if _, err := leseWoerterbuch(buch[:laenge]); err == nil {
			t.Fatalf("leseWoerterbuch der ersten %d von %d Byte = nil, erwartet einen Fehler", laenge, len(buch))
		}
	}

	for name, f := range map[string]struct {
		buch []byte
		want []float64
	}{
		"vier Byte": {zahlenbuch(buchGanzzahl, 4, 5, uint64(math.MaxUint32)), []float64{5, -1}},
		"acht Byte": {zahlenbuch(buchGanzzahl, 8, 1<<40, math.MaxUint64), []float64{1 << 40, -1}},
		"Komma":     {zahlenbuch(buchKomma, 8, math.Float64bits(7.95)), []float64{7.95}},
	} {
		werte, err := leseWoerterbuch(f.buch)
		var got []float64
		for _, w := range werte {
			got = append(got, w.zahl)
		}
		if err != nil || !slices.Equal(got, f.want) {
			t.Errorf("leseWoerterbuch(%s) = %v, %v, erwartet %v", name, got, err, f.want)
		}
	}
	for name, buch := range map[string][]byte{
		"unbekannte Art":    zahlenbuch(7, 8, 1),
		"Komma, vier Byte":  zahlenbuch(buchKomma, 4, 1),
		"Breite null":       zahlenbuch(buchGanzzahl, 0, 1),
		"Zeichensatz fremd": bytes.Replace(buch, binary.LittleEndian.AppendUint32(nil, zeichensatzUTF16), []byte{1, 2, 3, 4}, 1),
	} {
		if _, err := leseWoerterbuch(buch); err == nil {
			t.Errorf("leseWoerterbuch(%s) = nil, erwartet einen Fehler", name)
		}
	}
}

// Ein Wert, der nicht zum Datentyp der Spalte passt, ist ein Lesefehler und kommt nicht als Text
// in die Übernahme.
func TestCSVLehntFremdeDatentypenAb(t *testing.T) {
	for _, f := range []struct {
		w   wert
		typ string
	}{
		{wert{istText: true, text: "x"}, typGanz}, {wert{zahl: 3}, typText}, {wert{zahl: 3}, "128"},
	} {
		if text, err := f.w.csv(f.typ); err == nil {
			t.Errorf("csv(%+v) als Typ %s = %q, erwartet einen Fehler", f.w, f.typ, text)
		}
	}
}
