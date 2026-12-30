// Package katalogdienste fragt die Katalogdienste nach den Angaben zu einem Buch: die Deutsche
// Nationalbibliothek, Google Books und OpenLibrary. Es liest ihre Antworten, schätzt aus dem Titel
// Fach und Jahrgang und legt das gefundene Cover in der lokalen Ablage ab (internal/pkg/coverablage).
//
// Das Paket formuliert keine Anweisung an die Datenbank. Wer einen Treffer speichert, ist die
// Tür, die ihn bekommt: die Maske eines Titels, die Bestellung über die ISBN, der Listenimport und
// der Abgleich der Cover.
package katalogdienste

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/coverquelle"
	"bibliothek/internal/pkg/isbnutil"
	"bibliothek/internal/pkg/safehttp"
	"bibliothek/internal/repository"
)

// MetadatenClient fragt die Katalogdienste (DNB, Google Books, OpenLibrary) über HTTP nach den
// Angaben zu einem Buch.
type MetadatenClient struct {
	httpClient *http.Client
}

// MetadatenErgebnis bündelt die gefundenen Metadaten eines Buches in einer
// einheitlichen Struktur über alle genutzten APIs hinweg.
type MetadatenErgebnis struct {
	ISBN       string `json:"isbn"`
	Titel      string `json:"title"`
	Untertitel string `json:"subtitle"`
	Autor      string `json:"author"`
	CoverURL   string `json:"coverUrl"`
	Fach       string `json:"subject"`
	// JahrgangVon und JahrgangBis nennen die Schulstufe aus dem Titel als Spanne; 0 und 0
	// heißt wie am Buch, dass keine bekannt ist (stufenAusText).
	JahrgangVon int    `json:"jahrgangVon"`
	JahrgangBis int    `json:"jahrgangBis"`
	Verlag      string `json:"verlag"`
	Jahr        string `json:"jahr"`
	// Reihe ohne Bandzählung und Sprache des Textes als deutsche Namen („Deutsch, Englisch“); leer,
	// wenn die Quelle nichts nennt.
	Reihe      string `json:"reihe"`
	Sprache    string `json:"sprache"`
	Zielgruppe string `json:"zielgruppe"` // Altersempfehlung des Verlags, z. B. "ab 10 Jahre" (DNB 653)
	// Preis ist der DNB-Ladenpreis (MARC21 020 $c) als Vorschlag. 0 = keiner ermittelbar.
	// Er gilt zum Erscheinungszeitpunkt und ist nicht der Schulpreis — die Oberflaeche
	// darf ihn nur vorschlagen, nie als erfasste Ausgabe verbuchen.
	Preis betrag.Cent `json:"preis,omitempty"`
	// Stichwoerter sind die Gattungsbegriffe (655 $a) und die freien Wörter des Verlags (653 $a ohne
	// Vorsatz) der DNB, Kandidaten für den Vorschlag der Schlagworte beim Bestellen über die ISBN
	// (repository.ladeSchlagworteAusStichwoertern). Nie gespeichert und nie ausgeliefert: Ein Satz
	// trägt bis zu 98 Wörter des Verlags, darunter Werbung („TikTok", „Must Read"); vorgeschlagen
	// wird nur, was es in der eigenen Liste gibt.
	Stichwoerter []string `json:"-"`
	// Normdaten sind die Schlagwörter der Gemeinsamen Normdatei (MARC 600–651 mit $2 gnd), ein
	// festes Vokabular ohne Werbewörter. Angeboten werden sie auch, wenn die eigene Liste sie noch
	// nicht kennt (repository.ladeSchlagworteAusNormdaten). Nie gespeichert und nie ausgeliefert.
	Normdaten []repository.Normdatenbegriff `json:"-"`
	// IstSchulbuch: Die DNB führt das Buch als Schulbuch (marcBibDaten.istSchulbuch). Ein Vorschlag für
	// das Fenster der Bestellsuche (service.BestellTreffer.LernmittelVorschlag) und für einen neuen Titel
	// in der Titelmaske (GET /api/lookup/{isbn}), nie ein Eintrag am Titel.
	IstSchulbuch bool `json:"-"`
	// CoverHindernis sagt, warum CoverURL leer blieb, obwohl eine Quelle vielleicht ein Cover hat:
	// ein CoverAusfallFehler oder ErrCoverNichtGespeichert, nil, wenn keine Quelle eins hat. Nie
	// ausgeliefert; die Tür „Cover neu holen“ macht daraus ihre Meldung.
	CoverHindernis error `json:"-"`
}

