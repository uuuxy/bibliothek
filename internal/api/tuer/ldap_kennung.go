package tuer

import (
	"context"
	"net/http"

	"bibliothek/internal/apierrors"
)

// Die LDAP-Kennung öffnet ein Konto wie die E-Mail (ARCHITEKTUR A30). Benutzer & Rechte und
// „Leser anlegen“ prüfen sie hier, mit denselben Sätzen.

// Sätze zur LDAP-Kennung.
const (
	MeldungLDAPKennungVergeben = "Diese LDAP-Kennung gehört schon zu einem anderen Konto"
	MeldungLDAPKennungZuLang   = "Die LDAP-Kennung hat höchstens 255 Zeichen"
)

// LDAPKennungAbfragen fragt, ob eine Kennung schon zu einem Konto gehört
// (repository.KontoAbfragen).
type LDAPKennungAbfragen interface {
	IstLDAPKennungVergeben(ctx context.Context, kennung string, ausserID string) (bool, error)
}

// IstLDAPKennungZuLang sagt, ob eine Kennung länger ist als die Spalte benutzer.ldap_kennung.
func IstLDAPKennungZuLang(kennung string) bool {
	return len(kennung) > 255
}

// PruefeLDAPKennungFrei lehnt eine Kennung ab, die ein anderes Konto als Kennung oder als E-Mail
// trägt; ausserID nimmt das Konto aus, das gerade bearbeitet wird. Die Anmeldung findet ein Konto
// über beides, und eine Eingabe, die zwei Konten trifft, meldet keines an. Bei false steht die
// Antwort schon.
func PruefeLDAPKennungFrei(ctx context.Context, w http.ResponseWriter, abfragen LDAPKennungAbfragen, kennung, ausserID string) bool {
	vergeben, err := abfragen.IstLDAPKennungVergeben(ctx, kennung, ausserID)
	if err != nil {
		apierrors.AntworteFehler(w, http.StatusInternalServerError, err)
		return false
	}
	if vergeben {
		apierrors.AntworteFeldFehler(w, http.StatusBadRequest, "ldap_kennung", MeldungLDAPKennungVergeben, nil)
		return false
	}
	return true
}
