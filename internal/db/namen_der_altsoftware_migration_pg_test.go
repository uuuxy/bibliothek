package db

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pgtest"

	"github.com/jackc/pgx/v5"
)

// ersatzName steht im Test für den alten Namen der bisherigen Bibliothekssoftware: Das Repository
// ist öffentlich, und Migration 211 kennt den Namen nur als md5-Prüfsumme.
const ersatzName = "vorgaenger"

// stand211 liest je Ort, den Migration 211 umbenennt, die Zeilen des Tests als eine Zeile Text.
// aktualisiert_am und zugang_am stehen mit darin: Die Migration darf keinen Trigger auslösen.
var stand211 = []struct{ ort, abfrage, soll string }{
	{"Titel", `SELECT string_agg(erweiterte_eigenschaften::text || ' ' || to_char(aktualisiert_am AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI'), ' | ' ORDER BY titel)
		FROM buecher_titel WHERE titel LIKE 'M211-%'`,
		`{"quelle": "altsoftware", "isbn_roh": "x", "altsoftware_id": 7} 2026-01-02 03:04 | ` +
			`{"quelle": "hand", "vorgaengerx": 1, "nummer_vorgaenger": 2} 2026-01-02 03:04`},
	{"Exemplare", `SELECT string_agg(eigentum_quelle || ' ' || erweiterte_eigenschaften::text || ' ' || zugang_am || ' ' ||
			to_char(aktualisiert_am AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI'), ' | ' ORDER BY barcode_id)
		FROM buecher_exemplare WHERE barcode_id LIKE 'M211-%'`,
		`altsoftware {"altsoftware_status": "frei"} 2025-08-01 2026-01-02 03:04 | hand {} 2025-08-01 2026-01-02 03:04`},
	{"Bestellverlauf", `SELECT herkunft FROM bestellungen_verlauf WHERE lieferant_name = 'M211'`, "altsoftware"},
	{"Leser", `SELECT string_agg(lusd_id || ' ' || to_char(aktualisiert_am AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI'), ' | ' ORDER BY barcode_id)
		FROM leser WHERE barcode_id LIKE 'M211-%'`,
		"altsoftware:4711 2026-01-02 03:04 | vorgaengerx:1 2026-01-02 03:04"},
	{"Konten", `SELECT string_agg(email || ' ' || to_char(aktualisiert_am AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI'), ' | ' ORDER BY nachname)
		FROM benutzer WHERE nachname LIKE 'M211-%'`,
		"altsoftware-12@altsoftware.invalid 2026-01-02 03:04 | altsoftware-13@altsoftware.invalid 2026-01-02 03:04 | " +
			"vorgaenger-14@schule.example 2026-01-02 03:04"},
	// M211_B hatte beide Namen: Der Wert unter dem alten gilt, ihn hat jemand gesetzt.
	{"Rechte", `SELECT string_agg(role || ' ' || permission || ' ' || allowed, ' | ' ORDER BY role, permission)
		FROM role_permissions WHERE role LIKE 'M211%'`,
		"M211_A import_altsoftware true | M211_A import_lusd true | M211_B import_altsoftware false"},
	{"Einstellungen", `SELECT string_agg(schluessel, ' | ') FROM system_einstellungen WHERE wert = 'M211'`,
		"altsoftware_uebernahme_ergebnis"},
	{"Protokoll", `SELECT string_agg(aktion, ' | ' ORDER BY aktion) FROM audit_logs
		WHERE aktion IN ('ALTSOFTWARE_IMPORT', 'LUSD_IMPORT', 'VORGAENGER_IMPORT')`,
		"ALTSOFTWARE_IMPORT | LUSD_IMPORT"},
	{"Bedingungen", `SELECT string_agg(conname || ' ' || (pg_get_constraintdef(oid) LIKE '%''altsoftware''%'
			AND pg_get_constraintdef(oid) NOT LIKE '%vorgaenger%')::text, ' | ' ORDER BY conname)
		FROM pg_constraint WHERE conname IN ('chk_exemplar_eigentum_quelle', 'bestellungen_verlauf_herkunft_check')`,
		"bestellungen_verlauf_herkunft_check true | chk_exemplar_eigentum_quelle true"},
	{"Trigger wieder an", `SELECT count(*)::text FROM pg_trigger WHERE tgenabled = 'O' AND tgname IN
		('trg_buecher_titel_aktualisiert_am', 'trg_buecher_exemplare_aktualisiert_am', 'trg_exemplar_zugangsdatum',
		 'trg_schueler_aktualisiert_am', 'trg_benutzer_aktualisiert_am')`, "5"},
	{"Hilfsfunktionen weg", `SELECT count(*)::text FROM pg_proc WHERE pronamespace = pg_my_temp_schema()`, "0"},
}

