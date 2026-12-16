package altsoftwareexcel

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"sort"
	"unicode/utf16"
)

var errWoerterbuch = errors.New("das wörterbuch der spalte ist beschädigt")

// Arten der Wörterbücher.
const (
	buchGanzzahl = 0
	buchKomma    = 1
	buchText     = 2
)

// Der Zeichensatz einer gepackten Seite: ein Byte je Zeichen mit gemeinsamem oberem Byte, oder die
// Bytes des Texts in UTF-16.
const (
	zeichensatzEinByte = 703121
	zeichensatzUTF16   = 703122
)

// Marken um jede Seite.
const (
	seiteAnfang = 0xAABBCCDD
	seiteEnde   = 0xABCDABCD
)

// byteleser liest der Reihe nach aus einem Stück; nach dem ersten Fehler liefert er nur noch Nullen,
// und der Rufer fragt einmal am Ende nach.
type byteleser struct {
	daten []byte
	err   error
}

func (b *byteleser) nimm(n int) []byte {
	if b.err != nil || n < 0 || n > len(b.daten) {
		b.err = errWoerterbuch
		return make([]byte, max(0, min(n, 8)))
	}
	stueck := b.daten[:n]
	b.daten = b.daten[n:]
	return stueck
}

func (b *byteleser) u8() int     { return int(b.nimm(1)[0]) }
func (b *byteleser) u32() uint32 { return binary.LittleEndian.Uint32(b.nimm(4)) }
func (b *byteleser) u64() uint64 { return binary.LittleEndian.Uint64(b.nimm(8)) }
func (b *byteleser) laenge() int { return b.alsLaenge(b.u64()) }
func (b *byteleser) anzahl() int { return b.alsLaenge(b.u64()) }
func (b *byteleser) marke(m uint32) {
	if b.u32() != m {
		b.err = errWoerterbuch
	}
}

func (b *byteleser) alsLaenge(n uint64) int {
	if n > uint64(math.MaxInt32) {
		b.err = errWoerterbuch
		return 0
	}
	return int(n)
}

// leseWoerterbuch liest die Werte einer Spalte in der Reihenfolge ihrer Nummern.
func leseWoerterbuch(daten []byte) ([]wert, error) {
	b := &byteleser{daten: daten}
	art := b.u32()
	b.nimm(24) // Kennzahlen der Streuung
	switch art {
	case buchGanzzahl, buchKomma:
		return leseZahlenbuch(b, art)
	case buchText:
		return leseTextbuch(b)
	}
	return nil, fmt.Errorf("%w: art %d", errWoerterbuch, art)
}

func leseZahlenbuch(b *byteleser, art uint32) ([]wert, error) {
	n, breite := b.anzahl(), int(b.u32())
	if b.err != nil || (breite != 8 && (art != buchGanzzahl || breite != 4)) || n > len(b.daten)/breite {
		return nil, errWoerterbuch
	}
	werte := make([]wert, n)
	for i := range werte {
		switch {
		case art == buchKomma:
			werte[i] = wert{zahl: math.Float64frombits(b.u64())}
		case breite == 8:
			werte[i] = wert{zahl: float64(int64(b.u64()))}
		default:
			werte[i] = wert{zahl: float64(int32(b.u32()))}
		}
	}
	return werte, b.err
}

// textseite ist eine Seite des Wörterbuchs: ungepackt als UTF-16 oder gepackt nach Huffman.
type textseite struct {
	texte   int
	gepackt bool
	inhalt  []byte
	bits    int // Länge des Gepackten
	einByte bool
	oben    byte   // oberes Byte jedes Zeichens, wenn einByte
	laengen []byte // Länge des Kürzels je Byte, zwei je Stelle
}

