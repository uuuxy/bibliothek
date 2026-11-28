package altsoftwareexcel

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
	"testing"
	"unicode/utf16"
)

// Diese Datei baut Datenmodelle, wie Excel sie schreibt, so weit der Leser sie versteht. Echte
// Mappen tragen Personendaten und liegen nicht im Repository.

func alsUTF16(s string) []byte {
	var b []byte
	for _, z := range utf16.Encode([]rune(s)) {
		b = binary.LittleEndian.AppendUint16(b, z)
	}
	return b
}

// packe packt nach MS-XCA „Plain LZ77“: gierig, mit jedem Verweis ab drei Byte.
func packe(klar []byte) []byte {
	var gepackt []byte
	for anfang := 0; anfang < len(klar); anfang += blockHoechstens {
		block := klar[anfang:min(anfang+blockHoechstens, len(klar))]
		g := packeBlock(block)
		if len(g) >= len(block) {
			g = block // ein Block, den das Packen nicht kürzt, steht ungepackt da
		}
		gepackt = binary.LittleEndian.AppendUint16(gepackt, uint16(len(block)%blockHoechstens))
		gepackt = binary.LittleEndian.AppendUint16(gepackt, uint16(len(g)))
		gepackt = append(gepackt, g...)
	}
	return gepackt
}

func packeBlock(block []byte) []byte {
	var aus []byte
	var kennzeichen uint32
	kennzeichenOrt, uebrig, halb := 0, 0, 0
	letzte := map[[3]byte]int{}
	for i := 0; i < len(block); {
		if uebrig == 0 {
			kennzeichenOrt, kennzeichen, uebrig = len(aus), 0, 32
			aus = append(aus, 0, 0, 0, 0)
		}
		uebrig--
		laenge, abstand := sucheVerweis(block, i, letzte)
		if laenge < 3 {
			aus = append(aus, block[i])
			laenge = 1
		} else {
			kennzeichen |= 1 << uebrig
			aus, halb = schreibeVerweis(aus, laenge, abstand, halb)
		}
		binary.LittleEndian.PutUint32(aus[kennzeichenOrt:], kennzeichen)
		for range laenge {
			if i+3 <= len(block) {
				letzte[[3]byte(block[i:])] = i
			}
			i++
		}
	}
	return aus
}

func sucheVerweis(block []byte, i int, letzte map[[3]byte]int) (laenge, abstand int) {
	if i+3 > len(block) {
		return 0, 0
	}
	von, ok := letzte[[3]byte(block[i:])]
	if !ok || i-von > 1<<13 {
		return 0, 0
	}
	for i+laenge < len(block) && block[von+laenge] == block[i+laenge] {
		laenge++
	}
	return laenge, i - von
}

func schreibeVerweis(aus []byte, laenge, abstand, halb int) ([]byte, int) {
	rest := laenge - 3
	aus = binary.LittleEndian.AppendUint16(aus, uint16((abstand-1)<<3|min(rest, 7)))
	if rest < 7 {
		return aus, halb
	}
	viertel := min(rest-7, 15)
	if halb == 0 {
		halb = len(aus)
		aus = append(aus, byte(viertel))
	} else {
		aus[halb] |= byte(viertel << 4)
		halb = 0
	}
	if viertel < 15 {
		return aus, halb
	}
	if rest-22 < 255 {
		return append(aus, byte(rest-22)), halb
	}
	return binary.LittleEndian.AppendUint16(append(aus, 255), uint16(rest)), halb
}

// probespalte ist eine Spalte des gebauten Modells: ihre Dateien und ihre Beschreibung.
type probespalte struct {
	name, typ        string
	werte, buch      []byte
	buchKlasse       string
	buchEigenschaft  string
	abschnitte       string
	woerterbuchDatei string
}

