package portal

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/mailservice"
	"bibliothek/internal/repository"
)

// klassensatzReservierungAnfrage ist die Reservierung eines Klassensatzes aus „Mein Portal".
type klassensatzReservierungAnfrage struct {
	TitelID string `json:"titel_id" validate:"omitempty,uuid_oder_leer"`
	Klasse  string `json:"klasse"`
	Anzahl  int    `json:"anzahl"`
	Notiz   string `json:"notiz,omitempty"`
	// IdempotenzSchluessel vergibt die Oberfläche je Absenden. Ein Doppelklick schickt
	// denselben Schlüssel und legt keine zweite Reservierung an; ohne Schlüssel legt jedes
	// Absenden eine an. Er geht als UUID in die Datenbank.
	IdempotenzSchluessel string `json:"idempotency_key,omitempty" validate:"omitempty,uuid_oder_leer"`
}

// KlassensatzReservierungAnlegen nimmt die Reservierung eines Klassensatzes durch eine
// Lehrkraft an.
// POST /api/reservierungen/klassensatz
func (t *Tueren) KlassensatzReservierungAnlegen() http.HandlerFunc {
	return t.legeKlassensatzReservierungAn
}

// legeKlassensatzReservierungAn prüft Titel und Bestand und legt die Reservierung an.
func (t *Tueren) legeKlassensatzReservierungAn(w http.ResponseWriter, r *http.Request) {
	var req klassensatzReservierungAnfrage
	if !tuer.LeseAnfrage(w, r, &req) {
		return
	}
	if !pruefeKlassensatzAnfrage(w, &req) {
		return
	}

	kontoID, ok := kontoDerSitzung(w, r)
	if !ok {
		return
	}

	ctx := r.Context()
	abfragen := repository.NewReservierungsAbfragen(t.DB.Pool)

	// Ein Datenbankfehler ist kein „nicht gefunden": Sonst endete ein Verbindungsabbruch
	// als 404, und die Lehrkraft läse „Buchtitel nicht gefunden" für einen Titel, der da ist.
	vorhanden, err := abfragen.IstTitelVorhanden(ctx, req.TitelID)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}
	if !vorhanden {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, tuer.MeldungTitelNichtGefunden, nil)
		return
	}

	// Mehr Exemplare, als die Bibliothek hat oder bestellt hat, ergäben eine Aufgabe, die sich
	// nie erfüllen lässt; die Menge wird deshalb dagegen geprüft (ohne ausgesonderte).
	reservierbar, err := abfragen.ZaehleReservierbare(ctx, req.TitelID)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}
	if req.Anzahl > reservierbar {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, fmt.Sprintf("Nur %s im Bestand oder bestellt, %d lassen sich nicht reservieren", exemplarText(reservierbar), req.Anzahl), nil)
		return
	}

	id, neu, err := abfragen.LegeAn(ctx, req.TitelID, req.Klasse, req.Anzahl, leerAlsNil(req.Notiz), kontoID, leerAlsNil(req.IdempotenzSchluessel))
	if errors.Is(err, repository.ErrTitelNichtGefunden) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, tuer.MeldungTitelNichtGefunden, err)
		return
	}
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}

	// neu=false: Derselbe Idempotenz-Schlüssel lief schon durch (Doppelklick); die Antwort
	// nennt die bestehende Reservierung.
	status := "erstellt"
	if !neu {
		status = "bereits_vorhanden"
	}
	// Scheitert das Lesen, steht die Reservierung trotzdem: Die Antwort bleibt 201, davor ist
	// null, und das Portal nennt die Warteschlange, die es kennt.
	davor, err := abfragen.LadeVorgaenger(ctx, id)
	if err != nil {
		slog.Error("Warteschlange vor der neuen Reservierung nicht gelesen", "reservierung", id, "fehler", err)
		davor = nil
	}
	tuer.AntworteJSON(w, http.StatusCreated, klassensatzAngelegt{ID: id, Status: status, Davor: davor})
}

// klassensatzAngelegt ist die Antwort auf eine Reservierung. Davor nennt, wer beim Speichern
// vor ihr in der Warteschlange desselben Titels stand: Wer fast gleichzeitig reserviert hat,
// fehlt in der Warteschlange, die das Portal beim Öffnen geladen hat.
type klassensatzAngelegt struct {
	ID     string                          `json:"id"`
	Status string                          `json:"status"`
	Davor  []repository.OffeneReservierung `json:"davor"`
}