func leseTextbuch(b *byteleser) ([]wert, error) {
	anzahl := b.anzahl()
	b.nimm(1) // ob das Buch gepackte Seiten führt; jede sagt es selbst
	b.nimm(8) // Länge des längsten Texts
	seiten, err := leseTextseiten(b)
	if err != nil {
		return nil, err
	}
	stellen, err := leseGriffe(b, len(seiten))
	if err != nil {
		return nil, err
	}
	var werte []wert
	for i, s := range seiten {
		if len(stellen[i]) != s.texte {
			return nil, fmt.Errorf("%w: seite %d nennt %d von %d Texten", errWoerterbuch, i, len(stellen[i]), s.texte)
		}
		texte, err := s.texteAn(stellen[i])
		if err != nil {
			return nil, fmt.Errorf("seite %d: %w", i, err)
		}
		for _, t := range texte {
			werte = append(werte, wert{istText: true, text: t})
		}
	}
	if len(werte) != anzahl {
		return nil, fmt.Errorf("%w: %d von %d Texten", errWoerterbuch, len(werte), anzahl)
	}
	return werte, b.err
}

func leseTextseiten(b *byteleser) ([]textseite, error) {
	anzahl := b.anzahl()
	if b.err != nil || anzahl > len(b.daten) {
		return nil, errWoerterbuch
	}
	seiten := make([]textseite, 0, anzahl)
	for range anzahl {
		s := leseTextseite(b)
		if b.err != nil {
			return nil, b.err
		}
		seiten = append(seiten, s)
	}
	return seiten, nil
}

// leseGriffe liest je Text seine Stelle und seine Seite, geordnet nach der Seite.
func leseGriffe(b *byteleser, seiten int) ([][]int, error) {
	griffe, breite := b.anzahl(), int(b.u32())
	if b.err != nil || breite < 8 || griffe > len(b.daten)/breite {
		return nil, errWoerterbuch
	}
	stellen := make([][]int, seiten)
	for range griffe {
		g := b.nimm(breite)
		stelle, seite := int(binary.LittleEndian.Uint32(g)), int(binary.LittleEndian.Uint32(g[4:]))
		if seite >= seiten {
			return nil, errWoerterbuch
		}
		stellen[seite] = append(stellen[seite], stelle)
	}
	return stellen, nil
}

func leseTextseite(b *byteleser) textseite {
	b.nimm(8 + 1 + 8) // Maske, leere Texte, erster Text der Seite
	s := textseite{texte: b.anzahl()}
	s.gepackt = b.u8() != 0
	b.marke(seiteAnfang)
	if s.gepackt {
		s.bits = int(b.u32())
		switch b.u32() {
		case zeichensatzEinByte:
			s.einByte = true
			b.nimm(8) // Länge einschließlich des oberen Bytes
			s.oben = byte(b.u8())
		case zeichensatzUTF16:
			b.nimm(8)
		default:
			b.err = errWoerterbuch
		}
		b.nimm(4) // Breite, mit der Excel liest
		s.laengen = b.nimm(128)
		s.inhalt = b.nimm(b.laenge())
	} else {
		b.nimm(8)                       // freier Platz der Seite
		zeichen := b.laenge()           // belegte Zeichen
		s.inhalt = b.nimm(b.laenge())   // mit dem freien Platz
		if 2*zeichen <= len(s.inhalt) { // dahinter steht nichts
			s.inhalt = s.inhalt[:2*zeichen]
		}
	}
	b.marke(seiteEnde)
	return s
}

// texteAn liest die Texte einer Seite. Ungepackt endet jeder an einem leeren Zeichen, gepackt an
// der Stelle des nächsten.
func (s textseite) texteAn(stellen []int) ([]string, error) {
	if s.gepackt {
		return s.entpackeTexte(stellen)
	}
	zeichen := make([]uint16, len(s.inhalt)/2)
	for i := range zeichen {
		zeichen[i] = binary.LittleEndian.Uint16(s.inhalt[2*i:])
	}
	texte := make([]string, 0, len(stellen))
	for _, von := range stellen {
		if von > len(zeichen) {
			return nil, errWoerterbuch
		}
		bis := von
		for bis < len(zeichen) && zeichen[bis] != 0 {
			bis++
		}
		if bis == len(zeichen) {
			return nil, errWoerterbuch
		}
		texte = append(texte, string(utf16.Decode(zeichen[von:bis])))
	}
	return texte, nil
}