// Migration 211 benennt um, was die Übernahme mit dem Namen der bisherigen Bibliothekssoftware
// gespeichert hat, und nur das: Ein Wert, der den Namen nur enthält, bleibt. Der Test spielt die
// Lage davor mit ersatzName nach, auch die beiden CHECKs. Ein zweiter Lauf ändert nichts.
func TestMigration211_BenenntGespeicherteNamenUm(t *testing.T) {
	ctx := context.Background()
	tx, err := pgtest.Pool(t).Begin(ctx)
	if err != nil {
		t.Fatalf("Transaktion öffnen: %v", err)
	}
	t.Cleanup(func() {
		if err := tx.Rollback(context.Background()); err != nil {
			t.Errorf("zurückrollen: %v", err)
		}
	})

	sql := migration211MitErsatzname(t, tx)

	if _, err := tx.Exec(ctx, `
		ALTER TABLE buecher_exemplare DROP CONSTRAINT chk_exemplar_eigentum_quelle;
		ALTER TABLE buecher_exemplare ADD CONSTRAINT chk_exemplar_eigentum_quelle
		    CHECK (eigentum_quelle IS NULL OR eigentum_quelle IN ('vorgaenger', 'hand'));
		ALTER TABLE bestellungen_verlauf DROP CONSTRAINT bestellungen_verlauf_herkunft_check;
		ALTER TABLE bestellungen_verlauf ADD CONSTRAINT bestellungen_verlauf_herkunft_check
		    CHECK (herkunft IS NULL OR herkunft = 'vorgaenger');

		INSERT INTO buecher_titel (titel, erweiterte_eigenschaften, aktualisiert_am) VALUES
		    ('M211-1', '{"vorgaenger_id": 7, "quelle": "Vorgaenger", "isbn_roh": "x"}', '2026-01-02 03:04+00'),
		    ('M211-2', '{"quelle": "hand", "vorgaengerx": 1, "nummer_vorgaenger": 2}', '2026-01-02 03:04+00');
		INSERT INTO buecher_exemplare (titel_id, barcode_id, eigentum, eigentum_quelle, erweiterte_eigenschaften,
		                               zugang_am, aktualisiert_am)
		SELECT id, 'M211-E' || n, 'land', q, e::jsonb, '2025-08-01', '2026-01-02 03:04+00'
		  FROM buecher_titel, (VALUES (1, 'vorgaenger', '{"vorgaenger_status": "frei"}'), (2, 'hand', '{}')) AS f(n, q, e)
		 WHERE titel = 'M211-1';
		INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, herkunft)
		VALUES ('M211', 'test@example.org', 'vorgaenger');
		INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr, lusd_id, aktualisiert_am) VALUES
		    ('M211-L1', 'Vor', 'M211-L1', '07H1', 2030, 'vorgaenger:4711', '2026-01-02 03:04+00'),
		    ('M211-L2', 'Vor', 'M211-L2', '07H1', 2030, 'vorgaengerx:1', '2026-01-02 03:04+00');
		INSERT INTO benutzer (vorname, nachname, email, rolle, aktualisiert_am) VALUES
		    ('Vor', 'M211-B1', 'vorgaenger-12@vorgaenger.invalid', 'kollegium', '2026-01-02 03:04+00'),
		    ('Vor', 'M211-B2', 'Vorgaenger-13@VORGAENGER.INVALID', 'kollegium', '2026-01-02 03:04+00'),
		    ('Vor', 'M211-B3', 'vorgaenger-14@schule.example', 'kollegium', '2026-01-02 03:04+00');
		INSERT INTO role_permissions (role, permission, allowed) VALUES
		    ('M211_A', 'import_vorgaenger', true), ('M211_A', 'import_lusd', true),
		    ('M211_B', 'import_vorgaenger', false), ('M211_B', 'import_altsoftware', true);
		INSERT INTO system_einstellungen (schluessel, wert) VALUES ('vorgaenger_uebernahme_ergebnis', 'M211');
		INSERT INTO audit_logs (aktion) VALUES ('VORGAENGER_IMPORT'), ('LUSD_IMPORT');
		-- Im Betrieb läuft die Migration in einer eigenen Transaktion; hier stünden sonst die
		-- aufgeschobenen Prüfungen der neuen Konten noch aus, und ALTER TABLE lehnte ab.
		SET CONSTRAINTS ALL IMMEDIATE;`); err != nil {
		t.Fatalf("Lage vor der Migration anlegen: %v", err)
	}

	for lauf := 1; lauf <= 2; lauf++ {
		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatalf("Lauf %d: %v", lauf, err)
		}
		for _, p := range stand211 {
			var ist string
			if err := tx.QueryRow(ctx, p.abfrage).Scan(&ist); err != nil {
				t.Fatalf("Lauf %d, %s lesen: %v", lauf, p.ort, err)
			}
			if ist != p.soll {
				t.Errorf("Lauf %d, %s:\n ist  %s\n soll %s", lauf, p.ort, ist, p.soll)
			}
		}
	}
}