// NewMetadatenClient baut den Client mit einer Frist von 8 Sekunden, damit ein hängender Dienst
// die Anfrage nicht aufhält.
//
// Der Client kommt aus internal/pkg/safehttp und nicht mehr blank aus http.Client: Er spricht
// mit fremden Servern (DNB, Google, OpenLibrary, lobid) und lädt über dieselbe Instanz
// auch Cover herunter. Die Hostnamen-Allowlist in coverquelle.Hole prüft nur die URL,
// die WIR bilden — wohin ein erlaubter Host per Redirect weiterschickt, sah sie nicht.
// safehttp lehnt nicht-öffentliche Ziele auf Dialer-Ebene ab und damit bei jedem Hop.
func NewMetadatenClient() *MetadatenClient {
	return &MetadatenClient{
		httpClient: safehttp.NewClient(8 * time.Second),
	}
}

// SetzeHTTPClientFuerTest injiziert einen HTTP-Client mit eigenem Transport. Der Zweck
// ist ausschließlich, in Tests anderer Pakete den echten Netzzugriff zu kappen (DNB/
// Google/OpenLibrary): Innerhalb des Pakets reicht das unexportierte httpClient-Feld,
// aber ein Test der Bestellsuche in internal/service kommt sonst nur über unsafe/reflect an
// das Feld — genau die Fragilität, die bei einer Feldumbenennung still bricht. Diese
// eine exportierte Naht macht den Weg sicher und benennt ihn ehrlich.
func (c *MetadatenClient) SetzeHTTPClientFuerTest(httpClient *http.Client) {
	c.httpClient = httpClient
}

// ErrKatalogdiensteNichtErreichbar heißt: Keine der Quellen (DNB, Google, OpenLibrary) war
// erreichbar. Das ist ein Ausfall (502 beim Aufrufer), kein Fehlen eines Treffers (404); sähen
// beide gleich aus, katalogisierte die Theke bei einer Störung des WLANs Bücher von Hand, die
// längst in der DNB stehen.
var ErrKatalogdiensteNichtErreichbar = errors.New("katalogdienste (DNB, Google Books, OpenLibrary) nicht erreichbar")

// errQuelleNichtErreichbar markiert Ausfälle einer Quelle (holeInhalt): Verbindung
// gescheitert, mitten in der Antwort abgerissen oder Status ≥ 500. Alles andere — 4xx, leere Antwort, „nicht gefunden",
// unlesbare Nutzlast — heißt: Die Quelle war da, sie hatte nur nichts.
var errQuelleNichtErreichbar = errors.New("quelle nicht erreichbar")

// ErrDNBNichtErreichbar heißt: Die DNB hat nicht geantwortet (Verbindung gescheitert oder
// Status ≥ 500) — ein Ausfall, kein „kennt die ISBN nicht" (502 beim Aufrufer).
var ErrDNBNichtErreichbar = errors.New("DNB nicht erreichbar")

// ErrNichtInDerDNB heißt: Die DNB hat geantwortet und kennt die ISBN nicht.
var ErrNichtInDerDNB = errors.New("die DNB kennt diese ISBN nicht")

// errQuelleWeistAb markiert eine Antwort, mit der eine Quelle das Programm abweist, statt über das
// Buch zu antworten (holeInhalt): 403 (gesperrt), 408 und 429 (zu viele Anfragen). 408 und 429
// gehen vorüber (Google Cloud Storage, „Retry strategy“); ein anderer Status der 4xx-Reihe gilt
// wie bisher als Antwort ohne Treffer.
var errQuelleWeistAb = errors.New("quelle weist die anfrage ab")

// ErrDNBWeistAb heißt: Die DNB hat das Programm abgewiesen (errQuelleWeistAb). Es steht neben
// ErrNichtInDerDNB im Fehler: Das Formular des Titels sagt dann „kennt die ISBN nicht“, der
// Abgleich der Angaben (internal/service/angaben.go) hört auf, ohne den Titel als gefragt zu
// vermerken.
var ErrDNBWeistAb = errors.New("die DNB weist die anfrage ab")

// ErrUngueltigeISBN heißt: Die Eingabe hat nicht die Form einer ISBN; gefragt wurde niemand.
var ErrUngueltigeISBN = errors.New("ungültiges ISBN-Format")

// ErrISBNUnbekannt heißt: Jede Quelle hat geantwortet, keine kennt die ISBN. War eine Quelle
// nicht erreichbar, ist das nicht belegt, und SucheNachISBN liefert einen anderen Fehler.
var ErrISBNUnbekannt = errors.New("keine metadaten für ISBN gefunden")

