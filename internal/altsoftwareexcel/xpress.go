package altsoftwareexcel

import (
	"encoding/binary"
	"errors"
)

var errGepackt = errors.New("gepackte daten sind beschädigt")

// blockHoechstens ist die Länge eines ganzen Blocks; im Kopf steht sie als 0.
const blockHoechstens = 1 << 16

// entpacke liest eine Datei der Sicherung: Blöcke aus entpackter Länge, gepackter Länge (je zwei
// Byte) und den Bytes, gepackt nach MS-XCA „Plain LZ77“. Ein Block, den das Packen nicht kürzt,
// steht ungepackt da; hinter dem letzten folgt ein Rest, der nicht dazugehört.
func entpacke(daten []byte, gesamt int) ([]byte, error) {
	if gesamt < 0 || gesamt > modellHoechstens {
		return nil, errGepackt
	}
	klar := make([]byte, 0, gesamt)
	for len(klar) < gesamt {
		if len(daten) < 4 {
			return nil, errGepackt
		}
		entpackt := int(binary.LittleEndian.Uint16(daten))
		gepackt := int(binary.LittleEndian.Uint16(daten[2:]))
		if entpackt == 0 {
			entpackt = blockHoechstens
		}
		if gepackt == 0 {
			gepackt = blockHoechstens
		}
		daten = daten[4:]
		if gepackt > len(daten) {
			return nil, errGepackt
		}
		block := daten[:gepackt]
		daten = daten[gepackt:]
		if gepackt == entpackt {
			klar = append(klar, block...)
			continue
		}
		b := lz77{ein: block, aus: make([]byte, 0, entpackt)}
		if err := b.entpacke(entpackt); err != nil {
			return nil, err
		}
		klar = append(klar, b.aus...)
	}
	return klar, nil
}

// lz77 entpackt einen Block: Ein Wort aus 32 Kennzeichen sagt je Schritt, ob ein Byte folgt oder
// ein Verweis auf schon entpackte Bytes.
type lz77 struct {
	ein  []byte
	aus  []byte
	i    int
	halb int // Byte, dessen obere Hälfte die nächste Länge trägt; 0 heißt keins
}

func (b *lz77) entpacke(laenge int) error {
	var kennzeichen uint32
	uebrig := 0
	for len(b.aus) < laenge {
		if uebrig == 0 {
			if b.i+4 > len(b.ein) {
				return errGepackt
			}
			kennzeichen = binary.LittleEndian.Uint32(b.ein[b.i:])
			b.i, uebrig = b.i+4, 32
		}
		uebrig--
		if kennzeichen>>uebrig&1 == 0 {
			if b.i >= len(b.ein) {
				return errGepackt
			}
			b.aus = append(b.aus, b.ein[b.i])
			b.i++
			continue
		}
		if err := b.verweis(laenge); err != nil {
			return err
		}
	}
	return nil
}

func (b *lz77) verweis(hoechstens int) error {
	wort, err := b.wort()
	if err != nil {
		return err
	}
	abstand := wort>>3 + 1
	laenge, err := b.laenge(wort & 7)
	if err != nil {
		return err
	}
	if abstand > len(b.aus) || laenge > hoechstens-len(b.aus) {
		return errGepackt
	}
	// Byte für Byte: Ein Verweis darf über das Ende hinausreichen und wiederholt dann sich selbst.
	anfang := len(b.aus) - abstand
	for k := range laenge {
		b.aus = append(b.aus, b.aus[anfang+k])
	}
	return nil
}

// laenge liest die Länge eines Verweises: drei Bit im Wort, dann je nach Größe ein halbes Byte,
// ein Byte und zwei Byte dahinter.
func (b *lz77) laenge(kurz int) (int, error) {
	const mindestens = 3
	if kurz < 7 {
		return kurz + mindestens, nil
	}
	halbes, err := b.halbesByte()
	if err != nil {
		return 0, err
	}
	if halbes < 15 {
		return halbes + 7 + mindestens, nil
	}
	ganzes, err := b.byteWert()
	if err != nil {
		return 0, err
	}
	if ganzes < 255 {
		return ganzes + 15 + 7 + mindestens, nil
	}
	lang, err := b.wort()
	if err != nil {
		return 0, err
	}
	// 0 heißt, dass die Länge nicht in zwei Byte passt; ein Block ist nie so lang.
	if lang < 15+7 {
		return 0, errGepackt
	}
	return lang + mindestens, nil
}

// halbesByte liest vier Bit. Zwei Längen teilen sich ein Byte: erst die untere Hälfte, beim
// nächsten Mal die obere desselben Bytes.
func (b *lz77) halbesByte() (int, error) {
	if b.halb != 0 {
		wert := int(b.ein[b.halb] >> 4)
		b.halb = 0
		return wert, nil
	}
	b.halb = b.i
	wert, err := b.byteWert()
	return wert & 15, err
}

func (b *lz77) byteWert() (int, error) {
	if b.i >= len(b.ein) {
		return 0, errGepackt
	}
	b.i++
	return int(b.ein[b.i-1]), nil
}

func (b *lz77) wort() (int, error) {
	if b.i+2 > len(b.ein) {
		return 0, errGepackt
	}
	b.i += 2
	return int(binary.LittleEndian.Uint16(b.ein[b.i-2:])), nil
}
