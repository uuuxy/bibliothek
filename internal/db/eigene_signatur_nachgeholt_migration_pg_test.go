package db

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5"
)

// Migration 214 trägt die Signatur aus der bisherigen Bibliothekssoftware als eigene ein, wo sie
// weder die häufigste des Titels noch die des Titels ist; nur wo 204 und 211 im selben Start liefen.

// Nach einem Sprung über 204 und 211 in einem Start: die echten Dateien in ihrer Reihenfolge, die
// Schlüssel so, wie die Übernahme sie vor 211 schrieb. Ein zweiter Lauf ändert nichts.
func TestMigration214_TraegtNachDemSprungEin(t *testing.T) {
	inTx(t, pgTestPool(t), func(tx pgx.Tx) {
		setzeEinspielzeit(t, tx, "2026-12-16 18:00:00+00", "2026-12-16 18:00:03+00")
		soll := legeSignaturFaelleAn(t, tx, ersatzName+"_signatur")

		fuehreSQLAus(t, tx, leseMigrationsdatei(t, "204_signatur_je_exemplar.sql"))
		fuehreSQLAus(t, tx, migration211MitErsatzname(t, tx))
		for lauf := 1; lauf <= 2; lauf++ {
			fuehreSQLAus(t, tx, leseMigrationsdatei(t, "214_eigene_signatur_nachgeholt.sql"))
			if ist := leseEigeneSignaturen(t, tx); !maps.Equal(ist, soll) {
				t.Errorf("Lauf %d:\n ist  %v\n soll %v", lauf, ist, soll)
			}
		}
	})
}

// Lief 204 in einer Fassung vor 211, hat sie selbst aufgefüllt, und was seither fehlt, hat jemand
// weggenommen: 214 lässt alles, wie es ist.
func TestMigration214_LaesstEineFruehereFassungInRuhe(t *testing.T) {
	inTx(t, pgTestPool(t), func(tx pgx.Tx) {
		setzeEinspielzeit(t, tx, "2026-12-15 21:00:00+00", "2026-12-16 16:00:00+00")
		legeSignaturFaelleAn(t, tx, "altsoftware_signatur")
		vorher := leseEigeneSignaturen(t, tx)

		fuehreSQLAus(t, tx, leseMigrationsdatei(t, "214_eigene_signatur_nachgeholt.sql"))
		if ist := leseEigeneSignaturen(t, tx); !maps.Equal(ist, vorher) {
			t.Errorf("geändert:\n ist    %v\n vorher %v", ist, vorher)
		}
	})
}

