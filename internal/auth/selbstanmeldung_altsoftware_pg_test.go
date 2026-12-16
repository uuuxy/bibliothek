package auth

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// Eine aus der bisherigen Bibliothekssoftware übernommene Lehrkraft trägt eine Adresse als Platzhalter
// (altsoftware-<id>@altsoftware.invalid, internal/altsoftware/schreiber_personen.go), ihr Ausweis und ihre
// Ausleihen hängen an diesem Eintrag. Meldet sie sich mit ihrem Postfach der Schule selbst an,
// findet die Anmeldung sie über die E-Mail nicht; es entsteht eine zweite, inaktive
// Zugangsanfrage.
//
// Das ist für die Sicherheit gewollt: Die Anmeldung verbindet nie über den Namen. Der Name einer
// Selbstanmeldung ist aus der Adresse geraten, zwei Lehrkräfte können gleich heißen, und wer den
// Eintrag übernähme, bekäme fremde Ausleihen und einen fremden Ausweis. Die Verbindung stellt die
// Bibliothek beim Freischalten her; die Zeile der Anfrage in der Benutzerverwaltung zeigt dafür
// den gleichnamigen Eintrag aus der bisherigen Bibliothekssoftware (Zugangsanfragen.svelte).
func TestSelbstanmeldung_UebernimmtKeinenAltsoftwareEintragUeberDenNamen(t *testing.T) {
	t.Setenv("APP_ENV", "test")
	t.Setenv("IMAP_HOST", "mock")
	t.Setenv(selbstanmeldeDomainVariable, "selbsttest.invalid")

	pool := pgPoolFuerSelbstanmeldung(t)
	ctx := context.Background()
	const (
		schulAdresse       = "hanne.altsoftware@selbsttest.invalid"
		platzhalter        = "altsoftware-990011@altsoftware.invalid"
		altsoftwareAusweis = "L-990011"
	)
	raeumeKontoAb(t, pool, schulAdresse)
	raeumeKontoAb(t, pool, platzhalter)

	var altsoftwareID, altsoftwareLeserID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv)
		VALUES ('Hanne', 'Altsoftware', $1, 'kollegium', true)
		RETURNING id, leser_id::text`, platzhalter).Scan(&altsoftwareID, &altsoftwareLeserID); err != nil {
		t.Fatalf("Eintrag aus der bisherigen Bibliothekssoftware anlegen: %v", err)
	}
	// Der Ausweis gehört zur Leserzeile.
	if _, err := pool.Exec(ctx, `UPDATE leser SET barcode_id = $1 WHERE id = $2`,
		altsoftwareAusweis, altsoftwareLeserID); err != nil {
		t.Fatalf("Ausweis eintragen: %v", err)
	}

	code, meldung := anmelden(t, pool, schulAdresse)
	if code != http.StatusForbidden || !strings.Contains(meldung, "beantragt") {
		t.Fatalf("Selbstanmeldung: Status %d (%q), erwartet 403 mit „beantragt“", code, meldung)
	}

	// Der Eintrag aus der bisherigen Bibliothekssoftware bleibt, wie er war: Adresse, Ausweis, aktiv.
	var email, ausweis string
	var aktiv bool
	if err := pool.QueryRow(ctx, `
		SELECT b.email, coalesce(l.barcode_id, ''), b.aktiv
		FROM benutzer b LEFT JOIN leser l ON l.id = b.leser_id WHERE b.id = $1`, altsoftwareID).
		Scan(&email, &ausweis, &aktiv); err != nil {
		t.Fatalf("Eintrag aus der bisherigen Bibliothekssoftware lesen: %v", err)
	}
	if email != platzhalter || ausweis != altsoftwareAusweis || !aktiv {
		t.Errorf("der Eintrag aus der bisherigen Bibliothekssoftware wurde verändert: E-Mail %q, Ausweis %q, aktiv %v", email, ausweis, aktiv)
	}

	// Die Anfrage ist ein eigener Eintrag, ohne Ausweis und inaktiv.
	var anfrageID, anfrageAusweis string
	var anfrageAktiv bool
	if err := pool.QueryRow(ctx, `
		SELECT b.id, coalesce(l.barcode_id, ''), b.aktiv
		FROM benutzer b LEFT JOIN leser l ON l.id = b.leser_id WHERE LOWER(b.email) = $1`, schulAdresse).
		Scan(&anfrageID, &anfrageAusweis, &anfrageAktiv); err != nil {
		t.Fatalf("Anfrage lesen: %v", err)
	}
	if anfrageID == altsoftwareID {
		t.Fatal("die Anmeldung hat den Eintrag aus der bisherigen Bibliothekssoftware übernommen")
	}
	if anfrageAusweis != "" || anfrageAktiv {
		t.Errorf("die Anfrage trägt Ausweis %q, aktiv %v — erwartet ohne Ausweis und inaktiv", anfrageAusweis, anfrageAktiv)
	}
}
