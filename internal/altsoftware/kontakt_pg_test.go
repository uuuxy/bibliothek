package altsoftware

import (
	"context"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// Telefon und Bemerkung kommen an jedem Leser mit, die E-Mail der Schüler als die der Eltern, das
// Geburtsdatum auch im Kollegium.
func TestKontaktUndBemerkungKommenMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	mit := func(l Leser, email string) Leser {
		l.Telefon, l.Bemerkung, l.EMail = "06000 1234; 0170 999", "Laptop ausgeliehen", email
		return l
	}
	bericht, err := s.schreibePersonen(context.Background(), &Altbestand{Leser: []Leser{
		mit(leser("1", "101", "07H1", ArtSchueler), "Kind@Example.org"),
		mit(leser("2", "102", "Ab", ArtAbgegangen), ""),
		leser("3", "103", "07H1", ArtSchueler),
		mit(leser("4", "104", "", ArtLehrkraft), ""),
		mit(leser("5", "105", "", ArtPraktikum), ""),
		mit(leser("6", "106", "07H1", ArtSchueler), "keine Adresse"),
		// Mit einem Namen davor liest sie ein Mailprogramm, das Feld der Akte nicht.
		mit(leser("7", "107", "07H1", ArtSchueler), "Kind <kind7@example.org>"),
	}})
	if err != nil || bericht.Uebersprungen != 0 {
		t.Fatalf("schreibePersonen: %v, übersprungen %d", err, bericht.Uebersprungen)
	}
	for ausweis, soll := range map[string]string{
		"101": "06000 1234; 0170 999|kind@example.org|Laptop ausgeliehen",
		"102": "06000 1234; 0170 999|-|Laptop ausgeliehen",
		"103": "-|-|-",
		"104": "06000 1234; 0170 999|-|Laptop ausgeliehen",
		"105": "06000 1234; 0170 999|-|Laptop ausgeliehen",
		"106": "06000 1234; 0170 999|-|Laptop ausgeliehen",
		"107": "06000 1234; 0170 999|-|Laptop ausgeliehen",
	} {
		var ist string
		if err := pool.QueryRow(context.Background(), `SELECT concat_ws('|', coalesce(telefon, '-'),
			coalesce(eltern_email, '-'), coalesce(bemerkung, '-')) FROM leser WHERE barcode_id = $1`,
			ausweis).Scan(&ist); err != nil {
			t.Fatalf("Ausweis %s: %v", ausweis, err)
		}
		if ist != soll {
			t.Errorf("Ausweis %s: Telefon, Eltern-E-Mail, Bemerkung = %q, erwartet %q", ausweis, ist, soll)
		}
	}
	if text := protokoll(); !strings.Contains(text, "die E-Mail ist keine Adresse") || strings.Contains(text, "keine Adresse;keine") {
		t.Errorf("das Protokoll nennt die unbrauchbare E-Mail nicht:\n%s", text)
	}
}

// Das Geburtsdatum kommt im Kollegium mit und Konto oder keins spielt dabei keine Rolle. Steht dieselbe
// Person zweimal in der bisherigen Bibliothekssoftware, tragen es beide Zeilen; eindeutig sind Name und
// Geburtsdatum nur unter Schülern (Migration 219).
func TestGeburtsdatumImKollegium(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)
	ctx := context.Background()

	geboren := func(l Leser, vorname, nachname string) Leser {
		l.Vorname, l.Nachname, l.Geburtsdatum = vorname, nachname, "03/04/68 00:00:00"
		return l
	}
	bericht, err := s.schreibePersonen(ctx, &Altbestand{Leser: []Leser{
		geboren(leser("1", "101", "", ArtLehrkraft), "Eva", "Eins"),
		geboren(leser("2", "102", "", ArtPraktikum), "Pia", "Praktikum"),
		geboren(leser("3", "103", "", ArtLehrkraft), "Eva", "Eins"),
		leser("4", "104", "", ArtLehrkraft),
	}})
	if err != nil || bericht.Uebersprungen != 0 {
		t.Fatalf("schreibePersonen: %v, übersprungen %d", err, bericht.Uebersprungen)
	}
	for ausweis, soll := range map[string]string{"101": "1968-03-04", "102": "1968-03-04", "103": "1968-03-04", "104": "-"} {
		var ist string
		if err := pool.QueryRow(ctx, `SELECT coalesce(geburtsdatum::text, '-') FROM leser WHERE barcode_id = $1`, ausweis).Scan(&ist); err != nil {
			t.Fatalf("Ausweis %s: %v", ausweis, err)
		}
		if ist != soll {
			t.Errorf("Ausweis %s: Geburtsdatum %s, erwartet %s", ausweis, ist, soll)
		}
	}
}

