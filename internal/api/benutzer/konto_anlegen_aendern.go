package benutzer

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/pkg/httpresp"
	"bibliothek/internal/repository"
)

// kontoPflege sind die Abfragen, mit denen Anlegen und Ändern ein Konto prüfen und schreiben
// (repository.KontoAbfragen). Die Tests der Rechtetrennung setzen eine Attrappe ein.
type kontoPflege interface {
	// IstEmailVergeben meldet, ob eine Adresse schon zu einem Konto gehört; ausserID nimmt das
	// Konto aus, das gerade bearbeitet wird.
	IstEmailVergeben(ctx context.Context, email string, ausserID string) (bool, error)
	// IstLDAPKennungVergeben meldet, ob eine LDAP-Kennung schon als Kennung oder E-Mail zu einem
	// anderen Konto gehört.
	IstLDAPKennungVergeben(ctx context.Context, kennung string, ausserID string) (bool, error)
	// IstAusweisnummerVergeben meldet, ob eine Ausweisnummer schon vergeben ist; die Leserzeile
	// des Kontos ausserID zählt nicht mit.
	IstAusweisnummerVergeben(ctx context.Context, ausweisnummer string, ausserID string) (bool, error)
	// HatLeserzeileOhneKonto meldet, ob ein Kollege dieses Namens schon eine Leserzeile ohne
	// Konto hat.
	HatLeserzeileOhneKonto(ctx context.Context, vorname, nachname string) (bool, error)
	// LegeAn legt ein Konto samt Leserzeile an und liefert seine ID.
	LegeAn(ctx context.Context, neu repository.KontoNeu) (string, error)
	// Aendere ändert die genannten Felder eines Kontos und liefert seinen Stand danach;
	// repository.ErrKontoNichtGefunden, wenn es das Konto nicht gibt.
	Aendere(ctx context.Context, p repository.KontoAenderung) (repository.KontoStand, error)
	// LadeRolle liefert die gespeicherte Rolle eines Kontos in Großschreibung; ohne Treffer ("",
	// nil). Die Rolle aus dem Rumpf der Anfrage taugt dafür nicht: Wer das Konto eines Admins
	// bearbeitet, schickt selbst mit, welche Rolle daraus werden soll. Ob das Ziel jetzt ein
	// Admin ist und die Bearbeitung damit Admin-Rechte verlangt, steht nur in der Datenbank.
	LadeRolle(ctx context.Context, id string) (string, error)
}

// kontoAnlegenAnfrage nennt die Angaben eines neuen Kontos.
type kontoAnlegenAnfrage struct {
	BarcodeID string `json:"barcode_id"`
	Vorname   string `json:"vorname" validate:"required"`
	Nachname  string `json:"nachname" validate:"required"`
	Email     string `json:"email" validate:"required,email"`
	Rolle     string `json:"rolle" validate:"required"`
	// Anmeldeverfahren fehlt oder ist "imap" oder "ldap"; LDAPKennung braucht nur LDAP.
	Anmeldeverfahren string `json:"anmeldeverfahren"`
	LDAPKennung      string `json:"ldap_kennung"`
	// Zustaendig fehlt oder nennt die Bereiche (repository.Bereiche); ohne Angabe ist das Konto
	// für alle zuständig.
	Zustaendig []string `json:"zustaendig"`
}

// KontoAnlegen legt ein Konto an. Ein Passwort gibt es nicht: Es prüft der Mailserver der Schule
// (IMAP) oder der Verzeichnisdienst (LDAP).
func (t *Tueren) KontoAnlegen(kontoAbfragen kontoPflege) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t.legeKontoAn(w, r, kontoAbfragen)
	}
}