func (s textseite) entpackeTexte(stellen []int) ([]string, error) {
	baum, err := baueKuerzel(s.laengen)
	if err != nil {
		return nil, err
	}
	texte := make([]string, 0, len(stellen))
	for k, von := range stellen {
		bis := s.bits
		if k+1 < len(stellen) {
			bis = stellen[k+1]
		}
		roh, err := baum.entpacke(s.inhalt, von, bis)
		if err != nil {
			return nil, err
		}
		texte = append(texte, s.alsText(roh))
	}
	return texte, nil
}

func (s textseite) alsText(roh []byte) string {
	if !s.einByte {
		return leseUTF16(roh)
	}
	zeichen := make([]uint16, len(roh))
	for i, c := range roh {
		zeichen[i] = uint16(s.oben)<<8 | uint16(c)
	}
	return string(utf16.Decode(zeichen))
}

// kuerzelBits ist die größte Länge eines Kürzels.
const kuerzelBits = 16

// kuerzel ordnet jeder Folge von 16 Bit das Byte zu, dessen Kürzel sie beginnt, und dessen Länge.
type kuerzel struct {
	zeichen [1 << kuerzelBits]byte
	laenge  [1 << kuerzelBits]uint8
}

// baueKuerzel baut den kanonischen Huffman-Code aus den Längen: je Byte eine Längenangabe von vier
// Bit, die untere zuerst.
func baueKuerzel(laengen []byte) (*kuerzel, error) {
	type eintrag struct {
		laenge  int
		zeichen int
	}
	var eintraege []eintrag
	for i, b := range laengen {
		for k, l := range []int{int(b & 15), int(b >> 4)} {
			if l > 0 {
				eintraege = append(eintraege, eintrag{l, 2*i + k})
			}
		}
	}
	sort.SliceStable(eintraege, func(i, j int) bool { return eintraege[i].laenge < eintraege[j].laenge })
	t := &kuerzel{}
	code, vorher := 0, 0
	for _, e := range eintraege {
		code <<= e.laenge - vorher
		vorher = e.laenge
		anfang := code << (kuerzelBits - e.laenge)
		ende := anfang + 1<<(kuerzelBits-e.laenge)
		if ende > 1<<kuerzelBits {
			return nil, errWoerterbuch
		}
		for k := anfang; k < ende; k++ {
			t.zeichen[k], t.laenge[k] = byte(e.zeichen), uint8(e.laenge)
		}
		code++
	}
	return t, nil
}

// entpacke liest die Kürzel von Bit von bis Bit bis. Die Bits stehen in Wörtern zu 16 Bit, das
// höchste zuerst.
func (t *kuerzel) entpacke(daten []byte, von, bis int) ([]byte, error) {
	if von < 0 || bis < von || bis > 8*(len(daten)+1) {
		return nil, errWoerterbuch
	}
	var klar []byte
	for von < bis {
		blick := bits16(daten, von)
		l := int(t.laenge[blick])
		if l == 0 {
			return nil, errWoerterbuch
		}
		klar = append(klar, t.zeichen[blick])
		von += l
	}
	if von != bis {
		return nil, fmt.Errorf("%w: ein text endet im kürzel", errWoerterbuch)
	}
	return klar, nil
}

// bits16 liest 16 Bit ab einer Stelle; hinter dem Ende stehen Nullen.
func bits16(daten []byte, stelle int) uint16 {
	wort := func(i int) uint32 {
		var w uint32
		if 2*i < len(daten) {
			w = uint32(daten[2*i])
		}
		if 2*i+1 < len(daten) {
			w |= uint32(daten[2*i+1]) << 8
		}
		return w
	}
	i := stelle / 16
	zwei := wort(i)<<16 | wort(i+1)
	return uint16(zwei >> (16 - stelle%16))
}
