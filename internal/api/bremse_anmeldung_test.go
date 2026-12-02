package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/sse"
)

// schulAdresse ist die eine Adresse, mit der die Geräte einer Schule beim Server ankommen, wenn er
// außerhalb des Schulnetzes steht: Theken, Lehrerzimmer und das Portal im WLAN.
const schulAdresse = "203.0.113.10"

// baueTestAnmeldung baut eine Anmeldung ohne Datenbank; Tokens ausstellen und ihre Signatur
// prüfen braucht keine.
func baueTestAnmeldung(t *testing.T, geheimnis string, laufzeit time.Duration) *auth.Anmeldung {
	t.Helper()
	anmeldung, err := auth.NewAnmeldung(geheimnis, nil, laufzeit)
	if err != nil {
		t.Fatal(err)
	}
	return anmeldung
}

const geheimnisDerBremse = "geheimnis-der-bremse-mit-mindestens-32-zeichen"

// bremseMitAnmeldung baut die allgemeine Bremse mit jeSekunde und einer Anmeldung, deren Tokens
// der Test ausstellt.
func bremseMitAnmeldung(t *testing.T, jeSekunde int) (http.Handler, *auth.Anmeldung) {
	t.Helper()
	anmeldung := baueTestAnmeldung(t, geheimnisDerBremse, time.Hour)
	tuer := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	return anfrageBremse(jeSekunde, anmeldung)(tuer), anmeldung
}

