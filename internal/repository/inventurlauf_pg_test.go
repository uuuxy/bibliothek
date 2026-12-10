package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
)

// Zwei Läufe in verschiedenen Bereichen beeinflussen sich weder im Fortschritt noch beim
// Abschluss: Sie haben kein Exemplar gemeinsam.
func TestInventurParallelbetrieb(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)
	bearbeiter := legeBearbeiterAn(t, pool)

	mathe, deutsch := "Mathematik", "Deutsch"
	matheEx := legeSignaturMitExemplarenAn(t, pool, mathe, 5)
	deutschEx := legeSignaturMitExemplarenAn(t, pool, deutsch, 4)

	// Kollege A: Lauf für Mathematik, scannt 3 von 5.
	sessA, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &mathe}, "Mathematik", "")
	if err != nil {
		t.Fatalf("Session A anlegen: %v", err)
	}
	for _, ex := range matheEx[:3] {
		if _, err := repo.VerbucheScan(ctx, sessA.ID, sessA.Bereich(), ex); err != nil {
			t.Fatalf("Scan A: %v", err)
		}
	}

	// Kollege B startet daneben einen Lauf für Deutsch; der Fortschritt von A bleibt.
	sessB, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &deutsch}, "Deutsch", "")
	if err != nil {
		t.Fatalf("Session B anlegen: %v", err)
	}

	aErfasst := erfassungsZahl(t, pool, sessA.ID)
	if aErfasst != 3 {
		t.Errorf("A's Fortschritt nach B's Start = %d, erwartet 3", aErfasst)
	}

	// A schließt ab: genau die 2 nicht gescannten Mathe-Exemplare gelten als Verlust.
	verloren, _, err := repo.SchliesseLaufAb(ctx, sessA.ID, InventurBereich{Signatur: &mathe}, bearbeiter)
	if err != nil {
		t.Fatalf("Finish A: %v", err)
	}
	if verloren != 2 {
		t.Errorf("Mathe-Verluste = %d, erwartet 2", verloren)
	}

	// Der Bestand für Deutsch (der Bereich von B) bleibt unberührt.
	if ausgesondert := ausgesonderteZahl(t, pool, deutschEx); ausgesondert != 0 {
		t.Errorf("Deutsch-Exemplare fälschlich ausgesondert: %d (Session B lief parallel)", ausgesondert)
	}
	_ = sessB
}

// Ein verliehenes Buch ist beim Schüler und nicht verschwunden: Beim Abschluss wird es nicht
// als Verlust gebucht, obwohl es niemand scannen konnte.
func TestInventurAusgelieheneNichtVerloren(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)
	bearbeiter := legeBearbeiterAn(t, pool)

	physik := "Physik"
	ex := legeSignaturMitExemplarenAn(t, pool, physik, 3)
	leiheAus(t, pool, ex[0]) // ein Exemplar verliehen

	// Lauf starten, nichts scannen, abschließen: Nur die 2 im Regal fehlen. Das verliehene Buch
	// ist nicht darunter.
	sess, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &physik}, "Physik", "")
	if err != nil {
		t.Fatalf("Session anlegen: %v", err)
	}
	stand, err := repo.ZaehleStand(ctx, sess.ID, sess.Bereich())
	if err != nil {
		t.Fatalf("ZaehleStand: %v", err)
	}
	if stand != (LaufStand{Erwartet: 2, Fehlend: 2}) {
		t.Errorf("Stand mit 1 verliehenen = %+v, erwartet 2 erwartet und 2 fehlend", stand)
	}
	verloren, _, err := repo.SchliesseLaufAb(ctx, sess.ID, InventurBereich{Signatur: &physik}, bearbeiter)
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if verloren != 2 {
		t.Errorf("Verluste = %d, erwartet 2 (nur anwesende) — das verliehene Buch wurde fälschlich mitgezählt", verloren)
	}
	if ausgesondert := ausgesonderteZahl(t, pool, ex[:1]); ausgesondert != 0 {
		t.Error("das verliehene Buch wurde als Verlust ausgesondert")
	}
}

