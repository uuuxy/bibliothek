package main

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Die Nummern der Ausweise speichert die bisherige Bibliothekssoftware nicht, es rechnet sie beim Druck. Sie kommen deshalb
// aus dem Etikettendruck „Barcode – Leser“: Je Etikett steht über der Lesernummer ihr Strichcode.
// pdftotext nennt die Lage der Wörter, zbarimg liest die Strichcodes der gezeichneten Seite mit
// ihrer Lage, und die Lage ordnet beide einander zu.

// Aufloesung, mit der die Seiten gezeichnet werden, und wie viele Punkte des PDF ein Bildpunkt ist.
const (
	aufloesung     = 300
	punkteJePixel  = 72.0 / aufloesung
	spaltenSpiel   = 5  // Punkte, um die eine Lesernummer neben ihrem Strichcode stehen darf
	zeilenSpiel    = 2  // Punkte, um die Wörter einer Zeile auseinanderstehen dürfen
	etikettAbstand = 10 // näher stehen zwei Strichcodes nie übereinander
)

// wortlage ist ein Wort des Drucks mit seiner Lage in Punkten.
type wortlage struct {
	X0   float64 `xml:"xMin,attr"`
	Y0   float64 `xml:"yMin,attr"`
	X1   float64 `xml:"xMax,attr"`
	Y1   float64 `xml:"yMax,attr"`
	Text string  `xml:",chardata"`
}

// codelage ist ein gelesener Strichcode mit seiner Lage in Punkten.
type codelage struct {
	x0, x1, y1 float64
	wert       string
}

// ausweisbilanz zählt, was der Druck hergab.
type ausweisbilanz struct {
	Seiten, Codes int
	Nummern       map[string]string // Lesernummer → Strichcode
	OhneCode      int
	Mehrdeutig    int
	Ungenutzt     int // Strichcodes, zu denen keine Lesernummer gehört
}

// vollstaendig sagt, ob jedes Etikett und jeder Strichcode seinen Partner fand und keine zwei Leser
// denselben tragen.
func (b *ausweisbilanz) vollstaendig() bool {
	return b.OhneCode == 0 && b.Mehrdeutig == 0 && b.Ungenutzt == 0 && b.doppelt() == 0 && len(b.Nummern) > 0
}

// doppelt zählt die Leser, deren Strichcode schon ein anderer Leser trägt: Dann fehlte auf der Seite
// der eigene, und der nächste darüber gehört einem anderen Etikett.
func (b *ausweisbilanz) doppelt() int {
	verschieden := make(map[string]bool, len(b.Nummern))
	for _, strichcode := range b.Nummern {
		verschieden[strichcode] = true
	}
	return len(b.Nummern) - len(verschieden)
}

// leseAusweise liest den Etikettendruck mit pdftotext, pdftoppm und zbarimg. Die gezeichneten
// Seiten liegen nur im Arbeitsverzeichnis und werden sofort gelöscht.
func leseAusweise(ctx context.Context, pdf string) (ausweisbilanz, error) {
	b := ausweisbilanz{Nummern: map[string]string{}}
	for _, werkzeug := range []string{"pdftotext", "pdftoppm", "zbarimg"} {
		if _, err := exec.LookPath(werkzeug); err != nil {
			return b, fmt.Errorf("%s fehlt (brew install poppler zbar)", werkzeug)
		}
	}
	lagen, err := exec.CommandContext(ctx, "pdftotext", "-bbox", pdf, "-").Output() // #nosec G204 - Datei aus dem Aufruf
	if err != nil {
		return b, fmt.Errorf("etikettendruck lesen: %w", err)
	}
	seiten, err := leseSeiten(lagen)
	if err != nil {
		return b, err
	}
	arbeit, err := os.MkdirTemp("", "altsoftware-paket")
	if err != nil {
		return b, err
	}
	defer func() {
		if err := os.RemoveAll(arbeit); err != nil {
			fmt.Fprintln(os.Stderr, "Arbeitsverzeichnis nicht gelöscht:", err)
		}
	}()
	for i, woerter := range seiten {
		codes, err := leseSeitencodes(ctx, pdf, i+1, filepath.Join(arbeit, "seite"))
		if err != nil {
			return b, fmt.Errorf("seite %d: %w", i+1, err)
		}
		b.ordneZu(woerter, codes)
	}
	return b, nil
}

// leseSeitencodes zeichnet eine Seite und liest ihre Strichcodes.
func leseSeitencodes(ctx context.Context, pdf string, seite int, ziel string) ([]codelage, error) {
	nr := strconv.Itoa(seite)
	// #nosec G204 - Datei aus dem Aufruf, Nummer gezählt
	if err := exec.CommandContext(ctx, "pdftoppm", "-r", strconv.Itoa(aufloesung), "-gray", "-png",
		"-singlefile", "-f", nr, "-l", nr, pdf, ziel).Run(); err != nil {
		return nil, fmt.Errorf("pdftoppm: %w", err)
	}
	bild := ziel + ".png"
	defer func() { _ = os.Remove(bild) }() //nolint:errcheck // das Verzeichnis löscht leseAusweise
	// #nosec G204 - das eben gezeichnete Bild
	ausgabe, err := exec.CommandContext(ctx, "zbarimg", "-q", "--xml", "-Sdisable", "-Scode128.enable", bild).Output()
	var ende *exec.ExitError
	if err != nil && (!errors.As(err, &ende) || ende.ExitCode() != 4) { // 4 heißt: kein Strichcode auf der Seite
		return nil, fmt.Errorf("zbarimg: %w", err)
	}
	return leseCodes(ausgabe)
}

