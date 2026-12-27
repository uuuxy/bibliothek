package repository_test

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"testing"

	"bibliothek/internal/lusd"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/testweg"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Zusammenführen zweier Datensätze — das Sicherheitsnetz hinter der Vorschau-Paarung,
// am echten Postgres: Vorgänge wandern, die Quelle verschwindet, das Ziel trägt die
// LUSD-frischen Stammdaten, Sperre und Abgänger-Stempel werden bereinigt, und die
// Protokollspuren zeigen auf den verbliebenen Datensatz.

func zfZaehle(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestZusammenfuehren_QuelleGehtImZielAuf(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	// Ziel: der alte Datensatz mit Ausweis — vom letzten Jahr bestätigt, jetzt Abgänger in
	// der Karenz (der Export hat ihn unter neuem Namen nicht wiedererkannt).
	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Alt", Nachname: "Name", Klasse: "07A", Barcode: "ZF-1", Geburtsdatum: testdaten.Datum(2012, 3, 3), IstAbgaenger: true})
	// Quelle: der frisch importierte Datensatz — von der LUSD soeben bestätigt, mit
	// Anschrift und Klasse, und mit einer offenen Ausleihe, die schon an ihm hängt.
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Neu", Nachname: "Name", Klasse: "08A", Barcode: "ZF-2", Geburtsdatum: testdaten.Datum(2012, 3, 3)})
	if _, err := pool.Exec(ctx, `UPDATE schueler SET lusd_bestaetigt_am = NOW(), strasse = 'Neuweg', plz = '12345', ort = 'Beispielhausen' WHERE id = $1`, quelle); err != nil {
		t.Fatal(err)
	}
	testdaten.LegeOffeneAusleiheAn(t, pool, quelle, "ZFQ")
	// Protokollspur der Quelle (Lesehistorie) — muss danach auf das Ziel zeigen.
	if _, err := pool.Exec(ctx, `INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, details)
		VALUES ('ausleihen', 'CREATE', gen_random_uuid(), 'USER', jsonb_build_object('schueler_id', $1::text, 'entleiher', 'Neu Name'))`, quelle); err != nil {
		t.Fatal(err)
	}

	erg, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle})
	if err != nil {
		t.Fatalf("Zusammenführen: %v", err)
	}
	if erg.ZielID != ziel || erg.BarcodeID != "ZF-1" || erg.QuelleBarcode != "ZF-2" || erg.Ausleihen != 1 || erg.Nachname != "Name" || erg.Vorname != "Neu" {
		t.Errorf("Ergebnis falsch: %+v", erg)
	}

	if n := zfZaehle(t, pool, `SELECT count(*) FROM schueler WHERE id = $1`, quelle); n != 0 {
		t.Error("die Quelle existiert noch")
	}
	var vorname, klasse, strasse, grund string
	var abg, gesperrt, seit bool
	if err := pool.QueryRow(ctx, `SELECT vorname, klasse, COALESCE(strasse,''), ist_abgaenger, ist_gesperrt, COALESCE(block_reason,''), abgaenger_seit IS NOT NULL
		FROM schueler WHERE id = $1`, ziel).Scan(&vorname, &klasse, &strasse, &abg, &gesperrt, &grund, &seit); err != nil {
		t.Fatal(err)
	}
	// LUSD führend: Name, Klasse und Anschrift der frischer bestätigten Quelle.
	if vorname != "Neu" || !lusd.IstKlasseGleich(klasse, "08A") || strasse != "Neuweg" {
		t.Errorf("Stammdaten nicht von der LUSD-frischen Seite: vorname=%q klasse=%q strasse=%q", vorname, klasse, strasse)
	}
	// Kein Abgänger mehr, und die automatische Sperre fällt auch mit der offenen Ausleihe.
	if abg || seit || gesperrt || grund != "" {
		t.Errorf("Status falsch: abg=%v seit=%v gesperrt=%v grund=%q", abg, seit, gesperrt, grund)
	}
	if n := zfZaehle(t, pool, `SELECT count(*) FROM ausleihen WHERE schueler_id = $1 AND rueckgabe_am IS NULL`, ziel); n != 1 {
		t.Errorf("offene Ausleihe nicht gewandert (n=%d)", n)
	}
	if n := zfZaehle(t, pool, `SELECT count(*) FROM audit_log WHERE tabelle='ausleihen' AND details->>'schueler_id' = $1`, ziel); n != 1 {
		t.Errorf("Protokollspur zeigt nicht auf das Ziel (n=%d)", n)
	}
}

// Ohne offene Vorgänge fällt die automatische Abgänger-Sperre des Ziels; eine manuelle
// Sperre bliebe (anderer Grund) — hier der automatische Fall.
func TestZusammenfuehren_HebtAbgaengerSperreOhneVorgaengeAuf(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Alt", Nachname: "Frei", Klasse: "07A", Barcode: "ZF-3", Geburtsdatum: testdaten.Datum(2012, 4, 4), IstAbgaenger: true})
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Alt", Nachname: "Frei-Neu", Klasse: "08A", Barcode: "ZF-4", Geburtsdatum: testdaten.Datum(2012, 4, 4)})

	if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle}); err != nil {
		t.Fatal(err)
	}
	var gesperrt bool
	var grund *string
	if err := pool.QueryRow(ctx, `SELECT ist_gesperrt, block_reason FROM schueler WHERE id = $1`, ziel).Scan(&gesperrt, &grund); err != nil {
		t.Fatal(err)
	}
	if gesperrt || grund != nil {
		t.Errorf("Ziel ohne Vorgänge muss entsperrt sein: gesperrt=%v grund=%v", gesperrt, grund)
	}
}

func TestZusammenfuehren_Abweisungen(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	a := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "A", Nachname: "Eins", Klasse: "07A", Barcode: "ZF-5", Geburtsdatum: testdaten.Datum(2012, 5, 5)})
	anon := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Abgänger", Nachname: "Anonymisiert-x", Klasse: "ABG", Barcode: "ANON-x"})
	if _, err := pool.Exec(ctx, `UPDATE schueler SET anonymized_at = NOW() WHERE id = $1`, anon); err != nil {
		t.Fatal(err)
	}

	if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: a, QuelleID: a}); !errors.Is(err, repository.ErrZusammenfuehrenGleich) {
		t.Errorf("gleicher Datensatz: %v", err)
	}
	if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: a, QuelleID: anon}); !errors.Is(err, repository.ErrZusammenfuehrenAnonymisiert) {
		t.Errorf("anonymisierte Quelle: %v", err)
	}
	if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: a, QuelleID: "00000000-0000-0000-0000-000000000000"}); !errors.Is(err, repository.ErrZusammenfuehrenNichtGefunden) {
		t.Errorf("unbekannte Quelle: %v", err)
	}
	if n := zfZaehle(t, pool, `SELECT count(*) FROM schueler WHERE deleted_at IS NULL`); n != 2 {
		t.Errorf("Abweisungen dürfen nichts verändern (n=%d)", n)
	}
}