// Die E-Mail steht entweder an der Person oder an ihrem Konto oder in den Altdaten, nie nirgends und nie
// zweimal. Was keine Adresse ist oder nicht in die Spalte passt, wird keine Kontoadresse.
func TestMailOhneFeldStehtInDenAltdaten(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO benutzer (vorname, nachname, email, rolle) VALUES
		('Vera', 'Vorhanden', 'vera@schule.example', 'kollegium'), ('Gerd', 'Gleich', 'Gerd@example.org', 'kollegium')`); err != nil {
		t.Fatal(err)
	}
	mit := func(l Leser, vorname, nachname, mail string) Leser {
		l.Vorname, l.Nachname, l.EMail = vorname, nachname, mail
		return l
	}
	lang := strings.Repeat("a", 250) + "@example.org"
	liste := []Leser{
		mit(leser("1", "101", "07H1", ArtSchueler), "Kim", "Kind", "kind@example.org"),
		mit(leser("2", "102", "07H1", ArtSchueler), "Lu", "Lang", lang),
		mit(leser("3", "103", "", ArtLehrkraft), "Nora", "Neu", " Nora@Example.org "),
		mit(leser("4", "104", "", ArtLehrkraft), "Kai", "Kaputt", "keine Adresse"),
		mit(leser("5", "105", "", ArtLehrkraft), "Zoe", "Zweit", "nora@example.org"),
		mit(leser("6", "106", "", ArtLehrkraft), "Vera", "Vorhanden", "vera@privat.example"),
		mit(leser("7", "107", "", ArtLehrkraft), "Gerd", "Gleich", "gerd@example.org"),
		mit(leser("8", "108", "", ArtPraktikum), "Pia", "Praktikum", "pia@example.org"),
		mit(leser("9", "109", "", ArtLehrkraft), "Lena", "Laenge", lang),
	}
	zeilen := "Buchungsnummer,Lesernummer,eMail\n"
	for _, l := range liste {
		zeilen += l.ID + "," + l.Lesernummer + ",\"" + l.EMail + "\"\n"
	}
	ab := &Altbestand{Leser: liste, quelle: schreibeExport(t, map[string]string{dateiLeser: zeilen})}
	bericht, err := s.schreibePersonen(ctx, ab)
	if err != nil || bericht.Uebersprungen != 0 {
		t.Fatalf("schreibePersonen: %v, übersprungen %d", err, bericht.Uebersprungen)
	}
	if altdaten, err := s.schreibeAltdaten(ctx, ab, bericht); err != nil || altdaten.Leser != len(liste) {
		t.Fatalf("schreibeAltdaten: %v, %d Leser, erwartet %d", err, altdaten.Leser, len(liste))
	}
	for ausweis, want := range map[string]string{
		"101": "kind@example.org||-", "102": "-||" + lang, "103": "-|nora@example.org|-", "104": "-|altsoftware-4@altsoftware.invalid|keine Adresse",
		"105": "-|altsoftware-5@altsoftware.invalid|nora@example.org", "106": "-|vera@schule.example|vera@privat.example",
		"107": "-|Gerd@example.org|-", "108": "-||pia@example.org", "109": "-|altsoftware-9@altsoftware.invalid|" + lang,
	} {
		var got string
		if err := pool.QueryRow(ctx, `SELECT concat_ws('|', coalesce(l.eltern_email, '-'), coalesce(b.email, ''),
			coalesce(l.altdaten->0->'Leser'->0->>'eMail', '-')) FROM leser l LEFT JOIN benutzer b ON b.leser_id = l.id WHERE l.barcode_id = $1`,
			ausweis).Scan(&got); err != nil {
			t.Fatalf("Ausweis %s: %v", ausweis, err)
		}
		if got != want {
			t.Errorf("Ausweis %s: Feld, Konto, Altdaten = %q, erwartet %q", ausweis, got, want)
		}
	}
	if n := strings.Count(protokoll(), "die E-Mail ist keine Adresse"); n != 3 {
		t.Errorf("das Protokoll nennt %d unbrauchbare E-Mails, erwartet 3", n)
	}
}

// Was an einem vorhandenen Konto anders steht, was in kein Feld passt oder kein Feld bekam, steht in den
// Altdaten der Person; was ankam, steht nur an ihr.
func TestWasKeinFeldBekamStehtInDenAltdaten(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `INSERT INTO benutzer (vorname, nachname, email, rolle, anmeldeverfahren, ldap_kennung) VALUES
		('Vera', 'Vorhanden', 'vera@schule.example', 'kollegium', 'imap', NULL), ('Johann', 'Müller', 'jm@schule.example', 'kollegium', 'ldap', 'MUE'),
		('Nina', 'Nochleer', 'nina@schule.example', 'kollegium', 'imap', NULL),
		('Olga', 'Ohne', 'olga@schule.example', 'kollegium', 'imap', NULL)`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE leser SET telefon = '06000 1111', bemerkung = 'Alt', geburtsdatum = '1970-01-02'
		WHERE nachname IN ('Vorhanden', 'Ohne')`); err != nil {
		t.Fatal(err)
	}
	langerVorname, langeStrasse := strings.Repeat("V", 101), strings.Repeat("S", 256)
	// Eine 0 ist der leere Wert der bisherigen Bibliothekssoftware: Sie fehlt niemandem.
	zeilen := "Buchungsnummer,Lesernummer,Vorname,Nachname,Titel,Lesergruppe,Geburtsdatum,Telefon,Mobiltelefon,Bemerkung,Info,Adresse,PLZ,Ort,GesperrtAm\n" +
		"1,101,Vera,Vorhanden,,31,03/04/68 00:00:00,06000 9999,0170 1,Schlüssel Nr. 4,Info,Weg 1,12345,Ort,\n" +
		"2,102,Eva,Eins,,31,03/04/68 00:00:00,06000 2,0,Laptop,,,,,\n" +
		"3,103,Eva,Eins,,31,03/04/68 00:00:00,,,,,,,,\n" +
		"4,104,Hans,Mueller,MUE,31,,,,,,,,,\n" +
		"5,105,Nina,Nochleer,,31,03/04/75 00:00:00,06000 5,0170 5,Neu,Info,,,,\n" +
		"6,106,Kim,Kind,,30,kein Datum,06000 6,,Brille,,Weg 6,12345,Ort,\n" +
		"7,107," + langerVorname + ",Kind,,30,05/06/12 00:00:00,,,,," + langeStrasse + ",12345,Ort,\n" +
		"8,108,Olga,Ohne,,31,,0,0,0,0,,,,\n" +
		"9,109,Gerd,Gesperrt,,31,,,,,,,,,01/02/24 00:00:00\n"
	ab, err := leseAltbestandMit(schreibeExport(t, map[string]string{dateiLeser: zeilen,
		dateiLeserUG: "Buchungsnummer,KurzBez,Untergruppe\n30,\"07H1\",\"Schüler\"\n31,\"Le\",\"Lehrer\"\n"}), entscheidungen{})
	if err != nil {
		t.Fatal(err)
	}
	bericht, err := s.schreibePersonen(ctx, ab)
	if err != nil || bericht.Uebersprungen != 0 || bericht.Vorhanden != 4 {
		t.Fatalf("schreibePersonen: %v, übersprungen %d, vorhandene Konten %d, erwartet 4", err, bericht.Uebersprungen, bericht.Vorhanden)
	}
	if _, err := s.schreibeAltdaten(ctx, ab, bericht); err != nil {
		t.Fatal(err)
	}
	const angaben = `(SELECT string_agg(k || '=' || left(a->>k, 16), ', ' ORDER BY k) FROM jsonb_object_keys(a) k
		WHERE k NOT IN ('Buchungsnummer', 'Lesernummer', 'Lesergruppe', 'Titel'))`
	want := []string{
		"101: Adresse=Weg 1, Bemerkung=Schlüssel Nr. 4, Geburtsdatum=03/04/68 00:00:0, Info=Info, Mobiltelefon=0170 1, Ort=Ort, PLZ=12345, Telefon=06000 9999",
		"102: -", "103: -", "104: Nachname=Mueller, Vorname=Hans", "105: -",
		"106: Geburtsdatum=kein Datum", "107: Adresse=SSSSSSSSSSSSSSSS, Vorname=VVVVVVVVVVVVVVVV",
		"108: -", "109: GesperrtAm=01/02/24 00:00:0",
	}
	got := texte(t, pool, `SELECT barcode_id || ': ' || coalesce(`+angaben+`, '-')
		FROM (SELECT barcode_id, altdaten->0->'Leser'->0 AS a FROM leser) z WHERE a IS NOT NULL ORDER BY barcode_id`)
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Altdaten der Leser (-erwartet +ist):\n%s", diff)
	}
}