// nummern schreibt die Nummern einer Spalte in einem Abschnitt. breite 0 schreibt nur
// Wiederholungen; sonst steht alles im gepackten Teil.
func nummern(werte []uint32, breite uint) (daten []byte, abschnitt string) {
	var wiederholungen, woerter []byte
	var anzahl, wortzahl uint64
	minimum := uint32(0)
	klasse := "XMRENoSplitCompressionInfo&lt;1&gt;"
	if breite == 0 {
		for i := 0; i < len(werte); {
			n := 1
			for i+n < len(werte) && werte[i+n] == werte[i] {
				n++
			}
			wiederholungen = binary.LittleEndian.AppendUint32(wiederholungen, werte[i])
			wiederholungen = binary.LittleEndian.AppendUint32(wiederholungen, uint32(n))
			anzahl, i = anzahl+1, i+n
		}
	} else {
		klasse = fmt.Sprintf("XMRENoSplitCompressionInfo&lt;%d&gt;", breite)
		minimum = werte[0]
		for _, w := range werte {
			minimum = min(minimum, w)
		}
		jeWort := 64 / int(breite)
		for i := 0; i < len(werte); i += jeWort {
			var wort uint64
			for k := i; k < min(i+jeWort, len(werte)); k++ {
				wort |= uint64(werte[k]-minimum) << (breite * uint(k-i))
			}
			woerter = binary.LittleEndian.AppendUint64(woerter, wort)
			wortzahl++
		}
		wiederholungen = binary.LittleEndian.AppendUint32(wiederholungen, ausGepacktem)
		wiederholungen = binary.LittleEndian.AppendUint32(wiederholungen, uint32(len(werte)))
		anzahl = 1
	}
	daten = binary.LittleEndian.AppendUint64(daten, anzahl)
	daten = append(daten, wiederholungen...)
	daten = binary.LittleEndian.AppendUint64(daten, wortzahl)
	return append(daten, woerter...), abschnittXML(len(werte), minimum, klasse)
}

func abschnittXML(zeilen int, minimum uint32, klasse string) string {
	return fmt.Sprintf(`<XMObject class="XMColumnSegment"><Properties><Records>%d</Records></Properties><Members>
		<Member><Name>CompressionInfo</Name><XMObject class="XMHybridRLECompressionInfo"><Members>
		<Member><Name>SubCompression</Name><XMObject class="%s"><Properties><Min>%d</Min></Properties></XMObject></Member>
		</Members></XMObject></Member></Members></XMObject>`, zeilen, klasse, minimum)
}

// fortlaufend zählt die Zeilen, wie __XL_RowNumber es meist tut.
func fortlaufend(zeilen int, ab uint32) (daten []byte, abschnitt string) {
	daten = binary.LittleEndian.AppendUint64(daten, 1)
	daten = binary.LittleEndian.AppendUint32(daten, ausGepacktem)
	daten = binary.LittleEndian.AppendUint32(daten, uint32(zeilen))
	daten = binary.LittleEndian.AppendUint64(daten, 0)
	return daten, abschnittXML(zeilen, ab, "XM123CompressionInfo")
}

// zahlenbuch schreibt ein Wörterbuch aus Zahlen; breite ist 4 oder 8, komma für Kommazahlen.
func zahlenbuch(art uint32, breite int, werte ...uint64) []byte {
	b := binary.LittleEndian.AppendUint32(nil, art)
	b = append(b, make([]byte, 24)...)
	b = binary.LittleEndian.AppendUint64(b, uint64(len(werte)))
	b = binary.LittleEndian.AppendUint32(b, uint32(breite))
	for _, w := range werte {
		if breite == 4 {
			b = binary.LittleEndian.AppendUint32(b, uint32(w))
		} else {
			b = binary.LittleEndian.AppendUint64(b, w)
		}
	}
	return b
}

// probeseite ist eine Seite eines Textbuchs. art: "klar", "ein Byte" oder "UTF-16".
type probeseite struct {
	art   string
	oben  byte
	texte []string
}

// textbuch schreibt ein Wörterbuch aus Texten.
func textbuch(seiten ...probeseite) []byte {
	b := binary.LittleEndian.AppendUint32(nil, buchText)
	b = append(b, make([]byte, 24)...)
	anzahl := 0
	for _, s := range seiten {
		anzahl += len(s.texte)
	}
	b = binary.LittleEndian.AppendUint64(b, uint64(anzahl))
	b = append(b, 1)
	b = binary.LittleEndian.AppendUint64(b, 99)
	b = binary.LittleEndian.AppendUint64(b, uint64(len(seiten)))
	var griffe []byte
	erster := 0
	for nr, s := range seiten {
		b = append(b, make([]byte, 8+1)...)
		b = binary.LittleEndian.AppendUint64(b, uint64(erster))
		b = binary.LittleEndian.AppendUint64(b, uint64(len(s.texte)))
		erster += len(s.texte)
		var stellen []int
		if s.art == "klar" {
			b, stellen = schreibeKlareSeite(b, s)
		} else {
			b, stellen = schreibeGepackteSeite(b, s)
		}
		b = binary.LittleEndian.AppendUint32(b, seiteEnde)
		for _, stelle := range stellen {
			griffe = binary.LittleEndian.AppendUint32(griffe, uint32(stelle))
			griffe = binary.LittleEndian.AppendUint32(griffe, uint32(nr))
		}
	}
	b = binary.LittleEndian.AppendUint64(b, uint64(anzahl))
	b = binary.LittleEndian.AppendUint32(b, 8)
	return append(b, griffe...)
}

