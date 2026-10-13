package repository

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// AltsoftwareHerkunftPraefix ist die Marke, die der Altsoftware-Altbestandsimport in
// schueler.lusd_id schreibt ('altsoftware:<Buchungsnummer>', internal/altsoftware). Sie ist
// KEINE LUSD-ID: Für den Landesabgleich gilt ein solcher Schüler als ID-los — er muss
// per Name+Geburtsdatum zugeordnet werden und darf NICHT als „LUSD-verwaltet" gelten,
// sonst stünde er bei jedem Import als Abgänger da (seine Marke steht nie in der CSV)
// und würde anonymisiert. Bis 21.08.2026 war genau das der Fall.
const AltsoftwareHerkunftPraefix = "altsoftware:"

// HatEchteLusdID sagt, ob ein lusd_id-Wert eine LUSD-Kennung ist (gesetzt und keine
// Altsoftware-Herkunftsmarke).
func HatEchteLusdID(lusdID *string) bool {
	return lusdID != nil && *lusdID != "" && !strings.HasPrefix(*lusdID, AltsoftwareHerkunftPraefix)
}

// LusdSchluessel normalisiert Vorname, Nachname und Geburtsdatum zu einem
// vergleichbaren Schlüssel (Namen in der Normalform suchnorm, Datum als YYYY-MM-DD).
// Leerer String, wenn kein Geburtsdatum vorliegt — ohne Datum ist kein sicherer
// Abgleich möglich.
func LusdSchluessel(vorname, nachname string, geb *time.Time) string {
	if geb == nil {
		return ""
	}
	return namensteilNorm(vorname) + "\x1f" + namensteilNorm(nachname) + "\x1f" + geb.Format("2006-01-02")
}

// LusdNamensSchluessel ist der Nur-Name-Schlüssel (Vorname + Nachname in der Normalform
// suchnorm) — die letzte Stufe, wenn der Export weder ID noch Geburtsdatum trägt.
func LusdNamensSchluessel(vorname, nachname string) string {
	return namensteilNorm(vorname) + "\x1f" + namensteilNorm(nachname)
}

// namensteilNorm ist die EINE Regel hinter beiden Schlüsseln: Ränder und Mehrfach-
// Leerzeichen weg, dann die Normalform suchnorm (Migration 054, Go-Zwilling Suchnorm).
// Bis 05.09.2026 stand hier nur lower+trim — „Anna Müller" von Hand angelegt wurde vom
// Export „Anna Mueller" nie gefunden: Neuanlage plus „nicht im Export" statt Zuordnung.
// Gefahrlos ist die weitere Regel, weil der Import einen doppelt belegten Schlüssel als
// mehrdeutig markiert und dann niemanden anfasst (internal/lusd/bestand.go, trageEin): Ein
// Schlüssel, der zwei Menschen zusammenwirft, fällt auf das alte Verhalten zurück, nie
// in eine falsche Zuordnung. Bindestriche bleiben bewusst stehen — „Anna-Lena" und
// „Anna" sind verschiedene Vornamen; die Umbenennungs-Paarung (internal/lusd/paarung.go)
// hat dafür ihre eigene, weitere Regel mit menschlicher Bestätigung.
func namensteilNorm(s string) string {
	return Suchnorm(strings.Join(strings.Fields(s), " "))
}

// LusdBestandsSchueler ist eine nicht gelöschte schueler-Zeile, so wie der LUSD-Import
// sie sieht. LusdID ist "" ohne ECHTE Kennung (NULL oder Altsoftware-Marke), Schluessel der
// Name+Geburtsdatum-Schlüssel ("" ohne Datum), Namensschluessel der Nur-Name-Schlüssel,
// LusdBestaetigt spiegelt lusd_bestaetigt_am IS NOT NULL (Migration 084).
//
// Geburtsdatum, EintrittAm, Strasse und PLZ trägt die Zeile seit dem 02.09.2026 roh mit:
// Die Umbenennungs-Paarung (internal/lusd/paarung.go) vergleicht damit einen Abgänger mit
// einem vermeintlichen Neuzugang — gleiches Geburtsdatum, gleicher Schuleintritt, gleiche
// Anschrift sind die Signale, die eine Namensänderung überstehen. Anonymisiert sagt, ob
// die Zeile bereits ihre Personendaten verloren hat; sie taugt dann für keine Paarung.
type LusdBestandsSchueler struct {
	ID, Klasse, Vorname, Nachname        string
	LusdID, Schluessel, Namensschluessel string
	Strasse, PLZ                         string
	Geburtsdatum, EintrittAm             *time.Time
	IstAbgaenger, LusdBestaetigt         bool
	Anonymisiert                         bool
}

// LadeLusdBestand liest ALLE nicht soft-gelöschten Schüler — aktive UND Abgänger. Beide
// braucht der Import: Aktive für Klassenwechsel und Abgänger-Erkennung, Abgänger für
// Rückkehrer. deleted_at IS NULL ist zwingend: Eine Papierkorb-Zeile darf nie matchen,
// sonst würde der aktive Schüler nie neu angelegt. Läuft in der Import-Transaktion.
//
// art = 'schueler' ist seit Migration 123 ebenso zwingend. Die Tabelle führt alle Leser,
// und durch die LUSD kommen ausschließlich Schüler (16.09.2026). Ohne die
// Einschränkung stünde jeder Kollege im Bestand, den der Export nicht kennt — also jeder —
// und der Abgleich machte ihn zum Abgänger: gesperrt, und nach der Karenz Name, Adresse
// und Geburtsdatum geleert. Gemerkt hätte es niemand, bis jemand einen Namen sucht.
//
// Der Scan in *string unten wäre dabei schon vorher gestolpert: Ein Kollege hat keine
// Klasse, und die Spalte ist bei ihm NULL (repository/leser_lusd_schutz_pg_test.go zeigt beides).
// Das ist ein Glücksfall, kein Schutz — ein Absturz wäre die harmlose Hälfte des Fehlers.
// Die zweite Schranke steht deshalb in der Datenbank: chk_leser_nur_schueler_werden_abgaenger.
func LadeLusdBestand(ctx context.Context, tx pgx.Tx) ([]LusdBestandsSchueler, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, klasse, vorname, nachname, lusd_id, geburtsdatum, ist_abgaenger,
		       lusd_bestaetigt_am IS NOT NULL, schul_eintritt_am,
		       COALESCE(strasse, ''), COALESCE(plz, ''), anonymized_at IS NOT NULL
		FROM schueler WHERE deleted_at IS NULL AND art = 'schueler'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bestand []LusdBestandsSchueler
	for rows.Next() {
		var s LusdBestandsSchueler
		var lusdID *string
		if err := rows.Scan(&s.ID, &s.Klasse, &s.Vorname, &s.Nachname, &lusdID, &s.Geburtsdatum, &s.IstAbgaenger,
			&s.LusdBestaetigt, &s.EintrittAm, &s.Strasse, &s.PLZ, &s.Anonymisiert); err != nil {
			return nil, err
		}
		if HatEchteLusdID(lusdID) {
			s.LusdID = *lusdID
		}
		s.Schluessel = LusdSchluessel(s.Vorname, s.Nachname, s.Geburtsdatum)
		s.Namensschluessel = LusdNamensSchluessel(s.Vorname, s.Nachname)
		bestand = append(bestand, s)
	}
	return bestand, rows.Err()
}
