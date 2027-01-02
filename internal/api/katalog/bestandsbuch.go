package katalog

import (
	"context"
	"net/http"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

// Die Abschnitte eines Bestandsnachweises: ein Ort für Reihenfolge und Überschriften.
//
// Zugangs- und Abgangsbuch zeigen ihre Zeilen getrennt nach Topf, weil die Finanzen von Land
// und Schulträger getrennt geführt werden (docs/FACHKONZEPT.md §7). Beide Bücher gibt
// es zweimal, auf dem Bildschirm und als Blatt. Der Server baut die Abschnitte samt Überschrift
// (mitteltopf.Beschriftung), damit Ausdruck und Bildschirm für denselben Topf dasselbe Wort
// tragen.

// topfAbschnitt ist der Teil eines Bestandsnachweises, der zu einem Topf gehört.
type topfAbschnitt[T any] struct {
	// Topf ist der gespeicherte Wert ('land', 'schultraeger', 'spende', '' = ohne Zuordnung).
	Topf string `json:"topf"`
	// Titel ist die Überschrift, wie ein Mensch sie liest.
	Titel string `json:"titel"`
	// Exemplare zählt die Exemplare des Abschnitts. Eine Zeile kann mehrere tragen
	// (internal/bestandsbuch); Überschrift, Filter und Summe zählen Exemplare.
	Exemplare int `json:"exemplare"`
	Zeilen    []T `json:"zeilen"`
}

// abschnitteAus gruppiert Zeilen nach Topf, in der Reihenfolge, die im ganzen Programm gilt
// (mitteltopf.Reihenfolge: Lernmittel zuerst, dann die Schülerbücherei und die Spende, zuletzt
// ohne Zuordnung).
//
// Die drei echten Töpfe stehen immer da, auch leer: Der Bildschirm zeigt jeden Abschnitt als
// Feld mit seiner Zahl, und die Null sagt, dass nichts kam oder ging; ein fehlendes Feld sähe
// nach einem Filterfehler aus. Der Ausdruck überspringt die leeren, weil ein Blatt zum
// Abheften keine Überschrift ohne Inhalt tragen soll.
//
// „Ohne Zuordnung" erscheint nur, wenn es solche Zeilen gibt. Beim Abgangsbuch kann es sie
// nicht geben (repository.ExemplarTopfSQL endet in der Faustregel aus dem Titel und hat immer
// eine Antwort), beim Zugangsbuch schon: Ein Exemplar ohne Eigentum am Exemplar und ohne
// Bestellung trägt keinen Beleg darüber, aus welchem Geld es bezahlt wurde, und geraten wird
// das nicht (repository.exemplarTopfBelegtSQL).
func abschnitteAus[T any](zeilen []T, topfVon func(T) string, anzahl func(T) int) []topfAbschnitt[T] {
	nach := map[string][]T{}
	for _, z := range zeilen {
		topf := topfVon(z)
		nach[topf] = append(nach[topf], z)
	}
	aus := make([]topfAbschnitt[T], 0, len(mitteltopf.Reihenfolge()))
	for _, topf := range mitteltopf.Reihenfolge() {
		if topf == "" && len(nach[topf]) == 0 {
			continue
		}
		zeilenDesTopfs := nach[topf]
		if zeilenDesTopfs == nil {
			zeilenDesTopfs = []T{}
		}
		exemplare := 0
		for _, z := range zeilenDesTopfs {
			exemplare += anzahl(z)
		}
		aus = append(aus, topfAbschnitt[T]{Topf: topf, Titel: mitteltopf.Beschriftung(topf), Exemplare: exemplare, Zeilen: zeilenDesTopfs})
	}
	return aus
}

// meldungZeitraumUeberEinJahr lehnt einen Zeitraum ab, der länger ist als ein Jahr.
const meldungZeitraumUeberEinJahr = "Der Zeitraum darf höchstens ein Jahr umfassen"

// bestandsbuchZeitraum liest von und bis aus der Anfrage; fehlt eines, gilt der Zeitraum, den
// vorgabe zu heute liefert: beim Zugangsbuch das vorige Schulhalbjahr (schulzeit.VorigesHalbjahr),
// beim Abgangsbuch das laufende (schulzeit.Halbjahr), je mit den Stichtagen 15.3. und 15.9.
//
// Eine Stelle für beide Bücher und für beide Türen jedes Buchs (Bildschirm und Blatt): Zwei
// Auslegungen eines Halbjahres ergäben einen Ausdruck, der einen anderen Zeitraum abdeckt als
// die Liste, aus der er entstand.
//
// Ein Zeitraum umfasst höchstens ein Jahr, „bis" eingeschlossen: Jede Zeile steht in der Antwort,
// weil jemand den Nachweis unterschreibt und eine fehlende Zeile seine Zahl änderte. Mehrere
// Jahre gehen als mehrere Ausdrucke.
func bestandsbuchZeitraum(r *http.Request, vorgabe func(time.Time) (time.Time, time.Time)) (von, bis time.Time, err error) {
	von, bis = vorgabe(schulzeit.Jetzt())
	lies := func(schluessel string, ziel *time.Time) error {
		roh := r.URL.Query().Get(schluessel)
		if roh == "" {
			return nil
		}
		tag, fehler := schulzeit.Kalendertag(roh)
		if fehler != nil {
			if schluessel == "von" {
				return apierrors.BadRequest(tuer.MeldungAnfangKeinDatum, fehler)
			}
			return apierrors.BadRequest(tuer.MeldungEndeKeinDatum, fehler)
		}
		*ziel = tag
		return nil
	}
	if err = lies("von", &von); err != nil {
		return von, bis, err
	}
	if err = lies("bis", &bis); err != nil {
		return von, bis, err
	}
	if bis.Before(von) {
		return von, bis, apierrors.BadRequest("Das Ende des Zeitraums liegt vor seinem Anfang", nil)
	}
	if !bis.Before(von.AddDate(1, 0, 0)) {
		return von, bis, apierrors.BadRequest(meldungZeitraumUeberEinJahr, nil)
	}
	return von, bis, nil
}

// kuerzeAufTopf behält vom Buch den Topf, auf den der Bildschirm gefiltert ist (?topf=, der leere
// Wert ist „ohne Zuordnung“), und nennt seine Exemplare als Gesamtzahl; ohne den Parameter bleibt
// das ganze Buch. Der Ausdruck folgt so der Wahl, wie jeder andere Druckknopf dem Filter seiner
// Liste. Fehlt der Abschnitt („ohne Zuordnung“ ohne Zeilen), bleibt das Blatt leer und sagt das.
func kuerzeAufTopf[T any](r *http.Request, abschnitte []topfAbschnitt[T], gesamt int) ([]topfAbschnitt[T], int, error) {
	abfrage := r.URL.Query()
	if !abfrage.Has("topf") {
		return abschnitte, gesamt, nil
	}
	topf := abfrage.Get("topf")
	if topf != "" && !mitteltopf.IstGueltig(topf) {
		return nil, 0, apierrors.BadRequest("Diesen Topf gibt es nicht", nil)
	}
	for _, abschnitt := range abschnitte {
		if abschnitt.Topf == topf {
			return []topfAbschnitt[T]{abschnitt}, abschnitt.Exemplare, nil
		}
	}
	return []topfAbschnitt[T]{}, 0, nil
}

// antworteBestandsbuchBlatt druckt ein geladenes Bestandsbuch als Blatt und zeigt es im Tab. Zugangs-
// und Abgangsbuch unterscheiden sich nur im Namen, im Zeitraum und in zeichne.
func (t *Tueren) antworteBestandsbuchBlatt(ctx context.Context, w http.ResponseWriter, name string,
	von, bis time.Time, zeichne func(pdf.SchuleInfo) ([]byte, error)) error {
	zeitraum := von.Format(tuer.DatumsformatISO) + "_bis_" + bis.Format(tuer.DatumsformatISO)
	return t.antworteNachweisBlatt(ctx, w, name, zeitraum, zeichne)
}

// antworteNachweisBlatt druckt einen Nachweis mit dem Kopf der Schule und zeigt ihn im Tab; stand ist der
// Tag oder der Zeitraum im Dateinamen.
func (t *Tueren) antworteNachweisBlatt(ctx context.Context, w http.ResponseWriter, name, stand string,
	zeichne func(pdf.SchuleInfo) ([]byte, error)) error {
	einst, err := repository.NewEinstellungsAbfragen(t.DB.Pool).Lade(ctx)
	if err != nil {
		return apierrors.Internal(tuer.MeldungEinstellungenUnlesbar, err)
	}
	blatt, err := zeichne(tuer.SchuleAus(einst))
	if err != nil {
		return apierrors.Internal(name+" konnte nicht gedruckt werden", err)
	}
	tuer.AntworteDatei(w, tuer.ContentTypePDF, tuer.Zeigen, name+"_"+stand+".pdf", blatt)
	return nil
}
