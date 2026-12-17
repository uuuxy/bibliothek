// Package pdftest liest aus einem erzeugten PDF heraus, was auf dem Blatt gedruckt wird.
//
// Geprüft wird am fertigen PDF, weil die Schichten davor einen Fehler im Druck nicht zeigen:
// Ein Feld kann im Struct stehen und von der Abfrage kommen, ohne gezeichnet zu werden. Erst
// der Inhaltsstrom sagt, was auf dem Blatt steht.
//
// Wie internal/pgtest und internal/smtptest ist es ein gewöhnliches Paket, das nur Testdateien
// einbinden. Die Etiketten und die Lernmittelliste lesen ihr PDF mit demselben Leser, damit
// die Fallen der Bauform an einer Stelle behandelt sind.
package pdftest

import (
	"bytes"
	"compress/zlib"
	"io"
	"regexp"
	"sort"
	"strings"
	"testing"
	"unicode/utf16"
)

// tjText findet die gezeichneten Textstücke im Inhaltsstrom: `(Ansch.J. 2016 · LMF-Deutsch 5)Tj`.
//
// `\s*` steht vor dem Tj, weil nicht jeder Erzeuger gleich schreibt: gofpdf setzt `)Tj`, maroto
// (Kontoauszug der Abgänger) `) Tj`. Ohne es fände der Leser in einem PDF von maroto nichts
// und meldete eine leere Seite.
var tjText = regexp.MustCompile(`\(((?:\\.|[^()\\])*)\)\s*Tj`)

// Texte liefert die gedruckten Textstücke des Dokuments, sortiert.
//
// gofpdf packt die Ströme meist (FlateDecode); im rohen PDF steht der Text dann nicht, nach
// dem Entpacken liegt er als `(…)Tj` vor. Der Text steht dort in UTF-16BE, bis Klartext ihn
// wandelt.
//
// Ein Strom, der sich nicht entpacken lässt, wird roh gelesen: Der Kontoauszug der Abgänger
// kommt ungepackt aus dem Erzeuger, und ohne diesen Weg bräche der Leser bei ihm mit „kein
// lesbarer Inhaltsstrom" ab.
func Texte(t *testing.T, roh []byte) []string {
	t.Helper()
	_, texte := lies(t, roh)
	return texte
}

// TexteJeSeite liefert die Textstücke getrennt nach Inhaltsstrom; bei gofpdf ist das je Seite
// einer.
//
// Damit lässt sich ein Seitenumbruch mitten in einem Block prüfen, den der Text des ganzen
// Dokuments nicht zeigt: Steht „Name des/der" unten auf Seite 1 und „Schülers/Schülerin" oben
// auf Seite 2, ist im Gesamttext beides vorhanden.
func TexteJeSeite(t *testing.T, roh []byte) [][]string {
	t.Helper()
	stroeme := stroemeAus(t, roh)
	seiten := make([][]string, 0, len(stroeme))
	for _, strom := range stroeme {
		texte := texteAus(strom)
		// Ströme ohne Gedrucktes (Schriften, Bilder) sind keine Seiten.
		if len(texte) > 0 {
			seiten = append(seiten, texte)
		}
	}
	if len(seiten) == 0 {
		t.Fatalf("keine Seite mit Text im PDF (%d Bytes) — Textextraktion kaputt", len(roh))
	}
	return seiten
}

// InhaltJeSeite liefert die entpackten Inhaltsströme getrennt, je Seite einen. Für Prüfungen am
// Ort von Text und Bild: Koordinaten gelten je Seite.
func InhaltJeSeite(t *testing.T, roh []byte) [][]byte {
	t.Helper()
	var seiten [][]byte
	for _, strom := range stroemeAus(t, roh) {
		// Ströme ohne Gedrucktes (Schriften, Bilder) sind keine Seiten.
		if len(texteAus(strom)) > 0 {
			seiten = append(seiten, strom)
		}
	}
	if len(seiten) == 0 {
		t.Fatalf("keine Seite mit Text im PDF (%d Bytes) — Textextraktion kaputt", len(roh))
	}
	return seiten
}

