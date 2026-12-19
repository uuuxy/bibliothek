package repository

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Klassenleitung ist eine Zeile der Zuordnung von Klasse und Adresse der Klassenleitung
// (klassen_lehrer_mapping). An diese Adresse gehen die Mahnlisten der Klasse.
type Klassenleitung struct {
	Klasse, LehrerEmail string
	ErstelltAm          time.Time
	// Ehemalig heißt, die Adresse gehört jemandem, der als ehemalig markiert ist: Die Klasse hat dann
	// keine Klassenleitung, bis jemand anderes eingetragen oder die Person wieder aktiv gesetzt ist.
	Ehemalig bool
}

// adresseEinesEhemaligenSQL ist die eine Bedingung, ob eine Adresse zum Konto von jemandem gehört, der
// als ehemalig markiert ist (SetzeEhemalig). Wer eine Klassenleitung nennt oder anschreibt, fragt sie:
// Die Listen einer Klasse nennen Schüler mit ihren Büchern. Die Zeile der Zuordnung bleibt dabei
// stehen; „Wieder aktiv setzen“ gibt der Person ihre Klasse zurück.
func adresseEinesEhemaligenSQL(adresse string) string {
	return `EXISTS (SELECT 1 FROM benutzer b JOIN leser l ON l.id = b.leser_id
		WHERE l.ist_abgaenger AND lower(b.email) = lower(` + adresse + `))`
}

// IstAdresseEinesEhemaligen sagt, ob die Adresse zum Konto von jemandem gehört, der als ehemalig
// markiert ist.
func IstAdresseEinesEhemaligen(ctx context.Context, db Datenbank, adresse string) (bool, error) {
	var ehemalig bool
	err := db.QueryRow(ctx, `SELECT `+adresseEinesEhemaligenSQL("$1"), adresse).Scan(&ehemalig)
	return ehemalig, err
}

