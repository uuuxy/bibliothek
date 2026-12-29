package katalog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/katalogdienste"
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
)

// TitelAendern verarbeitet PUT-Anfragen für ein bestehendes Buch. Geschrieben
// werden die Felder, die der Rumpf nennt; die Maske schickt die, die sie geändert hat.
func (t *Tueren) TitelAendern() http.HandlerFunc {
	return t.aendereTitel
}

// aendereTitel ist der Rumpf von TitelAendern. Er steht auf der obersten Ebene, weil eine Closure
// für die Komplexitätsmessung als eigene Ebene zählt.
func (t *Tueren) aendereTitel(antwort http.ResponseWriter, anfrage *http.Request) {
	id, ok := titelKennungAusPfad(antwort, anfrage)
	if !ok {
		return
	}

	eingabe, felder, fehler := leseAenderung(antwort, anfrage)
	if fehler != nil {
		tuer.AntworteUnlesbar(antwort, fehler)
		return
	}

	if validierungsFehler := bereinigeTitelEingabe(&eingabe); validierungsFehler != nil {
		apierrors.AntworteFehler(antwort, http.StatusBadRequest, validierungsFehler)
		return
	}
	schlagworte, fehler := schlagworteAusAnfrage(eingabe.Schlagworte)
	if fehler != nil {
		apierrors.AntworteFehlerMitMeldung(antwort, http.StatusBadRequest, repository.MitGrund(meldungSchlagworteNichtGespeichert, fehler), nil)
		return
	}

	// Beim Ändern ist ein leerer Titel ein Fehler, kein Anlass für einen Platzhalter: Davor
	// steht ein Mensch, der das Feld geleert hat, oder ein Formular, das es nie befüllt hat.
	// Die Katalogdienste füllen hier nichts nach — sonst wartete das Speichern auf sie, und
	// in der Akte stünde, was niemand eingetragen und niemand gesehen hat.
	if slices.Contains(felder, "title") && eingabe.Titel == "" {
		apierrors.AntworteFehlerMitMeldung(antwort, http.StatusBadRequest, "Der Titel darf nicht leer sein. Beim Ändern setzt das Programm keinen Platzhalter ein.", nil)

		return
	}

	buch := repository.KatalogTitel{
		ISBN:                    eingabe.ISBN,
		Titel:                   eingabe.Titel,
		Autor:                   eingabe.Autor,
		CoverURL:                eingabe.CoverURL,
		Fach:                    eingabe.Fach,
		Zweig:                   eingabe.Schulzweig,
		IstLernmittel:           eingabe.IstLernmittel,
		ZuletztGezaehlt:         eingabe.ZaehlDatum,
		Medientyp:               eingabe.Medientyp,
		JahrgangVon:             eingabe.JahrgangVon,
		JahrgangBis:             eingabe.JahrgangBis,
		Mehrjahresband:          eingabe.Mehrjahresband,
		Untertitel:              eingabe.Untertitel,
		Auflage:                 strings.TrimSpace(eingabe.Auflage),
		Listenpreis:             eingabe.Listenpreis,
		Verlag:                  eingabe.Verlag,
		Erscheinungsjahr:        eingabe.Erscheinungsjahr,
		Reihe:                   strings.TrimSpace(eingabe.Reihe),
		Sprache:                 strings.TrimSpace(eingabe.Sprache),
		Signatur:                strings.TrimSpace(eingabe.Signatur),
		ErweiterteEigenschaften: eingabe.ErweiterteEigenschaften,
		Schlagworte:             schlagworte,
	}

	bestand := bestandsangabe(anfrage, eingabe)
	if fehler := t.titelAbfragen().AendereTitel(anfrage.Context(), id, buch, felder,
		bestand, exemplarangabe(anfrage, eingabe)); fehler != nil {
		antworteAufAenderungsfehler(antwort, id, fehler)
		return
	}
	// Trifft die Senkung ein Buch im Abholfach, wartet dessen Leser wieder.
	if bestand.IstSenkung() {
		t.MeldeAusleihAenderung("")
	}

	buch.ID = id
	tuer.AntworteJSON(antwort, http.StatusOK, t.gespeichert(anfrage.Context(), buch))
}

