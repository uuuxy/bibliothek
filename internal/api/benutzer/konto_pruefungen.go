package benutzer

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/repository"
)

// Feldprüfungen der Benutzerverwaltung: Rolle normalisieren, E-Mail und Ausweisnummer auf
// Eindeutigkeit prüfen. Getrennt von den Türen (konto_anlegen_aendern.go) und vom Schutz der
// Admin-Konten (admin_schutz.go), weil es drei verschiedene Fragen sind: „ist die Eingabe
// wohlgeformt", „wer ruft auf", „was tut die Tür".

// normalisiereRolle bildet die Rolle der Eingabe auf einen Wert ab, den die Datenbank kennt.
// bekannt=false: Diese Rolle gibt es nicht, und die Tür lehnt ab.
//
// Eine Rückfallebene gibt es nicht: "mitarbeiter" sieht und ändert Schülerdaten, und ein
// Tippfehler wie "kolleguim" bekäme sonst mehr Rechte als gemeint. Vergeben darf "admin"
// zusätzlich nur, wer pruefeAdminVergabe passiert.
func normalisiereRolle(rolle string) (normalisiert string, bekannt bool) {
	klein := strings.ToLower(strings.TrimSpace(rolle))
	switch klein {
	case "admin", "leitung", "kollegium", "mitarbeiter", "helfer":
		return klein, true
	default:
		return "", false
	}
}

// meldungRolleUnbekannt steht, wenn eine Anfrage eine Rolle nennt, die es nicht gibt. Die
// Benutzerverwaltung bietet nur bekannte an; die Meldung trifft ein Skript oder einen alten Namen.
const meldungRolleUnbekannt = "Diese Rolle gibt es nicht. Erlaubt sind admin, leitung, kollegium, mitarbeiter und helfer."

// ordneZustaendig prüft die genannten Bereiche und bringt sie ohne Doppelte in die Reihenfolge
// der Maske (repository.Bereiche); nil heißt nicht genannt und bleibt nil. Ein unbekannter
// Bereich und eine leere Liste sind ein 400: Ein Konto ist für mindestens einen zuständig,
// sonst sähe es keine Klassensätze und Meldungen, obwohl seine Rolle sie zeigt.
func ordneZustaendig(w http.ResponseWriter, genannt []string) ([]string, bool) {
	if genannt == nil {
		return nil, true
	}
	for _, bereich := range genannt {
		if !slices.Contains(repository.Bereiche, bereich) {
			apierrors.AntworteFeldFehler(w, http.StatusBadRequest, "zustaendig", "Diesen Bereich gibt es nicht. Erlaubt sind buecherei, lernmittel und oberstufe.", nil)
			return nil, false
		}
	}
	geordnet := []string{}
	for _, bereich := range repository.Bereiche {
		if slices.Contains(genannt, bereich) {
			geordnet = append(geordnet, bereich)
		}
	}
	if len(geordnet) == 0 {
		apierrors.AntworteFeldFehler(w, http.StatusBadRequest, "zustaendig", "Bitte mindestens einen Bereich wählen, für den das Konto zuständig ist", nil)
		return nil, false
	}
	return geordnet, true
}

// pruefeEmailEindeutig prüft, dass kein anderes Konto die E-Mail trägt (ausgenommeneID leer
// bei einem neuen Konto, sonst die eigene Kennung). Bei einem Konflikt oder Fehler der
// Datenbank ist die Antwort schon geschrieben, und es liefert false.
//
// Die Eindeutigkeit ist hier mehr als Datenhygiene: Die Anmeldung findet das Konto
// über seine E-Mail (internal/auth/anmelden.go). Zwei Datensätze mit derselben Adresse hießen,
// dass nicht mehr feststeht, wessen Konto ein Login öffnet.
func pruefeEmailEindeutig(ctx context.Context, w http.ResponseWriter, kontoAbfragen kontoPflege, email, ausgenommeneID string) bool {
	vergeben, err := kontoAbfragen.IstEmailVergeben(ctx, email, ausgenommeneID)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return false
	}
	if vergeben {
		apierrors.AntworteFeldFehler(w, http.StatusBadRequest, "email", meldungEmailVergeben, nil)
		return false
	}
	return true
}

// meldeEmailKollision übersetzt die Ablehnung der Datenbank hinter der Vorprüfung: dieselbe Adresse
// von zwei Plätzen gleichzeitig. Sie steht hinter den anderen Übersetzungen, denn
// IstAdressenKollision erkennt jede verletzte Eindeutigkeit. false: ein anderer Fehler.
func meldeEmailKollision(w http.ResponseWriter, err error) bool {
	if !repository.IstAdressenKollision(err) {
		return false
	}
	apierrors.AntworteFeldFehler(w, http.StatusConflict, "email", meldungEmailVergeben, nil)
	return true
}