// Die Kandidatensuche findet Abgänger und Gesperrte, nie den Ausgangsdatensatz selbst
// und nie Anonymisierte.
func TestZusammenfuehren_KandidatenSucheSiehtAbgaenger(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	ich := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Mira", Nachname: "Suchwort", Klasse: "07A", Barcode: "ZF-6", Geburtsdatum: testdaten.Datum(2012, 6, 6)})
	alt := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Mira", Nachname: "Suchwort-Alt", Klasse: "06A", Barcode: "ZF-7", Geburtsdatum: testdaten.Datum(2012, 6, 6), IstAbgaenger: true})
	anon := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Mira", Nachname: "Suchwort-Anon", Klasse: "ABG", Barcode: "ZF-8"})
	if _, err := pool.Exec(ctx, `UPDATE schueler SET anonymized_at = NOW() WHERE id = $1`, anon); err != nil {
		t.Fatal(err)
	}
	// Die Liste zählt nur die offenen Ausleihen des Treffers: keine zurückgegebene, keine fremde.
	testdaten.LegeOffeneAusleiheAn(t, pool, alt, "ZFK1")
	testdaten.LegeOffeneAusleiheAn(t, pool, alt, "ZFK2")
	testdaten.LegeOffeneAusleiheAn(t, pool, alt, "ZFK4")
	testdaten.LegeOffeneAusleiheAn(t, pool, ich, "ZFK3")
	if _, err := pool.Exec(ctx, `UPDATE ausleihen SET rueckgabe_am = NOW() + interval '1 minute'
		WHERE exemplar_id = (SELECT id FROM buecher_exemplare WHERE barcode_id = 'EX-ZFK2')`); err != nil {
		t.Fatal(err)
	}

	// Die Sperre von Hand und die Art kommen mit: Der Vermerk „gesperrt“ folgt der Regel der
	// Theke (sperrStatus.ausleiheGesperrt) und braucht beide.
	if _, err := pool.Exec(ctx, `UPDATE leser SET is_manually_blocked = true WHERE id = $1`, alt); err != nil {
		t.Fatal(err)
	}

	treffer, err := repository.FindeZusammenfuehrenKandidaten(ctx, pool, ich, "Suchwort", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(treffer) != 1 || treffer[0].Nachname != "Suchwort-Alt" || !treffer[0].IstAbgaenger || !treffer[0].IstGesperrt {
		t.Fatalf("FindeZusammenfuehrenKandidaten(…) = %+v, erwartet genau den gesperrten Abgänger", treffer)
	}
	if !treffer[0].IstVonHandGesperrt || treffer[0].Art != "schueler" {
		t.Errorf("Treffer: is_manually_blocked = %v, art = %q; erwartet true und schueler",
			treffer[0].IstVonHandGesperrt, treffer[0].Art)
	}
	if treffer[0].OffeneAusleihen != 2 {
		t.Errorf("offene Ausleihen des Treffers = %d, erwartet 2", treffer[0].OffeneAusleihen)
	}
}

// Gate über alle Tabellen, die an einem Schüler hängen: Der erste Test säte nur die
// Ausleihe (FK RESTRICT — ein ausgelassener Schritt bräche laut). Vormerkungen und Foto
// hängen per CASCADE, der Bescheid per SET NULL: Fällt ihr UPDATE weg, nimmt der DELETE
// der Quelle sie still mit bzw. lässt sie personenlos zurück.
//
// Die Tabellen kommen aus testdaten.DSGVOLeserQuellen, nicht aus einer Abschrift: Eine
// eigene Liste bleibt stehen, wenn eine Migration eine neue Tabelle in die echte Liste
// bringt, wie Migration 110 die Bescheide.
// Das Zusammenführen ließe den Bescheid der Quelle dann ohne Schüler
// zurück: weg aus der Akte, weg aus der Art.-15-Auskunft, und die Tilgung (sie sucht
// über schueler_id) fände Name und Anschrift im Snapshot nie mehr. Eine neue
// Quelle ohne Fall im switch macht diesen Test rot.
func TestZusammenfuehren_JedeTabelleWandert(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ziel", Nachname: "Tabelle", Klasse: "07A", Barcode: "ZF-T1", Geburtsdatum: testdaten.Datum(2012, 7, 7)})
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Quelle", Nachname: "Tabelle", Klasse: "07A", Barcode: "ZF-T2", Geburtsdatum: testdaten.Datum(2012, 7, 7)})

	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("%s: %v", sql[:40], err)
		}
	}
	type zaehlung struct{ was, sql string }
	var zaehlungen []zaehlung
	for _, q := range testdaten.DSGVOLeserQuellen {
		switch q.Tabelle {
		case "leser":
			// Die Zeile selbst wandert nicht — sie geht im Ziel auf.
		case "ausleihen":
			testdaten.LegeOffeneAusleiheAn(t, pool, quelle, "ZFT")
			zaehlungen = append(zaehlungen, zaehlung{"ausleihen", `SELECT count(*) FROM ausleihen WHERE schueler_id = $1`})
		case "schadensfaelle":
			testdaten.LegeOffenenSchadenAn(t, pool, quelle, "ZFT")
			zaehlungen = append(zaehlungen, zaehlung{"schadensfaelle", `SELECT count(*) FROM schadensfaelle WHERE schueler_id = $1`})
		case "vormerkungen":
			titelID := testdaten.LegeTitelAn(t, pool, "Vormerktitel-ZFT")
			exec(`INSERT INTO vormerkungen (titel_id, schueler_id) VALUES ($1, $2)`, titelID, quelle)
			zaehlungen = append(zaehlungen, zaehlung{"vormerkungen", `SELECT count(*) FROM vormerkungen WHERE schueler_id = $1`})
		case "schueler_fotos":
			exec(`INSERT INTO schueler_fotos (schueler_id, foto_encrypted) VALUES ($1, '\x00'::bytea)`, quelle)
			zaehlungen = append(zaehlungen, zaehlung{"schueler_fotos", `SELECT count(*) FROM schueler_fotos WHERE schueler_id = $1`})
		case "schadensersatz_bescheide":
			exec(`INSERT INTO schadensersatz_bescheide
					(schueler_id, mittel, kassenjahr, laufende_nr, referenznummer, frist_bis, gesamtbetrag, empfaenger_snapshot)
				VALUES ($1, 'land', 2026, 1, '4711 2026 1234 0001', CURRENT_DATE + 28, 24.90,
					jsonb_build_object('name', 'Quelle Tabelle'))`, quelle)
			zaehlungen = append(zaehlungen, zaehlung{"schadensersatz_bescheide", `SELECT count(*) FROM schadensersatz_bescheide WHERE schueler_id = $1`})
		case "audit_log":
			exec(`INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, details)
				VALUES ('ausleihen', 'CREATE', gen_random_uuid(), 'USER', jsonb_build_object('schueler_id', $1::text))`, quelle)
			exec(`INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, details)
				VALUES ('schueler', 'UPDATE', $1::uuid, 'USER', '{"feld":"klasse"}'::jsonb)`, quelle)
			// Die Spur einer Forderung und einer Vormerkung, die mit ihrem Titel gelöscht
			// wurden, trägt den Leser ebenfalls in den Details (protokolliereOffeneForderungen,
			// ProtokolliereWartendeBezuege). Bliebe sie an der Quelle, fände die Tilgung des
			// Ziels den Namen darin nicht.
			exec(`INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, details)
				VALUES ('schadensfaelle', 'DELETE', gen_random_uuid(), 'SYSTEM',
					jsonb_build_object('schueler_id', $1::text, 'schuldner', 'Quelle Tabelle'))`, quelle)
			exec(`INSERT INTO audit_log (tabelle, aktion, datensatz_id, akteur, details)
				VALUES ('vormerkungen', 'DELETE', gen_random_uuid(), 'SYSTEM',
					jsonb_build_object('schueler_id', $1::text, 'betrifft', 'Quelle Tabelle'))`, quelle)
			zaehlungen = append(zaehlungen,
				zaehlung{"audit_log Lesehistorie", `SELECT count(*) FROM audit_log WHERE tabelle = 'ausleihen' AND details->>'schueler_id' = $1`},
				zaehlung{"audit_log Datensatz-Historie", `SELECT count(*) FROM audit_log WHERE tabelle = 'schueler' AND aktion = 'UPDATE' AND datensatz_id = $1::uuid`},
				zaehlung{"audit_log Spur einer gelöschten Forderung", `SELECT count(*) FROM audit_log WHERE tabelle = 'schadensfaelle' AND details->>'schueler_id' = $1`},
				zaehlung{"audit_log Spur einer gelöschten Vormerkung", `SELECT count(*) FROM audit_log WHERE tabelle = 'vormerkungen' AND details->>'schueler_id' = $1`})
		case "audit_logs":
			exec(`INSERT INTO audit_logs (aktion, details) VALUES ('LUSD_ID_NACHGETRAGEN', jsonb_build_object('schueler_id', $1::text))`, quelle)
			zaehlungen = append(zaehlungen, zaehlung{"audit_logs", `SELECT count(*) FROM audit_logs WHERE aktion = 'LUSD_ID_NACHGETRAGEN' AND details->>'schueler_id' = $1`})
		case "nachbuch_meldungen":
			// Migration 117: die Quelle stand als Vorbesitzer in einer Meldung der Theke.
			exec(`INSERT INTO nachbuch_meldungen (idempotency_key, barcode, ergebnis, grund, vorbesitzer_schueler_id, gescannt_am)
				VALUES (gen_random_uuid(), 'B-ZFT-NB', 'umgebucht', 'Zusammenführen-Gate', $1, NOW())`, quelle)
			zaehlungen = append(zaehlungen, zaehlung{"nachbuch_meldungen", `SELECT count(*) FROM nachbuch_meldungen WHERE ausleiher_schueler_id = $1 OR vorbesitzer_schueler_id = $1`})
		case "benutzer":
			// Migration 123: Auf die Quelle zeigt ein Zugangskonto. Nach dem
			// Zusammenführen muss es auf das Ziel zeigen — sonst macht der DELETE der
			// Quelle die Anmeldung still leserlos, und die Person sieht ihre Bücher nicht
			// mehr. (Beide Seiten mit eigenem Konto bricht bewusst ab; das prüft
			// TestZusammenfuehren_ZweiKontenBrichtAb.)
			exec(`INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv, leser_id)
				VALUES ('Zft', 'Konto', 'zft-konto@test.invalid', 'kollegium', true, $1::uuid)`, quelle)
			zaehlungen = append(zaehlungen, zaehlung{"benutzer", `SELECT count(*) FROM benutzer WHERE leser_id = $1`})
		case "leser_nicht_doppelt":
			// Wandert nicht: Das Paar fällt mit der Quelle (ON DELETE CASCADE). Ob das Ziel mit dem
			// anderen Leser verwechselt werden kann, fragt „Vielleicht doppelt“ danach neu; das
			// prüft TestVielleichtDoppelt_ZusammenfuehrenNimmtDasPaarMit.
		default:
			t.Fatalf("testdaten.DSGVOLeserQuellen kennt %s (%s), das Zusammenführen-Gate nicht — "+
				"verschiebeVorgaenge und diesen Test nachziehen", q.Tabelle, q.Bezug)
		}
	}

	erg, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle})
	if err != nil {
		t.Fatalf("Zusammenführen: %v", err)
	}
	if erg.NachbuchMeldungen != 1 {
		t.Errorf("Ergebnis nennt %d Nachbuch-Meldungen, erwartet 1", erg.NachbuchMeldungen)
	}

	for _, z := range zaehlungen {
		if n := zfZaehle(t, pool, z.sql, ziel); n != 1 {
			t.Errorf("%s = %d, erwartet 1 Zeile am Ziel", z.was, n)
		}
	}
	// Nichts hängt mehr an der Quelle — weder als FK noch als Protokollschlüssel.
	for _, z := range zaehlungen {
		if n := zfZaehle(t, pool, z.sql, quelle); n != 0 {
			t.Errorf("%s: Quelle hat noch %d Zeile(n)", z.was, n)
		}
	}

	// Der Rückweg-Eintrag nennt jede gewanderte Zeile (Rasterfrage 10). Die Protokollzeilen
	// stehen nicht darin: Sie tragen den Leser nur als Schlüssel in den Details.
	rueckwegSchluessel := map[string]string{
		"ausleihen": "ausleihen", "schadensfaelle": "schadensfaelle", "vormerkungen": "vormerkungen",
		"schueler_fotos": "foto", "schadensersatz_bescheide": "bescheide",
		"nachbuch_meldungen": "nachbuch_meldungen", "benutzer": "konten",
	}
	var gewandert map[string]any
	if err := pool.QueryRow(ctx, `SELECT details->'gewandert' FROM audit_log
		WHERE tabelle = 'schueler' AND aktion = 'ZUSAMMENGEFUEHRT' AND datensatz_id = $1::uuid`, ziel).Scan(&gewandert); err != nil {
		t.Fatalf("Rückweg-Eintrag lesen: %v", err)
	}
	for _, z := range zaehlungen {
		if strings.HasPrefix(z.was, "audit_log") {
			continue
		}
		schluessel, bekannt := rueckwegSchluessel[z.was]
		if !bekannt {
			t.Errorf("%s wandert, rueckwegSchluessel kennt die Tabelle nicht — schreibeRueckwegEintrag und diesen Test nachziehen", z.was)
			continue
		}
		switch wert := gewandert[schluessel].(type) {
		case []any:
			if len(wert) != 1 {
				t.Errorf("Rückweg-Eintrag: %s nennt %d Kennungen, erwartet 1", schluessel, len(wert))
			}
		case bool:
			if !wert {
				t.Errorf("Rückweg-Eintrag: %s = false, erwartet true", schluessel)
			}
		default:
			t.Errorf("Rückweg-Eintrag ohne %s (Tabelle %s): %+v", schluessel, z.was, gewandert)
		}
	}
}