// leseAenderung liest den Rumpf einer Änderung: die Werte und die Namen der Felder, die er
// nennt. Ein Feld, das fehlt, bleibt am Titel, wie es ist; eines, das titelAnfrage nicht kennt,
// ist ein Fehler, sonst hielte der Aufrufer ein vertipptes Feld für gespeichert. Groß- und
// Kleinschreibung der Namen zählt nicht, wie beim Dekodieren in titelAnfrage.
func leseAenderung(antwort http.ResponseWriter, anfrage *http.Request) (titelAnfrage, []string, error) {
	var eingabe titelAnfrage
	var roh json.RawMessage
	var genannt map[string]json.RawMessage
	if fehler := tuer.DekodiereRumpf(antwort, anfrage, &roh); fehler != nil {
		return eingabe, nil, fehler
	}
	streng := json.NewDecoder(bytes.NewReader(roh))
	streng.DisallowUnknownFields()
	if fehler := streng.Decode(&eingabe); fehler != nil {
		return eingabe, nil, fehler
	}
	if fehler := json.Unmarshal(roh, &genannt); fehler != nil {
		return eingabe, nil, fehler
	}
	felder := []string{}
	for _, name := range repository.TitelFeldNamen() {
		for schluessel := range genannt {
			if strings.EqualFold(schluessel, name) {
				felder = append(felder, name)
				break
			}
		}
	}
	return eingabe, felder, nil
}

// antworteAufAenderungsfehler ordnet ein, warum ein Titel sich nicht ändern ließ: doppelte
// ISBN, veralteter Bestand, unbekannter Titel, geleerter Autor, ISBN-Format, halbe Spanne,
// Mehrjahresband ohne Spanne, kleinerer Bestand ohne Sitzung, Standort oder Hinweis ohne Exemplar
// oder zu lang, zu viele Schlagworte; alles andere 500.
func antworteAufAenderungsfehler(antwort http.ResponseWriter, id string, fehler error) {
	if errors.Is(fehler, repository.ErrISBNDoppelt) {
		schreibeDubletteISBN(antwort, fehler)
		return
	}
	if meldung, ok := meldungZurSpanne(fehler); ok {
		apierrors.AntworteFehlerMitMeldung(antwort, http.StatusBadRequest, meldung, nil)
		return
	}
	var veraltet *repository.BestandVeraltet
	if errors.As(fehler, &veraltet) {
		// Mit dem Stand in der Antwort stellt die Maske ihr Feld nach, ohne dass die
		// übrigen Eingaben verloren gehen.
		tuer.AntworteJSON(antwort, http.StatusConflict, map[string]any{
			"error":   veraltet.Meldung(),
			"bestand": veraltet.Aktuell,
		})

		return
	}
	var verliehen *repository.BestandVerliehen
	if errors.As(fehler, &verliehen) {
		apierrors.AntworteFehlerMitMeldung(antwort, http.StatusConflict, verliehen.Meldung(), nil)
		return
	}
	if errors.Is(fehler, repository.ErrTitelNichtGefunden) {
		apierrors.AntworteFehlerMitMeldung(antwort, http.StatusNotFound, "Buch nicht gefunden", nil)
		return
	}
	if errors.Is(fehler, repository.ErrAutorGeleert) {
		apierrors.AntworteFehlerMitMeldung(antwort, http.StatusBadRequest, "Der Autor darf nicht leer sein. Beim Ändern setzt das Programm keinen Platzhalter ein.", nil)

		return
	}
	if errors.Is(fehler, repository.ErrISBNFormat) {
		apierrors.AntworteFehlerMitMeldung(antwort, http.StatusBadRequest, "Die ISBN ist ungültig", nil)
		return
	}
	if errors.Is(fehler, repository.ErrStandortUngueltig) {
		apierrors.AntworteFehlerMitMeldung(antwort, http.StatusBadRequest, repository.MitGrund(meldungStandortNichtGespeichert, fehler), nil)
		return
	}
	if errors.Is(fehler, repository.ErrHinweisUngueltig) {
		apierrors.AntworteFehlerMitMeldung(antwort, http.StatusBadRequest, repository.MitGrund(meldungHinweisNichtGespeichert, fehler), nil)
		return
	}
	if errors.Is(fehler, repository.ErrSchlagwortUngueltig) {
		apierrors.AntworteFehlerMitMeldung(antwort, http.StatusBadRequest, repository.MitGrund(meldungSchlagworteNichtGespeichert, fehler), nil)
		return
	}
	if errors.Is(fehler, repository.ErrAussonderungOhneBearbeiter) {
		apierrors.AntworteFehlerMitMeldung(antwort, http.StatusUnauthorized, auth.MeldungNichtAngemeldet, nil)
		return
	}
	apierrors.AntworteFehlerMitMeldung(antwort, http.StatusInternalServerError, "buch konnte nicht aktualisiert werden", fmt.Errorf("titel ändern: %w", fehler))
}