// legeKontoAn prüft Rolle, Adresse und Ausweis, legt das Konto an und protokolliert es.
func (t *Tueren) legeKontoAn(w http.ResponseWriter, r *http.Request, kontoAbfragen kontoPflege) {
	var req kontoAnlegenAnfrage
	if !tuer.LeseAnfrage(w, r, &req) {
		return
	}

	// `validate:"required"` lässt ein Feld aus Leerzeichen durch; es zählt wie beim Ändern als leer.
	if !pruefeGenanntePflichtfelder(w, &req.Vorname, &req.Nachname, &req.Email, &req.Rolle) {
		return
	}

	rolle, bekannt := normalisiereRolle(req.Rolle)
	if !bekannt {
		apierrors.AntworteFeldFehler(w, http.StatusBadRequest, "rolle", meldungRolleUnbekannt, nil)
		return
	}
	zustaendig, ok := ordneZustaendig(w, req.Zustaendig)
	if !ok {
		return
	}

	// Einen Administrator darf nur ein Administrator anlegen (siehe admin_schutz.go).
	if !pruefeAdminVergabe(w, r, req.Rolle) {
		return
	}

	ctx := r.Context()

	if !pruefeEmailEindeutig(ctx, w, kontoAbfragen, req.Email, "") {
		return
	}
	if !pruefeKeineLeserzeileOhneKonto(ctx, w, kontoAbfragen, req.Vorname, req.Nachname) {
		return
	}

	verfahren, kennung, ok := pruefeAnmeldeverfahren(ctx, w, kontoAbfragen, anmeldePruefung{
		verfahren: &req.Anmeldeverfahren, kennung: &req.LDAPKennung, neu: true,
	})
	if !ok {
		return
	}

	nummer, ok := pruefeAusweisnummerEindeutig(ctx, w, kontoAbfragen, ausweisPruefung{
		nummer:          req.BarcodeID,
		ausgenommeneID:  "",
		konfliktmeldung: meldungAusweisnummerVergeben,
	})
	if !ok {
		return
	}

	// Die Leserzeile — und damit der Platz für Ausweis und Ausleihen — entsteht dabei
	// von selbst (Trigger trg_benutzer_hat_leserzeile).
	kontoID, err := kontoAbfragen.LegeAn(ctx, repository.KontoNeu{
		Vorname: req.Vorname, Nachname: req.Nachname, Email: req.Email, Rolle: rolle,
		Anmeldeverfahren: *verfahren, LDAPKennung: deref(kennung), Ausweisnummer: nummer,
		Zustaendig: zustaendig,
	})
	if err != nil {
		if meldeAusweisKollision(w, err) || meldeLDAPKennungFehler(w, err) || meldeEmailKollision(w, err) {
			return
		}
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}

	t.ProtokolliereKontoAnlage(r.Context(), tuer.KontoAnlage{
		KontoID: kontoID, Email: req.Email, Rolle: rolle, Vorname: req.Vorname, Nachname: req.Nachname,
		Anmeldeverfahren: *verfahren, LDAPKennung: deref(kennung), Zustaendig: zustaendig,
	})

	w.Header().Set(tuer.HeaderContentType, tuer.ContentTypeJSON)
	httpresp.Schreibe(w, []byte(`{"status":"success"}`))
}

// kontoAendernAnfrage nennt, was an einem Konto geändert wird. Ein fehlendes Feld bleibt, wie es
// ist: Die Maske schickt nur, was sie seit dem Öffnen geändert hat, damit sie nichts
// überschreibt, was ein anderer Platz inzwischen gespeichert hat. Ein Passwort gibt es hier
// nicht; es prüft der Mailserver der Schule (IMAP) oder der Verzeichnisdienst (LDAP).
type kontoAendernAnfrage struct {
	BarcodeID        *string `json:"barcode_id"`
	Vorname          *string `json:"vorname"`
	Nachname         *string `json:"nachname"`
	Email            *string `json:"email" validate:"omitempty,email"`
	Rolle            *string `json:"rolle"`
	Aktiv            *bool   `json:"aktiv"`
	Anmeldeverfahren *string `json:"anmeldeverfahren"`
	LDAPKennung      *string `json:"ldap_kennung"`
	// Zustaendig nil (fehlt oder null) lässt die Bereiche stehen.
	Zustaendig []string `json:"zustaendig"`
}

// KontoAendern ändert Name, E-Mail, Ausweisnummer, Rolle, „aktiv", das Anmeldeverfahren oder
// die Bereiche, für die ein Konto zuständig ist.
func (t *Tueren) KontoAendern(kontoAbfragen kontoPflege) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t.aendereKonto(w, r, kontoAbfragen)
	}
}