// tokenDerSitzung stellt ein Token der Anmeldung sitzung aus.
func tokenDerSitzung(t *testing.T, anmeldung *auth.Anmeldung, sitzung string) string {
	t.Helper()
	token, err := anmeldung.ErzeugeToken("konto-"+sitzung, auth.RolleAdmin, sitzung)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// schickeMitToken schickt eine Anfrage von adresse durch handler, mit token als Cookie der
// Sitzung (leer: ohne Cookie), und liefert den Status.
func schickeMitToken(t *testing.T, handler http.Handler, adresse, token string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/books", nil)
	req.RemoteAddr = adresse + ":40000"
	if token != "" {
		req.AddCookie(&http.Cookie{Name: "session_token", Value: token}) // #nosec G124 -- Cookie einer Anfrage im Test
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Code
}

// Drei Anmeldungen hinter einer Adresse haben je ihren Vorrat. Je Adresse gezählt, kämen von ihren
// 15 Anfragen nur 5 durch.
func TestAnfrageBremse_AnmeldungenHinterEinerAdresseZaehlenGetrennt(t *testing.T) {
	handler, anmeldung := bremseMitAnmeldung(t, 5)
	tokens := []string{
		tokenDerSitzung(t, anmeldung, "theke-1"),
		tokenDerSitzung(t, anmeldung, "theke-2"),
		tokenDerSitzung(t, anmeldung, "portal-1"),
	}

	for n, token := range tokens {
		for i := 1; i <= 5; i++ {
			if code := schickeMitToken(t, handler, schulAdresse, token); code != http.StatusOK {
				t.Fatalf("Anfrage %d der Anmeldung %d hinter der Adresse der Schule: Status %d, erwartet 200", i, n+1, code)
			}
		}
	}
	if code := schickeMitToken(t, handler, schulAdresse, tokens[0]); code != http.StatusTooManyRequests {
		t.Errorf("sechste Anfrage derselben Anmeldung: Status %d, erwartet 429; die Grenze je Anmeldung greift nicht", code)
	}
}

// Ein Token, das an der Tür scheitern würde, zählt bei seiner Adresse: Ein gefälschtes oder
// abgelaufenes holt sich keinen frischen Vorrat.
func TestAnfrageBremse_UngueltigesTokenZaehltBeiDerAdresse(t *testing.T) {
	handler, _ := bremseMitAnmeldung(t, 5)
	fremde := baueTestAnmeldung(t, "ein-anderes-geheimnis-mit-mindestens-32-zeichen", time.Hour)
	abgelaufene := baueTestAnmeldung(t, geheimnisDerBremse, -time.Minute)
	ungueltig := []string{
		tokenDerSitzung(t, fremde, "fremd-1"),
		tokenDerSitzung(t, fremde, "fremd-2"),
		tokenDerSitzung(t, abgelaufene, "abgelaufen-1"),
		tokenDerSitzung(t, abgelaufene, "abgelaufen-2"),
		"kein-token",
		"",
	}

	erlaubt := 0
	for _, token := range ungueltig {
		if schickeMitToken(t, handler, schulAdresse, token) == http.StatusOK {
			erlaubt++
		}
	}
	if erlaubt != 5 {
		t.Errorf("sechs Anfragen einer Adresse mit fremdem, abgelaufenem oder ohne Token: %d durchgelassen, erwartet 5", erlaubt)
	}
}

// Viele Anmeldungen hinter einer Adresse tragen zusammen das Zehnfache einer: Wer sich Anmeldungen
// holt, um die Grenze je Anmeldung zu vervielfachen, kommt nicht weiter. Eine andere Adresse trifft
// das nicht.
func TestAnfrageBremse_AdresseBegrenztVieleAnmeldungen(t *testing.T) {
	handler, anmeldung := bremseMitAnmeldung(t, 1)
	tokens := make([]string, 15)
	for i := range tokens {
		tokens[i] = tokenDerSitzung(t, anmeldung, fmt.Sprintf("sitzung-%d", i))
	}

	erlaubt := 0
	for _, token := range tokens {
		if schickeMitToken(t, handler, schulAdresse, token) == http.StatusOK {
			erlaubt++
		}
	}
	if erlaubt != anmeldungenJeAdresse {
		t.Errorf("15 Anmeldungen hinter einer Adresse mit je einer Anfrage: %d durchgelassen, erwartet %d", erlaubt, anmeldungenJeAdresse)
	}
	if code := schickeMitToken(t, handler, "198.51.100.20", tokenDerSitzung(t, anmeldung, "andere-schule")); code != http.StatusOK {
		t.Errorf("erste Anfrage von einer anderen Adresse: Status %d, erwartet 200", code)
	}
}

// Ein Gerät außer Takt nimmt vom gemeinsamen Vorrat seiner Adresse nur, was es selbst durchlassen
// darf; die übrigen Geräte der Schule arbeiten weiter.
func TestAnfrageBremse_GeraetAusserTaktLaesstDenAnderenIhrenVorrat(t *testing.T) {
	handler, anmeldung := bremseMitAnmeldung(t, 1)
	flut := tokenDerSitzung(t, anmeldung, "flut")
	tokens := make([]string, anmeldungenJeAdresse-1)
	for i := range tokens {
		tokens[i] = tokenDerSitzung(t, anmeldung, fmt.Sprintf("theke-%d", i))
	}

	for i := 0; i < 100; i++ {
		schickeMitToken(t, handler, schulAdresse, flut)
	}
	for i, token := range tokens {
		if code := schickeMitToken(t, handler, schulAdresse, token); code != http.StatusOK {
			t.Errorf("erste Anfrage der Anmeldung %d neben einem Gerät außer Takt: Status %d, erwartet 200", i+1, code)
		}
	}
}

// Über den Router: Der Server gibt der Bremse seine Anmeldung mit. Ohne sie zählten die Geräte
// hinter einer Adresse wieder gemeinsam.
func TestServer_BremseZaehltJeAnmeldung(t *testing.T) {
	t.Setenv("RATE_LIMIT", "2")
	t.Chdir(t.TempDir())
	anmeldung := baueTestAnmeldung(t, geheimnisDerBremse, time.Hour)
	router := NewServer(&db.Verbindung{}, anmeldung, sse.NewBroker(), ServerKonfig{}).Routes()

	for _, sitzung := range []string{"theke-1", "theke-2", "lehrerzimmer"} {
		token := tokenDerSitzung(t, anmeldung, sitzung)
		for i := 1; i <= 2; i++ {
			req := httptest.NewRequest(http.MethodGet, "/api/gibt-es-nicht", nil)
			req.RemoteAddr = schulAdresse + ":40000"
			req.AddCookie(&http.Cookie{Name: "session_token", Value: token}) // #nosec G124 -- Cookie einer Anfrage im Test
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			// 404: Die Route gibt es nicht, die Anfrage kam also an der Bremse vorbei bis zum Mux.
			if rec.Code != http.StatusNotFound {
				t.Fatalf("Anfrage %d der Anmeldung %s: Status %d, erwartet 404; bei 429 zählt die Bremse die Geräte hinter einer Adresse gemeinsam", i, sitzung, rec.Code)
			}
		}
	}
}
