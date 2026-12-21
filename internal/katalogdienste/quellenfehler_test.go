package katalogdienste

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

// holeInhalt trennt „die Quelle ist kaputt" von „die Quelle kennt das Buch nicht".
//
// Am Fehlerwert errQuelleNichtErreichbar hängt die Antwort nach draußen: 502 („Netz weg, später
// noch einmal") statt 404 („Buch unbekannt, von Hand erfassen"). Wer die beiden verwechselt,
// schickt die Bibliothek bei einem Ausfall der DNB ans Abtippen oder lässt sie bei einem wirklich
// unbekannten Titel warten. Geprüft wird auch, dass ein 4xx den Fehlerwert nicht trägt.
func TestHoleInhalt_KaputteQuelleIstNichtLeer(t *testing.T) {
	antwort := func(status int) func(*http.Request) (*http.Response, error) {
		return func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewBufferString("")), Header: make(http.Header)}, nil
		}
	}
	faelle := []struct {
		name          string
		roundTrip     func(*http.Request) (*http.Response, error)
		nichtErreicht bool
		teil          string
	}{
		{"5xx: Quelle kaputt", antwort(http.StatusServiceUnavailable), true, "status 503"},
		{"5xx: die Grenze 500 gehört dazu", antwort(http.StatusInternalServerError), true, "status 500"},
		{"4xx: Quelle hat geantwortet", antwort(http.StatusNotFound), false, "status 404"},
		{"Transportfehler", func(*http.Request) (*http.Response, error) {
			return nil, errors.New("connection refused")
		}, true, "connection refused"},
		// Die Frist des Clients gilt auch für das Lesen des Rumpfs; reißt die Verbindung dabei ab,
		// war die Quelle so wenig da wie ohne Antwort.
		{"Abbruch mitten in der Antwort", func(*http.Request) (*http.Response, error) {
			rumpf := io.MultiReader(strings.NewReader("<searchRetrieveResponse"), iotest.ErrReader(io.ErrUnexpectedEOF))
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(rumpf), Header: make(http.Header)}, nil
		}, true, "unexpected EOF"},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			client := &MetadatenClient{httpClient: &http.Client{Transport: &mockTransport{roundTripFunc: f.roundTrip}}}
			_, err := client.holeInhalt(context.Background(), "https://services.dnb.de/sru/dnb")
			if err == nil {
				t.Fatal("kein Fehler")
			}
			if got := errors.Is(err, errQuelleNichtErreichbar); got != f.nichtErreicht {
				t.Errorf("errQuelleNichtErreichbar = %v, erwartet %v: %v", got, f.nichtErreicht, err)
			}
			if !strings.Contains(err.Error(), f.teil) {
				t.Errorf("Meldung nennt %q nicht: %v", f.teil, err)
			}
		})
	}
}

// aufloeseCover fragt die Quellen der Reihe nach; eine scheiternde hält die nächste nicht auf,
// und scheitern alle, bleibt das Cover leer, der Titel selbst wird trotzdem angelegt. Geprüft
// wird auch, dass die Quellen des Rückfalls wirklich gefragt wurden; sonst wäre auch ein Abbruch
// nach der ersten Quelle grün.
func TestAufloeseCover_AlleQuellenScheitern(t *testing.T) {
	var gefragt []string
	client := NewMetadatenClient()
	client.SetzeHTTPClientFuerTest(&http.Client{Transport: &mockTransport{
		roundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
			gefragt = append(gefragt, anfrage.URL.Host)
			return nil, http.ErrServerClosed
		},
	}})

	cover, hindernis := client.aufloeseCover(context.Background(), &MetadatenErgebnis{}, "9783141011540", false, nil)

	if cover != "" {
		t.Errorf("Cover %q, obwohl keine Quelle geantwortet hat", cover)
	}
	// Die erste scheiternde Quelle steht als Hindernis da: Ohne sie sagte „Cover neu holen“, es
	// gebe keins.
	var ausfall *CoverAusfallFehler
	if !errors.As(hindernis, &ausfall) || ausfall.Quelle != "DNB" || !ausfall.Unerreichbar {
		t.Errorf("Hindernis %v, erwartet: DNB nicht erreichbar", hindernis)
	}
	for _, host := range []string{"portal.dnb.de", "covers.openlibrary.org"} {
		if !strings.Contains(strings.Join(gefragt, " "), host) {
			t.Errorf("%s wurde nicht gefragt — eine scheiternde Quelle hat die Rückfallquellen verdeckt (gefragt: %v)", host, gefragt)
		}
	}
}

