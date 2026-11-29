package altsoftware

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// lehrkraft ist eine Lehrkraft des Altbestands mit Namen und Kürzel.
func lehrkraft(id, vorname, nachname, kuerzel string) Leser {
	l := leser(id, "L"+id, "", ArtLehrkraft)
	l.Vorname, l.Nachname, l.Kuerzel = vorname, nachname, kuerzel
	return l
}

// kontoVon nennt Anmeldung, Kennung, Rolle und Ausweis des Kontos zu einem Namen.
func kontoVon(t *testing.T, pool *pgxpool.Pool, nachname string) string {
	t.Helper()
	var ist string
	if err := pool.QueryRow(context.Background(), `
		SELECT concat_ws('|', b.anmeldeverfahren, coalesce(b.ldap_kennung, '-'), b.rolle, coalesce(l.barcode_id, '-'))
		FROM benutzer b JOIN leser l ON l.id = b.leser_id WHERE b.nachname = $1`, nachname).Scan(&ist); err != nil {
		t.Fatalf("Konto %s: %v", nachname, err)
	}
	return ist
}

// Mit der Entscheidung im Paket wird das Kürzel die Kennung des Kontos. Ein Kürzel, das Altsoftware bei
// zwei Personen führt oder das schon zu einem fremden Konto gehört, bekommt niemand: Wer sich damit
// anmeldet, stünde sonst vor den Büchern eines anderen.
func TestKuerzelWirdKennung(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)
	if _, err := pool.Exec(context.Background(), `INSERT INTO benutzer (vorname, nachname, email, rolle, anmeldeverfahren, ldap_kennung)
		VALUES ('Nora', 'Neu', 'nora.neu@example.org', 'kollegium', 'ldap', 'ALT')`); err != nil {
		t.Fatal(err)
	}

	bericht, err := s.schreibePersonen(context.Background(), &Altbestand{leserregel: leserregel{Kuerzel: true}, Leser: []Leser{
		lehrkraft("1", "Eva", "Eindeutig", "EIN"),
		lehrkraft("2", "Doris", "Doppelt", "DOP"),
		lehrkraft("3", "Dora", "Dopplung", "dop"),
		lehrkraft("4", "Olga", "Ohne", ""),
		// Das Kürzel ALT gehört am Server inzwischen einer anderen Person.
		lehrkraft("5", "Alma", "Altkraft", "ALT"),
	}})
	if err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	if bericht.Kuerzel != 1 || bericht.KuerzelOffen != 3 || bericht.Vorhanden != 0 || !bericht.AbgleichOK {
		t.Errorf("Bericht = %d mit Kürzel, %d offen, %d an vorhandenen Konten, Abgleich %t; erwartet 1, 3, 0, true",
			bericht.Kuerzel, bericht.KuerzelOffen, bericht.Vorhanden, bericht.AbgleichOK)
	}
	for nachname, soll := range map[string]string{
		"Eindeutig": "ldap|EIN|kollegium|L1", "Doppelt": "imap|-|kollegium|L2", "Dopplung": "imap|-|kollegium|L3",
		"Ohne": "imap|-|kollegium|L4", "Altkraft": "imap|-|kollegium|L5",
	} {
		if ist := kontoVon(t, pool, nachname); ist != soll {
			t.Errorf("Konto %s = %s, erwartet %s", nachname, ist, soll)
		}
	}
	text := protokoll()
	if n := strings.Count(text, "gehört nicht dieser Person allein"); n != 3 {
		t.Errorf("das Protokoll nennt %d offene Kürzel, erwartet 3:\n%s", n, text)
	}
	if strings.Contains(text, "DOP") || strings.Contains(text, "Doppelt") {
		t.Errorf("das Protokoll nennt Kürzel oder Namen:\n%s", text)
	}
}