// lies entpackt alle Inhaltsströme des Dokuments und liefert sie roh und als Textstücke.
func lies(t *testing.T, roh []byte) ([]byte, []string) {
	t.Helper()

	var inhalt bytes.Buffer
	for _, strom := range stroemeAus(t, roh) {
		inhalt.Write(strom)
	}
	if inhalt.Len() == 0 {
		t.Fatalf("kein lesbarer Inhaltsstrom im PDF (%d Bytes) — Textextraktion kaputt, "+
			"der Test würde ab hier alles durchwinken", len(roh))
	}
	return inhalt.Bytes(), texteAus(inhalt.Bytes())
}

// schriftStrom findet die Ströme, die eine Schrift beschreiben: Glyphenzuordnung, Schriftdatei
// und Unicode-Tabelle, auf die das Objekt der Schrift verweist. Gedrucktes steht darin nicht.
// Jede eingebettete Schrift bringt eine Glyphenzuordnung von 128 KB mit; liefen die Ausdrücke für
// Text darüber, brauchte ein Test mit vielen Blättern unter -race Minuten.
var schriftStrom = regexp.MustCompile(`/(?:CIDToGIDMap|FontFile2|ToUnicode) (\d+) 0 R`)

// stroemeAus entpackt die Inhaltsströme einzeln, gepackte wie ungepackte. Ströme einer Schrift
// und Bilder liest sie nicht.
func stroemeAus(t *testing.T, roh []byte) [][]byte {
	t.Helper()

	// Eine Standardschrift (Type1) schreibt cp1252 in den Strom, und Klartext läse den Text falsch.
	// Jeder Erzeuger setzt die eingebetteten Schriften aus pdfzeichen.NewDokument.
	if bytes.Contains(roh, []byte("/Subtype /Type1")) {
		t.Fatalf("das PDF setzt eine Standardschrift ohne eingebettete Datei (Type1): ş, ł oder ğ " +
			"fehlten auf dem Blatt; das Dokument entsteht nicht über pdfzeichen.NewDokument")
	}
	schriftDaten := map[string]bool{}
	for _, verweis := range schriftStrom.FindAllSubmatch(roh, -1) {
		schriftDaten[string(verweis[1])] = true
	}

	var stroeme [][]byte
	rest := roh
	for {
		i := bytes.Index(rest, []byte("stream"))
		if i < 0 {
			break
		}
		rumpf := bytes.TrimLeft(rest[i+len("stream"):], "\r\n")
		j := bytes.Index(rumpf, []byte("endstream"))
		if j < 0 {
			break
		}
		if nummer, kopf := objektKopf(rest[:i]); !schriftDaten[nummer] && !bytes.Contains(kopf, []byte("/Subtype /Image")) {
			stroeme = append(stroeme, entpacke(t, rumpf[:j]))
		}
		// Weiter hinter dem "endstream" und nicht davor: Sonst fände der nächste Durchlauf
		// das "stream" in "endstream", läse ab dort Unsinn und überspränge den nächsten
		// Strom. Gelesen würde dann nur die erste Seite.
		rest = rumpf[j+len("endstream"):]
	}
	return stroeme
}

// objektKopf liefert Nummer und Kopf des Objekts, dessen Strom auf text folgt: die Nummer vor dem
// letzten „0 obj“ in text und alles dahinter, das Verzeichnis des Stroms eingeschlossen.
func objektKopf(text []byte) (string, []byte) {
	k := bytes.LastIndex(text, []byte(" 0 obj"))
	if k < 0 {
		return "", nil
	}
	anfang := k
	for anfang > 0 && text[anfang-1] >= '0' && text[anfang-1] <= '9' {
		anfang--
	}
	return string(text[anfang:k]), text[k:]
}

// entpacke liest einen Strom. Nicht jeder Strom ist gepackt; was zlib nicht öffnet, gilt als
// ungepackt. Was zlib öffnet, muss ganz lesbar sein; sonst prüfte der Test nur den Teil, den er
// entpacken konnte.
func entpacke(t *testing.T, strom []byte) []byte {
	t.Helper()
	entpacker, err := zlib.NewReader(bytes.NewReader(strom))
	if err != nil {
		return strom
	}
	entpackt, leseFehler := io.ReadAll(entpacker)
	if leseFehler != nil {
		t.Fatalf("Inhaltsstrom nicht vollständig lesbar: %v", leseFehler)
	}
	if schliessFehler := entpacker.Close(); schliessFehler != nil {
		t.Fatalf("Inhaltsstrom nicht sauber abgeschlossen: %v", schliessFehler)
	}
	return entpackt
}