// aendereKonto prüft die Schutzregeln vor jedem Schreibzugriff, ändert das Konto und
// protokolliert es.
func (t *Tueren) aendereKonto(w http.ResponseWriter, r *http.Request, kontoAbfragen kontoPflege) {
	id := r.PathValue("id")
	if id == "" {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, "Die Kennung des Kontos fehlt", nil)
		return
	}

	var req kontoAendernAnfrage
	// Streng: Ein vertippter Feldname nennte sonst nichts, und die Tür meldete Erfolg, ohne zu
	// schreiben („aktive" statt „aktiv" ließe ein Konto freigeschaltet).
	if !tuer.LeseAnfrageStreng(w, r, &req) {
		return
	}
	if !pruefeGenanntePflichtfelder(w, req.Vorname, req.Nachname, req.Email, req.Rolle) {
		return
	}

	ctx := r.Context()
	if req.nenntNichts() {
		antworteOhneKontoAenderung(ctx, w, kontoAbfragen, id)
		return
	}

	// Reihenfolge ist Absicht: erst die eigene Rolle/Aktivierung schützen, dann die
	// Vergabe der Admin-Rolle, dann den Schutz bestehender Admin-Konten. Alle drei
	// laufen vor jedem Schreibzugriff (siehe admin_schutz.go).
	if !pruefeSelbstschutz(w, r, id, req) {
		return
	}
	if req.Rolle != nil && !pruefeAdminVergabe(w, r, *req.Rolle) {
		return
	}
	if !pruefeAdminZiel(ctx, w, r, kontoAbfragen, id) {
		return
	}

	aenderung, ok := kontoAenderungAus(ctx, w, kontoAbfragen, id, req)
	if !ok {
		return
	}
	if claims, ok := auth.ClaimsAusKontext(ctx); ok {
		aenderung.SitzungBehalten = claims.SitzungID
	}
	stand, err := kontoAbfragen.Aendere(ctx, aenderung)
	if err != nil {
		// Kein Protokolleintrag und kein Leeren des Rechte-Caches für eine Änderung, die nie
		// stattfand.
		antworteAufKontoAenderungsfehler(w, err)
		return
	}

	// Konten und Rollen stehen im Protokoll, damit sich feststellen lässt, wer ein Konto wann
	// angelegt oder geändert hat. Der Eintrag nennt den Stand nach der Änderung, auch für
	// Felder, die der Rumpf nicht nannte. Die LDAP-Kennung steht dabei wie die E-Mail: Beide
	// öffnen das Konto.
	details := map[string]any{
		"ziel_id": id, "email": stand.Email, "rolle": stand.Rolle, "aktiv": stand.Aktiv,
		"anmeldeverfahren": stand.Anmeldeverfahren, "zustaendig": stand.Zustaendig,
	}
	if stand.LDAPKennung != "" {
		details["ldap_kennung"] = stand.LDAPKennung
	}
	t.ProtokolliereVerwaltung(r.Context(), "USER_UPDATE", details)

	t.Rechte.Leere()

	w.Header().Set(tuer.HeaderContentType, tuer.ContentTypeJSON)
	httpresp.Schreibe(w, []byte(`{"status":"success"}`))
}

// nenntNichts sagt, ob der Rumpf kein Feld des Kontos nennt.
func (a kontoAendernAnfrage) nenntNichts() bool {
	return a.BarcodeID == nil && a.Vorname == nil && a.Nachname == nil &&
		a.Email == nil && a.Rolle == nil && a.Aktiv == nil &&
		a.Anmeldeverfahren == nil && a.LDAPKennung == nil && a.Zustaendig == nil
}