// Rückweg (Rasterfrage 10): Ein falsch bestätigtes Paar muss sich wieder trennen lassen.
// Der Eintrag in audit_log (tabelle='schueler', datensatz_id=Ziel, in der Transaktion)
// trägt die Stammdaten der Quelle, den Stand des Ziels davor und die Kennungen der
// gewanderten Zeilen — dieser Test geht den Rückweg am Ergebnis: Quelle aus dem Eintrag
// neu anlegen, Ausleihe zurückschlüsseln, Ziel auf den alten Stand setzen.
func TestZusammenfuehren_RueckwegAusDemProtokoll(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Alt", Nachname: "Rueckweg", Klasse: "07A", Barcode: "ZF-R1", Geburtsdatum: testdaten.Datum(2012, 8, 8), IstAbgaenger: true})
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Falsch", Nachname: "Rueckweg", Klasse: "08B", Barcode: "ZF-R2", Geburtsdatum: testdaten.Datum(2012, 8, 8)})
	if _, err := pool.Exec(ctx, `UPDATE schueler SET lusd_bestaetigt_am = NOW(), strasse = 'Irrweg', plz = '12345', ort = 'Beispielhausen' WHERE id = $1`, quelle); err != nil {
		t.Fatal(err)
	}
	testdaten.LegeOffeneAusleiheAn(t, pool, quelle, "ZFR")

	if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle}); err != nil {
		t.Fatal(err)
	}

	// Der Eintrag: in der Transaktion, am Ziel, mit allem, was der Rückweg braucht.
	var details map[string]any
	if err := pool.QueryRow(ctx, `SELECT details FROM audit_log WHERE tabelle = 'schueler' AND aktion = 'ZUSAMMENGEFUEHRT' AND datensatz_id = $1::uuid`, ziel).Scan(&details); err != nil {
		t.Fatalf("Rückweg-Eintrag fehlt: %v", err)
	}
	teil := func(k string) map[string]any {
		t.Helper()
		m, ok := details[k].(map[string]any)
		if !ok {
			t.Fatalf("Eintrag ohne %q: %+v", k, details)
		}
		return m
	}
	q, vorher, gewandert := teil("quelle"), teil("ziel_vorher"), teil("gewandert")
	ausleihen, ok := gewandert["ausleihen"].([]any)
	if !ok {
		t.Fatalf("gewandert.ausleihen fehlt: %+v", gewandert)
	}
	if q["id"] != quelle || q["barcode_id"] != "ZF-R2" || q["vorname"] != "Falsch" || q["strasse"] != "Irrweg" || q["geburtsdatum"] != "2012-08-08" {
		t.Errorf("Quelle unvollständig im Eintrag: %+v", q)
	}
	if vorher["vorname"] != "Alt" || vorher["ist_abgaenger"] != true || vorher["block_reason"] == nil {
		t.Errorf("Ziel-Stand davor unvollständig: %+v", vorher)
	}
	if len(ausleihen) != 1 {
		t.Fatalf("gewanderte Ausleihe fehlt: %+v", gewandert)
	}

	// Der Rückweg von Hand, allein aus dem Eintrag — erst das Ziel zurück (sonst
	// kollidiert Name + Geburtsdatum am Unique-Index), dann die Quelle neu, dann die Zeilen.
	if _, err := pool.Exec(ctx, `UPDATE schueler SET vorname = $2, nachname = $3, klasse = $4, ist_abgaenger = true, ist_gesperrt = true, block_reason = $5 WHERE id = $1`,
		ziel, vorher["vorname"], vorher["nachname"], vorher["klasse"], vorher["block_reason"]); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO schueler (id, barcode_id, vorname, nachname, klasse, geburtsdatum, abgaenger_jahr, strasse, plz, ort)
		VALUES ($1, $2, $3, $4, $5, $6::date, 2031, $7, $8, $9)`,
		q["id"], q["barcode_id"], q["vorname"], q["nachname"], q["klasse"], q["geburtsdatum"], q["strasse"], q["plz"], q["ort"]); err != nil {
		t.Fatalf("Quelle aus dem Eintrag neu anlegen: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE ausleihen SET schueler_id = $1 WHERE id = $2::uuid`, quelle, ausleihen[0]); err != nil {
		t.Fatal(err)
	}
	if n := zfZaehle(t, pool, `SELECT count(*) FROM ausleihen WHERE schueler_id = $1 AND rueckgabe_am IS NULL`, quelle); n != 1 {
		t.Errorf("Ausleihe nach dem Rückweg nicht bei der Quelle (n=%d)", n)
	}
	if n := zfZaehle(t, pool, `SELECT count(*) FROM schueler WHERE id = $1 AND vorname = 'Alt' AND ist_abgaenger`, ziel); n != 1 {
		t.Error("Ziel nicht auf den alten Stand zurück")
	}
}