// Der partielle Unique-Index: Ein zweiter Start im selben Bereich wird als
// ErrInventurLaeuftBereits abgewiesen und übernimmt nicht den Fortschritt des ersten.
func TestInventurEinOffenerLaufJeBereich(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)

	chemie := "Chemie"
	legeSignaturMitExemplarenAn(t, pool, chemie, 2)

	if _, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &chemie}, "Chemie", ""); err != nil {
		t.Fatalf("erste Session: %v", err)
	}

	_, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &chemie}, "Chemie", "")
	if !errors.Is(err, ErrInventurLaeuftBereits) {
		t.Errorf("zweite Session im selben Scope = %v, erwartet ErrInventurLaeuftBereits", err)
	}

	// Nach dem Verwerfen ist der Bereich wieder frei.
	offen, err := repo.LadeOffeneLaeufe(ctx)
	if err != nil {
		t.Fatalf("ListOffene: %v", err)
	}
	if len(offen) != 1 {
		t.Fatalf("len(offen) = %d, erwartet 1 offene Session", len(offen))
	}
	if err := repo.VerwerfeLauf(ctx, offen[0].ID); err != nil {
		t.Fatalf("Abort: %v", err)
	}
	if _, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &chemie}, "Chemie", ""); err != nil {
		t.Errorf("nach Abbruch muss ein Neustart möglich sein, war: %v", err)
	}
}

// Eine Inventur nach Fach und Jahrgang erfasst genau die Titel mit passendem Fach und passendem
// Jahrgangsbereich, nicht die mit anderem Fach oder außerhalb des Jahrgangs.
func TestInventurBereichFachUndJahrgang(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)
	bearbeiter := legeBearbeiterAn(t, pool)

	matheKl5 := legeFachExemplarAn(t, pool, "Mathematik", 5, 6, "BC-MA5")  // im Scope
	matheKl9 := legeFachExemplarAn(t, pool, "Mathematik", 9, 10, "BC-MA9") // falsche Klasse
	deutschKl5 := legeFachExemplarAn(t, pool, "Deutsch", 5, 6, "BC-DE5")   // falsches Fach
	// Ein Titel ohne Jahrgangsangabe gehört zu keinem Jahrgang. Läge er in jeder Inventur der
	// Jahrgänge 5 bis 10, stünde er beim Abschluss als Verlust im Bericht.
	matheOhne := legeFachExemplarAn(t, pool, "Mathematik", 5, 6, "BC-MA0")
	if _, err := pool.Exec(ctx, `UPDATE buecher_titel SET jahrgang_von = NULL, jahrgang_bis = NULL
		WHERE id = (SELECT titel_id FROM buecher_exemplare WHERE id = $1)`, matheOhne); err != nil {
		t.Fatalf("Titel ohne Jahrgang: %v", err)
	}

	subject, grade := "Mathematik", 5
	scope := InventurBereich{Fach: &subject, Jahrgang: &grade}

	sess, err := repo.LegeLaufAn(ctx, "filter", scope, "Mathematik · Kl. 5", "")
	if err != nil {
		t.Fatalf("Filter-Session anlegen: %v", err)
	}
	if stand, err := repo.ZaehleStand(ctx, sess.ID, scope); err != nil {
		t.Fatalf("ZaehleStand: %v", err)
	} else if stand.Erwartet != 1 {
		t.Errorf("Scope 'Mathe Kl.5' = %d, erwartet 1", stand.Erwartet)
	}

	// Die Warnung beim Scan: Nur das Exemplar mit passendem Fach und Jahrgang gehört dazu.
	if in, err := repo.IstExemplarImBereich(ctx, matheKl5, scope); err != nil {
		t.Fatalf("IstExemplarImBereich matheKl5: %v", err)
	} else if !in {
		t.Error("Mathe Kl.5 sollte im Scope sein")
	}

	if in, err := repo.IstExemplarImBereich(ctx, deutschKl5, scope); err != nil {
		t.Fatalf("IstExemplarImBereich deutschKl5: %v", err)
	} else if in {
		t.Error("Deutsch Kl.5 sollte NICHT im Scope sein (falsches Fach)")
	}
	if in, err := repo.IstExemplarImBereich(ctx, matheOhne, scope); err != nil {
		t.Fatalf("IstExemplarImBereich matheOhne: %v", err)
	} else if in {
		t.Error("Mathe ohne Jahrgang sollte NICHT im Scope einer Klasse sein")
	}

	// Nichts scannen, abschließen: Genau das eine Exemplar im Bereich fehlt.
	verloren, _, err := repo.SchliesseLaufAb(ctx, sess.ID, scope, bearbeiter)
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if verloren != 1 {
		t.Errorf("Verluste = %d, erwartet 1 (nur Mathe Kl.5)", verloren)
	}
	if aus := ausgesonderteZahl(t, pool, []string{matheKl5}); aus != 1 {
		t.Errorf("In-Scope Mathe Kl.5 nicht als Verlust ausgesondert: %d", aus)
	}
	if aus := ausgesonderteZahl(t, pool, []string{matheKl9, deutschKl5, matheOhne}); aus != 0 {
		t.Errorf("Out-of-Scope-Exemplare fälschlich ausgesondert: %d", aus)
	}
}