// pruefeKeineLeserzeileOhneKonto bremst, wenn ein Kollege gleichen Namens schon eine
// Leserzeile ohne Konto hat: nach dem Löschen seines Kontos oder aus der
// Übernahme aus der bisherigen Bibliothekssoftware. Der Wächter trg_benutzer_hat_leserzeile hängt jedem neuen Konto eine
// frische Leserzeile an — dieselbe Person stünde dann zweimal in der Leserdatei, einmal mit
// Ausweis und Geschichte, einmal leer. Der Weg zum Konto an der vorhandenen Zeile ist die
// Schul-E-Mail in der Akte (LegeKollegiumskontoAn); dorthin verweist die Antwort (409).
//
// Was zählt, entscheidet KontoAbfragen.HatLeserzeileOhneKonto.
func pruefeKeineLeserzeileOhneKonto(ctx context.Context, w http.ResponseWriter, kontoAbfragen kontoPflege, vorname, nachname string) bool {
	vorhanden, err := kontoAbfragen.HatLeserzeileOhneKonto(ctx, vorname, nachname)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return false
	}
	if vorhanden {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusConflict, fmt.Sprintf("Für %s %s steht schon ein Eintrag ohne Konto in der Leserdatei. Das Konto entsteht über die Schul-E-Mail in der Akte, sonst gäbe es dieselbe Person zweimal.", vorname, nachname),
			errors.New("schon ein Eintrag ohne Konto in der Leserdatei"))
		return false
	}
	return true
}

// ausweisPruefung bündelt, was die Prüfung der Ausweisnummer braucht: die Nummer, das Konto,
// das sie schon tragen darf, und die Meldung bei einem Konflikt.
type ausweisPruefung struct {
	nummer          string
	ausgenommeneID  string
	konfliktmeldung string
}

// pruefeAusweisnummerEindeutig liefert die Ausweisnummer als Zeiger, nil ohne Nummer, und prüft,
// dass kein anderes Konto sie trägt. Bei einem Konflikt oder Fehler der Datenbank ist die
// Antwort schon geschrieben (ok=false).
func pruefeAusweisnummerEindeutig(ctx context.Context, w http.ResponseWriter, kontoAbfragen kontoPflege, pruefung ausweisPruefung) (nummer *string, ok bool) {
	if pruefung.nummer == "" {
		return nil, true
	}
	vergeben, err := kontoAbfragen.IstAusweisnummerVergeben(ctx, pruefung.nummer, pruefung.ausgenommeneID)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return nil, false
	}
	if vergeben {
		apierrors.AntworteFeldFehler(w, http.StatusBadRequest, "barcode_id", pruefung.konfliktmeldung, nil)
		return nil, false
	}
	return &pruefung.nummer, true
}

// meldeAusweisKollision übersetzt die Ablehnung der Datenbank beim Eintragen einer
// Ausweisnummer in eine Auskunft (409) und sagt, ob sie geschrieben wurde. Zwei Wächter greifen
// hinter der Vorprüfung (pruefeAusweisnummerEindeutig, sie kennt nur die Leserzeilen):
// dieselbe Nummer bei einer anderen Person (zwei Arbeitsplätze gleichzeitig) und die Nummer
// eines Buchs. Wie die drei Türen für Schüler übersetzt sie beides in eine Auskunft statt in
// eine 500.
func meldeAusweisKollision(w http.ResponseWriter, err error) bool {
	switch {
	case repository.IstNummerBuchOderAusweisKollision(err):
		apierrors.AntworteFeldFehler(w, http.StatusConflict, "barcode_id", "Diese Nummer ist der Barcode eines Buchs und kann kein Ausweis sein", nil)
		return true
	case repository.IstAusweisKollision(err):
		apierrors.AntworteFeldFehler(w, http.StatusConflict, "barcode_id", "Diese Ausweisnummer trägt bereits eine andere Person aus der Schülerschaft oder dem Kollegium", nil)
		return true
	}
	return false
}

// Sätze der Prüfung des Anmeldeverfahrens.
const (
	meldungAnmeldeverfahrenUnbekannt = "Das Anmeldeverfahren ist IMAP oder LDAP"
	meldungLDAPKennungFehlt          = "Ein LDAP-Konto braucht eine LDAP-Kennung"
	meldungLDAPKennungOhneVerfahren  = "Mit der LDAP-Kennung bitte auch das Anmeldeverfahren angeben"
)