// pruefeGenanntePflichtfelder lehnt ein genanntes, aber leeres Pflichtfeld ab, auch eins aus
// Leerzeichen; nil heißt nicht genannt. Vorname, Nachname, E-Mail und Rolle lassen sich ändern,
// nicht leeren. Die Antwort nennt das Feld, damit der Satz dort steht.
func pruefeGenanntePflichtfelder(w http.ResponseWriter, vorname, nachname, email, rolle *string) bool {
	for _, pflicht := range []struct {
		feld, meldung string
		wert          *string
	}{
		{"vorname", "Bitte einen Vornamen eintragen", vorname},
		{"nachname", "Bitte einen Nachnamen eintragen", nachname},
		{"email", "Bitte eine E-Mail-Adresse eintragen", email},
		{"rolle", "Bitte eine Rolle wählen", rolle},
	} {
		if pflicht.wert != nil && strings.TrimSpace(*pflicht.wert) == "" {
			apierrors.AntworteFeldFehler(w, http.StatusBadRequest, pflicht.feld, pflicht.meldung, nil)
			return false
		}
	}
	return true
}

// antworteOhneKontoAenderung beantwortet einen Rumpf, der nichts nennt: nichts geschrieben,
// kein Protokolleintrag. Ein unbekanntes Konto bleibt eine 404.
func antworteOhneKontoAenderung(ctx context.Context, w http.ResponseWriter, kontoAbfragen kontoPflege, id string) {
	rolle, err := kontoAbfragen.LadeRolle(ctx, id)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return
	}
	if rolle == "" {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungKontoNichtGefunden, nil)
		return
	}
	w.Header().Set(tuer.HeaderContentType, tuer.ContentTypeJSON)
	httpresp.Schreibe(w, []byte(`{"status":"success"}`))
}

// kontoAenderungAus prüft die genannte E-Mail und Ausweisnummer auf Eindeutigkeit und baut die
// Änderung für die Abfragen. Bei false ist die Ablehnung schon beantwortet.
func kontoAenderungAus(ctx context.Context, w http.ResponseWriter, kontoAbfragen kontoPflege, id string, req kontoAendernAnfrage) (repository.KontoAenderung, bool) {
	aenderung := repository.KontoAenderung{
		ID: id, Vorname: req.Vorname, Nachname: req.Nachname, Email: req.Email, Aktiv: req.Aktiv,
	}
	if req.Email != nil && !pruefeEmailEindeutig(ctx, w, kontoAbfragen, *req.Email, id) {
		return aenderung, false
	}
	if req.Anmeldeverfahren != nil || req.LDAPKennung != nil {
		verfahren, kennung, ok := pruefeAnmeldeverfahren(ctx, w, kontoAbfragen, anmeldePruefung{
			verfahren: req.Anmeldeverfahren, kennung: req.LDAPKennung, ausgenommeneID: id,
		})
		if !ok {
			return aenderung, false
		}
		aenderung.Anmeldeverfahren, aenderung.LDAPKennung = verfahren, kennung
	}
	if req.BarcodeID != nil {
		nummer, ok := pruefeAusweisnummerEindeutig(ctx, w, kontoAbfragen, ausweisPruefung{
			nummer:          *req.BarcodeID,
			ausgenommeneID:  id,
			konfliktmeldung: meldungAusweisnummerVergeben,
		})
		if !ok {
			return aenderung, false
		}
		aenderung.BarcodeGenannt, aenderung.Barcode = true, nummer
	}
	if req.Rolle != nil {
		rolle, bekannt := normalisiereRolle(*req.Rolle)
		if !bekannt {
			apierrors.AntworteFeldFehler(w, http.StatusBadRequest, "rolle", meldungRolleUnbekannt, nil)
			return aenderung, false
		}
		aenderung.Rolle = &rolle
	}
	zustaendig, ok := ordneZustaendig(w, req.Zustaendig)
	if !ok {
		return aenderung, false
	}
	aenderung.Zustaendig = zustaendig
	return aenderung, true
}

// antworteAufKontoAenderungsfehler ordnet den Fehler beim Ändern eines Kontos ein: unbekannte
// Kennung 404, belegter Ausweis, belegte LDAP-Kennung oder Adresse 409, alles andere 500.
func antworteAufKontoAenderungsfehler(w http.ResponseWriter, err error) {
	if errors.Is(err, repository.ErrKontoNichtGefunden) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusNotFound, meldungKontoNichtGefunden, err)
		return
	}
	if meldeAusweisKollision(w, err) || meldeLDAPKennungFehler(w, err) || meldeEmailKollision(w, err) {
		return
	}
	apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
}