// VerbucheScan liefert den Stand des Laufs. Ein zweiter Scan desselben Exemplars ändert ihn
// nicht, ein Scan in einem anderen Lauf auch nicht.
func TestVerbucheScan_ZaehltExemplareNichtScans(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)

	mathe, deutsch := "Mathematik", "Deutsch"
	matheEx := legeSignaturMitExemplarenAn(t, pool, mathe, 2)
	deutschEx := legeSignaturMitExemplarenAn(t, pool, deutsch, 1)
	matheLauf, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &mathe}, "Mathematik", "")
	if err != nil {
		t.Fatalf("Lauf Mathematik anlegen: %v", err)
	}
	deutschLauf, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &deutsch}, "Deutsch", "")
	if err != nil {
		t.Fatalf("Lauf Deutsch anlegen: %v", err)
	}

	for i, schritt := range []struct {
		lauf     *Inventurlauf
		exemplar string
		stand    LaufStand
	}{
		{matheLauf, matheEx[0], LaufStand{Erwartet: 2, Fehlend: 1}},
		{matheLauf, matheEx[0], LaufStand{Erwartet: 2, Fehlend: 1}},
		{deutschLauf, deutschEx[0], LaufStand{Erwartet: 1, Fehlend: 0}},
		{matheLauf, matheEx[1], LaufStand{Erwartet: 2, Fehlend: 0}},
	} {
		stand, err := repo.VerbucheScan(ctx, schritt.lauf.ID, schritt.lauf.Bereich(), schritt.exemplar)
		if err != nil {
			t.Fatalf("Scan %d: %v", i+1, err)
		}
		if stand != schritt.stand {
			t.Errorf("Scan %d: Stand = %+v, erwartet %+v", i+1, stand, schritt.stand)
		}
	}
}