// SucheDNBNachISBN fragt nur die DNB, für den Vorschlag der Schlagworte im Formular des Titels
// und beim Nachbestellen (GET /api/schlagworte/dnb-vorschlag). Schlagworte liefert keine andere
// Quelle; SucheNachISBN fragt nach der DNB auch Google Books und OpenLibrary und lädt das Cover
// herunter, für einen Vorschlag unnötig, und das anonyme Kontingent von Google für den Tag teilt
// das Programm mit allen.
func (c *MetadatenClient) SucheDNBNachISBN(kontext context.Context, isbn string) (*MetadatenErgebnis, error) {
	saubereISBN := isbnutil.OhneTrenner(isbn)
	if !isbnutil.HatForm(saubereISBN) {
		return nil, ErrUngueltigeISBN
	}
	ergebnis, fehler := c.sucheDNB(kontext, saubereISBN)
	switch {
	case errors.Is(fehler, errQuelleNichtErreichbar):
		return nil, fmt.Errorf("%w: %w", ErrDNBNichtErreichbar, fehler)
	case errors.Is(fehler, errQuelleWeistAb):
		return nil, fmt.Errorf("%w: %w: %w", ErrNichtInDerDNB, ErrDNBWeistAb, fehler)
	case fehler != nil:
		// „nicht gefunden" oder unlesbare Antwort: Die DNB war da (wie in SucheNachISBN).
		return nil, fmt.Errorf("%w: %w", ErrNichtInDerDNB, fehler)
	}
	ergebnis.passeInDieSpaltenEin()
	return ergebnis, nil
}

// SucheNachISBN iteriert der Reihe nach über verschiedene Buch-APIs (DNB, Google, OpenLibrary),
// bis für die gesuchte ISBN gültige Titel-/Autorendaten gefunden wurden.
func (c *MetadatenClient) SucheNachISBN(kontext context.Context, isbn string) (*MetadatenErgebnis, error) {
	var ergebnis *MetadatenErgebnis
	var fehler error

	// ISBN von Strichen und Leerzeichen befreien
	saubereISBN := isbnutil.OhneTrenner(isbn)

	// SSRF und Argument Injection Schutz: Nur gültige ISBN-Zeichenfolgen zulassen
	// isbnutil.HatForm nimmt einen vorab übersetzten regulären Ausdruck, statt ihn bei jedem Aufruf
	// neu zu übersetzen.
	if !isbnutil.HatForm(saubereISBN) {
		return nil, fmt.Errorf("%w: sicherheitsabbruch", ErrUngueltigeISBN)
	}

	// Der Reihe nach: DNB (beste Quelle für deutsche Schulbücher), Google, OpenLibrary.
	// Nebenbei wird gezählt, ob überhaupt eine Quelle geantwortet hat: „alle nicht
	// erreichbar" ist ein Ausfall (Sentinel → 502 beim Aufrufer), kein Nicht-Treffer.
	// google merkt sich, ob Google schon gefragt ist: Die Cover-Suche fragt es dann nicht noch
	// einmal (aufloeseCover), und war es nicht erreichbar, steht das im Hindernis des Covers.
	quellen := []struct {
		frage  func(context.Context, string) (*MetadatenErgebnis, error)
		google bool
	}{
		{c.sucheDNB, false},
		{c.sucheBeiGoogle, true},
		{c.sucheOpenLibrary, false},
	}
	erreichbar := false
	googleGefragt := false
	var letzterAusfall, googleAusfall error
	for _, quelle := range quellen {
		ergebnis, fehler = quelle.frage(kontext, saubereISBN)
		googleGefragt = googleGefragt || quelle.google
		if fehler == nil && ergebnis != nil && (ergebnis.Titel != "" || ergebnis.Autor != "") {
			return c.beendeSuche(kontext, ergebnis, saubereISBN, googleGefragt, googleAusfall), nil
		}
		if errors.Is(fehler, errQuelleNichtErreichbar) {
			letzterAusfall = fehler
			if quelle.google {
				googleAusfall = fehler
			}
			continue
		}
		// „nicht gefunden", leere Nutzlast oder unlesbare Antwort: Die Quelle war da.
		erreichbar = true
	}

	if !erreichbar {
		return nil, fmt.Errorf("%w (zuletzt: %w)", ErrKatalogdiensteNichtErreichbar, letzterAusfall)
	}
	if letzterAusfall != nil {
		return nil, fmt.Errorf("keine metadaten für ISBN gefunden, nicht jede quelle war erreichbar: %w", letzterAusfall)
	}
	return nil, ErrISBNUnbekannt
}

