package katalogdienste

import (
	"context"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// Die Breite, auf die der Dienst kürzt, ist die der sechs Spalten.
func TestSpaltenbreite_StehtSoImSchema(t *testing.T) {
	schema, err := os.ReadFile("../../schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	_, ab, _ := strings.Cut(string(schema), "CREATE TABLE buecher_titel (")
	tabelle, _, _ := strings.Cut(ab, "\n);")
	for _, spalte := range []string{"titel", "untertitel", "autor", "verlag", "reihe", "sprache"} {
		if !regexp.MustCompile(`(?m)^\s+` + spalte + `\s+VARCHAR\(` + strconv.Itoa(spaltenbreite) + `\)`).MatchString(tabelle) {
			t.Errorf("buecher_titel.%s ist nicht VARCHAR(%d)", spalte, spaltenbreite)
		}
	}
}

// dienst antwortet als DNB oder, wenn deren Antwort leer ist, als Google Books; Cover gibt es keine.
func dienst(dnb, google string) *MetadatenClient {
	client := NewMetadatenClient()
	client.SetzeHTTPClientFuerTest(&http.Client{Transport: &mockTransport{
		roundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
			koerper := map[string]string{"services.dnb.de": dnb, "www.googleapis.com": google}[anfrage.URL.Host]
			status := http.StatusOK
			if koerper == "" {
				status = http.StatusNotFound
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(koerper)), Header: make(http.Header)}, nil
		},
	}})
	return client
}

// feld ist ein Feld eines Satzes der DNB mit einem Unterfeld je Paar aus Kennung und Wert.
func feld(tag string, paare ...string) string {
	var b strings.Builder
	b.WriteString(`<datafield tag="` + tag + `" ind1=" " ind2=" ">`)
	for i := 0; i < len(paare); i += 2 {
		b.WriteString(`<subfield code="` + paare[i] + `">` + paare[i+1] + `</subfield>`)
	}
	return b.String() + `</datafield>`
}

func dnbAntwort(felder ...string) string {
	return `<searchRetrieveResponse xmlns="http://www.loc.gov/zing/srw/"><records><record><recordData>
		<record xmlns="http://www.loc.gov/MARC21/slim">` + strings.Join(felder, "") + `</record>
		</recordData></record></records></searchRetrieveResponse>`
}

// Was ein Dienst nennt, passt in die Spalten des Katalogs. Der Titel endet gekürzt, denn ohne ihn
// gäbe es das Buch nicht; eine andere Angabe, die zu lang ist, bleibt draußen. Fach und Jahrgang liest
// die Suche aus dem ganzen Titel, hier aus seinem Ende.
func TestSucheNachISBN_PasstInDieSpalten(t *testing.T) {
	zuLang := strings.Repeat("ü", spaltenbreite+1)
	// Mit zwei Leerzeichen in Folge; die Datenbank speichert eins.
	genau, genauRoh := strings.Repeat("ü", spaltenbreite-2)+" ü", strings.Repeat("ü", spaltenbreite-2)+"  ü"
	werbung := strings.Repeat("Übung ", 50) + "Mathematik Klasse 7"
	// Die Reihe heißt unten anders als der Verlag; eine gleichnamige lässt schon der Leser der DNB weg.

	faelle := []struct {
		name, dnb, google string
		erwartet          MetadatenErgebnis
	}{
		{
			name:     "langer Zusatz zum Titel",
			dnb:      dnbAntwort(feld("100", "a", "Muster, Erika"), feld("245", "a", "Musterkartei", "b", werbung)),
			erwartet: MetadatenErgebnis{Titel: string([]rune("Musterkartei " + werbung)[:spaltenbreite-1]) + "…", Autor: "Muster, Erika", Fach: "Mathematik", JahrgangVon: 7, JahrgangBis: 7},
		},
		{
			name: "die übrigen Angaben zu lang",
			dnb: dnbAntwort(feld("100", "a", zuLang), feld("245", "a", "Wolkenkind"), feld("264", "b", zuLang),
				feld("490", "a", strings.Repeat("ö", spaltenbreite+1))),
			erwartet: MetadatenErgebnis{Titel: "Wolkenkind"},
		},
		{
			name: "genau so breit wie die Spalte",
			dnb: dnbAntwort(feld("100", "a", genauRoh), feld("245", "a", genauRoh), feld("264", "b", genauRoh),
				feld("490", "a", strings.ReplaceAll(genauRoh, "ü", "ö"))),
			erwartet: MetadatenErgebnis{Titel: genau, Autor: genau, Verlag: genau, Reihe: strings.ReplaceAll(genau, "ü", "ö")},
		},
		{
			name:     "langer Untertitel von Google",
			google:   `{"items":[{"volumeInfo":{"title":"Wolkenkind","subtitle":"` + zuLang + `","authors":["Muster, Erika"]}}]}`,
			erwartet: MetadatenErgebnis{Titel: "Wolkenkind", Autor: "Muster, Erika"},
		},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			treffer, err := dienst(f.dnb, f.google).SucheNachISBN(context.Background(), "9783161484100")
			if err != nil {
				t.Fatal(err)
			}
			for _, a := range []struct{ name, ist, soll string }{
				{"Titel", treffer.Titel, f.erwartet.Titel}, {"Untertitel", treffer.Untertitel, f.erwartet.Untertitel},
				{"Autor", treffer.Autor, f.erwartet.Autor}, {"Verlag", treffer.Verlag, f.erwartet.Verlag},
				{"Reihe", treffer.Reihe, f.erwartet.Reihe}, {"Fach", treffer.Fach, f.erwartet.Fach},
			} {
				if a.ist != a.soll {
					t.Errorf("%s mit %d Zeichen: %q, erwartet %q", a.name, utf8.RuneCountInString(a.ist), a.ist, a.soll)
				}
			}
			if treffer.JahrgangVon != f.erwartet.JahrgangVon || treffer.JahrgangBis != f.erwartet.JahrgangBis {
				t.Errorf("Jahrgang %d bis %d, erwartet %d bis %d", treffer.JahrgangVon, treffer.JahrgangBis, f.erwartet.JahrgangVon, f.erwartet.JahrgangBis)
			}
		})
	}
}