// LadeKlassenleitungen liefert alle Zuordnungen nach Klasse geordnet, auch die von Ehemaligen: Der
// LUSD-Import ersetzt oder entfernt sie wie jede andere.
func LadeKlassenleitungen(ctx context.Context, db Datenbank) ([]Klassenleitung, error) {
	rows, err := db.Query(ctx, `
		SELECT m.klasse, m.lehrer_email, m.erstellt_am, `+adresseEinesEhemaligenSQL("m.lehrer_email")+`
		FROM klassen_lehrer_mapping m ORDER BY m.klasse COLLATE deutsch`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var zeilen []Klassenleitung
	for rows.Next() {
		var k Klassenleitung
		if err := rows.Scan(&k.Klasse, &k.LehrerEmail, &k.ErstelltAm, &k.Ehemalig); err != nil {
			return nil, zeileUnlesbar(err)
		}
		zeilen = append(zeilen, k)
	}
	return zeilen, rows.Err()
}

// LadeKlassenleitungsAdressen liefert die Zuordnung als Nachschlagetabelle, die Klasse in der Form
// von KlassenSchluessel: „5A" in der Zuordnung trifft die Klasse „5a". Die Adresse eines Ehemaligen
// fehlt darin. Jeder Fehler bricht ab: Ein Versand, der mit einer halben Tabelle weiterliefe, hielte
// jede fehlende Klasse für eine ohne Adresse und meldete das wie ein Ergebnis.
func LadeKlassenleitungsAdressen(ctx context.Context, db Datenbank) (map[string]string, error) {
	rows, err := db.Query(ctx, `
		SELECT m.klasse, m.lehrer_email FROM klassen_lehrer_mapping m
		WHERE NOT `+adresseEinesEhemaligenSQL("m.lehrer_email"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	adressen := map[string]string{}
	for rows.Next() {
		var klasse, email string
		if err := rows.Scan(&klasse, &email); err != nil {
			return nil, zeileUnlesbar(err)
		}
		adressen[KlassenSchluessel(klasse)] = email
	}
	return adressen, rows.Err()
}

// SetzeKlassenleitung trägt die Adresse für die Klasse ein oder ersetzt sie. neu sagt, dass es
// für die Klasse noch keine Zuordnung gab, unveraendert, dass dieselbe Adresse schon dastand:
// Daran entscheidet der Aufrufer über den Eintrag im Protokoll. Der Auslöser schreibt die Klasse
// in der Schreibweise des Vokabulars („5f1“ als „05F1“); den Stand davor findet deshalb
// klassen_normkey, nicht der Vergleich mit der Eingabe.
func SetzeKlassenleitung(ctx context.Context, db Datenbank, klasse, lehrerEmail string) (neu, unveraendert bool, err error) {
	err = db.QueryRow(ctx, `
			WITH alt AS (SELECT lehrer_email FROM klassen_lehrer_mapping
			             WHERE klassen_normkey(klasse) = klassen_normkey($1))
			INSERT INTO klassen_lehrer_mapping (klasse, lehrer_email)
			VALUES ($1, $2)
			ON CONFLICT (klasse) DO UPDATE SET lehrer_email = EXCLUDED.lehrer_email
			RETURNING NOT EXISTS (SELECT 1 FROM alt),
			          EXISTS (SELECT 1 FROM alt WHERE lehrer_email = $2)
		`, klasse, lehrerEmail).Scan(&neu, &unveraendert)
	return neu, unveraendert, err
}

// LoescheKlassenleitung entfernt die Zuordnung der Klasse in jeder Schreibweise (klassen_normkey)
// und nennt die Zahl der getroffenen Zeilen; null heißt, es gab keine.
func LoescheKlassenleitung(ctx context.Context, db Datenbank, klasse string) (int64, error) {
	tag, err := db.Exec(ctx,
		`DELETE FROM klassen_lehrer_mapping WHERE klassen_normkey(klasse) = klassen_normkey($1)`, klasse)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// klassenleitungVersetzung ist eine Zeile der Zuordnung mit ihrem Namen nach dem
// Schuljahreswechsel. Entfaellt heißt: Die Klasse gibt es danach nicht mehr (Abschlussklasse)
// oder sie wird neu gebildet (nach der 6 und nach der 10).
type klassenleitungVersetzung struct {
	Alt, Neu  string
	Entfaellt bool
}

// ladeKlassenleitungVersetzungen liest die Zuordnungen absteigend nach Stufe und liest sie ganz,
// bevor die Transaktion wieder schreibt.
func ladeKlassenleitungVersetzungen(ctx context.Context, db Datenbank) ([]klassenleitungVersetzung, error) {
	rows, err := db.Query(ctx, `
		SELECT klasse,
		       lpad((substring(klasse from '^\d+')::int + 1)::text,
		            greatest(length(substring(klasse from '^\d+')), length((substring(klasse from '^\d+')::int + 1)::text)), '0')
		         || substring(klasse from '^\d+(.*)$') AS neue_klasse,
		       (`+AbschlussklasseSQL("klasse")+`
		        OR substring(klasse from '^\d+')::int IN (6, 10)) AS entfaellt
		FROM klassen_lehrer_mapping
		WHERE `+jahrgangImBereichSQL("klasse")+`
		ORDER BY substring(klasse from '^\d+')::int DESC, klasse COLLATE deutsch DESC`)
	if err != nil {
		return nil, err
	}
	var zeilen []klassenleitungVersetzung
	for rows.Next() {
		var z klassenleitungVersetzung
		if err := rows.Scan(&z.Alt, &z.Neu, &z.Entfaellt); err != nil {
			rows.Close()
			return nil, err
		}
		zeilen = append(zeilen, z)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return zeilen, nil
}

// istKlassenleitungVorhanden sagt, ob es für die Klasse in irgendeiner Schreibweise eine
// Zuordnung gibt (klassen_normkey).
func istKlassenleitungVorhanden(ctx context.Context, db Datenbank, klasse string) (bool, error) {
	var vorhanden bool
	err := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM klassen_lehrer_mapping
		WHERE klassen_normkey(klasse) = klassen_normkey($1))`, klasse).Scan(&vorhanden)
	return vorhanden, err
}

// Klassenleitungswechsel sind die Zahlen von VersetzeKlassenleitungen: mit aufgerückte und
// entfernte Zuordnungen, dazu die, deren neuer Name schon belegt war („09A -> 10A“).
type Klassenleitungswechsel struct {
	Versetzt, Entfernt int
	Konflikte          []string
}

// VersetzeKlassenleitungen zählt die Klassen der Zuordnung hoch, wie VersetzeSchueler die der
// Schüler; die Versetzung und der LUSD-Import mit den Klassen des neuen Schuljahrs rufen sie auf.
// Absteigend nach Stufe, damit '9a' erst nach dem Wegzug von '10a' auf den freien Namen rückt.
// Zeilen der Abschlussklassen fallen weg, ebenso die der Jahrgänge 6 und 10: Danach bildet die
// Schule die Klassen neu (aus der Förderstufe werden die Zweige, aus der 10 die Oberstufe).
// Hochgezählt landete die Zuordnung auf „07F1" oder „11G1", Klassen, die es nicht gibt.
//
// Ein belegter Name lässt die Zeile stehen und wird genannt. Seit dem Klassen-Vokabular
// (Migration 079) kann er nicht mehr entstehen; der Zweig bleibt, damit ein Namenskonflikt den
// Schuljahreswechsel nie scheitern lässt.
func VersetzeKlassenleitungen(ctx context.Context, db Datenbank) (Klassenleitungswechsel, error) {
	var wechsel Klassenleitungswechsel
	zeilen, err := ladeKlassenleitungVersetzungen(ctx, db)
	if err != nil {
		return wechsel, err
	}
	for _, z := range zeilen {
		if z.Entfaellt {
			if _, err := LoescheKlassenleitung(ctx, db, z.Alt); err != nil {
				return wechsel, err
			}
			wechsel.Entfernt++
			continue
		}
		belegt, err := istKlassenleitungVorhanden(ctx, db, z.Neu)
		if err != nil {
			return wechsel, err
		}
		if belegt {
			wechsel.Konflikte = append(wechsel.Konflikte, z.Alt+" -> "+z.Neu)
			continue
		}
		if err := benenneKlassenleitungUm(ctx, db, z.Neu, z.Alt); err != nil {
			return wechsel, err
		}
		wechsel.Versetzt++
	}
	return wechsel, nil
}

// LoescheKlassenleitungenDerEinfuehrungsphase entfernt die Zuordnungen von ET1, E2 und so weiter und
// nennt ihre Zahl. Den Namen tragen nach dem Wechsel andere Schüler, und hochzählen lässt er sich
// nicht: Die Gruppen der 12 bildet die Schule neu.
func LoescheKlassenleitungenDerEinfuehrungsphase(ctx context.Context, db Datenbank) (int, error) {
	tag, err := db.Exec(ctx, `DELETE FROM klassen_lehrer_mapping WHERE klasse ILIKE 'e%'`)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

// benenneKlassenleitungUm hängt die Zuordnung einer Klasse an deren neuen Namen.
func benenneKlassenleitungUm(ctx context.Context, db Datenbank, neu, alt string) error {
	_, err := db.Exec(ctx, `UPDATE klassen_lehrer_mapping SET klasse = $1 WHERE klasse = $2`, neu, alt)
	return err
}

// verschiebeKlassenleitungen gibt den Klassen, deren Leitung die bisherige Adresse eines Kontos ist,
// seine neue (dieselbe Bedingung wie entferneKonto). Sonst ginge die Mahnliste weiter an die alte
// Adresse, bis die nächste LUSD-Datei kommt. Eine andere Schreibweise derselben Adresse ändert nichts.
func verschiebeKlassenleitungen(ctx context.Context, db Datenbank, bisher, neu string) error {
	if strings.EqualFold(bisher, neu) {
		return nil
	}
	_, err := db.Exec(ctx, `UPDATE klassen_lehrer_mapping SET lehrer_email = $2 WHERE lower(lehrer_email) = lower($1)`, bisher, neu)
	if err != nil {
		return fmt.Errorf("klassenleitungen auf die neue adresse umstellen: %w", err)
	}
	return nil
}