// beendeSuche füllt das MetadatenErgebnis mit fehlenden Informationen auf:
// automatische Kategorisierung (Fach und Schulstufe) sowie das lokal gespeicherte Cover. Gekürzt wird
// danach: Die Kategorisierung liest den ganzen Titel.
func (c *MetadatenClient) beendeSuche(kontext context.Context, ergebnis *MetadatenErgebnis, isbn string, googleGefragt bool, googleAusfall error) *MetadatenErgebnis {
	ergebnis.CoverURL, ergebnis.CoverHindernis = c.aufloeseCover(kontext, ergebnis, isbn, googleGefragt, googleAusfall)

	ergebnis.Fach, ergebnis.JahrgangVon, ergebnis.JahrgangBis = automatischeKategorisierung(ergebnis.Titel, ergebnis.Untertitel)
	ergebnis.passeInDieSpaltenEin()
	return ergebnis
}

// aufloeseCover probiert mehrere Cover-Quellen der Reihe nach durch und gibt den lokalen
// /uploads/-Pfad der ersten Quelle zurück, die tatsächlich ein dekodierbares Bild liefert.
// Liefert keine eins, gibt sie "" zurück (der Titel bleibt erhalten) und dazu, was im Weg stand:
// den ersten Ausfall einer Quelle oder, vorrangig, ein Cover, das sich nicht ablegen ließ. Ohne
// Fehler heißt "", dass keine Quelle ein Cover hat.
//
// Wir verlassen uns bewusst nicht mehr auf einen HEAD-Verfügbarkeits-Check: Eine Bot-Schranke
// kann mit HTTP 200 + HTML antworten (siehe coverFetchUserAgent), wodurch ein HEAD-200
// fälschlich „Cover vorhanden" bedeutete, die Fallback-Quellen blockierte und am Ende eine
// HTML-Seite statt eines Bildes lieferte. Stattdessen laden wir jeden Kandidaten echt herunter;
// downloadAndSaveCoverLocally akzeptiert nur dekodierbare Bilder ausreichender Größe. Ein
// fehlgeschlagener Download verwirft hier nicht mehr ein bereits gefundenes Cover.
//
// Google wird erst gefragt, wenn die Kandidaten davor nichts liefern, und gar nicht, wenn die
// Suche es schon gefragt hat (googleGefragt): Ohne Schlüssel teilt die Schule das tägliche
// Kontingent mit allen Nutzern, und ein Treffer von Google steht als Kandidat 1 schon da. War es
// bei der Suche nicht erreichbar (googleAusfall), steht das im Hindernis: Vielleicht hat es eins.
func (c *MetadatenClient) aufloeseCover(kontext context.Context, ergebnis *MetadatenErgebnis, isbn string, googleGefragt bool, googleAusfall error) (string, error) {
	// DNB und OpenLibrary werden mit der Normalform gefragt, derselben Regel wie in der
	// Datenbank: Eine zehnstellige ISBN wird nur mit richtigem Prüfzeichen dreizehnstellig.
	nummer := isbnutil.Normalform(isbn)
	var hindernis coverHindernis
	probiere := func(quelle, kandidat string) string {
		lokal, err := speichereCoverLokal(kontext, c.httpClient, quelle, kandidat, isbn)
		hindernis.merke(err)
		return lokal
	}

	// 1. Bereits aus der Metadatensuche (Google/OpenLibrary) bekanntes Cover.
	if ergebnis.CoverURL != "" && strings.HasPrefix(ergebnis.CoverURL, "http") {
		if lokal := probiere(quelleDesCovers(ergebnis.CoverURL), ergebnis.CoverURL); lokal != "" {
			return lokal, nil
		}
	}

	// 2. DNB MVB Cover (primär, beste Quelle für deutsche Schulbücher).
	if lokal := probiere("DNB", fmt.Sprintf("https://portal.dnb.de/opac/mvb/cover?isbn=%s", url.QueryEscape(nummer))); lokal != "" {
		return lokal, nil
	}

	// 3. Google Books, wenn die Metadaten von der DNB kamen (sie liefert keine Cover-URL im
	// Datensatz) und die DNB kein Cover hat.
	switch {
	case googleAusfall != nil:
		merkeGoogleAusfall(&hindernis, googleAusfall)
	case !googleGefragt:
		if adresse := c.coverAdresseVonGoogle(kontext, isbn, &hindernis); adresse != "" {
			if lokal := probiere(quelleGoogle, adresse); lokal != "" {
				return lokal, nil
			}
		}
	}

	// 4. OpenLibrary — default=false erzwingt ein echtes 404 statt eines 1×1-Platzhalters.
	if lokal := probiere("OpenLibrary", fmt.Sprintf("https://covers.openlibrary.org/b/isbn/%s-L.jpg?default=false", nummer)); lokal != "" {
		return lokal, nil
	}
	return "", hindernis.err
}