// Ohne die Entscheidung im Paket meldet sich niemand mit einem Kürzel aus Altsoftware an.
func TestKuerzelNurAufEntscheidung(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	bericht, err := s.schreibePersonen(context.Background(), &Altbestand{Leser: []Leser{
		lehrkraft("1", "Eva", "Eindeutig", "EIN"), lehrkraft("2", "Dora", "Dopplung", "EIN")}})
	if err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM benutzer WHERE ldap_kennung IS NOT NULL`); n != 0 || bericht.KuerzelOffen != 0 {
		t.Errorf("%d Konten mit Kennung, %d offene Kürzel; erwartet je 0", n, bericht.KuerzelOffen)
	}
}

// Am Server der Schule bestehen schon Konten, bevor die Übernahme läuft. Wer eins hat, bekommt Ausweis
// und Ausleihen an dessen Leserzeile; Rolle, Anmeldung und Adresse bleiben, wie sie sind. Ohne das
// stünde die Person zweimal da, und ihre Bücher hingen an dem Eintrag, mit dem sie sich nicht anmeldet.
func TestVorhandenesKontoBekommtDiePerson(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO benutzer (vorname, nachname, email, rolle, anmeldeverfahren, ldap_kennung) VALUES
		('Nele', 'Name', 'nele@example.org', 'admin', 'ldap', 'NAM'),
		('M.', 'Mail', 'm.mail@example.org', 'mitarbeiter', 'imap', NULL),
		('Katharina', 'Kürzel', 'kk@example.org', 'kollegium', 'ldap', 'KUE'),
		('Zora', 'Zwei', 'zora1@example.org', 'kollegium', 'imap', NULL),
		('Zora', 'Zwei', 'zora2@example.org', 'kollegium', 'imap', NULL)`); err != nil {
		t.Fatal(err)
	}
	vorher := zaehle(t, pool, `SELECT count(*) FROM leser`)

	mail := lehrkraft("2", "Mia", "Mail", "")
	mail.EMail = "M.Mail@example.org"
	bericht, err := s.schreibePersonen(ctx, &Altbestand{leserregel: leserregel{Kuerzel: true}, Leser: []Leser{
		lehrkraft("1", "Nele", "Name", "NA"), // anderes Kürzel als am Server: Der Name entscheidet.
		mail,
		lehrkraft("3", "Kathi", "Kuerzel", "KUE"),
		lehrkraft("4", "Zora", "Zwei", ""), // zwei Konten passen: keins.
		lehrkraft("5", "Nele", "Name", ""), // dasselbe Konto kein zweites Mal.
		lehrkraft("6", "Franz", "Fremd", "FRE"),
	}})
	if err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	if bericht.Kollegium != 6 || bericht.Vorhanden != 3 || bericht.Kuerzel != 1 || !bericht.AbgleichOK {
		t.Errorf("Bericht = %d im Kollegium, %d an vorhandenen Konten, %d mit Kürzel, Abgleich %t; erwartet 6, 3, 1, true",
			bericht.Kollegium, bericht.Vorhanden, bericht.Kuerzel, bericht.AbgleichOK)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM leser`) - vorher; n != 3 {
		t.Errorf("neue Leserzeilen = %d, erwartet 3", n)
	}
	for email, soll := range map[string]string{
		"nele@example.org": "ldap|NAM|admin|L1", "m.mail@example.org": "imap|-|mitarbeiter|L2", "kk@example.org": "ldap|KUE|kollegium|L3",
	} {
		var ist string
		if err := pool.QueryRow(ctx, `SELECT concat_ws('|', b.anmeldeverfahren, coalesce(b.ldap_kennung, '-'), b.rolle, l.barcode_id)
			FROM benutzer b JOIN leser l ON l.id = b.leser_id WHERE b.email = $1`, email).Scan(&ist); err != nil {
			t.Fatal(err)
		}
		if ist != soll {
			t.Errorf("Konto %s = %s, erwartet %s", email, ist, soll)
		}
	}
	// Die Ausleihen hängen an derselben Leserzeile, mit der sich die Person anmeldet.
	var leserID string
	if err := pool.QueryRow(ctx, `SELECT leser_id::text FROM benutzer WHERE email = 'nele@example.org'`).Scan(&leserID); err != nil {
		t.Fatal(err)
	}
	if ziel := bericht.Zielleser["1"]; ziel.LeserID != leserID {
		t.Errorf("Zielleser = %s, erwartet die Leserzeile des Kontos %s", ziel.LeserID, leserID)
	}
	if n := strings.Count(protokoll(), "das Konto besteht schon"); n != 3 {
		t.Errorf("das Protokoll nennt %d vorhandene Konten, erwartet 3", n)
	}
}

// Führt Altsoftware für die Person keine Nummer, behält ihre Leserzeile die, die sie hat.
func TestVorhandenesKontoBehaeltSeinenAusweis(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO benutzer (vorname, nachname, email, rolle) VALUES ('Nele', 'Name', 'nele@example.org', 'admin')`); err != nil {
		t.Fatal(err)
	}
	vorher := kontoVon(t, pool, "Name")
	ohneNummer := lehrkraft("1", "Nele", "Name", "")
	ohneNummer.Lesernummer = ""
	if bericht, err := s.schreibePersonen(ctx, &Altbestand{Leser: []Leser{ohneNummer}}); err != nil || bericht.Vorhanden != 1 {
		t.Fatalf("schreibePersonen: %v, an vorhandenen Konten %d, erwartet 1", err, bericht.Vorhanden)
	}
	if ist := kontoVon(t, pool, "Name"); ist != vorher {
		t.Errorf("Konto = %s, erwartet unverändert %s", ist, vorher)
	}
}