// Eine manuelle Sperre der Quelle (Ausweis verloren, Hausverbot …) darf beim Zusammen-
// führen nicht still verschwinden — sie gehört zur Person, nicht zum Datensatz.
// Das Ziel trägt sie danach mit demselben Grund.
func TestZusammenfuehren_ManuelleSperreDerQuelleBleibt(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ziel", Nachname: "Sperre", Klasse: "07A", Barcode: "ZF-M1", Geburtsdatum: testdaten.Datum(2012, 9, 9)})
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Quelle", Nachname: "Sperre", Klasse: "07A", Barcode: "ZF-M2", Geburtsdatum: testdaten.Datum(2012, 9, 9)})
	if _, err := pool.Exec(ctx, `UPDATE schueler SET ist_gesperrt = true, is_manually_blocked = true, block_reason = 'Manuell: Ausweis als gestohlen gemeldet' WHERE id = $1`, quelle); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle}); err != nil {
		t.Fatal(err)
	}
	var gesperrt, manuell bool
	var grund string
	if err := pool.QueryRow(ctx, `SELECT ist_gesperrt, COALESCE(is_manually_blocked, false), COALESCE(block_reason, '') FROM schueler WHERE id = $1`, ziel).Scan(&gesperrt, &manuell, &grund); err != nil {
		t.Fatal(err)
	}
	if !gesperrt || !manuell || grund != "Manuell: Ausweis als gestohlen gemeldet" {
		t.Errorf("manuelle Sperre der Quelle verloren: gesperrt=%v manuell=%v grund=%q", gesperrt, manuell, grund)
	}
}

// Führend ist der Datensatz, den die LUSD zuletzt bestätigt hat — aber ein aktiver
// Datensatz schlägt einen Abgänger, auch wenn er nie bestätigt wurde: Das Kind kam nach
// der Umbenennung an die Theke, wurde von Hand neu angelegt (Handanlage, aktuelle Klasse),
// und der Admin behält den alten Datensatz wegen des Ausweises. Gewännen
// dann Name und Klasse des Abgängers, spaltete der nächste Namensmodus-Import das
// Kind erneut.
func TestZusammenfuehren_AktiveHandanlageSchlaegtAbgaenger(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Alt", Nachname: "Fuehrend", Klasse: "07A", Barcode: "ZF-F1", Geburtsdatum: testdaten.Datum(2012, 10, 10), IstAbgaenger: true})
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Neu", Nachname: "Fuehrend-Neu", Klasse: "08A", Barcode: "ZF-F2", Geburtsdatum: testdaten.Datum(2012, 10, 10)})
	// Die Handanlage wurde nie von der LUSD bestätigt.
	if _, err := pool.Exec(ctx, `UPDATE schueler SET lusd_bestaetigt_am = NULL WHERE id = $1`, quelle); err != nil {
		t.Fatal(err)
	}
	erg, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle})
	if err != nil {
		t.Fatal(err)
	}
	if erg.Nachname != "Fuehrend-Neu" || !lusd.IstKlasseGleich(erg.Klasse, "08A") {
		t.Errorf("aktive Handanlage muss die Stammdaten stellen, nicht der Abgänger: %+v", erg)
	}
}

// Vormerkungs-Dublette: Beide haben denselben Titel vorgemerkt, die Quelle ist schon
// „abholbereit" (Exemplar liegt bereit), das Ziel noch „wartend". Fiele
// die Vormerkung der Quelle, verlöre das Kind den bereitgestellten Platz, das Exemplar
// stünde frei, und niemand würde bedient. Es bleibt die weiter fortgeschrittene Vormerkung,
// egal auf welcher Seite sie steht.
func TestZusammenfuehren_FortgeschritteneVormerkungBleibt(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ziel", Nachname: "Vormerk", Klasse: "07A", Barcode: "ZF-V1", Geburtsdatum: testdaten.Datum(2012, 11, 11)})
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Quelle", Nachname: "Vormerk", Klasse: "07A", Barcode: "ZF-V2", Geburtsdatum: testdaten.Datum(2012, 11, 11)})
	titelID := testdaten.LegeTitelAn(t, pool, "Vormerktitel-ZFV")
	exID := testdaten.LegeExemplarAn(t, pool, titelID, "EX-ZFV", true, "")
	if _, err := pool.Exec(ctx, `INSERT INTO vormerkungen (titel_id, schueler_id, status) VALUES ($1, $2, 'wartend')`, titelID, ziel); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis)
		VALUES ($1, $2, 'abholbereit', $3, CURRENT_TIMESTAMP + INTERVAL '2 days')`, titelID, quelle, exID); err != nil {
		t.Fatal(err)
	}
	erg, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle})
	if err != nil {
		t.Fatal(err)
	}
	var status string
	var exemplarID *string
	if err := pool.QueryRow(ctx, `SELECT status, bereitgestellt_exemplar_id::text FROM vormerkungen WHERE schueler_id = $1 AND titel_id = $2`, ziel, titelID).Scan(&status, &exemplarID); err != nil {
		t.Fatal(err)
	}
	if status != "abholbereit" || exemplarID == nil || *exemplarID != exID {
		t.Errorf("die abholbereite Vormerkung muss überleben: status=%q exemplar=%v (Ergebnis %+v)", status, exemplarID, erg)
	}
	if n := zfZaehle(t, pool, `SELECT count(*) FROM vormerkungen WHERE titel_id = $1`, titelID); n != 1 {
		t.Errorf("Vormerkungen des Titels = %d, erwartet genau eine", n)
	}
}

// Lag für beide Datensätze schon je ein Exemplar desselben Titels im Abholfach, bleibt die
// ältere Vormerkung. Das Exemplar der anderen ist danach frei und geht an den Nächsten in der
// Warteschlange wie beim Löschen einer Vormerkung; sonst stünde es im Regal, während er wartet.
func TestZusammenfuehren_FreiesAbholfachGehtAnDenNaechsten(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ziel", Nachname: "Abholfach", Klasse: "07A", Barcode: "ZF-A1", Geburtsdatum: testdaten.Datum(2012, 9, 9)})
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Quelle", Nachname: "Abholfach", Klasse: "07A", Barcode: "ZF-A2", Geburtsdatum: testdaten.Datum(2012, 9, 9)})
	dritte := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Dritte", Nachname: "Wartet", Klasse: "07B", Barcode: "ZF-A3", Geburtsdatum: testdaten.Datum(2012, 8, 8)})
	titelID := testdaten.LegeTitelAn(t, pool, "Abholfach-ZFA")
	exZiel := testdaten.LegeExemplarAn(t, pool, titelID, "EX-ZFA-1", true, "")
	exQuelle := testdaten.LegeExemplarAn(t, pool, titelID, "EX-ZFA-2", true, "")
	for _, v := range []struct{ leser, status, exemplar, alter string }{
		{ziel, "abholbereit", exZiel, "2 days"},
		{quelle, "abholbereit", exQuelle, "1 day"},
		{dritte, "wartend", "", "1 hour"},
	} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis, erstellt_am)
			VALUES ($1, $2, $3::text, NULLIF($4, '')::uuid,
			        CASE WHEN $3::text = 'abholbereit' THEN now() + interval '3 days' END, now() - $5::interval)`,
			titelID, v.leser, v.status, v.exemplar, v.alter); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle}); err != nil {
		t.Fatal(err)
	}
	for _, w := range []struct{ name, leser, exemplar string }{{"Ziel", ziel, exZiel}, {"Dritte", dritte, exQuelle}} {
		var status string
		var exemplar *string
		if err := pool.QueryRow(ctx, `SELECT status, bereitgestellt_exemplar_id::text FROM vormerkungen WHERE schueler_id = $1`,
			w.leser).Scan(&status, &exemplar); err != nil {
			t.Fatalf("Vormerkung von %s lesen: %v", w.name, err)
		}
		if status != "abholbereit" || exemplar == nil || *exemplar != w.exemplar {
			t.Errorf("%s: %s mit Exemplar %v, erwartet abholbereit mit %s", w.name, status, exemplar, w.exemplar)
		}
	}
}