// bestandsangabe liest aus der Eingabe, was sie zum Bestand sagt. Ohne das Feld „stock" sagt
// sie nichts (nil), und die Exemplare bleiben unangetastet. Wer speichert, nennt die Sitzung
// der Anfrage; ohne sie lehnt der Schreibpfad einen kleineren Bestand ab.
func bestandsangabe(anfrage *http.Request, eingabe titelAnfrage) *repository.Bestandsangabe {
	if eingabe.Bestand == nil {
		return nil
	}
	angabe := &repository.Bestandsangabe{Soll: *eingabe.Bestand, Gesehen: eingabe.BestandGesehen}
	if claims, ok := auth.ClaimsAusKontext(anfrage.Context()); ok {
		angabe.BearbeiterID = claims.KontoID
	}
	return angabe
}

// exemplarangabe liest aus der Eingabe, was sie zu Standort und Hinweis aller Exemplare sagt. Ohne die
// beiden Felder sagt sie nichts (nil). Wer speichert, steht mit jeder Änderung im Protokoll.
func exemplarangabe(anfrage *http.Request, eingabe titelAnfrage) *repository.Exemplarangabe {
	if eingabe.Standort == nil && eingabe.Hinweis == nil {
		return nil
	}
	angabe := &repository.Exemplarangabe{Standort: eingabe.Standort, Hinweis: eingabe.Hinweis}
	if claims, ok := auth.ClaimsAusKontext(anfrage.Context()); ok {
		angabe.BearbeiterID = claims.KontoID
	}
	return angabe
}

// bereinigeTitelEingabe entfernt Leerzeichen an den Rändern der Felder und prüft sie; der
// Fehler ist als Meldung für die Oberfläche geschrieben.
// ISBN und Mehrjahresband prüft sie nicht: Was sich ändert und was am Titel steht, weiß erst
// der Schreibpfad, der den gespeicherten Titel liest (pruefeAenderung).
func bereinigeTitelEingabe(eingabe *titelAnfrage) error {
	eingabe.ISBN = strings.TrimSpace(eingabe.ISBN)
	eingabe.Titel = strings.TrimSpace(eingabe.Titel)
	eingabe.Autor = strings.TrimSpace(eingabe.Autor)
	eingabe.CoverURL = strings.TrimSpace(eingabe.CoverURL)
	eingabe.Fach = strings.TrimSpace(eingabe.Fach)
	eingabe.Schulzweig = strings.TrimSpace(eingabe.Schulzweig)
	eingabe.Medientyp = strings.TrimSpace(eingabe.Medientyp)
	eingabe.Untertitel = strings.TrimSpace(eingabe.Untertitel)
	eingabe.Verlag = strings.TrimSpace(eingabe.Verlag)

	if fehler := pruefeBestand(eingabe.Bestand); fehler != nil {
		return fehler
	}
	if eingabe.BestandGesehen != nil && *eingabe.BestandGesehen < 0 {
		return apierrors.BadRequest("Der gesehene Bestand darf nicht negativ sein", nil)
	}
	return pruefeJahrUndPreis(eingabe)
}

