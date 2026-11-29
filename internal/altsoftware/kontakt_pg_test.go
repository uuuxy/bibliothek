package altsoftware

import (
	"context"
	"strings"
	"testing"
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
// Person zweimal in Altsoftware, trägt die zweite Zeile keines: Name und Geburtsdatum gibt es nur einmal.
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
	for ausweis, soll := range map[string]string{"101": "1968-03-04", "102": "1968-03-04", "103": "-", "104": "-"} {
		var ist string
		if err := pool.QueryRow(ctx, `SELECT coalesce(geburtsdatum::text, '-') FROM leser WHERE barcode_id = $1`, ausweis).Scan(&ist); err != nil {
			t.Fatalf("Ausweis %s: %v", ausweis, err)
		}
		if ist != soll {
			t.Errorf("Ausweis %s: Geburtsdatum %s, erwartet %s", ausweis, ist, soll)
		}
	}
}