// Hat die eine Seite den Titel ausgeliehen, den die andere vorgemerkt hat, ist die Vormerkung nach
// dem Zusammenführen erfüllt wie nach einer Ausleihe (FACHKONZEPT 4.1, Schutz): Sie fällt, auf
// welcher Seite sie auch stand, und ein für sie bereitgelegtes Exemplar bekommt die Nächste. Sonst
// läge es drei Tage im Abholfach für ein Kind, das den Titel schon hat, oder die nächste Rückgabe
// teilte ihm ein zweites zu.
func TestZusammenfuehren_AusleiheErfuelltVormerkung(t *testing.T) {
	for _, fall := range []struct {
		name, ausleihe, vormerkung, status string
	}{
		{"Ziel leiht, Quelle hat abholbereit", "ziel", "quelle", "abholbereit"},
		{"Quelle leiht, Ziel wartet", "quelle", "ziel", "wartend"},
	} {
		t.Run(fall.name, func(t *testing.T) {
			pool := pgtest.Pool(t)
			testdaten.LeereBestandsdaten(t, pool)
			ctx := context.Background()
			leser := map[string]string{
				"ziel":   testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ziel", Nachname: "Erfuellt", Klasse: "07A", Barcode: "ZF-E1", Geburtsdatum: testdaten.Datum(2012, 7, 7)}),
				"quelle": testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Quelle", Nachname: "Erfuellt", Klasse: "07A", Barcode: "ZF-E2", Geburtsdatum: testdaten.Datum(2012, 7, 7)}),
			}
			dritte := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Dritte", Nachname: "Wartet", Klasse: "07B", Barcode: "ZF-E3", Geburtsdatum: testdaten.Datum(2012, 6, 6)})
			titelID := testdaten.LegeTitelAn(t, pool, "Erfuellt-ZFE")
			exAusgeliehen := testdaten.LegeExemplarAn(t, pool, titelID, "EX-ZFE-1", true, "")
			exFach := testdaten.LegeExemplarAn(t, pool, titelID, "EX-ZFE-2", true, "")
			testdaten.LegeAusleiheVorZweiTagenAn(t, pool, exAusgeliehen, leser[fall.ausleihe])
			bereit := ""
			if fall.status == "abholbereit" {
				bereit = exFach
			}
			for _, v := range []struct{ leser, status, exemplar, alter string }{
				{leser[fall.vormerkung], fall.status, bereit, "2 days"},
				{dritte, "wartend", "", "1 hour"},
			} {
				if _, err := pool.Exec(ctx, `
					INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis, erstellt_am)
					VALUES ($1, $2, $3::text, NULLIF($4, '')::uuid,
					        CASE WHEN $3::text = 'abholbereit' THEN now() + interval '3 days' END, now() - $5::interval)`,
					titelID, v.leser, v.status, v.exemplar, v.alter); err != nil {
					t.Fatal(err)
				}
			}

			erg, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: leser["ziel"], QuelleID: leser["quelle"]})
			if err != nil {
				t.Fatal(err)
			}
			if n := zfZaehle(t, pool, `SELECT count(*) FROM vormerkungen WHERE schueler_id = $1`, leser["ziel"]); n != 0 || erg.DoppelteVormerkungen != 1 {
				t.Errorf("Vormerkungen des Ziels = %d, gezählt als doppelt %d; erwartet 0 und 1", n, erg.DoppelteVormerkungen)
			}
			wantStatus, wantExemplar := "wartend", ""
			if fall.status == "abholbereit" {
				wantStatus, wantExemplar = "abholbereit", exFach
			}
			var status, exemplar string
			if err := pool.QueryRow(ctx, `SELECT status, COALESCE(bereitgestellt_exemplar_id::text, '') FROM vormerkungen WHERE schueler_id = $1`,
				dritte).Scan(&status, &exemplar); err != nil {
				t.Fatal(err)
			}
			if status != wantStatus || exemplar != wantExemplar {
				t.Errorf("Dritte: %s mit Exemplar %q, erwartet %s mit %q", status, exemplar, wantStatus, wantExemplar)
			}
		})
	}
}

// Foto: kommt nie aus der LUSD — das jüngere gewinnt, egal auf welcher Seite. Bliebe
// immer das Foto des Ziels, stürbe das jüngere der Quelle im CASCADE.
func TestZusammenfuehren_JuengeresFotoGewinnt(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ziel", Nachname: "Foto", Klasse: "07A", Barcode: "ZF-P1", Geburtsdatum: testdaten.Datum(2012, 12, 12)})
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Quelle", Nachname: "Foto", Klasse: "07A", Barcode: "ZF-P2", Geburtsdatum: testdaten.Datum(2012, 12, 12)})
	for _, f := range []struct {
		id, bytes, alter string
	}{{ziel, `\x01`, "2 years"}, {quelle, `\x02`, "1 day"}} {
		if _, err := pool.Exec(ctx, `INSERT INTO schueler_fotos (schueler_id, foto_encrypted, aktualisiert_am) VALUES ($1, $2::bytea, NOW() - $3::interval)`, f.id, f.bytes, f.alter); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle}); err != nil {
		t.Fatal(err)
	}
	var foto []byte
	if err := pool.QueryRow(ctx, `SELECT foto_encrypted FROM schueler_fotos WHERE schueler_id = $1`, ziel).Scan(&foto); err != nil {
		t.Fatal(err)
	}
	if len(foto) != 1 || foto[0] != 0x02 {
		t.Errorf("das jüngere Foto der Quelle muss am Ziel hängen, gefunden %x", foto)
	}
	if n := zfZaehle(t, pool, `SELECT count(*) FROM schueler_fotos`); n != 1 {
		t.Errorf("Fotos = %d, erwartet genau eins", n)
	}
	// Das Foto des Ziels ist damit verloren, und der Rückweg-Eintrag sagt es.
	if n := zfZaehle(t, pool, `SELECT count(*) FROM audit_log WHERE aktion = 'ZUSAMMENGEFUEHRT' AND datensatz_id = $1::uuid
		AND details->'gewandert'->>'ziel_foto_gewichen' = 'true'`, ziel); n != 1 {
		t.Errorf("Rückweg-Einträge mit dem gewichenen Foto = %d, erwartet 1", n)
	}
}