// KlassensatzReservierungen liefert der Bibliothek die Reservierungen aus den Bereichen des
// angemeldeten Kontos: die offenen in der Reihenfolge der Warteschlange, dahinter die erledigten.
// GET /api/reservierungen/klassensatz
func (t *Tueren) KlassensatzReservierungen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		kontoID, ok := kontoDerSitzung(w, r)
		if !ok {
			return
		}
		abfragen := repository.NewReservierungsAbfragen(t.DB.Pool)
		liste, err := abfragen.LadeAlle(r.Context(), kontoID)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}

		// Eine leere Liste kommt als [] an, nicht als null.
		if liste == nil {
			liste = []repository.Reservierung{}
		}

		tuer.AntworteJSON(w, http.StatusOK, liste)
	}
}

// KlassensatzReservierungenAnzahl zählt die offenen Reservierungen aus den Bereichen des
// angemeldeten Kontos für den Zähler am Menüpunkt.
// GET /api/reservierungen/klassensatz/anzahl
func (t *Tueren) KlassensatzReservierungenAnzahl() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		kontoID, ok := kontoDerSitzung(w, r)
		if !ok {
			return
		}
		abfragen := repository.NewReservierungsAbfragen(t.DB.Pool)
		anzahl, err := abfragen.ZaehleOffene(r.Context(), kontoID)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}

		tuer.AntworteJSON(w, http.StatusOK, map[string]int{"anzahl": anzahl})
	}
}

// OffeneKlassensatzReservierungen liefert die Warteschlange für das
// Kollegiums-Portal: wer vor der eigenen Reservierung steht (Titel, Klasse, Menge) —
// bewusst ohne Personendaten des Anfordernden. Eigener Endpunkt, weil die volle
// Liste (GET /api/reservierungen/klassensatz) hinter handle_requests liegt und dem
// Kollegium verschlossen bleibt.
// GET /api/reservierungen/klassensatz/offen
func (t *Tueren) OffeneKlassensatzReservierungen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		abfragen := repository.NewReservierungsAbfragen(t.DB.Pool)
		offene, err := abfragen.LadeOffene(r.Context())
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		tuer.AntworteJSON(w, http.StatusOK, offene)
	}
}

// EigeneKlassensatzReservierungen liefert der angemeldeten Lehrkraft ihre Reservierungen,
// offene und kürzlich abgeschlossene samt Notiz der Bibliothek.
// GET /api/reservierungen/klassensatz/eigene, Muster und Recht wie GET /api/anliegen/eigene.
func (t *Tueren) EigeneKlassensatzReservierungen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		kontoID, ok := kontoDerSitzung(w, r)
		if !ok {
			return
		}
		abfragen := repository.NewReservierungsAbfragen(t.DB.Pool)
		eigene, err := abfragen.LadeEigene(r.Context(), kontoID)
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		tuer.AntworteJSON(w, http.StatusOK, eigene)
	}
}

// KlassensatzReservierungErledigen schließt die Reservierung eines Klassensatzes ab.
// PUT /api/reservierungen/klassensatz/{id}/erledigen  { "notiz": "24 von 30, Rest bei der 8a" }
//
// Der Rumpf ist freiwillig (leer heißt ohne Notiz), damit ein Browser mit altem Stand der
// Oberfläche weiter abschließen kann.
func (t *Tueren) KlassensatzReservierungErledigen() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id == "" {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die Kennung fehlt", nil)
			return
		}
		notiz, ok := leseErledigtNotiz(w, r)
		if !ok {
			return
		}
		kontoID, ok := kontoDerSitzung(w, r)
		if !ok {
			return
		}

		abfragen := repository.NewReservierungsAbfragen(t.DB.Pool)
		erledigt, err := abfragen.Erledige(r.Context(), id, notiz, kontoID)
		if antworteAufNichtZustaendig(w, err) {
			return
		}
		if err != nil {
			apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
			return
		}
		if erledigt == nil {
			apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, "Reservierung nicht gefunden oder schon erledigt", nil)
			return
		}

		tuer.AntworteJSON(w, http.StatusOK, map[string]string{"mail": t.sendeBereitMail(r.Context(), erledigt)})
	}
}

// sendeBereitMail schickt der Lehrkraft die Bereit-Mail und nennt den Ausgang. Sie ist das
// Signal an die Lehrkraft; einen Menüpunkt dafür gibt es nicht. Das Abschließen gilt, auch wenn
// der Versand scheitert: Die Antwort nennt den Ausgang, und die Oberfläche bittet dann, die
// Lehrkraft selbst zu benachrichtigen. Ohne Adresse am Konto geht keine Mail.
func (t *Tueren) sendeBereitMail(ctx context.Context, erledigt *repository.ErledigteReservierung) string {
	if erledigt.AnfragendeMail == nil || !repository.IstZustellbar(*erledigt.AnfragendeMail) {
		return mailStatusKeineAdresse
	}
	if err := t.Post().Sende(ctx, mailservice.Nachricht{
		An:      *erledigt.AnfragendeMail,
		Betreff: fmt.Sprintf("Ihr Klassensatz liegt bereit: %s", erledigt.TitelName),
		Text:    klassensatzBereitText(erledigt),
		Art:     mailservice.MailartPortal,
	}); err != nil {
		slog.Error("Klassensatz-Bereit-Mail fehlgeschlagen", "empfaenger", *erledigt.AnfragendeMail, "fehler", err)
		return mailStatusFehlgeschlagen
	}
	return mailStatusVersendet
}

