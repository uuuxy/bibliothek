package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type zusammengefuehrtesZiel struct {
	ZielID        string
	Fuehrend      *zusammenfuehrenZeile
	Andere        *zusammenfuehrenZeile
	AbgaengerJahr int
	Quelle        *zusammenfuehrenZeile
}

// schreibeZusammengefuehrtesZiel setzt die Stammdaten des führenden Datensatzes (f) auf
// das Ziel, füllt Lücken aus dem anderen (o) und macht das Ziel wieder aktiv, außer beide waren
// Ehemalige: Dann bleibt es ein Ehemaliger mit dem Abgangsjahr des führenden, dem früheren Abgang
// und der Sperre des Ziels, sonst fiele die Person aus Anonymisierung und Löschung. Die CASE-
// Ausdrücke für die Sperre lesen die alten Werte (Postgres wertet die rechte Seite vor
// der Zuweisung aus) — dieselbe Bauart wie der Rückkehrer-Pfad in AendereLUSDBestand.
//
// Eine manuelle Sperre der Quelle (Ausweis gestohlen, Hausverbot …) gehört zur Person,
// nicht zum Datensatz: Sie geht auf das Ziel über — mit ihrem Grund, sofern das Ziel
// nicht selbst schon manuell gesperrt ist (dann bleibt dessen Grund).
//
// Geliefert wird das Konto, das dabei wieder geöffnet wurde, nil ohne eines: Einer der beiden war
// als ehemalig markiert, und die Person ist da.
func schreibeZusammengefuehrtesZiel(ctx context.Context, tx pgx.Tx, p zusammengefuehrtesZiel) (*GeschaltetesKonto, error) {
	ehemalig := p.Fuehrend.abgaenger && p.Andere.abgaenger
	jahr, seit := p.AbgaengerJahr, (*time.Time)(nil)
	if ehemalig {
		jahr, seit = p.Fuehrend.abgaengerJahr, ersteZeit(p.Fuehrend.abgaengerSeit, p.Andere.abgaengerSeit)
		if p.Andere.abgaengerSeit != nil && seit != nil && p.Andere.abgaengerSeit.Before(*seit) {
			seit = p.Andere.abgaengerSeit
		}
	}
	strasse, hausnummer := ersteStrasse(p.Fuehrend, p.Andere)
	tag, err := tx.Exec(ctx, `
		UPDATE leser SET
			vorname = $2, nachname = $3,
			-- Der Ausweis des Ziels bleibt; hat es keinen (ein Kollege), übernimmt es den der Quelle,
			-- sonst ginge die Karte verloren, die die Person in der Hand hat.
			barcode_id = COALESCE(barcode_id, NULLIF($23, '')),
			-- Die Klasse gehört zum Schüler, das Abgangsjahr zum Schüler und zum Ehemaligen ($21).
			-- Bei einem Kollegen müssen sie sonst NULL bleiben: Die Klasse hat einen
			-- Fremdschlüssel auf klassen(name), und ein Abgangsjahr an einer aktiven Lehrkraft
			-- wäre eine Angabe, die niemand gemacht hat. Die Paarung steht hier und nicht nur im
			-- Aufrufer, weil dies der einzige Schreibweg des Zusammenführens ist.
			klasse         = CASE WHEN art = 'schueler' THEN $4::varchar ELSE NULL END,
			geburtsdatum = $5, schul_eintritt_am = $6,
			strasse = $7, hausnummer = $8, plz = $9, ort = $10, eltern_email = $11,
			lusd_id = $12, lusd_bestaetigt_am = $13,
			abgaenger_jahr = CASE WHEN art = 'schueler' OR $21 THEN $14::integer ELSE NULL END,
			telefon = $17, bemerkung = $18,
			-- Beide Listen hintereinander; ohne eine bleibt die andere.
			altdaten = COALESCE($19::jsonb || $20::jsonb, $19::jsonb, $20::jsonb),
			ist_abgaenger = $21, abgaenger_seit = $22,
			-- Die wandernden Ausleihen stempeln das Ziel selbst (leser_stempel_rueckgabe); eine schon vom
			-- Namen getrennte steht nur noch in diesem Stempel der Quelle.
			letzter_vorgang_am = GREATEST(letzter_vorgang_am, $24::timestamptz),
			is_manually_blocked = COALESCE(is_manually_blocked, false) OR $15,
			ist_gesperrt = CASE
				WHEN $15 THEN true
				WHEN $21 THEN ist_gesperrt
				WHEN `+sqlAbgaengerSperreAutomatisch+` THEN false
				ELSE ist_gesperrt END,
			block_reason = CASE
				WHEN $15 AND NOT COALESCE(is_manually_blocked, false) THEN $16
				WHEN $15 OR $21 THEN block_reason
				WHEN `+sqlAbgaengerSperreAutomatisch+` THEN NULL
				ELSE block_reason END,
			aktualisiert_am = NOW()
		WHERE id = $1`,
		p.ZielID, p.Fuehrend.vorname, p.Fuehrend.nachname, p.Fuehrend.klasse,
		ersteZeit(p.Fuehrend.geburtsdatum, p.Andere.geburtsdatum), ersteZeit(p.Fuehrend.eintritt, p.Andere.eintritt),
		strasse, hausnummer, erster(p.Fuehrend.plz, p.Andere.plz),
		erster(p.Fuehrend.ort, p.Andere.ort), erster(p.Fuehrend.elternEmail, p.Andere.elternEmail),
		ersteLUSDID(p.Fuehrend.lusdID, p.Andere.lusdID), ersteZeit(p.Fuehrend.bestaetigtAm, p.Andere.bestaetigtAm), jahr,
		p.Quelle.manuellGesperrt, p.Quelle.sperrgrund,
		erster(p.Fuehrend.telefon, p.Andere.telefon), beide(p.Fuehrend.bemerkung, p.Andere.bemerkung),
		p.Fuehrend.altdaten, p.Andere.altdaten, ehemalig, seit, p.Quelle.barcode, p.Quelle.letzterVorgang)
	if err != nil {
		return nil, fmt.Errorf("ziel schreiben: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return nil, ErrZusammenfuehrenNichtGefunden
	}
	// Sonst hieße dieselbe Person an der Theke anders als in der Benutzerverwaltung (wie AendereLeser).
	if err := schreibeNamenAnsKonto(ctx, tx, p.ZielID); err != nil {
		return nil, err
	}
	if ehemalig {
		return nil, nil
	}
	return schalteKontoMitAbgang(ctx, tx, p.ZielID, false)
}

func ersteZeit(a, b *time.Time) *time.Time {
	if a != nil {
		return a
	}
	return b
}

// ersteStrasse nimmt Straße und Hausnummer von derselben Seite: Die Nummer der anderen gehört zu deren
// Straße und gilt nur, wenn beide dieselbe nennen.
func ersteStrasse(fuehrend, andere *zusammenfuehrenZeile) (strasse, hausnummer *string) {
	strasse = erster(fuehrend.strasse, nil)
	zweite := erster(andere.strasse, nil)
	switch {
	case strasse == nil:
		return zweite, erster(andere.hausnummer, nil)
	case zweite != nil && *strasse == *zweite:
		return strasse, erster(fuehrend.hausnummer, andere.hausnummer)
	}
	return strasse, erster(fuehrend.hausnummer, nil)
}