// migration211MitErsatzname liest Migration 211 und setzt die Prüfsumme von ersatzName an die
// Stelle der Prüfsumme des alten Namens.
func migration211MitErsatzname(t *testing.T, tx pgx.Tx) string {
	t.Helper()
	roh, err := os.ReadFile(filepath.Join("..", "..", "migrations", "211_namen_der_altsoftware.sql"))
	if err != nil {
		t.Fatalf("Migration lesen: %v", err)
	}
	pruefsummen := regexp.MustCompile(`'[0-9a-f]{32}'`).FindAllString(string(roh), -1)
	if len(pruefsummen) != 1 {
		t.Fatalf("%d Prüfsummen in der Migration, erwartet genau eine", len(pruefsummen))
	}
	var ersatzSumme string
	if err := tx.QueryRow(context.Background(), `SELECT md5($1)`, ersatzName).Scan(&ersatzSumme); err != nil {
		t.Fatalf("Prüfsumme bilden: %v", err)
	}
	return strings.Replace(string(roh), pruefsummen[0], "'"+ersatzSumme+"'", 1)
}

// Die Migrationen 189, 194 und 196 tragen einen neuen Namen. Der Start führt eine, die unter
// ihrem alten Namen gelaufen ist, unter dem neuen weiter, mit dem Zeitpunkt von damals, und spielt
// sie nicht ein zweites Mal ein. 189 steht hier nur unter dem alten Namen, 194 unter beiden, 196
// nur unter dem neuen.
func TestFuehreMigrationenAus_UmbenannteLaufenNichtNochEinmal(t *testing.T) {
	ctx := context.Background()
	pool := pgtest.Pool(t)
	if _, err := pool.Exec(ctx, `
		DELETE FROM schema_migrations WHERE version = '189_alles_aus_altsoftware.sql';
		INSERT INTO schema_migrations (version, applied_at) VALUES
		    ('189_alles_aus_vorgaenger.sql', '2026-11-29 10:00+00'),
		    ('194_ehemalige_aus_vorgaenger.sql', '2026-12-04 10:00+00');`); err != nil {
		t.Fatalf("alte Namen eintragen: %v", err)
	}
	const abfrage = `SELECT string_agg(version || ' ' || to_char(applied_at AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI'), ' | ' ORDER BY version)
		FROM schema_migrations WHERE version ~ '^(189|194|196)_'`
	var vorher string
	if err := pool.QueryRow(ctx, abfrage).Scan(&vorher); err != nil {
		t.Fatalf("Stand vorher lesen: %v", err)
	}
	// Die Uhr der Datenbank, nicht die des Tests: Ein Container kann ein paar Sekunden abweichen.
	var beginn time.Time
	if err := pool.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&beginn); err != nil {
		t.Fatalf("Uhr der Datenbank lesen: %v", err)
	}

	v := &Verbindung{Pool: pool}
	if err := v.FuehreMigrationenAus(ctx, filepath.Join("..", "..", "migrations")); err != nil {
		t.Fatalf("Migrationen: %v", err)
	}

	// Die Zeilen unter den neuen Namen stammen aus schema.sql; 194 und 196 behalten ihren Zeitpunkt.
	teile := strings.Split(vorher, " | ")
	soll := "189_alles_aus_altsoftware.sql 2026-11-29 10:00 | " + teile[1] + " | " + teile[3]
	var ist string
	if err := pool.QueryRow(ctx, abfrage).Scan(&ist); err != nil {
		t.Fatalf("Stand nachher lesen: %v", err)
	}
	if ist != soll {
		t.Errorf("schema_migrations:\n ist  %s\n soll %s", ist, soll)
	}
	if neu := pgtest.ZaehleZeilen(t, pool, `SELECT count(*) FROM schema_migrations WHERE applied_at >= $1`, beginn); neu != 0 {
		t.Errorf("%d Migrationen liefen noch einmal", neu)
	}
}