// kontoDerSitzung liefert das angemeldete Konto. Ohne Anmeldung ist die Antwort schon gegeben
// (401).
func kontoDerSitzung(w http.ResponseWriter, r *http.Request) (string, bool) {
	claims, ok := auth.ClaimsAusKontext(r.Context())
	if !ok {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusUnauthorized, auth.MeldungNichtAngemeldet, nil)
		return "", false
	}
	return claims.KontoID, true
}

// antworteAufNichtZustaendig lehnt das Erledigen eines Eintrags außerhalb der Bereiche des Kontos
// mit 403 und dem Weg zur Abhilfe ab; true, wenn die Antwort damit gegeben ist.
func antworteAufNichtZustaendig(w http.ResponseWriter, err error) bool {
	if !errors.Is(err, repository.ErrNichtZustaendig) {
		return false
	}
	apierrors.AntworteFehlerMitMeldung(w, http.StatusForbidden, "Für diesen Bestand ist das Konto nicht zuständig. "+
		"Das ändert unter Benutzer & Rechte, wer „Benutzer & Rechte verwalten“ darf.", err)
	return true
}

// leseErledigtNotiz liest die freiwillige Notiz aus dem Rumpf. Ohne Rumpf ist sie leer; ein
// Rumpf, der sich nicht lesen lässt, ist ein 400.
func leseErledigtNotiz(w http.ResponseWriter, r *http.Request) (string, bool) {
	var body struct {
		Notiz string `json:"notiz"`
	}
	if !tuer.LeseFreiwilligeAnfrage(w, r, &body) {
		return "", false
	}
	return kuerze(strings.TrimSpace(body.Notiz), 500), true
}

// klassensatzBereitText ist die Bereit-Mail. Sie trägt die Notiz der Lehrkraft, damit die
// Antwort der Bibliothek einen Bezug hat, und diese Antwort (Teilmenge, Abholort), wie die
// Mail zum Anliegen.
func klassensatzBereitText(e *repository.ErledigteReservierung) string {
	text := fmt.Sprintf("Ihre Klassensatz-Reservierung ist fertig zusammengestellt und liegt in der Bibliothek zur Abholung bereit.\n\n"+
		"  Titel:  %s\n  Klasse: %s\n  Anzahl: %s\n",
		e.TitelName, e.Klasse, exemplarText(e.Anzahl))
	if e.Notiz != "" {
		text += fmt.Sprintf("  Ihre Notiz: %s\n", e.Notiz)
	}
	if e.ErledigtNotiz != "" {
		text += fmt.Sprintf("\nNotiz der Bibliothek:\n  %s\n", e.ErledigtNotiz)
	}
	return text + "\nDiese Mail wurde automatisch beim Bereitstellen des Klassensatzes verschickt."
}

// pruefeKlassensatzAnfrage prüft die Pflichtfelder und setzt die Anzahl (Vorgabe 1,
// höchstens 200). Bei false ist die Fehlerantwort schon geschrieben.
func pruefeKlassensatzAnfrage(w http.ResponseWriter, req *klassensatzReservierungAnfrage) bool {
	// Klasse oder Kurs ist Freitext wie beim Anliegen; Trimmen und Kürzen übernimmt deshalb die
	// Tür.
	req.Klasse = kuerze(strings.TrimSpace(req.Klasse), 50)
	if req.TitelID == "" || req.Klasse == "" {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Bitte Titel und Klasse angeben", nil)
		return false
	}
	if req.Anzahl <= 0 {
		req.Anzahl = 1
	}
	if req.Anzahl > 200 {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Höchstens 200 Exemplare je Reservierung", nil)
		return false
	}
	return true
}

// leerAlsNil macht aus einem leeren Text einen fehlenden Wert für Spalten, die NULL erlauben.
func leerAlsNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// exemplarText nennt eine Zahl von Exemplaren in Einzahl oder Mehrzahl, für die Meldung an die
// Lehrkraft und die Bereit-Mail.
func exemplarText(n int) string {
	if n == 1 {
		return "1 Exemplar"
	}
	return fmt.Sprintf("%d Exemplare", n)
}
