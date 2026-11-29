package altsoftware

import (
	"context"
	"strings"
	"testing"
)

// Telefon, Bemerkung und, wo das Paket es so entscheidet, die E-Mail der Schüler kommen mit. Das
// Kollegium führt kein Telefon; die Bemerkung steht an jedem Leser.
func TestKontaktUndBemerkungKommenMit(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, protokoll := testSchreiber(t, pool, nil)

	mit := func(l Leser, email string) Leser {
		l.Telefon, l.Bemerkung, l.EMail = "06000 1234; 0170 999", "Laptop ausgeliehen", email
		return l
	}
	bericht, err := s.schreibePersonen(context.Background(), &Altbestand{leserregel: leserregel{SchuelerMail: true, Telefon: true}, Leser: []Leser{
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
		"104": "-|-|Laptop ausgeliehen",
		"105": "-|-|Laptop ausgeliehen",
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

// Ohne die Entscheidung im Paket bleiben E-Mail und Telefon der Schüler draußen: Beides darf die Schule
// nur mit Einwilligung führen.
func TestKontaktNurAufEntscheidung(t *testing.T) {
	pool := pgTestPool(t)
	leereAlles(t, pool)
	s, _ := testSchreiber(t, pool, nil)

	l := leser("1", "101", "07H1", ArtSchueler)
	l.EMail, l.Telefon = "kind@example.org", "06000 1234"
	if _, err := s.schreibePersonen(context.Background(), &Altbestand{Leser: []Leser{l}}); err != nil {
		t.Fatalf("schreibePersonen: %v", err)
	}
	if n := zaehle(t, pool, `SELECT count(*) FROM leser WHERE eltern_email IS NOT NULL OR telefon IS NOT NULL`); n != 0 {
		t.Errorf("%d Leser mit Eltern-E-Mail oder Telefon, erwartet keinen", n)
	}
}