func schreibeKlareSeite(b []byte, s probeseite) ([]byte, []int) {
	b = append(b, 0)
	b = binary.LittleEndian.AppendUint32(b, seiteAnfang)
	var inhalt []byte
	var stellen []int
	for _, t := range s.texte {
		stellen = append(stellen, len(inhalt)/2)
		inhalt = append(inhalt, alsUTF16(t+"\x00")...)
	}
	belegt := len(inhalt) / 2
	inhalt = append(inhalt, 'r', 0, 'e', 0, 's', 0, 't', 0) // freier Platz
	b = binary.LittleEndian.AppendUint64(b, 8)
	b = binary.LittleEndian.AppendUint64(b, uint64(belegt))
	b = binary.LittleEndian.AppendUint64(b, uint64(len(inhalt)))
	return append(b, inhalt...), stellen
}

// probelaengen gibt jedem Byte ein Kürzel: den häufigen Buchstaben kurze, allen übrigen neun Bit.
func probelaengen() [256]int {
	var l [256]int
	for i := range l {
		l[i] = 9
	}
	l['e'], l['n'], l[0] = 3, 4, 4
	return l
}

func schreibeGepackteSeite(b []byte, s probeseite) ([]byte, []int) {
	laengen := probelaengen()
	var code [256]int
	naechster, vorher := 0, 0
	for l := 1; l <= 15; l++ {
		for z := range laengen {
			if laengen[z] != l {
				continue
			}
			naechster <<= l - vorher
			vorher = l
			code[z] = naechster
			naechster++
		}
	}
	var bits []byte // ein Bit je Byte
	var stellen []int
	for _, t := range s.texte {
		stellen = append(stellen, len(bits))
		roh := alsUTF16(t)
		if s.art == "ein Byte" {
			var kurz []byte
			for i := 0; i < len(roh); i += 2 {
				kurz = append(kurz, roh[i])
			}
			roh = kurz
		}
		for _, z := range roh {
			for k := laengen[z] - 1; k >= 0; k-- {
				bits = append(bits, byte(code[z]>>k&1))
			}
		}
	}
	gesamt := len(bits)
	for len(bits)%16 != 0 {
		bits = append(bits, 0)
	}
	var inhalt []byte
	for i := 0; i < len(bits); i += 16 {
		var wort uint16
		for _, bit := range bits[i : i+16] {
			wort = wort<<1 | uint16(bit)
		}
		inhalt = binary.LittleEndian.AppendUint16(inhalt, wort)
	}
	b = append(b, 1)
	b = binary.LittleEndian.AppendUint32(b, seiteAnfang)
	b = binary.LittleEndian.AppendUint32(b, uint32(gesamt))
	if s.art == "ein Byte" {
		b = binary.LittleEndian.AppendUint32(b, zeichensatzEinByte)
		b = append(binary.LittleEndian.AppendUint64(b, 1), s.oben)
	} else {
		b = binary.LittleEndian.AppendUint32(b, zeichensatzUTF16)
		b = binary.LittleEndian.AppendUint64(b, 1)
	}
	b = append(b, 12, 0, 0, 0)
	for z := 0; z < 256; z += 2 {
		b = append(b, byte(laengen[z]|laengen[z+1]<<4))
	}
	b = binary.LittleEndian.AppendUint64(b, uint64(len(inhalt)))
	return append(b, inhalt...), stellen
}

func (s probespalte) xml(nr int) string {
	buch := ""
	if s.buchKlasse != "" {
		datei := ""
		if s.woerterbuchDatei != "" {
			datei = fmt.Sprintf(` name=%q`, s.woerterbuchDatei)
		}
		buch = fmt.Sprintf(`<DataObject><XMObject class="%s"%s><Properties>%s</Properties></XMObject></DataObject>`,
			s.buchKlasse, datei, s.buchEigenschaft)
	}
	return fmt.Sprintf(`<XMObject class="XMRawColumn" name=%q><Members><Member><Name>ColumnStats</Name>
		<XMObject class="XMColumnStats"><Properties><DBType>%s</DBType></Properties></XMObject></Member></Members>
		<Collections><Collection><Name>Segments</Name>%s</Collection></Collections>
		<DataObjects>%s<DataObject><XMObject class="XMRawColumnPartitionDataObject" name="%d.idf"/></DataObject></DataObjects>
		</XMObject>`, s.name, s.typ, s.abschnitte, buch, nr)
}

