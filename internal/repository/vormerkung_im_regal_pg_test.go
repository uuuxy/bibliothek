package repository

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/testdaten"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/jackc/pgx/v5/pgxpool"
)

// regalFall ist ein Titel mit Exemplaren im Regal, den Schüler nacheinander vormerken.
type regalFall struct {
	pool      *pgxpool.Pool
	abfragen  *VormerkungsAbfragen
	konto     string
	titel     string
	exemplare []string
	leser     map[string]string
}

func legeRegalFallAn(t *testing.T, exemplare int) regalFall {
	t.Helper()
	pool := pgTestPool(t)
	resetInventurDaten(t, pool)
	f := regalFall{pool: pool, abfragen: NewVormerkungsAbfragen(pool), konto: legeBearbeiterAn(t, pool),
		titel: testdaten.LegeTitelMitSignaturAn(t, pool, "Regalbuch", "Rega"), leser: map[string]string{}}
	for i := range exemplare {
		f.exemplare = append(f.exemplare, testdaten.LegeExemplarAn(t, pool, f.titel, fmt.Sprintf("BC-REGAL-%d", i), true, ""))
	}
	for i, name := range []string{"Mia", "Tom", "Ben", "Zoe"} {
		f.leser[name] = legeSchuelerAn(t, pool, fmt.Sprintf("REGAL-%d", i), name, "06B")
	}
	return f
}

// merkeVor lässt die Schüler den Titel in dieser Reihenfolge vormerken.
func (f regalFall) merkeVor(t *testing.T, namen ...string) {
	t.Helper()
	for _, name := range namen {
		if _, err := f.abfragen.LegeAn(t.Context(), f.titel, "", f.leser[name]); err != nil {
			t.Fatalf("%s merkt vor: %v", name, err)
		}
	}
}