// leseSeiten liest die Wörter je Seite aus der Ausgabe von pdftotext -bbox.
func leseSeiten(ausgabe []byte) ([][]wortlage, error) {
	var dokument struct {
		Seiten []struct {
			Woerter []wortlage `xml:"word"`
		} `xml:"body>doc>page"`
	}
	d := xml.NewDecoder(bytes.NewReader(ausgabe))
	d.Strict, d.Entity = false, xml.HTMLEntity
	if err := d.Decode(&dokument); err != nil {
		return nil, fmt.Errorf("lage der wörter: %w", err)
	}
	seiten := make([][]wortlage, 0, len(dokument.Seiten))
	for _, s := range dokument.Seiten {
		seiten = append(seiten, s.Woerter)
	}
	return seiten, nil
}

// leseCodes liest die Strichcodes mit ihrer Lage aus der Ausgabe von zbarimg --xml.
func leseCodes(ausgabe []byte) ([]codelage, error) {
	var dokument struct {
		Symbole []struct {
			Daten   string `xml:"data"`
			Polygon struct {
				Punkte string `xml:"points,attr"`
			} `xml:"polygon"`
		} `xml:"source>index>symbol"`
	}
	if len(bytes.TrimSpace(ausgabe)) == 0 {
		return nil, nil
	}
	if err := xml.Unmarshal(ausgabe, &dokument); err != nil {
		return nil, fmt.Errorf("strichcodes: %w", err)
	}
	var codes []codelage
	for _, s := range dokument.Symbole {
		c := codelage{wert: strings.TrimSpace(s.Daten)}
		for i, punkt := range strings.Fields(s.Polygon.Punkte) {
			x, y, ok := strings.Cut(punkt, ",")
			xp, errX := strconv.Atoi(x)
			yp, errY := strconv.Atoi(y)
			if !ok || errX != nil || errY != nil {
				return nil, fmt.Errorf("lage eines strichcodes: %q", punkt)
			}
			px, py := float64(xp)*punkteJePixel, float64(yp)*punkteJePixel
			if i == 0 {
				c.x0, c.x1, c.y1 = px, px, py
			}
			c.x0, c.x1, c.y1 = min(c.x0, px), max(c.x1, px), max(c.y1, py)
		}
		codes = append(codes, c)
	}
	return codes, nil
}

var (
	bibliotheksMuster = regexp.MustCompile(`^\[\d{4}\]$`)
	nummernMuster     = regexp.MustCompile(`^\d+$`)
)

// ordneZu verbindet jede Lesernummer einer Seite („[1234] 4711“) mit dem Strichcode, der in
// derselben Spalte am nächsten darüber steht.
func (b *ausweisbilanz) ordneZu(woerter []wortlage, codes []codelage) {
	b.Seiten++
	b.Codes += len(codes)
	benutzt := map[int]bool{}
	for i := range woerter {
		if i+1 >= len(woerter) || !bibliotheksMuster.MatchString(woerter[i].Text) ||
			!nummernMuster.MatchString(woerter[i+1].Text) || woerter[i+1].Y0-woerter[i].Y0 > zeilenSpiel ||
			woerter[i].Y0-woerter[i+1].Y0 > zeilenSpiel {
			continue
		}
		nummer := woerter[i+1].Text
		nr, eindeutig := naechsterCode(woerter[i], codes)
		switch {
		case nr < 0:
			b.OhneCode++
			continue
		case !eindeutig:
			b.Mehrdeutig++
			continue
		}
		benutzt[nr] = true
		if vorher, schon := b.Nummern[nummer]; schon && vorher != codes[nr].wert {
			b.Mehrdeutig++
		}
		b.Nummern[nummer] = codes[nr].wert
	}
	b.Ungenutzt += len(codes) - len(benutzt)
}

// naechsterCode sucht den Strichcode über einem Wort; -1 heißt keiner. Stehen zwei gleich nah,
// ist die Zuordnung nicht eindeutig.
func naechsterCode(wort wortlage, codes []codelage) (nr int, eindeutig bool) {
	var darueber []int
	for i, c := range codes {
		if c.x0-spaltenSpiel <= wort.X0 && wort.X0 <= c.x1+spaltenSpiel && c.y1 <= wort.Y0+zeilenSpiel {
			darueber = append(darueber, i)
		}
	}
	if len(darueber) == 0 {
		return -1, false
	}
	sort.Slice(darueber, func(i, j int) bool { return codes[darueber[i]].y1 > codes[darueber[j]].y1 })
	eindeutig = len(darueber) == 1 || codes[darueber[0]].y1-codes[darueber[1]].y1 >= etikettAbstand
	return darueber[0], eindeutig
}
