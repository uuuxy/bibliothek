package altsoftware

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"

	"bibliothek/internal/pgtest"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"
)

// spieleLeeren führt scripts/bestand_leeren.sql wie auf dem Server mit psql aus, ohne ausfuehren als
// Vorschau.
func spieleLeeren(t *testing.T, angaben ...string) (ausgabe string, err error) {
	t.Helper()
	if _, err := exec.LookPath("psql"); err != nil {
		t.Skip("psql nicht im PATH")
	}
	args := []string{"--dbname=" + os.Getenv(pgtest.Variable), "--no-psqlrc", "-v", "ON_ERROR_STOP=1"}
	for _, a := range angaben {
		args = append(args, "-v", a)
	}
	befehl := exec.Command("psql", append(args, "--file=../../scripts/bestand_leeren.sql")...) //nolint:gosec // feste Datei aus dem Repo
	text, err := befehl.CombinedOutput()
	return string(text), err
}

// belegtesProgramm ist eine Anlage nach der Erprobung: eine Übernahme, dazu Konten mit Rolle und mit
// Kürzel, Einstellungen, ein Lieferant, eine Bestellung, ein Gerät und Protokoll.
func belegtesProgramm(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	leereAlles(t, pool)
	ctx := context.Background()
	ab := laufAltbestand()
	mitKuerzel := lehrkraft("L2", "Karla", "Kürzel", "KAR")
	ab.Leser = append(ab.Leser, mitKuerzel)
	if bericht, err := testLauf(t).FuehreAus(ctx, pool, ab); err != nil || bericht.Abbruch != nil || bericht.Personen.Kuerzel != 1 {
		t.Fatalf("Übernahme: %v, Abbruch %v, Kürzel %d", err, bericht.Abbruch, bericht.Personen.Kuerzel)
	}
	for _, sql := range []string{
		`INSERT INTO benutzer (vorname, nachname, email, rolle) VALUES ('Ada', 'Admin', 'ada@example.org', 'admin')`,
		`INSERT INTO system_einstellungen (schluessel, wert) VALUES ('schule_name', 'Musterschule')
			ON CONFLICT (schluessel) DO UPDATE SET wert = EXCLUDED.wert`,
		`INSERT INTO system_einstellungen (schluessel, wert) VALUES ('` + ErgebnisSchluessel + `', '{"abgebrochen": true}')
			ON CONFLICT (schluessel) DO UPDATE SET wert = EXCLUDED.wert`,
		`INSERT INTO lieferanten (name, email, kundennummer) VALUES ('Buchhandlung Muster', 'bestellung@example.org', 'K-1')`,
		`INSERT INTO audit_log (tabelle, aktion, datensatz_id, details) SELECT 'ausleihen', 'DELETE', id, '{"schueler_id": "x"}' FROM ausleihen LIMIT 1`,
		`INSERT INTO audit_log (tabelle, aktion, datensatz_id) SELECT 'benutzer', 'UPDATE', id FROM benutzer WHERE rolle = 'admin'`,
		`INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, herkunft) VALUES ('Aus der bisherigen Bibliothekssoftware', '', 'altsoftware'), ('Selbst bestellt', '', NULL)`,
		`INSERT INTO altdaten (tabelle, teil, zeilen, inhalt) VALUES ('Statistik', 1, 1, 'a')`,
		`INSERT INTO signatur_namen (signatur, name) VALUES ('Kri', 'Krimi')`,
		`UPDATE leser SET altdaten = '[]' WHERE id IN (SELECT leser_id FROM benutzer WHERE ldap_kennung = 'KAR')`,
		`INSERT INTO audit_logs (aktion, details) VALUES ('LESER_GESPERRT', '{"schueler_id": "x"}'), ('USER_CREATE', '{"ziel_id": "y"}')`,
	} {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}
}

// stand zählt, woran das Leeren etwas ändert und was es stehen lässt.
func stand(t *testing.T, pool *pgxpool.Pool) map[string]int {
	t.Helper()
	zahlen := map[string]int{}
	for name, sql := range map[string]string{
		"titel": `SELECT count(*) FROM buecher_titel`, "exemplare": `SELECT count(*) FROM buecher_exemplare`,
		"ausleihen": `SELECT count(*) FROM ausleihen`, "leser": `SELECT count(*) FROM leser`,
		"konten":         `SELECT count(*) FROM benutzer`,
		"admin":          `SELECT count(*) FROM benutzer b JOIN leser l ON l.id = b.leser_id WHERE b.rolle = 'admin' AND l.barcode_id IS NOT NULL`,
		"kuerzel":        `SELECT count(*) FROM benutzer b JOIN leser l ON l.id = b.leser_id WHERE b.ldap_kennung = 'KAR'`,
		"platzhalter":    `SELECT count(*) FROM benutzer WHERE email LIKE 'altsoftware-%' AND ldap_kennung IS NULL`,
		"lieferanten":    `SELECT count(*) FROM lieferanten`,
		"schulname":      `SELECT count(*) FROM system_einstellungen WHERE schluessel = 'schule_name' AND wert = 'Musterschule'`,
		"ergebnis":       `SELECT count(*) FROM system_einstellungen WHERE schluessel = '` + ErgebnisSchluessel + `'`,
		"rechte":         `SELECT count(*) FROM role_permissions`,
		"bestellungen":   `SELECT count(*) FROM bestellungen_verlauf`,
		"signaturnamen":  `SELECT count(*) FROM signatur_namen`,
		"altdaten":       `SELECT (SELECT count(*) FROM altdaten) + (SELECT count(*) FROM leser WHERE altdaten IS NOT NULL)`,
		"protokoll":      `SELECT count(*) FROM audit_log`,
		"protokoll_verw": `SELECT count(*) FROM audit_logs`,
	} {
		zahlen[name] = zaehle(t, pool, sql)
	}
	return zahlen
}