// Inhalt liefert den entpackten Inhaltsstrom roh: für Prüfungen, die nicht am Text hängen,
// etwa am Ort eingebetteter Bilder.
func Inhalt(t *testing.T, roh []byte) []byte {
	t.Helper()
	strom, _ := lies(t, roh)
	return strom
}

func texteAus(inhalt []byte) []string {
	texte := texteInReihenfolge(inhalt)
	sort.Strings(texte)
	return texte
}

func texteInReihenfolge(inhalt []byte) []string {
	var texte []string
	for _, treffer := range tjText.FindAllSubmatch(inhalt, -1) {
		if s := strings.TrimSpace(Klartext(treffer[1])); s != "" {
			texte = append(texte, s)
		}
	}
	return texte
}

// TexteInReihenfolge liefert die Textstücke so, wie der Erzeuger sie setzt: Seite für Seite, von
// oben nach unten. Für Prüfungen, die einen Abschnitt des Blatts meinen. Texte sortiert sie und
// taugt dafür nicht.
func TexteInReihenfolge(t *testing.T, roh []byte) []string {
	t.Helper()
	inhalt, _ := lies(t, roh)
	return texteInReihenfolge(inhalt)
}

// Klartext macht aus einem Textstück des PDF lesbaren Text: Es löst die Escapes des PDF auf
// und wandelt von UTF-16BE nach UTF-8. So schreibt gofpdf Text in eingebetteter Schrift, je
// Zeichen zwei Bytes.
//
// Ohne diesen Schritt träfe keine Erwartung: Im Inhaltsstrom steht „\x00G\x00e\x00z\x00\xe4…",
// und ein Test, der verlangt, dass „Gezählt" nicht gedruckt wird, bliebe auch dann grün, wenn
// es dasteht.
func Klartext(roh []byte) string {
	var b []byte
	for i := 0; i < len(roh); i++ {
		c := roh[i]
		if c != '\\' || i+1 >= len(roh) {
			b = append(b, c)
			continue
		}
		i++
		switch n := roh[i]; n {
		case 'n':
			b = append(b, '\n')
		case 'r':
			b = append(b, '\r')
		case 't':
			b = append(b, '\t')
		case '(', ')', '\\':
			b = append(b, n)
		default:
			// Ein Escape in Oktal (\050 ist die öffnende Klammer) hat bis zu drei Ziffern.
			if n < '0' || n > '7' {
				b = append(b, n)
				break
			}
			wert := int(n - '0')
			for k := 0; k < 2 && i+1 < len(roh) && roh[i+1] >= '0' && roh[i+1] <= '7'; k++ {
				i++
				wert = wert*8 + int(roh[i]-'0')
			}
			b = append(b, byte(wert))
		}
	}
	return ausUTF16(b)
}

// ausUTF16 liest Bytes als UTF-16BE. Eine ungerade Zahl von Bytes ist kaputte Eingabe; dann ist
// der rohe Text besser als keiner.
func ausUTF16(b []byte) string {
	if len(b)%2 != 0 {
		return string(b)
	}
	einheiten := make([]uint16, 0, len(b)/2)
	for i := 0; i < len(b); i += 2 {
		einheiten = append(einheiten, uint16(b[i])<<8|uint16(b[i+1]))
	}
	return string(utf16.Decode(einheiten))
}

// IstPDF prüft Signatur und Abschluss. Ein abgeschnittenes Dokument beginnt mit %PDF, hat
// aber kein %%EOF; so sähe ein Fehler bei der Ausgabe aus.
func IstPDF(t *testing.T, b []byte, was string) {
	t.Helper()
	if len(b) == 0 {
		t.Fatalf("%s: leeres Dokument", was)
	}
	if !bytes.HasPrefix(b, []byte("%PDF-")) {
		t.Fatalf("%s: fehlende PDF-Signatur, Anfang: %q", was, string(b[:min(16, len(b))]))
	}
	if !bytes.Contains(b[max(0, len(b)-1024):], []byte("%%EOF")) {
		t.Fatalf("%s: kein %%%%EOF am Ende — Dokument abgeschnitten (%d Bytes)", was, len(b))
	}
}
