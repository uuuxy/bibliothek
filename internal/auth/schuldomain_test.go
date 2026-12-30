package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Alle Postfächer des Kollegiums liegen auf derselben Domain: „mueller" muss reichen.
// Vollständige Adressen bleiben unangetastet, damit Empfänger und Konten anderer Domains
// möglich bleiben.
func TestErgaenzeSchulDomain(t *testing.T) {
	t.Setenv(selbstanmeldeDomainVariable, "schule.example")

	tests := []struct{ eingabe, want string }{
		{"mueller", "mueller@schule.example"},
		{"m.mueller", "m.mueller@schule.example"},
		{"extern@schulamt.hessen.de", "extern@schulamt.hessen.de"}, // vollständig → unverändert
		{"", ""},
	}
	for _, tt := range tests {
		if got := ErgaenzeSchulDomain(tt.eingabe); got != tt.want {
			t.Errorf("ErgaenzeSchulDomain(%q) = %q, erwartet %q", tt.eingabe, got, tt.want)
		}
	}
}

// Ohne eingetragene Domain wird nicht geraten: Die Eingabe bleibt und scheitert an der
// Adressprüfung oder am Konto mit einer klaren Meldung.
func TestErgaenzeSchulDomain_OhneDomainKeineRaterei(t *testing.T) {
	t.Setenv(selbstanmeldeDomainVariable, "")
	if got := ErgaenzeSchulDomain("mueller"); got != "mueller" {
		t.Fatalf("ErgaenzeSchulDomain = %q, erwartet unverändert %q", got, "mueller")
	}
}

// Die Anmeldeseite bekommt die Domain als Wert, ohne Anmeldung; ohne Domain einen leeren Text. Die
// Schüleransicht bietet sie nur an, wenn der Server ausdrücklich zum Vorführen da ist.
func TestDomain_NenntDieDomainDerSchule(t *testing.T) {
	for _, tt := range []struct{ eingetragen, ldapURL, ansicht, want string }{
		{"Schule.Example", "", "", `{"domain":"schule.example","ldap":false,"schueleransicht":false}`},
		{"", "", "", `{"domain":"","ldap":false,"schueleransicht":false}`},
		{"", "ldaps://dc.schule.test", "", `{"domain":"","ldap":true,"schueleransicht":false}`},
		{"", "", "true", `{"domain":"","ldap":false,"schueleransicht":true}`},
		{"", "", "false", `{"domain":"","ldap":false,"schueleransicht":false}`},
	} {
		t.Setenv(selbstanmeldeDomainVariable, tt.eingetragen)
		t.Setenv("LDAP_URL", tt.ldapURL)
		t.Setenv(schueleransichtVariable, tt.ansicht)
		rec := httptest.NewRecorder()
		Domain()(rec, httptest.NewRequest(http.MethodGet, "/api/auth/domain", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("Status %d, erwartet 200", rec.Code)
		}
		if got := rec.Body.String(); got != tt.want && got != tt.want+"\n" {
			t.Errorf("Antwort bei Domain %q, Schüleransicht %q = %q, erwartet %s", tt.eingetragen, tt.ansicht, got, tt.want)
		}
		// Wie jede JSON-Antwort mit Inhaltstyp: Ohne ihn liefert Go „text/plain", und mit
		// X-Content-Type-Options: nosniff behandelt ein strenger Client die Antwort als Text.
		if typ := rec.Header().Get("Content-Type"); !strings.HasPrefix(typ, "application/json") {
			t.Errorf("Content-Type = %q, erwartet application/json", typ)
		}
	}
}