// Das Leeren nimmt Bücher, Leser und Ausleihen und lässt Konten samt Ausweis, Rechte, Einstellungen und
// Lieferanten stehen. Danach läuft die Übernahme, und wer ein Konto hat, bekommt seine Bücher wieder.
func TestBestandLeeren(t *testing.T) {
	pool := pgTestPool(t)
	belegtesProgramm(t, pool)
	ctx := context.Background()
	vorher := stand(t, pool)
	if vorher["titel"] != 2 || vorher["ausleihen"] != 2 || vorher["platzhalter"] != 1 || vorher["protokoll"] != 2 ||
		vorher["bestellungen"] != 2 || vorher["altdaten"] != 2 || vorher["ergebnis"] != 1 ||
		vorher["signaturnamen"] != 1 {
		t.Fatalf("der Aufbau trägt nicht, was geleert werden soll: %v", vorher)
	}

	ausgabe, err := spieleLeeren(t)
	if err != nil || !strings.Contains(ausgabe, "VORSCHAU") {
		t.Fatalf("Vorschau: %v\n%s", err, ausgabe)
	}
	if diff := cmp.Diff(vorher, stand(t, pool)); diff != "" {
		t.Errorf("die Vorschau hat geschrieben (-vorher +nachher):\n%s", diff)
	}

	if ausgabe, err = spieleLeeren(t, "ausfuehren=ja"); err != nil || !strings.Contains(ausgabe, "COMMIT") {
		t.Fatalf("Ausführen: %v\n%s", err, ausgabe)
	}
	soll := map[string]int{
		"titel": 0, "exemplare": 0, "ausleihen": 0, "leser": 2, "konten": 2, "admin": 1, "kuerzel": 1, "platzhalter": 0,
		"lieferanten": vorher["lieferanten"], "schulname": 1, "rechte": vorher["rechte"], "protokoll": 1, "protokoll_verw": 1,
		"bestellungen": 1, "altdaten": 0, "ergebnis": 0, "signaturnamen": 0,
	}
	if diff := cmp.Diff(soll, stand(t, pool)); diff != "" {
		t.Errorf("nach dem Leeren (-erwartet +ist):\n%s", diff)
	}
	if err := PruefeLeereDatenbank(ctx, pool); err != nil {
		t.Errorf("die Übernahme hielte an: %v", err)
	}

	ab := laufAltbestand()
	ab.Leser = append(ab.Leser, lehrkraft("L2", "Karla", "Kürzel", "KAR"))
	lauf := testLauf(t)
	lauf.Pruefe = PruefeLeereDatenbank
	bericht, err := lauf.FuehreAus(ctx, pool, ab)
	if err != nil || bericht.Abbruch != nil || !bericht.Personen.AbgleichOK {
		t.Fatalf("zweite Übernahme: %v, Abbruch %v, Abgleich %t", err, bericht.Abbruch, bericht.Personen.AbgleichOK)
	}
	// Die Karte, die am Konto blieb, gilt weiter: Sie ist keine fremde, die vergeben wäre.
	if ist, want := kontoVon(t, pool, "Kürzel"), "ldap|KAR|kollegium|LL2"; ist != want {
		t.Errorf("Konto nach der zweiten Übernahme = %s, erwartet %s", ist, want)
	}
	if bericht.Personen.Vorhanden != 1 || bericht.Bestand.Titel != 2 {
		t.Errorf("an vorhandenen Konten %d, Titel %d; erwartet 1 und 2", bericht.Personen.Vorhanden, bericht.Bestand.Titel)
	}
}

// Ein Schadensfall ist ein Beleg, und eine Tabelle, die das Skript nicht kennt, könnte einer sein:
// Beides hält es an, bevor etwas fehlt.
func TestBestandLeerenHaeltAn(t *testing.T) {
	pool := pgTestPool(t)
	belegtesProgramm(t, pool)
	ctx := context.Background()
	vorher := stand(t, pool)
	for name, f := range map[string]struct{ hin, zurueck, meldung string }{
		"Schadensfall": {`INSERT INTO schadensfaelle (schueler_id, exemplar_id, beschreibung, betrag)
			SELECT schueler_id, exemplar_id, 'Wasserschaden', 5 FROM ausleihen LIMIT 1`, `DELETE FROM schadensfaelle`, "Schadensfälle"},
		"neue Tabelle": {`CREATE TABLE probe_unbekannt (id int)`, `DROP TABLE probe_unbekannt`, "nicht eingeordnete Tabellen: probe_unbekannt"},
	} {
		if _, err := pool.Exec(ctx, f.hin); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		ausgabe, err := spieleLeeren(t, "ausfuehren=ja")
		if err == nil || !strings.Contains(ausgabe, f.meldung) {
			t.Errorf("%s: Fehler %v, Ausgabe ohne %q:\n%s", name, err, f.meldung, ausgabe)
		}
		if _, err := pool.Exec(ctx, f.zurueck); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if diff := cmp.Diff(vorher, stand(t, pool)); diff != "" {
			t.Errorf("%s: das Skript hat geschrieben (-vorher +nachher):\n%s", name, diff)
		}
	}
}