// Steht ein Buch im Regal, das laut Programm verliehen oder gesperrt ist, und wird es gescannt,
// zählt es nicht als gefunden: Der Abschluss erwartet es nicht. Der Stand nennt als fehlend
// genau die Bücher, die der Abschluss danach als Verlust bucht. Zählte er jede Erfassung, hieße
// es „alle gescannt", und der Abschluss buchte trotzdem einen Verlust.
func TestZaehleStand_NenntWasDerAbschlussBucht(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)
	bearbeiter := legeBearbeiterAn(t, pool)

	biologie := "Biologie"
	ex := legeSignaturMitExemplarenAn(t, pool, biologie, 4)
	leiheAus(t, pool, ex[2])
	if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET ist_ausleihbar = false WHERE id = $1`, ex[3]); err != nil {
		t.Fatalf("Exemplar sperren: %v", err)
	}
	lauf, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &biologie}, "Biologie", "")
	if err != nil {
		t.Fatalf("Lauf anlegen: %v", err)
	}

	// Gescannt: ein erwartetes Buch, das verliehene und das gesperrte. Das zweite erwartete fehlt.
	var stand LaufStand
	for _, id := range []string{ex[0], ex[2], ex[3]} {
		if stand, err = repo.VerbucheScan(ctx, lauf.ID, lauf.Bereich(), id); err != nil {
			t.Fatalf("Scan: %v", err)
		}
	}
	if stand != (LaufStand{Erwartet: 2, Fehlend: 1}) {
		t.Errorf("Stand nach drei Scans = %+v, erwartet 2 erwartet und 1 fehlend", stand)
	}

	verloren, _, err := repo.SchliesseLaufAb(ctx, lauf.ID, lauf.Bereich(), bearbeiter)
	if err != nil {
		t.Fatalf("Abschluss: %v", err)
	}
	if verloren != stand.Fehlend {
		t.Errorf("Abschluss buchte %d Verluste, der Stand nannte %d fehlend", verloren, stand.Fehlend)
	}
	if aus := ausgesonderteZahl(t, pool, ex[1:2]); aus != 1 {
		t.Error("das nicht gescannte, erwartete Buch ist nicht als Verlust gebucht")
	}
}

// Eine unbekannte Kennung ist kein Erfolg: Die Tür antwortet 404, statt „verworfen" zu melden.
func TestVerwerfeLauf_UnbekannterLaufIstNichtGefunden(t *testing.T) {
	repo := NewInventurAbfragen(pgTestPool(t))
	err := repo.VerwerfeLauf(context.Background(), "00000000-0000-0000-0000-000000000000")
	if !errors.Is(err, ErrInventurlaufNichtGefunden) {
		t.Errorf("VerwerfeLauf(unbekannt) = %v, erwartet ErrInventurlaufNichtGefunden", err)
	}
}

// Der Abschluss sperrt genau den genannten, noch offenen Lauf. Ist er schon abgeschlossen (ein
// zweiter Klick, ein anderer Platz), gibt es keinen; ein anderer offener Lauf bleibt unberührt.
// Sonst buchte der Abschluss dessen Bereich als Verlust.
func TestSperreLaufFuerAbschluss_NurDerGenannteOffeneLauf(t *testing.T) {
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	ctx := context.Background()
	repo := NewInventurAbfragen(pool)

	deu, mat := "BIB Deu", "BIB Mat"
	erster, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &deu}, "Signatur BIB Deu", "")
	if err != nil {
		t.Fatalf("Lauf Deu: %v", err)
	}
	zweiter, err := repo.LegeLaufAn(ctx, "signature", InventurBereich{Signatur: &mat}, "Signatur BIB Mat", "")
	if err != nil {
		t.Fatalf("Lauf Mat: %v", err)
	}

	gesperrt, err := repo.SperreLaufFuerAbschluss(ctx, zweiter.ID)
	if err != nil || gesperrt.ID != zweiter.ID {
		t.Fatalf("offener Lauf: %v, Kennung %v, erwartet %s", err, gesperrt, zweiter.ID)
	}

	if _, err := pool.Exec(ctx, `UPDATE inventur_sessions SET abgeschlossen_am = now() WHERE id = $1`, erster.ID); err != nil {
		t.Fatalf("ersten Lauf abschließen: %v", err)
	}
	if lauf, err := repo.SperreLaufFuerAbschluss(ctx, erster.ID); !errors.Is(err, pgx.ErrNoRows) {
		t.Errorf("abgeschlossener Lauf: %v, Lauf %+v; erwartet keinen (pgx.ErrNoRows), nicht den anderen offenen", err, lauf)
	}
}