func (f regalFall) setze(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

// liste nennt, für wen die Bibliothek ein Buch aus dem Regal holt, und wie viele dort zur Wahl stehen.
func (f regalFall) liste(t *testing.T) string {
	t.Helper()
	liste, err := f.abfragen.LadeImRegal(t.Context(), f.konto)
	if err != nil {
		t.Fatalf("LadeImRegal: %v", err)
	}
	var zeilen []string
	for _, v := range liste {
		zeilen = append(zeilen, fmt.Sprintf("%s %d", strings.Fields(v.SchuelerName)[0], v.Verfuegbar))
	}
	return strings.Join(zeilen, ", ")
}

// verfuegbar zählt wie der Katalog, je Titel und mit gejointen Exemplaren.
func (f regalFall) verfuegbar(t *testing.T) (jeTitel, gejoint int) {
	t.Helper()
	if err := f.pool.QueryRow(t.Context(), `SELECT `+SQLBestandVerfuegbar+` FROM buecher_titel b WHERE b.id = $1`,
		f.titel).Scan(&jeTitel); err != nil {
		t.Fatalf("SQLBestandVerfuegbar: %v", err)
	}
	if err := f.pool.QueryRow(t.Context(), `SELECT `+sqlFilterVerfuegbar+` FROM buecher_titel b
		LEFT JOIN buecher_exemplare e ON e.titel_id = b.id
		LEFT JOIN ausleihen a ON a.exemplar_id = e.id AND a.rueckgabe_am IS NULL
		WHERE b.id = $1`, f.titel).Scan(&gejoint); err != nil {
		t.Fatalf("sqlFilterVerfuegbar: %v", err)
	}
	return jeTitel, gejoint
}

// Wer einen Titel vormerkt, dem gehört ein Exemplar davon, solange welche im Regal stehen: Es steht auf
// der Liste der Bibliothek und zählt nicht mehr als verfügbar. Wer leer ausgeht, wartet auf die nächste
// Rückgabe; wer nicht abholen darf, hält kein Buch fest.
func TestLadeImRegal_DerReiheNachBisDasRegalLeerIst(t *testing.T) {
	const verleihe = `INSERT INTO ausleihen (exemplar_id, schueler_id, bearbeiter_id, rueckgabe_frist) VALUES ($1, $2, $3, CURRENT_DATE + 14)`
	for _, fall := range []struct {
		name       string
		exemplare  int
		wartende   []string
		danach     func(*testing.T, regalFall)
		liste      string
		verfuegbar int
	}{
		{"niemand wartet", 2, nil, nil, "", 2},
		{"eins von zweien", 2, []string{"Mia"}, nil, "Mia 2", 1},
		{"drei auf zwei", 2, []string{"Tom", "Mia", "Ben"}, nil, "Tom 2, Mia 1", 0},
		{"kein Exemplar", 0, []string{"Mia"}, nil, "", 0},
		{"die Erste gesperrt", 2, []string{"Mia", "Tom"}, func(t *testing.T, f regalFall) {
			f.setze(t, `UPDATE leser SET ist_gesperrt = true, block_reason = 'Test' WHERE id = $1`, f.leser["Mia"])
		}, "Tom 2", 1},
		{"die Erste von Hand gesperrt", 1, []string{"Mia", "Tom"}, func(t *testing.T, f regalFall) {
			f.setze(t, `UPDATE leser SET is_manually_blocked = true, block_reason = 'Test' WHERE id = $1`, f.leser["Mia"])
		}, "Tom 1", 0},
		{"die Erste im Papierkorb", 1, []string{"Mia", "Tom"}, func(t *testing.T, f regalFall) {
			f.setze(t, `UPDATE leser SET deleted_at = now() WHERE id = $1`, f.leser["Mia"])
		}, "Tom 1", 0},
		{"eins verliehen", 2, []string{"Mia", "Tom"}, func(t *testing.T, f regalFall) {
			f.setze(t, verleihe, f.exemplare[0], f.leser["Zoe"], f.konto)
		}, "Mia 1", 0},
		{"alle verliehen", 1, []string{"Mia"}, func(t *testing.T, f regalFall) {
			f.setze(t, verleihe, f.exemplare[0], f.leser["Zoe"], f.konto)
		}, "", 0},
		{"eins im Abholfach", 2, []string{"Mia", "Tom"}, func(t *testing.T, f regalFall) {
			f.setze(t, `INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis)
				VALUES ($1, $2, 'abholbereit', $3, now() + interval '2 days')`, f.titel, f.leser["Zoe"], f.exemplare[1])
		}, "Mia 1", 0},
		{"eins gesperrt", 2, []string{"Mia", "Tom"}, func(t *testing.T, f regalFall) {
			f.setze(t, `UPDATE buecher_exemplare SET ist_ausleihbar = false WHERE id = $1`, f.exemplare[0])
		}, "Mia 1", 0},
		{"eins ausgesondert", 2, []string{"Mia"}, func(t *testing.T, f regalFall) {
			f.setze(t, `UPDATE buecher_exemplare SET ist_ausgesondert = true, aussonderung_grund = 'VERLUST' WHERE id = $1`, f.exemplare[0])
		}, "Mia 1", 0},
		{"eins erst bestellt", 0, []string{"Mia"}, func(t *testing.T, f regalFall) {
			testdaten.LegeExemplarImZulaufAn(t, f.pool, f.titel, "BC-REGAL-BESTELLT")
		}, "", 0},
	} {
		t.Run(fall.name, func(t *testing.T) {
			f := legeRegalFallAn(t, fall.exemplare)
			f.merkeVor(t, fall.wartende...)
			if fall.danach != nil {
				fall.danach(t, f)
			}
			if got := f.liste(t); got != fall.liste {
				t.Errorf("LadeImRegal = %q, erwartet %q", got, fall.liste)
			}
			anzahl, err := f.abfragen.ZaehleImRegal(t.Context(), f.konto)
			if erwartet := len(strings.FieldsFunc(fall.liste, func(r rune) bool { return r == ',' })); err != nil || anzahl != erwartet {
				t.Errorf("ZaehleImRegal = %d, %v; erwartet %d", anzahl, err, erwartet)
			}
			if jeTitel, gejoint := f.verfuegbar(t); jeTitel != fall.verfuegbar || gejoint != fall.verfuegbar {
				t.Errorf("verfügbar %d (je Titel) und %d (gejoint), erwartet %d", jeTitel, gejoint, fall.verfuegbar)
			}
		})
	}
}

// Zwei Titel, die gleichzeitig vorgemerkt sind, teilen sich keine Exemplare, und die ältere Vormerkung
// steht oben.
func TestLadeImRegal_AeltesteZuerstUeberDieTitel(t *testing.T) {
	f := legeRegalFallAn(t, 1)
	zweiter := testdaten.LegeTitelAn(t, f.pool, "Zweites Regalbuch")
	testdaten.LegeExemplarAn(t, f.pool, zweiter, "BC-REGAL-ZWEI", true, "")
	if _, err := f.abfragen.LegeAn(t.Context(), zweiter, "", f.leser["Tom"]); err != nil {
		t.Fatalf("Tom merkt vor: %v", err)
	}
	f.merkeVor(t, "Mia")
	if got := f.liste(t); got != "Tom 1, Mia 1" {
		t.Errorf("LadeImRegal = %q, erwartet %q", got, "Tom 1, Mia 1")
	}
}

// Zwei Vormerkungen mit demselben Zeitpunkt: Die Liste, die Theke und das Zurücklegen nehmen dasselbe Kind
// zuerst. Tom hat die kleinere Kennung und steht in der Tabelle hinten, Mia vorn.
func TestVorgemerktImRegal_GleicherZeitpunkt(t *testing.T) {
	f := legeRegalFallAn(t, 1)
	f.setze(t, `INSERT INTO vormerkungen (id, titel_id, schueler_id, erstellt_am) VALUES
		('ffffffff-0000-4000-8000-000000000000', $1, $2, '2026-12-30 10:00+01'),
		('00000000-0000-4000-8000-000000000001', $1, $3, '2026-12-30 10:00+01')`, f.titel, f.leser["Mia"], f.leser["Tom"])
	if got := f.liste(t); got != "Tom 1" {
		t.Errorf("LadeImRegal = %q, erwartet %q", got, "Tom 1")
	}
	for wer, fuerAndere := range map[string]bool{"Tom": false, "Mia": true} {
		if got, err := IstFuerAndereVorgemerkt(t.Context(), f.pool, f.titel, f.leser[wer]); err != nil || got != fuerAndere {
			t.Errorf("IstFuerAndereVorgemerkt(%s) = %v, %v; erwartet %v", wer, got, err, fuerAndere)
		}
	}
	tx, err := f.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Verwerfe(context.Background(), tx)
	naechste, da, err := SperreNaechsteWartendeVormerkung(t.Context(), tx, f.titel, nil)
	if err != nil || !da || naechste.Vorname != "Tom" {
		t.Errorf("SperreNaechsteWartendeVormerkung = %+v, %v, %v; erwartet Tom", naechste, da, err)
	}
}

// Die Zeile sagt, was zu holen ist, für wen und wo es steht. Genannt wird zuerst ein Exemplar, das an
// seinem Platz nach der Signatur des Titels steht, dann eins unter eigener Signatur, zuletzt das im
// Klassenzimmer.
func TestLadeImRegal_SagtWoEsSteht(t *testing.T) {
	f := legeRegalFallAn(t, 3)
	f.setze(t, `UPDATE buecher_titel SET isbn = '9783551551672', cover_url = '/uploads/covers/regal.webp' WHERE id = $1`, f.titel)
	f.setze(t, `UPDATE buecher_exemplare SET standort = 'Raum 12' WHERE id = $1`, f.exemplare[0])
	f.setze(t, `UPDATE buecher_exemplare SET signatur = 'Eng' WHERE id = $1`, f.exemplare[1])
	f.merkeVor(t, "Mia", "Tom", "Ben")

	liste, err := f.abfragen.LadeImRegal(t.Context(), f.konto)
	if err != nil {
		t.Fatalf("LadeImRegal: %v", err)
	}
	zeile := VormerkungImRegal{TitelID: f.titel, Titel: "Regalbuch", ISBN: "9783551551672",
		CoverURL: "/uploads/covers/regal.webp", Klasse: "06B"}
	mia, tom, ben := zeile, zeile, zeile
	mia.SchuelerName, mia.Signatur, mia.Verfuegbar = "Mia Test", "Rega", 3
	tom.SchuelerName, tom.Signatur, tom.Verfuegbar = "Tom Test", "Eng", 2
	ben.SchuelerName, ben.Signatur, ben.Standort, ben.Verfuegbar = "Ben Test", "Rega", "Raum 12", 1
	if diff := cmp.Diff([]VormerkungImRegal{mia, tom, ben}, liste,
		cmpopts.IgnoreFields(VormerkungImRegal{}, "ID", "ErstelltAm")); diff != "" {
		t.Errorf("LadeImRegal (-erwartet +ist):\n%s", diff)
	}
	for _, v := range liste {
		if v.ID == "" || time.Since(v.ErstelltAm) > time.Minute {
			t.Errorf("%s: Kennung %q, vorgemerkt %v; erwartet beides", v.SchuelerName, v.ID, v.ErstelltAm)
		}
	}
}

// Jedes Konto sieht, was zu seinen Bereichen gehört, wie bei den Klassensätzen, und die Zahl am Menüpunkt
// zählt dasselbe.
func TestLadeImRegal_NurDieEigenenBereiche(t *testing.T) {
	f := legeRegalFallAn(t, 1)
	f.merkeVor(t, "Mia")
	for _, fall := range []struct {
		zustaendig string
		erwartet   int
	}{
		{BereichBuecherei, 1},
		{BereichLernmittel, 0},
	} {
		f.setze(t, `UPDATE benutzer SET zustaendig = ARRAY[$2]::text[] WHERE id = $1`, f.konto, fall.zustaendig)
		liste, err := f.abfragen.LadeImRegal(t.Context(), f.konto)
		if err != nil || len(liste) != fall.erwartet {
			t.Errorf("%s: LadeImRegal = %d Zeilen, %v; erwartet %d", fall.zustaendig, len(liste), err, fall.erwartet)
		}
		anzahl, err := f.abfragen.ZaehleImRegal(t.Context(), f.konto)
		if err != nil || anzahl != fall.erwartet {
			t.Errorf("%s: ZaehleImRegal = %d, %v; erwartet %d", fall.zustaendig, anzahl, err, fall.erwartet)
		}
	}
}

// Die Theke verleiht ein Buch aus dem Regal, solange für jeden, der vorher vorgemerkt hat, eins übrig
// bleibt. Wer selbst vorgemerkt hat, steht an seinem Platz in der Schlange.
func TestIstFuerAndereVorgemerkt(t *testing.T) {
	const legeBereit = `INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_exemplar_id, bereitgestellt_bis)
		VALUES ($1, $2, 'abholbereit', $3, now() + interval '2 days')`
	for _, fall := range []struct {
		name      string
		exemplare int
		wartende  []string
		danach    func(*testing.T, regalFall)
		wer       string
		erwartet  bool
	}{
		{"niemand wartet", 1, nil, nil, "Zoe", false},
		{"niemand wartet, keins im Regal", 0, nil, nil, "Zoe", false},
		{"das letzte ist für Mia", 1, []string{"Mia"}, nil, "Zoe", true},
		{"es bleibt eins für Mia", 2, []string{"Mia"}, nil, "Zoe", false},
		{"zwei warten auf zwei", 2, []string{"Mia", "Tom"}, nil, "Zoe", true},
		{"Mia holt ihres", 1, []string{"Mia"}, nil, "Mia", false},
		{"Mia war zuerst", 1, []string{"Mia", "Tom"}, nil, "Mia", false},
		{"Tom kommt nach Mia", 1, []string{"Mia", "Tom"}, nil, "Tom", true},
		{"für Mia und Tom reicht es", 2, []string{"Mia", "Tom"}, nil, "Tom", false},
		{"Mia ist gesperrt", 1, []string{"Mia"}, func(t *testing.T, f regalFall) {
			f.setze(t, `UPDATE leser SET ist_gesperrt = true, block_reason = 'Test' WHERE id = $1`, f.leser["Mia"])
		}, "Zoe", false},
		{"für Zoe liegt schon eins im Abholfach", 2, []string{"Mia"}, func(t *testing.T, f regalFall) {
			f.setze(t, legeBereit, f.titel, f.leser["Zoe"], f.exemplare[1])
		}, "Zoe", false},
		{"im Abholfach liegt eins für Tom", 2, []string{"Mia"}, func(t *testing.T, f regalFall) {
			f.setze(t, legeBereit, f.titel, f.leser["Tom"], f.exemplare[1])
		}, "Zoe", true},
		{"im Abholfach liegt eins für Tom, zwei stehen im Regal", 3, []string{"Mia"}, func(t *testing.T, f regalFall) {
			f.setze(t, legeBereit, f.titel, f.leser["Tom"], f.exemplare[2])
		}, "Zoe", false},
	} {
		t.Run(fall.name, func(t *testing.T) {
			f := legeRegalFallAn(t, fall.exemplare)
			f.merkeVor(t, fall.wartende...)
			if fall.danach != nil {
				fall.danach(t, f)
			}
			got, err := IstFuerAndereVorgemerkt(context.Background(), f.pool, f.titel, f.leser[fall.wer])
			if err != nil || got != fall.erwartet {
				t.Errorf("IstFuerAndereVorgemerkt(%s) = %v, %v; erwartet %v", fall.wer, got, err, fall.erwartet)
			}
		})
	}
}

// Wer sein Buch selbst verlängern will, nimmt es niemandem weg, solange für jeden Wartenden eins im
// Regal steht (service.VerlaengernAndererWartet).
func TestLadeLaufendeAusleihen_AndererWartetNurOhneBuchImRegal(t *testing.T) {
	f := legeRegalFallAn(t, 2)
	legeAusleiheAn(t, f.pool, f.exemplare[0], f.leser["Zoe"], f.konto)
	wartet := func() bool {
		t.Helper()
		ausleihen, err := LadeLaufendeAusleihen(t.Context(), f.pool, f.leser["Zoe"])
		if err != nil || len(ausleihen) != 1 {
			t.Fatalf("LadeLaufendeAusleihen = %d Ausleihen, %v; erwartet eine", len(ausleihen), err)
		}
		return ausleihen[0].AndererWartet
	}
	f.merkeVor(t, "Mia")
	if wartet() {
		t.Error("AndererWartet = true, erwartet false: Für Mia steht eins im Regal")
	}
	f.merkeVor(t, "Tom")
	if !wartet() {
		t.Error("AndererWartet = false, erwartet true: Für Tom steht keins mehr da")
	}
}