// Die Gegenrichtung: Ist das Foto des Ziels das jüngere, bleibt es. Das ältere der Quelle verdrängt
// es nicht, nur weil die Quelle überhaupt eins hat.
func TestZusammenfuehren_JuengeresFotoDesZielsBleibt(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ziel", Nachname: "Fotojung", Klasse: "07A", Barcode: "ZF-P3", Geburtsdatum: testdaten.Datum(2012, 12, 13)})
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Quelle", Nachname: "Fotojung", Klasse: "07A", Barcode: "ZF-P4", Geburtsdatum: testdaten.Datum(2012, 12, 13)})
	for _, f := range []struct {
		id, bytes, alter string
	}{{ziel, `\x01`, "1 day"}, {quelle, `\x02`, "2 years"}} {
		if _, err := pool.Exec(ctx, `INSERT INTO schueler_fotos (schueler_id, foto_encrypted, aktualisiert_am) VALUES ($1, $2::bytea, NOW() - $3::interval)`, f.id, f.bytes, f.alter); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle}); err != nil {
		t.Fatal(err)
	}
	var foto []byte
	if err := pool.QueryRow(ctx, `SELECT foto_encrypted FROM schueler_fotos WHERE schueler_id = $1`, ziel).Scan(&foto); err != nil {
		t.Fatal(err)
	}
	if len(foto) != 1 || foto[0] != 0x01 {
		t.Errorf("das jüngere Foto des Ziels muss bleiben, gefunden %x", foto)
	}
}

// Hat nur eine der beiden Seiten Angaben aus der Altsoftware oder eine Bemerkung, bleiben sie, gleich
// welche führt.
func TestZusammenfuehren_AltdatenEinerSeiteBleiben(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	for seite, spalte := range map[string]string{"Ziel": "ziel", "Quelle": "quelle"} {
		testdaten.LeereBestandsdaten(t, pool)
		kennung := map[string]string{
			"ziel":   testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Alt", Nachname: "Daten", Klasse: "07A", Barcode: "ZF-A1"}),
			"quelle": testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Neu", Nachname: "Daten", Klasse: "08A", Barcode: "ZF-A2"}),
		}
		if _, err := pool.Exec(ctx, `UPDATE leser SET altdaten = '[{"Leser":[{"Nr":"1"}]}]', bemerkung = 'Etui' WHERE id = $1`, kennung[spalte]); err != nil {
			t.Fatal(err)
		}
		if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: kennung["ziel"], QuelleID: kennung["quelle"]}); err != nil {
			t.Fatalf("Zusammenführen: %v", err)
		}
		var altdaten, bemerkung string
		if err := pool.QueryRow(ctx, `SELECT coalesce(altdaten::text, '-'), coalesce(bemerkung, '-') FROM leser WHERE id = $1`, kennung["ziel"]).
			Scan(&altdaten, &bemerkung); err != nil {
			t.Fatal(err)
		}
		if want := `[{"Leser": [{"Nr": "1"}]}]`; altdaten != want {
			t.Errorf("Altdaten nur an %s = %s, erwartet %s", seite, altdaten, want)
		}
		if bemerkung != "Etui" {
			t.Errorf("Bemerkung nur an %s = %q, erwartet %q", seite, bemerkung, "Etui")
		}
	}
}

// Das Geburtsdatum kommt von der führenden Seite, auch wenn die andere eins hat; was der führenden
// fehlt, kommt von der anderen. Mit gleichen Daten auf beiden Seiten fiele eine Verwechslung nicht auf.
func TestZusammenfuehren_DatenKommenVonDerFuehrendenSeite(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Alt", Nachname: "Datum", Klasse: "07A", Barcode: "ZF-D1", Geburtsdatum: testdaten.Datum(2011, 1, 1)})
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Neu", Nachname: "Datum", Klasse: "08A", Barcode: "ZF-D2", Geburtsdatum: testdaten.Datum(2012, 3, 3)})
	if _, err := pool.Exec(ctx, `UPDATE schueler SET schul_eintritt_am = '2021-08-30', strasse = 'Altweg', ort = 'Altstadt',
		telefon = '06000 1', bemerkung = 'Laptop', altdaten = '[{"Leser":[{"Nr":"1"}]}]' WHERE id = $1`, ziel); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE schueler SET lusd_bestaetigt_am = NOW(), schul_eintritt_am = NULL, strasse = NULL, ort = 'Neustadt',
		telefon = '06000 2', bemerkung = 'Etui', altdaten = '[{"Leser":[{"Nr":"2"}]}]' WHERE id = $1`, quelle); err != nil {
		t.Fatal(err)
	}

	if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle}); err != nil {
		t.Fatalf("Zusammenführen: %v", err)
	}
	var geburt, eintritt, strasse, ort, telefon, bemerkung, altdaten string
	if err := pool.QueryRow(ctx, `SELECT geburtsdatum::text, schul_eintritt_am::text, strasse, ort, telefon, bemerkung, altdaten::text
		FROM schueler WHERE id = $1`, ziel).Scan(&geburt, &eintritt, &strasse, &ort, &telefon, &bemerkung, &altdaten); err != nil {
		t.Fatal(err)
	}
	if want := `[{"Leser": [{"Nr": "2"}]}, {"Leser": [{"Nr": "1"}]}]`; altdaten != want {
		t.Errorf("Altdaten = %s, erwartet beide, die der führenden Seite zuerst: %s", altdaten, want)
	}
	if telefon != "06000 2" {
		t.Errorf("Telefon = %s, erwartet das der führenden Seite", telefon)
	}
	if bemerkung != "Etui; Laptop" {
		t.Errorf("Bemerkung = %q, erwartet beide, die der führenden Seite zuerst", bemerkung)
	}
	if ort != "Neustadt" {
		t.Errorf("Ort = %s, erwartet den der führenden Seite", ort)
	}
	if strasse != "Altweg" {
		t.Errorf("Straße = %s, erwartet die der anderen Seite", strasse)
	}
	if geburt != "2012-03-03" {
		t.Errorf("Geburtsdatum = %s, erwartet das der führenden Seite", geburt)
	}
	if eintritt != "2021-08-30" {
		t.Errorf("Schuleintritt = %s, erwartet das der anderen Seite", eintritt)
	}
}

// Gleich alte Vormerkungen entstehen, wenn beide in einer Transaktion angelegt wurden. Dann bleibt
// die des Ziels; es darf nicht beide treffen, sonst stünde das Kind nicht mehr in der Warteschlange.
func TestZusammenfuehren_GleichAlteVormerkungBleibtEinmal(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ziel", Nachname: "Gleichalt", Klasse: "07A", Barcode: "ZF-G1", Geburtsdatum: testdaten.Datum(2012, 10, 10)})
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Quelle", Nachname: "Gleichalt", Klasse: "07A", Barcode: "ZF-G2", Geburtsdatum: testdaten.Datum(2012, 10, 10)})
	titelID := testdaten.LegeTitelAn(t, pool, "Vormerktitel-ZFG")
	if _, err := pool.Exec(ctx, `INSERT INTO vormerkungen (titel_id, schueler_id, erstellt_am)
		VALUES ($1, $2, '2026-05-04 10:00:00+00'), ($1, $3, '2026-05-04 10:00:00+00')`, titelID, ziel, quelle); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle}); err != nil {
		t.Fatal(err)
	}
	if n := zfZaehle(t, pool, `SELECT count(*) FROM vormerkungen WHERE titel_id = $1 AND schueler_id = $2`, titelID, ziel); n != 1 {
		t.Errorf("Vormerkungen des Ziels auf den Titel = %d, erwartet genau eine", n)
	}
}

// Das Zusammenführen berührt nur die beiden Datensätze: Foto und Protokoll eines Dritten bleiben,
// wo sie sind, auch wenn das Ziel noch kein Foto hat und das des Dritten älter ist.
func TestZusammenfuehren_DritterBleibtUnberuehrt(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ziel", Nachname: "Dritt", Klasse: "07A", Barcode: "ZF-U1", Geburtsdatum: testdaten.Datum(2012, 11, 1)})
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Quelle", Nachname: "Dritt", Klasse: "07A", Barcode: "ZF-U2", Geburtsdatum: testdaten.Datum(2012, 11, 1)})
	dritter := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Dritter", Nachname: "Anders", Klasse: "08A", Barcode: "ZF-U3", Geburtsdatum: testdaten.Datum(2011, 2, 2)})
	for _, f := range []struct {
		id, bytes, alter string
	}{{quelle, `\x02`, "1 day"}, {dritter, `\x03`, "2 years"}} {
		if _, err := pool.Exec(ctx, `INSERT INTO schueler_fotos (schueler_id, foto_encrypted, aktualisiert_am) VALUES ($1, $2::bytea, NOW() - $3::interval)`, f.id, f.bytes, f.alter); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO audit_log (tabelle, aktion, datensatz_id) VALUES ('schueler', 'UPDATE', $1)`, dritter); err != nil {
		t.Fatal(err)
	}

	if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle}); err != nil {
		t.Fatalf("Zusammenführen: %v", err)
	}

	for _, f := range []struct {
		was, id string
		byte    byte
	}{{"Ziel", ziel, 0x02}, {"Dritter", dritter, 0x03}} {
		var foto []byte
		if err := pool.QueryRow(ctx, `SELECT foto_encrypted FROM schueler_fotos WHERE schueler_id = $1`, f.id).Scan(&foto); err != nil {
			t.Fatalf("Foto %s: %v", f.was, err)
		}
		if len(foto) != 1 || foto[0] != f.byte {
			t.Errorf("Foto %s = %x, erwartet %x", f.was, foto, f.byte)
		}
	}
	if n := zfZaehle(t, pool, `SELECT count(*) FROM audit_log WHERE tabelle = 'schueler' AND datensatz_id = $1`, dritter); n != 1 {
		t.Errorf("Protokolleinträge des Dritten = %d, erwartet 1", n)
	}
}