// Die Cover-Suche fragt mit der Normalform der Nummer (isbnutil.Normalform), der einen Regel
// für die Länge einer ISBN. Eine zehnstellige mit richtigem Prüfzeichen geht dreizehnstellig
// hinaus; eine mit falschem bleibt, wie sie ist — gerechnet führte sie auf die ISBN eines
// anderen Buchs, und dessen Cover läge dann am Titel. 3499500252 steht so am Testserver.
func TestAufloeseCover_FragtMitDerNormalform(t *testing.T) {
	faelle := []struct{ name, isbn, gefragt string }{
		{"zehnstellig, Prüfzeichen stimmt", "3866801920", "9783866801929"},
		{"zehnstellig, Prüfzeichen falsch", "3499500252", "3499500252"},
		{"dreizehnstellig", "9783141011540", "9783141011540"},
		{"zwölfstellig, keine ISBN", "012345678905", "012345678905"},
	}
	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			var adressen []string
			client := NewMetadatenClient()
			client.SetzeHTTPClientFuerTest(&http.Client{Transport: &mockTransport{
				roundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
					adressen = append(adressen, anfrage.URL.String())
					return nil, http.ErrServerClosed
				},
			}})

			if _, hindernis := client.aufloeseCover(context.Background(), &MetadatenErgebnis{}, f.isbn, false, nil); hindernis == nil {
				t.Error("kein Hindernis, obwohl keine Quelle geantwortet hat")
			}

			for _, erwartet := range []string{
				"https://portal.dnb.de/opac/mvb/cover?isbn=" + f.gefragt,
				"https://covers.openlibrary.org/b/isbn/" + f.gefragt + "-L.jpg?default=false",
			} {
				if !slices.Contains(adressen, erwartet) {
					t.Errorf("%s wurde nicht gefragt (gefragt: %v)", erwartet, adressen)
				}
			}
		})
	}
}

// War Google Books schon bei der Suche nach dem Titel nicht erreichbar, fragt die Cover-Suche es
// nicht noch einmal. Der Ausfall steht dann als Hindernis da: Sonst vermerkte der Abgleich
// NOT_FOUND und fragte nie wieder, obwohl Google vielleicht ein Cover hat.
func TestSucheNachISBN_GoogleAusfallBleibtHindernis(t *testing.T) {
	googleAnfragen := 0
	client := NewMetadatenClient()
	client.SetzeHTTPClientFuerTest(&http.Client{Transport: &mockTransport{
		roundTripFunc: func(anfrage *http.Request) (*http.Response, error) {
			status, rumpf := http.StatusNotFound, ""
			switch anfrage.URL.Host {
			case "www.googleapis.com":
				googleAnfragen++
				status = http.StatusServiceUnavailable
			case "openlibrary.org":
				status, rumpf = http.StatusOK, `{"ISBN:9783161484100":{"title":"Buch von OpenLibrary"}}`
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(rumpf)), Header: make(http.Header)}, nil
		},
	}})

	ergebnis, err := client.SucheNachISBN(context.Background(), "9783161484100")
	if err != nil {
		t.Fatalf("SucheNachISBN: %v", err)
	}
	var ausfall *CoverAusfallFehler
	if ergebnis.CoverURL != "" || !errors.As(ergebnis.CoverHindernis, &ausfall) || ausfall.Quelle != "Google Books" {
		t.Errorf("Cover %q, Hindernis %v; erwartet: kein Cover, Google Books nicht erreichbar", ergebnis.CoverURL, ergebnis.CoverHindernis)
	}
	if googleAnfragen != 1 {
		t.Errorf("%d Anfragen an Google, erwartet eine", googleAnfragen)
	}
}
