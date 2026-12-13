package adressabgleich

import "strings"

// Name ist der Name einer Person, wie eine andere Quelle ihn schreibt, etwa die LUSD.
type Name struct{ Nachname, Vorname string }

// FindeKonten sucht zu jedem Namen das Konto der Person, in denselben drei Stufen wie
// BerechneZuordnung. Ein Name ohne sicheren Treffer fehlt im Ergebnis. Die Regeln:
//   - Die erste Stufe, auf der irgendein Konto passt, entscheidet, auch ein inaktives: Sonst bekäme
//     die Kollegin mit dem ähnlichen Namen, was der genannten gehört.
//   - Auf dieser Stufe muss genau ein Konto aktiv sein und eine Adresse der Schule (schulDomain)
//     tragen. Den Namen eines Kontos, das niemand freigeschaltet hat, hat auch niemand geprüft.
//   - Ein zweites Konto darf dort nur dieselbe Person sein. Trägt es einen anderen Namen (zwei
//     Doppelnamen mit einem gemeinsamen Teil), kann es das gemeinte sein, auch stillgelegt.
//   - Passen zwei verschiedene Namen auf dasselbe Konto, bekommt es der mit der strengeren Stufe, bei
//     gleicher Stufe keiner.
func FindeKonten(gesucht []Name, konten []Konto, schulDomain string) map[Name]Konto {
	schulDomain = "@" + strings.TrimPrefix(strings.ToLower(strings.TrimSpace(schulDomain)), "@")
	kontoNamen, brauchbar := make([]namen, len(konten)), make([]bool, len(konten))
	for i, k := range konten {
		_, anDerSchule := schuladresse([]string{k.Email}, schulDomain)
		kontoNamen[i], brauchbar[i] = namenAus(k.Nachname, k.Vorname), k.Aktiv && anDerSchule
	}

	treffer := map[Name]kontoTreffer{}
	for _, name := range gesucht {
		if t, ok := findeKonto(namenAus(name.Nachname, name.Vorname), kontoNamen, brauchbar); ok {
			treffer[name] = t
		}
	}
	ergebnis := map[Name]Konto{}
	for name, t := range treffer {
		if !t.istStrittig(treffer) {
			ergebnis[name] = konten[t.konto]
		}
	}
	return ergebnis
}

// kontoTreffer ist das Konto zu einem Namen (Stelle in der Liste) und die Stufe, auf der es passt.
type kontoTreffer struct {
	gesucht string // der gesuchte Name (namen.genau)
	konto   int
	stufe   int
}

func findeKonto(gesucht namen, kontoNamen []namen, brauchbar []bool) (kontoTreffer, bool) {
	if !gesucht.vollstaendig() {
		return kontoTreffer{}, false
	}
	for stufe := range anzahlStufen {
		var passende []namen
		brauchbare, einePerson := 0, true
		treffer := kontoTreffer{gesucht: gesucht.genau, stufe: stufe}
		for i, k := range kontoNamen {
			if !k.vollstaendig() || !passt(stufe, k, gesucht) {
				continue
			}
			passende = append(passende, k)
			einePerson = einePerson && passt(stufeTolerant, k, passende[0])
			if brauchbar[i] {
				brauchbare++
				treffer.konto = i
			}
		}
		if len(passende) > 0 {
			return treffer, brauchbare == 1 && einePerson
		}
	}
	return kontoTreffer{}, false
}

// istStrittig sagt, ob ein anderer Name dasselbe Konto trifft, auf derselben oder einer strengeren
// Stufe.
func (t kontoTreffer) istStrittig(alle map[Name]kontoTreffer) bool {
	for _, anderer := range alle {
		if anderer.konto == t.konto && anderer.gesucht != t.gesucht && anderer.stufe <= t.stufe {
			return true
		}
	}
	return false
}

// IstAnderePerson sagt, ob ein Konto sicher jemand anderem gehört als der Person mit diesem Namen:
// Weder der erste Vorname noch ein Teil des Nachnamens ist gleich. Ein Rufname oder ein neuer
// Nachname lässt es offen und zählt deshalb nicht.
func IstAnderePerson(name Name, konto Konto) bool {
	gesucht, gefunden := namenAus(name.Nachname, name.Vorname), namenAus(konto.Nachname, konto.Vorname)
	return gesucht.vollstaendig() && gefunden.vollstaendig() &&
		gesucht.vorname != gefunden.vorname && !teilenEinenTeil(gesucht.teile, gefunden.teile)
}
