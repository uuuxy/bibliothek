package pdf

import (
	"fmt"
	"time"

	"github.com/phpdave11/gofpdf"
)

// zeichneBestandsbuchFuss setzt unter jede Seite beider Bücher Titel, Zeitraum und „Seite x von
// y“: Am abgehefteten Blatt sieht man, ob eine Seite fehlt. Der Leitfaden Lernmittelfreiheit
// (11.5) verlangt den Ausdruck „fortlaufend paginiert"; über alle Ausdrucke hinweg wird nicht
// gezählt (FACHKONZEPT §20).
func zeichneBestandsbuchFuss(p *gofpdf.Fpdf, tr func(string) string, titel string, von, bis time.Time) {
	zeichneBlattFuss(p, tr, 1, fmt.Sprintf("%s · %s–%s", titel, von.Format(datumsformat), bis.Format(datumsformat)))
}

// zeichneBestandsbuchKopf setzt den Kopf beider Bücher: Schule, Datum, Titel, Zeitraum.
func zeichneBestandsbuchKopf(p *gofpdf.Fpdf, tr func(string) string, titel string, von, bis time.Time, schule SchuleInfo) {
	zeichneBlattKopf(p, tr, schule, titel, fmt.Sprintf("Zeitraum: %s bis %s", von.Format(datumsformat), bis.Format(datumsformat)))
}