// pruefeBestand prüft das Feld „Bestand" beim Anlegen und beim Ändern, bevor eine Exemplarnummer
// gezogen wird. nil heißt: nicht mitgeschickt.
func pruefeBestand(bestand *int) error {
	if bestand == nil {
		return nil
	}
	if *bestand < 0 {
		return apierrors.BadRequest("Der Bestand darf nicht negativ sein", nil)
	}
	if *bestand > repository.HoechsterBestandJeTitel {
		return apierrors.BadRequest(fmt.Sprintf("Der Bestand darf höchstens %s Exemplare betragen", betrag.Ganzzahl(repository.HoechsterBestandJeTitel)), nil)
	}
	return nil
}

// pruefeListenpreis nennt den erlaubten Bereich, bevor die Datenbank ablehnt
// (chk_listenpreis_nonneg): Sonst käme beim Ändern eine 500 und beim Anlegen „buch konnte nicht
// erstellt werden", beides ohne zu sagen, was erlaubt ist. Leer (nil) heißt „nicht erfasst" und
// ist etwas anderes als 0.
func pruefeListenpreis(preis *betrag.Cent) error {
	if preis != nil && *preis < 0 {
		return apierrors.BadRequest("Der Listenpreis darf nicht negativ sein. Leer lassen, wenn er unbekannt ist.", nil)
	}
	if preis != nil && *preis > service.HoechsterEinzelpreis {
		return apierrors.BadRequest("Der Listenpreis darf höchstens 99.999,99 € betragen", nil)
	}
	return nil
}

// pruefeJahrUndPreis prüft die beiden Felder, in die ein Scan mit dem Cursor am falschen Ort eine
// ISBN schreibt: Sie passt in keine der Spalten. Beim Jahr heißt 0 „nicht erfasst“.
func pruefeJahrUndPreis(eingabe *titelAnfrage) error {
	if eingabe.Erscheinungsjahr != 0 && !katalogdienste.IstErscheinungsjahr(eingabe.Erscheinungsjahr) {
		return apierrors.BadRequest("Das Erscheinungsjahr muss zwischen 1001 und 2099 liegen. Leer lassen, wenn es unbekannt ist.", nil)
	}
	return pruefeListenpreis(eingabe.Listenpreis)
}

// Sätze zu den beiden Regeln für die Oberfläche; die Fehlerwerte oben stehen im Log.
const (
	meldungJahrgangsSpanne = "Beim Jahrgang gehören „von“ und „bis“ zusammen oder bleiben beide leer. Beide liegen " +
		"zwischen 1 und 13, „von“ nicht über „bis“."
	meldungMehrjahresband = "Mehrjahresband nur bei einem Lernmittel und nur über mehr als einen Jahrgang, mit „bis“ " +
		"über „von“ und beiden zwischen 1 und 13"
)

// meldungZurSpanne nennt den Satz zu einem Verstoß gegen die Spanne oder den Mehrjahresband;
// ok ist false für jeden anderen Fehler.
func meldungZurSpanne(err error) (meldung string, ok bool) {
	switch {
	case errors.Is(err, repository.ErrJahrgangsSpanne):
		return meldungJahrgangsSpanne, true
	case errors.Is(err, repository.ErrMehrjahresband):
		return meldungMehrjahresband, true
	}
	return "", false
}