// Ein Platzhalter-Konto aus der bisherigen Bibliothekssoftware weicht nur dem echten Konto des anderen Datensatzes. Das echte
// Konto eines Dritten ändert nichts: Der Platzhalter wandert mit, und zwei Platzhalter gegeneinander
// brechen ab.
func TestZusammenfuehren_PlatzhalterWeichtNurDemKontoDesPaares(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	testdaten.LegeKontoAn(t, pool, "Ganz", "Anders", "ganz.anders@schule.invalid", "mitarbeiter", true)

	paar := func(t *testing.T, praefix string) (ziel, quelle string) {
		t.Helper()
		ziel = testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ziel", Nachname: praefix, Klasse: "07A", Barcode: praefix + "-Z", Geburtsdatum: testdaten.Datum(2012, 9, 9)})
		quelle = testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Quelle", Nachname: praefix, Klasse: "07A", Barcode: praefix + "-Q", Geburtsdatum: testdaten.Datum(2012, 9, 9)})
		return ziel, quelle
	}
	platzhalter := func(t *testing.T, leser, adresse string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv, leser_id)
			VALUES ('Platz', 'Halter', $1, 'kollegium', true, $2)`, adresse+repository.PlatzhalterDomain, leser); err != nil {
			t.Fatalf("Konto %s: %v", adresse, err)
		}
	}

	t.Run("wandert, wenn der andere Datensatz kein Konto hat", func(t *testing.T) {
		ziel, quelle := paar(t, "PHA")
		platzhalter(t, quelle, "pha")
		if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle}); err != nil {
			t.Fatalf("Zusammenführen: %v", err)
		}
		if n := zfZaehle(t, pool, `SELECT count(*) FROM benutzer WHERE leser_id = $1`, ziel); n != 1 {
			t.Errorf("Konten am Ziel = %d, erwartet das gewanderte Platzhalter-Konto", n)
		}
	})

	// Mit einer LDAP-Kennung meldet sich jemand an, auch unter der Ersatzadresse: Das Konto ist
	// ein Zugang. Es weicht keinem zweiten, und ein Platzhalter weicht ihm.
	aufLDAP := func(t *testing.T, leser, kennung string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `UPDATE benutzer SET anmeldeverfahren = 'ldap', ldap_kennung = $2 WHERE leser_id = $1`, leser, kennung); err != nil {
			t.Fatalf("Konto auf LDAP stellen: %v", err)
		}
	}
	t.Run("ein LDAP-Konto mit Ersatzadresse weicht nicht", func(t *testing.T) {
		ziel, quelle := paar(t, "PHC")
		platzhalter(t, quelle, "phc")
		aufLDAP(t, quelle, "phc.ldap")
		if _, err := pool.Exec(ctx, `INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv, leser_id)
			VALUES ('Echt', 'Konto', 'phc-echt@test.invalid', 'kollegium', true, $1)`, ziel); err != nil {
			t.Fatalf("Konto am Ziel: %v", err)
		}
		_, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle})
		if !errors.Is(err, repository.ErrZusammenfuehrenZweiKonten) {
			t.Errorf("Zusammenführen = %v, erwartet ErrZusammenfuehrenZweiKonten", err)
		}
		if n := zfZaehle(t, pool, `SELECT count(*) FROM benutzer WHERE leser_id = $1`, quelle); n != 1 {
			t.Errorf("LDAP-Konto an der Quelle = %d, erwartet 1", n)
		}
	})

	t.Run("ein Platzhalter weicht dem LDAP-Konto mit Ersatzadresse", func(t *testing.T) {
		ziel, quelle := paar(t, "PHD")
		platzhalter(t, ziel, "phd-z")
		aufLDAP(t, ziel, "phd.ldap")
		platzhalter(t, quelle, "phd-q")
		if _, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle}); err != nil {
			t.Fatalf("Zusammenführen: %v", err)
		}
		if n := zfZaehle(t, pool, `SELECT count(*) FROM benutzer WHERE leser_id = $1 AND ldap_kennung = 'phd.ldap'`, ziel); n != 1 {
			t.Errorf("LDAP-Konto am Ziel = %d, erwartet 1", n)
		}
	})

	t.Run("zwei Platzhalter brechen ab", func(t *testing.T) {
		ziel, quelle := paar(t, "PHB")
		platzhalter(t, ziel, "phb-z")
		platzhalter(t, quelle, "phb-q")
		_, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle})
		if !errors.Is(err, repository.ErrZusammenfuehrenZweiKonten) {
			t.Errorf("Zusammenführen = %v, erwartet ErrZusammenfuehrenZweiKonten", err)
		}
	})
}

// TestZusammenfuehren_ZweiKontenBrichtAb: Haben beide Datensätze ein eigenes
// Zugangskonto, wird nicht geraten.
//
// uniq_benutzer_leser verbietet zwei Anmeldungen auf einer Leserzeile.
// Ohne die Vorprüfung liefe das Zusammenführen in eine Constraint-Meldung, die an der
// Oberfläche als „Fehler beim Zusammenführen" ankäme; mit ihr steht dort, was zu tun ist.
// Vor allem aber: Welche der beiden Anmeldungen bleiben soll, ist eine Entscheidung über
// zwei Menschen — die trifft kein UPDATE.
func TestZusammenfuehren_ZweiKontenBrichtAb(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	ziel := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Ziel", Nachname: "Konto", Klasse: "07A", Barcode: "ZK-1", Geburtsdatum: testdaten.Datum(2012, 5, 5)})
	quelle := testweg.LegeLUSDSchuelerAn(t, pool, testweg.LUSDSchuelerNeu{Vorname: "Quelle", Nachname: "Konto", Klasse: "08A", Barcode: "ZK-2", Geburtsdatum: testdaten.Datum(2012, 5, 5)})

	for i, leser := range []string{ziel, quelle} {
		if _, err := pool.Exec(ctx, `INSERT INTO benutzer (vorname, nachname, email, rolle, aktiv, leser_id)
			VALUES ('Zwei', 'Konten', 'zwei-konten-' || $1::uuid::text || '@test.invalid', 'kollegium', true, $1::uuid)`,
			leser); err != nil {
			t.Fatalf("Konto %d anlegen: %v", i, err)
		}
	}

	_, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle})
	if err == nil {
		t.Fatal("das Zusammenführen ging durch — eine der beiden Anmeldungen wäre verloren")
	}
	if !errors.Is(err, repository.ErrZusammenfuehrenZweiKonten) {
		t.Errorf("Abbruch kam, aber nicht als die benannte Abweisung, an der die Route den Grund erkennt: %v", err)
	}

	// Und es ist wirklich nichts passiert: Die Quelle steht noch, beide Konten hängen noch.
	if n := zfZaehle(t, pool, `SELECT count(*) FROM schueler WHERE id = $1`, quelle); n != 1 {
		t.Error("die Quelle ist trotz Abbruch verschwunden — die Transaktion lief nicht zurück")
	}
	if n := zfZaehle(t, pool, `SELECT count(*) FROM benutzer WHERE leser_id IN ($1, $1)`, quelle); n != 1 {
		t.Errorf("das Konto der Quelle hängt nicht mehr an ihr (%d)", n)
	}
}

// Der Name der führenden Seite gilt auch am Konto, gleich auf welcher Seite es hing: Sonst hieße dieselbe
// Person an der Theke anders als in der Benutzerverwaltung.
func TestZusammenfuehren_KontoBekommtDenNamen(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	for _, kontoAm := range []string{"quelle", "ziel"} {
		testdaten.LeereBestandsdaten(t, pool)
		konto := testdaten.LegeKontoAn(t, pool, "H.", "Ledig", "h.ledig-"+kontoAm+"@test.invalid", "kollegium", true)
		var mitKonto string
		if err := pool.QueryRow(ctx, `SELECT leser_id::text FROM benutzer WHERE id = $1`, konto).Scan(&mitKonto); err != nil {
			t.Fatal(err)
		}
		ohneKonto := testdaten.LegeLeserAn(t, pool, "ZF-N-"+kontoAm, "Hanna", "Verheiratet", "lehrkraft")
		auftrag := repository.ZusammenfuehrenAuftrag{ZielID: ohneKonto, QuelleID: mitKonto}
		if kontoAm == "ziel" {
			auftrag = repository.ZusammenfuehrenAuftrag{ZielID: mitKonto, QuelleID: ohneKonto}
		}
		if _, err := repository.FuehreLeserZusammen(ctx, pool, auftrag); err != nil {
			t.Fatalf("Konto am %s: %v", kontoAm, err)
		}
		var leser, amKonto string
		if err := pool.QueryRow(ctx, `SELECT concat_ws(' ', l.vorname, l.nachname), concat_ws(' ', b.vorname, b.nachname)
			FROM benutzer b JOIN leser l ON l.id = b.leser_id WHERE b.id = $1`, konto).Scan(&leser, &amKonto); err != nil {
			t.Fatal(err)
		}
		if leser != amKonto {
			t.Errorf("Konto am %s: an der Leserzeile %q, am Konto %q", kontoAm, leser, amKonto)
		}
	}
}

// Eine LUSD-ID geht vor der Herkunftsmarke der bisherigen Bibliothekssoftware, gleich auf welcher Seite sie steht und wer führt: Die
// Quelle fällt weg, und an der Marke erkennt der nächste LUSD-Import niemanden.
func TestZusammenfuehren_LUSDIDGehtVorDerHerkunftsmarke(t *testing.T) {
	pool := pgtest.Pool(t)
	text := func(s string) *string { return &s }
	for _, f := range []struct {
		name         string
		ziel, quelle *string
		quelleFuehrt bool
		want         string
	}{
		{"Marke führt, ID an der Quelle", text("altsoftware:4711"), text("987654"), false, "987654"},
		{"Marke führt, ID am Ziel", text("987654"), text("altsoftware:4711"), true, "987654"},
		{"ID führt, Marke an der Quelle", text("987654"), text("altsoftware:4711"), false, "987654"},
		{"zwei Marken", text("altsoftware:1"), text("altsoftware:2"), true, "altsoftware:2"},
		{"Marke und nichts", nil, text("altsoftware:2"), false, "altsoftware:2"},
		{"zwei IDs", text("111"), text("222"), true, "222"},
	} {
		t.Run(f.name, func(t *testing.T) {
			testdaten.LeereBestandsdaten(t, pool)
			ctx := context.Background()
			ids := map[string]string{}
			for name, lusdID := range map[string]*string{"Ziel": f.ziel, "Quelle": f.quelle} {
				var id string
				if err := pool.QueryRow(ctx, `INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr, lusd_id, lusd_bestaetigt_am)
					VALUES ($1, 'Muster', '07A', $2, 2031, $3, CASE WHEN $4 THEN now() END) RETURNING id`,
					name, "ZF-"+name, lusdID, f.quelleFuehrt == (name == "Quelle")).Scan(&id); err != nil {
					t.Fatal(err)
				}
				ids[name] = id
			}
			erg, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ids["Ziel"], QuelleID: ids["Quelle"]})
			if err != nil {
				t.Fatal(err)
			}
			if fuehrt := erg.Vorname == "Quelle"; fuehrt != f.quelleFuehrt {
				t.Fatalf("es führt die Quelle: %t, erwartet %t", fuehrt, f.quelleFuehrt)
			}
			var got string
			if err := pool.QueryRow(ctx, `SELECT COALESCE(lusd_id, '') FROM schueler WHERE id = $1`, ids["Ziel"]).Scan(&got); err != nil {
				t.Fatal(err)
			}
			if got != f.want {
				t.Errorf("lusd_id = %q, erwartet %q", got, f.want)
			}
		})
	}
}

// Die Herkunftsmarke der bisherigen Bibliothekssoftware steht in der Spalte lusd_id, ist aber keine LUSD-ID: Keine Abfrage, die den Leser
// zeigt, gibt sie als solche aus.
func TestHerkunftsmarkeIstKeineLUSDID(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	for _, f := range []struct{ ausweis, lusdID, want string }{
		{"HM-1", "altsoftware:4711", "-"}, {"HM-2", "987654", "987654"}, {"HM-3", "", "-"},
	} {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO schueler (vorname, nachname, klasse, barcode_id, abgaenger_jahr, lusd_id)
			VALUES ('Max', 'Muster', '07A', $1, 2031, NULLIF($2, '')) RETURNING id`, f.ausweis, f.lusdID).Scan(&id); err != nil {
			t.Fatal(err)
		}
		oder := func(s *string) string {
			if s == nil {
				return "-"
			}
			return *s
		}
		leser, err := repository.NewLeserAbfragen(pool).Finde(ctx, id)
		if err != nil || oder(leser.LUSDID) != f.want {
			t.Errorf("Finde(%q).LUSDID = %s, %v, erwartet %s", f.lusdID, oder(leser.LUSDID), err, f.want)
		}
		auskunft, err := repository.LadeDSGVOStammdaten(ctx, pool, id)
		if err != nil || oder(auskunft.LUSDID) != f.want {
			t.Errorf("LadeDSGVOStammdaten(%q).LUSDID = %s, %v, erwartet %s", f.lusdID, oder(auskunft.LUSDID), err, f.want)
		}
		einzeln, err := repository.LadeLUSDIDDesLesers(ctx, pool, id)
		if err != nil || cmp.Or(einzeln, "-") != f.want {
			t.Errorf("LadeLUSDIDDesLesers(%q) = %q, %v, erwartet %s", f.lusdID, einzeln, err, f.want)
		}
	}
}