// legeSignaturFaelleAn legt die Exemplare des Tests an, jedes mit seiner Signatur aus der bisherigen
// Bibliothekssoftware unter schluessel, und liefert je Nummer die eigene Signatur, die es nach dem
// Auffüllen trägt.
func legeSignaturFaelleAn(t *testing.T, tx pgx.Tx, schluessel string) map[string]string {
	t.Helper()
	ctx := context.Background()
	titel := func(name, signatur string) string {
		t.Helper()
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO buecher_titel (titel, signatur) VALUES ($1, $2) RETURNING id`, name, signatur).
			Scan(&id); err != nil {
			t.Fatalf("Titel %s anlegen: %v", name, err)
		}
		return id
	}
	exemplar := func(titelID, nummer, signatur string) string {
		t.Helper()
		var id string
		if err := tx.QueryRow(ctx, `INSERT INTO buecher_exemplare (titel_id, barcode_id, erweiterte_eigenschaften)
			VALUES ($1, $2, CASE WHEN $3::text = '' THEN '{}'::jsonb ELSE jsonb_build_object($4::text, $3::text) END)
			RETURNING id`, titelID, nummer, signatur, schluessel).Scan(&id); err != nil {
			t.Fatalf("Exemplar %s anlegen: %v", nummer, err)
		}
		return id
	}

	soll := map[string]string{}
	// Die häufigste folgt dem Titel, die seltene wird die eigene, ohne Leerraum am Rand.
	andorra := titel("M214 Andorra", "Pa / Fri")
	for _, nummer := range []string{"M214-A1", "M214-A2", "M214-A3"} {
		exemplar(andorra, nummer, "Pa / Fri")
		soll[nummer] = ""
	}
	exemplar(andorra, "M214-K1", " KS 11 / Fri ")
	soll["M214-K1"] = "KS 11 / Fri"
	// Von Hand umbenannt: Die häufigste folgt weiter dem Titel, die seltene wird die eigene.
	faber := titel("M214 Homo faber", "Neu / Fri")
	exemplar(faber, "M214-U1", "Alt / Fri")
	exemplar(faber, "M214-U2", "Alt / Fri")
	exemplar(faber, "M214-U3", "KS 2 / Fri")
	soll["M214-U1"], soll["M214-U2"], soll["M214-U3"] = "", "", "KS 2 / Fri"
	// Gleichstand: „A“ ist die kleinere und folgt dem Titel; „B“ gleicht der des Titels.
	stiller := titel("M214 Stiller", "B")
	exemplar(stiller, "M214-G1", "A")
	exemplar(stiller, "M214-G2", "B")
	soll["M214-G1"], soll["M214-G2"] = "", ""
	// Wer eine eigene trägt, behält sie; ohne Angabe aus der Übernahme bleibt ein Exemplar ohne.
	eigene := exemplar(andorra, "M214-E1", "Ga / Fri")
	if _, err := tx.Exec(ctx, `UPDATE buecher_exemplare SET signatur = 'Hand / Fri' WHERE id = $1`, eigene); err != nil {
		t.Fatalf("eigene Signatur setzen: %v", err)
	}
	soll["M214-E1"] = "Hand / Fri"
	exemplar(andorra, "M214-O1", "")
	soll["M214-O1"] = ""
	// Jemand hat die eigene von Hand weggenommen; das Protokoll hält es fest, wie SetzeExemplarSignatur.
	weggenommen := exemplar(andorra, "M214-P1", "Pr / Fri")
	if _, err := tx.Exec(ctx, `INSERT INTO audit_log (tabelle, aktion, datensatz_id, kontext, details)
		VALUES ('buecher_exemplare', 'UPDATE', $1, 'Signatur geändert',
		        '{"signatur_alt": "Pr / Fri", "signatur_neu": "", "signatur_des_titels": "Pa / Fri"}')`, weggenommen); err != nil {
		t.Fatalf("Protokoll schreiben: %v", err)
	}
	soll["M214-P1"] = ""
	// Im Betrieb läuft jede Migration in einer eigenen Transaktion; 211 ändert Bedingungen der Tabelle.
	if _, err := tx.Exec(ctx, `SET CONSTRAINTS ALL IMMEDIATE`); err != nil {
		t.Fatalf("Prüfungen ausführen: %v", err)
	}
	return soll
}

// setzeEinspielzeit trägt ein, wann 204 und 211 eingespielt wurden.
func setzeEinspielzeit(t *testing.T, tx pgx.Tx, m204, m211 string) {
	t.Helper()
	for version, zeitpunkt := range map[string]string{"204_signatur_je_exemplar.sql": m204, "211_namen_der_altsoftware.sql": m211} {
		tag, err := tx.Exec(context.Background(), `UPDATE schema_migrations SET applied_at = $2 WHERE version = $1`, version, zeitpunkt)
		if err != nil || tag.RowsAffected() != 1 {
			t.Fatalf("%s eintragen: %v (%d Zeilen)", version, err, tag.RowsAffected())
		}
	}
}

// leseMigrationsdatei liest die Datei einer Migration.
func leseMigrationsdatei(t *testing.T, datei string) string {
	t.Helper()
	sql, err := os.ReadFile(filepath.Join("..", "..", "migrations", datei))
	if err != nil {
		t.Fatalf("%s lesen: %v", datei, err)
	}
	return string(sql)
}

// fuehreSQLAus spielt eine Migration in der Transaktion ein.
func fuehreSQLAus(t *testing.T, tx pgx.Tx, sql string) {
	t.Helper()
	if _, err := tx.Exec(context.Background(), sql); err != nil {
		t.Fatalf("Migration: %v", err)
	}
}

// leseEigeneSignaturen liest je Nummer die eigene Signatur der Exemplare des Tests, leer ohne.
func leseEigeneSignaturen(t *testing.T, tx pgx.Tx) map[string]string {
	t.Helper()
	rows, err := tx.Query(context.Background(),
		`SELECT barcode_id, coalesce(signatur, '') FROM buecher_exemplare WHERE barcode_id LIKE 'M214-%'`)
	if err != nil {
		t.Fatalf("Signaturen lesen: %v", err)
	}
	ist := map[string]string{}
	for rows.Next() {
		var nummer, signatur string
		if err := rows.Scan(&nummer, &signatur); err != nil {
			t.Fatalf("Signatur lesen: %v", err)
		}
		ist[nummer] = signatur
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("Signaturen lesen: %v", err)
	}
	return ist
}
