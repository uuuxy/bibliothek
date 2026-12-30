package portal

import (
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/pkg/httpresp"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

// opacTrefferKopf nennt, wie viele Titel eine Katalogsuche trifft. Die Antwort zeigt
// höchstens opacGrenze davon; ohne die Zahl sähen 50 gezeigte Treffer aus wie alle. Ein
// Kopf statt eines Felds, weil die Antwort eine Liste ist, die OPAC-Seite und „Mein Portal"
// so lesen — dasselbe Muster wie X-Sperre an der Theke (internal/api/theke/eingabe.go).
const (
	opacTrefferKopf = "X-Treffer-Gesamt"
	opacGrenze      = 50
)

// OPACTitel ist ein Treffer im öffentlichen Katalog: Angaben zum Titel und der Tag, an dem er
// zurückkommt, keine zu Lesern (DSGVO).
type OPACTitel struct {
	ID         string `json:"id"`
	Titel      string `json:"titel"`
	Autor      string `json:"autor"`
	ISBN       string `json:"isbn,omitempty"`
	CoverURL   string `json:"cover_url,omitempty"`
	Reihe      string `json:"reihe,omitempty"`
	Sprache    string `json:"sprache,omitempty"` // fehlt am nur deutschen Buch
	Verfuegbar int    `json:"verfuegbar"`        // Exemplare, die gerade ausleihbar sind
	Gesamt     int    `json:"gesamt"`            // alle Exemplare
	// Vormerkbar: Ein Schüler kann es sich zurücklegen lassen oder darauf warten. Sind alle gesperrt,
	// wartete er vergeblich.
	Vormerkbar bool `json:"vormerkbar"`
	// Vorgemerkt: Keins ist verfügbar, obwohl keins verliehen ist. Was da ist, liegt für andere
	// zurück.
	Vorgemerkt bool `json:"vorgemerkt"`
	// ZurueckBis ist der Tag (JJJJ-MM-TT), bis zu dem das nächste Exemplar zurück sein soll. Er fehlt,
	// solange eins frei ist, und wenn der Tag vorbei ist.
	ZurueckBis string `json:"zurueck_bis,omitempty"`
}

// opacTitelAus bildet einen Katalogtreffer auf die Antwort des öffentlichen Katalogs ab.
func opacTitelAus(t repository.KatalogTreffer) OPACTitel {
	titel := OPACTitel{
		ID: t.ID, Titel: t.Titel, Autor: t.Autor, ISBN: t.ISBN, CoverURL: t.CoverURL,
		Reihe: t.Reihe, Sprache: t.Sprache,
		Verfuegbar: t.Verfuegbar, Gesamt: t.Gesamt,
		Vormerkbar: t.Erwartbar > 0,
		Vorgemerkt: t.Verfuegbar == 0 && t.Verliehen == 0 && t.Erwartbar > t.ImZulauf,
	}
	if t.Verfuegbar == 0 && t.ZurueckBis != nil {
		titel.ZurueckBis = t.ZurueckBis.In(schulzeit.Zone()).Format(time.DateOnly)
	}
	return titel
}

// opacListeAus bildet die Katalogtreffer auf die Antwort des öffentlichen Katalogs ab.
func opacListeAus(treffer []repository.KatalogTreffer) []OPACTitel {
	liste := make([]OPACTitel, 0, len(treffer))
	for _, eintrag := range treffer {
		liste = append(liste, opacTitelAus(eintrag))
	}
	return liste
}

// schreibeLeereTrefferliste antwortet auf eine Suche ohne Suchtext und ohne Filter.
func schreibeLeereTrefferliste(w http.ResponseWriter) {
	w.Header().Set(tuer.HeaderContentType, tuer.ContentTypeJSON)
	httpresp.Schreibe(w, []byte("[]"))
}

// opacSuchtextMax ist die längste Eingabe, mit der die öffentliche Suche die Datenbank fragt.
const opacSuchtextMax = 200

// OPACSuche sucht im öffentlichen Katalog: GET /api/public/opac/suche?q=…, ohne Anmeldung und
// deshalb ohne Angaben zu Lesern (DSGVO).
//
// Was ohne Anmeldung sichtbar ist (kein Lernmittel, mindestens ein Exemplar im Haus), steht
// genau einmal in repository.OeffentlichSichtbar — dieselbe Regel wie im Flur-Monitor. Das
// Kollegium sucht über eine eigene Tür hinter der Anmeldung (katalog_kollegium.go), die
// auch Lernmittel und bestellte Titel zeigt; die Abfrage ist dieselbe.
func (t *Tueren) OPACSuche() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		if q == "" || utf8.RuneCountInString(q) > opacSuchtextMax {
			schreibeLeereTrefferliste(w)
			return
		}

		treffer, gesamt, err := repository.FindeImKatalog(r.Context(), t.DB.Pool, repository.KatalogSuche{
			Sichtbar: repository.OeffentlichSichtbar("bt"),
			Suchtext: q,
			Grenze:   opacGrenze,
		})
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}

		w.Header().Set(opacTrefferKopf, strconv.Itoa(gesamt))
		tuer.AntworteJSON(w, http.StatusOK, opacListeAus(treffer))
	}
}

// OPACNeu liefert die Bücher, mit denen der Katalog öffnet, solange niemand sucht: die neu
// eingetroffenen des Flur-Monitors (GET /api/public/opac/neu), ohne Anmeldung wie die Suche.
func (t *Tueren) OPACNeu() http.HandlerFunc {
	return apierrors.MitFehlerantwort(func(w http.ResponseWriter, r *http.Request) error {
		neue, err := repository.NewMonitorAbfragen(t.DB.Pool).LadeNeueImKatalog(r.Context())
		if err != nil {
			return apierrors.Internal("Fehler beim Laden der neuen Bücher", err)
		}
		tuer.AntworteJSON(w, http.StatusOK, opacListeAus(neue))
		return nil
	})
}