// coverAdresseVonGoogle fragt Google Books nach der Adresse eines Covers; "" heißt, es gibt
// keine. War Google nicht erreichbar, steht das als Ausfall im Hindernis.
func (c *MetadatenClient) coverAdresseVonGoogle(kontext context.Context, isbn string, hindernis *coverHindernis) string {
	gb, err := c.sucheBeiGoogle(kontext, isbn)
	if errors.Is(err, errQuelleNichtErreichbar) {
		merkeGoogleAusfall(hindernis, err)
	}
	if err != nil || gb == nil {
		return ""
	}
	return gb.CoverURL
}

// quelleGoogle nennt Google Books in Meldungen und Protokoll.
const quelleGoogle = "Google Books"

// merkeGoogleAusfall hält fest, dass Google Books nicht erreichbar war: Offen ist dann, ob es ein
// Cover hat.
func merkeGoogleAusfall(hindernis *coverHindernis, err error) {
	var verbindung *url.Error
	slog.Warn("Cover-Suche: Google Books nicht erreichbar", "fehler", err)
	hindernis.merke(&CoverAusfallFehler{Quelle: quelleGoogle, Unerreichbar: errors.As(err, &verbindung), Ursache: err})
}

// quelleDesCovers nennt die Quelle einer Cover-Adresse aus den Metadaten so, wie die Meldungen
// sie nennen. Eine solche Adresse setzen nur Google Books und OpenLibrary.
func quelleDesCovers(adresse string) string {
	if strings.Contains(adresse, "openlibrary.org") {
		return "OpenLibrary"
	}
	return quelleGoogle
}

// holeInhalt holt eine Adresse mit GET und liefert den Rumpf der Antwort.
func (c *MetadatenClient) holeInhalt(kontext context.Context, adresse string) ([]byte, error) {
	// Angefragt wird die NEU gebaute URL, nicht apiURL: Geprüft hätte url.Parse,
	// losgeschickt worden wäre der rohe String. Wo sich die beiden Parser über ein
	// Zeichen uneinig sind, geht die Anfrage an einen anderen Host als den geprüften
	// (Parsing Differential, gosec G704). Die Liste liegt in internal/pkg/coverquelle und ist
	// bewusst enger als die Cover-Liste.
	sichereURL, ok := coverquelle.SichereURL(adresse, coverquelle.MetadatenHosts)
	if !ok {
		return nil, fmt.Errorf("SSRF Schutz: Hostname ist nicht in der Whitelist: %s", adresse)
	}

	// #nosec G107 - URL aus geprüften Teilen neu gebaut (Host aus der Allowlist-Konstante)
	anfrage, fehler := http.NewRequestWithContext(kontext, http.MethodGet, sichereURL, nil)
	if fehler != nil {
		return nil, fehler
	}
	anfrage.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	antwort, fehler := c.httpClient.Do(anfrage)
	if fehler != nil {
		// Transportfehler tragen das Sentinel: Die Quelle war nicht da — der Unterschied
		// zwischen „Netz weg" (502) und „Buch unbekannt" (404) entsteht genau hier.
		return nil, fmt.Errorf("%w: %w", errQuelleNichtErreichbar, fehler)
	}
	defer func() { _ = antwort.Body.Close() }() //nolint:errcheck
	if antwort.StatusCode >= http.StatusInternalServerError {
		// 5xx: Die Quelle ist kaputt, nicht leer.
		return nil, fmt.Errorf("%w: status %d", errQuelleNichtErreichbar, antwort.StatusCode)
	}
	switch antwort.StatusCode {
	case http.StatusOK:
	case http.StatusForbidden, http.StatusRequestTimeout, http.StatusTooManyRequests:
		return nil, fmt.Errorf("%w: status %d", errQuelleWeistAb, antwort.StatusCode)
	default:
		// Ein anderer Status der 4xx-Reihe: Die Quelle hat geantwortet — das zählt als erreichbar
		// ohne Treffer.
		return nil, fmt.Errorf("status %d", antwort.StatusCode)
	}
	inhalt, fehler := io.ReadAll(io.LimitReader(antwort.Body, 2<<20)) // Max 2 MB
	if fehler != nil {
		// Abbruch oder Frist mitten im Rumpf: Eine halbe Antwort sagt nicht, dass das Buch fehlt.
		return nil, fmt.Errorf("%w: %w", errQuelleNichtErreichbar, fehler)
	}
	return inhalt, nil
}