// anmeldePruefung ist, was die Prüfung des Anmeldeverfahrens braucht. Beim Ändern heißt nil
// „nicht genannt"; beim Anlegen (neu) ist ein leeres Verfahren IMAP.
type anmeldePruefung struct {
	verfahren, kennung *string
	ausgenommeneID     string
	neu                bool
}

// pruefeAnmeldeverfahren prüft Verfahren und LDAP-Kennung und liefert sie bereinigt; die Kennung
// eines IMAP-Kontos fällt weg. Bei false ist die Antwort schon geschrieben.
//
// Die Kennung gehört zur Identität wie die E-Mail: Die Anmeldung findet das Konto auch über sie,
// und der Verzeichnisdienst prüft das Passwort des Eintrags, den sie trifft. Gehörte sie zwei
// Konten, oder wäre sie die E-Mail eines anderen, stünde nicht fest, wessen Konto eine Anmeldung
// öffnet.
func pruefeAnmeldeverfahren(ctx context.Context, w http.ResponseWriter, kontoAbfragen kontoPflege, p anmeldePruefung) (verfahren, kennung *string, ok bool) {
	verfahren, kennung, meldung := leseAnmeldeverfahren(p)
	if meldung != "" {
		feld := "ldap_kennung"
		if meldung == meldungAnmeldeverfahrenUnbekannt {
			feld = "anmeldeverfahren"
		}
		apierrors.AntworteFeldFehler(w, http.StatusBadRequest, feld, meldung, nil)
		return nil, nil, false
	}
	if kennung == nil {
		return verfahren, nil, true
	}
	if !tuer.PruefeLDAPKennungFrei(ctx, w, kontoAbfragen, *kennung, p.ausgenommeneID) {
		return nil, nil, false
	}
	return verfahren, kennung, true
}

// leseAnmeldeverfahren bereinigt Verfahren und Kennung der Anfrage, ohne Datenbank; passen sie
// nicht zusammen, liefert es den Satz dazu.
func leseAnmeldeverfahren(p anmeldePruefung) (verfahren, kennung *string, meldung string) {
	if p.verfahren != nil {
		v := strings.ToLower(strings.TrimSpace(*p.verfahren))
		if v == "" && p.neu {
			v = repository.AnmeldeverfahrenIMAP
		}
		if v != repository.AnmeldeverfahrenIMAP && v != repository.AnmeldeverfahrenLDAP {
			return nil, nil, meldungAnmeldeverfahrenUnbekannt
		}
		verfahren = &v
	}
	if p.kennung != nil {
		k := strings.TrimSpace(*p.kennung)
		kennung = &k
	}
	istIMAP := verfahren != nil && *verfahren == repository.AnmeldeverfahrenIMAP
	switch {
	case istIMAP:
		return verfahren, nil, ""
	case kennung == nil:
		if p.neu {
			return nil, nil, meldungLDAPKennungFehlt
		}
		return verfahren, nil, ""
	case *kennung == "":
		return nil, nil, meldungLDAPKennungFehlt
	case verfahren == nil:
		// Ob das Konto LDAP ist, steht nur in der Datenbank; ohne Verfahren bliebe die Kennung
		// eines IMAP-Kontos stillschweigend liegen.
		return nil, nil, meldungLDAPKennungOhneVerfahren
	case tuer.IstLDAPKennungZuLang(*kennung):
		return nil, nil, tuer.MeldungLDAPKennungZuLang
	}
	return verfahren, kennung, ""
}

// meldeLDAPKennungFehler übersetzt die Ablehnung der Datenbank hinter der Vorprüfung: dieselbe
// Kennung von zwei Plätzen gleichzeitig (409) und ein LDAP-Konto ohne Kennung (400), etwa wenn
// eine Änderung nur das Verfahren nennt. Es sagt, ob die Antwort geschrieben wurde.
func meldeLDAPKennungFehler(w http.ResponseWriter, err error) bool {
	switch {
	case repository.IstLDAPKennungKollision(err):
		apierrors.AntworteFeldFehler(w, http.StatusConflict, "ldap_kennung", tuer.MeldungLDAPKennungVergeben, nil)
		return true
	case repository.IstLDAPKennungFehlend(err):
		apierrors.AntworteFeldFehler(w, http.StatusBadRequest, "ldap_kennung", meldungLDAPKennungFehlt, nil)
		return true
	}
	return false
}

// deref liefert den Text hinter einem Zeiger, "" für nil.
func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