// baueModell setzt ein Datenmodell mit den genannten Tabellen zusammen.
func baueModell(tabellen map[string][]probespalte) []byte {
	const kennung = "_0123abcd-0000-1111-2222-333344445555"
	dateien := map[string][]byte{}
	for name, spalten := range tabellen {
		ordner := name + kennung
		var x strings.Builder
		x.WriteString(`<XMObject xmlns="http://schemas.microsoft.com/analysisservices/imbi" class="XMSimpleTable"><Collections><Collection><Name>Columns</Name>`)
		for i, s := range spalten {
			x.WriteString(s.xml(i))
			dateien[fmt.Sprintf(`%s.0.dim\%d.idf`, ordner, i)] = s.werte
			if s.woerterbuchDatei != "" {
				dateien[ordner+`.0.dim\`+s.woerterbuchDatei] = s.buch
			}
		}
		x.WriteString(`</Collection></Collections></XMObject>`)
		dateien[ordner+`.0.dim\`+ordner+`.3.tbl.xml`] = []byte(x.String())
		// Eine Hilfstabelle derselben Spalte, die kein Teil der Daten ist.
		dateien[ordner+`.0.dim\H$`+ordner+`.3.tbl.xml`] = []byte("<XMObject/>")
	}
	return baueSicherung(dateien)
}

func baueSicherung(dateien map[string][]byte) []byte {
	daten := make([]byte, kopfLaenge)
	var protokoll, verzeichnis strings.Builder
	protokoll.WriteString("<BackupLog>")
	verzeichnis.WriteString("<VirtualDirectory>")
	lege := func(pfad string, inhalt []byte) {
		fmt.Fprintf(&verzeichnis, "<BackupFile><Path>%s</Path><Size>%d</Size><m_cbOffsetHeader>%d</m_cbOffsetHeader></BackupFile>",
			pfad, len(inhalt), len(daten))
		daten = append(daten, inhalt...)
	}
	nr := 0
	for pfad, inhalt := range dateien {
		speicher := fmt.Sprintf("DATEI%d", nr)
		nr++
		fmt.Fprintf(&protokoll, `<BackupFile><Path>\\?\C:\Temp\Modell.0.db\%s</Path><StoragePath>%s</StoragePath><Size>%d</Size></BackupFile>`,
			pfad, speicher, len(inhalt))
		// Hinter dem letzten Block stehen vier Byte, die nicht dazugehören.
		lege(speicher, append(packe(inhalt), 0, 0, 0, 0))
	}
	protokoll.WriteString("</BackupLog>")
	lege("LOG", append([]byte{0xFF, 0xFE}, alsUTF16(protokoll.String()+"\x00\x00")...))
	verzeichnis.WriteString("</VirtualDirectory>")
	ort := len(daten)
	daten = append(daten, alsUTF16(verzeichnis.String())...)
	kopf := fmt.Sprintf("STREAM_STORAGE<BackupLog><m_cbOffsetHeader>%d</m_cbOffsetHeader><DataSize>%d</DataSize></BackupLog>", ort, len(daten)-ort)
	copy(daten, []byte{0xFF, 0xFE})
	copy(daten[2:kopfLaenge], alsUTF16(kopf))
	return daten
}

// baueMappe packt ein Datenmodell in eine Excel-Datei.
func baueMappe(t *testing.T, modell []byte) []byte {
	t.Helper()
	var puffer bytes.Buffer
	archiv := zip.NewWriter(&puffer)
	for name, inhalt := range map[string][]byte{"xl/workbook.xml": []byte("<workbook/>"), modellPfad: modell} {
		w, err := archiv.Create(name)
		if err != nil {
			t.Fatalf("Mappe bauen: %v", err)
		}
		if _, err := w.Write(inhalt); err != nil {
			t.Fatalf("Mappe bauen: %v", err)
		}
	}
	if err := archiv.Close(); err != nil {
		t.Fatalf("Mappe bauen: %v", err)
	}
	return puffer.Bytes()
}
