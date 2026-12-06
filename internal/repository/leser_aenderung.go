package repository

import (
	"context"
	"fmt"
	"strings"
	"time"

	"bibliothek/internal/db"

	"github.com/jackc/pgx/v5"
)

// LeserAenderung nennt, was an einer Leserzeile geändert wird. Ein Feld ohne Wert (nil) ist
// nicht genannt und bleibt, wie es ist. Welche Spalte ein Feld setzt, steht in zuweisungen;
// die Tür reicht nur Werte.
type LeserAenderung struct {
	Vorname  *string
	Nachname *string
	// Ausweisnummer, Anschrift, Elternkontakt, Telefon und Bemerkung lassen sich leeren: Ein leerer
	// Wert wird NULL.
	Ausweisnummer *string
	Klasse        *string
	AbgaengerJahr *int
	// Ein Geburtsdatum ohne Wert (time.Time{}) wird NULL. Die Tür nennt es nur beim Kollegium:
	// Beim Schüler ist es der Schlüssel des LUSD-Abgleichs.
	Geburtsdatum *time.Time
	Strasse      *string
	Hausnummer   *string
	Plz          *string
	Ort          *string
	ElternEmail  *string
	Telefon      *string
	Bemerkung    *string
	// LUSDID und Art haben eigene Regeln (nur nachtragbar, kein Wechsel über die Grenze zum
	// Schüler). Die Tür prüft sie, bevor sie eines der beiden Felder nennt.
	LUSDID *string
	Art    *string
}

// spaltenWerte sammelt die Zuweisungen einer Anweisung, deren SET-Liste von den genannten
// Feldern abhängt.
type spaltenWerte struct {
	spalten []string
	werte   []any
}

func (z *spaltenWerte) setze(spalte string, wert any) {
	z.spalten = append(z.spalten, spalte)
	z.werte = append(z.werte, wert)
}

func (z *spaltenWerte) text(spalte string, wert *string) {
	if wert != nil {
		z.setze(spalte, *wert)
	}
}

// leerbar schreibt einen leeren Wert als NULL, wie der DSGVO-Lauf und die LUSD-Ausleitung:
// Sonst stünde für „gelöscht" je nach Weg NULL oder ein leerer Text in der Spalte, und bei
// der Ausweisnummer stieße der zweite leere Text an die Eindeutigkeit.
func (z *spaltenWerte) leerbar(spalte string, wert *string) {
	if wert == nil {
		return
	}
	if strings.TrimSpace(*wert) == "" {
		z.setze(spalte, nil)
		return
	}
	z.setze(spalte, *wert)
}

// zuweisungen nennt je genanntem Feld die Spalte und ihren Wert, in der Reihenfolge der
// Anweisung.
func (a LeserAenderung) zuweisungen() spaltenWerte {
	var z spaltenWerte
	z.text("vorname", a.Vorname)
	z.text("nachname", a.Nachname)
	z.leerbar("barcode_id", a.Ausweisnummer)
	z.text("klasse", a.Klasse)
	if a.AbgaengerJahr != nil {
		z.setze("abgaenger_jahr", *a.AbgaengerJahr)
	}
	if a.Geburtsdatum != nil && a.Geburtsdatum.IsZero() {
		z.setze("geburtsdatum", nil)
	} else if a.Geburtsdatum != nil {
		z.setze("geburtsdatum", a.Geburtsdatum)
	}
	z.leerbar("strasse", a.Strasse)
	z.leerbar("hausnummer", a.Hausnummer)
	z.leerbar("plz", a.Plz)
	z.leerbar("ort", a.Ort)
	z.leerbar("eltern_email", a.ElternEmail)
	z.leerbar("telefon", a.Telefon)
	z.leerbar("bemerkung", a.Bemerkung)
	z.text("lusd_id", a.LUSDID)
	z.text("art", a.Art)
	return z
}

// Spalten nennt die Spalten, die die Änderung setzt.
func (a LeserAenderung) Spalten() []string {
	return a.zuweisungen().spalten
}

// IstLeer sagt, ob die Änderung kein Feld nennt.
func (a LeserAenderung) IstLeer() bool {
	return len(a.Spalten()) == 0
}

// anweisung setzt das UPDATE aus den genannten Feldern zusammen; die Kennung ist der letzte
// Parameter. Die Spaltennamen stammen aus zuweisungen, nie aus der Anfrage.
func (a LeserAenderung) anweisung(id string) (string, []any) {
	z := a.zuweisungen()
	query := "UPDATE leser SET aktualisiert_am = CURRENT_TIMESTAMP"
	args := make([]any, 0, len(z.werte)+1)
	for i, spalte := range z.spalten {
		query += fmt.Sprintf(", %s = $%d", spalte, i+1)
		args = append(args, z.werte[i])
	}
	// Eine Zeile im Papierkorb oder eine anonymisierte trägt keine Person, die sich ändern ließe;
	// eine an einem anderen Platz noch offene Akte schriebe sonst Daten oder ein Konto hinein.
	query += fmt.Sprintf(" WHERE id = $%d AND deleted_at IS NULL AND anonymized_at IS NULL", len(z.spalten)+1)
	args = append(args, id)
	return query, args
}

// AendereLeser schreibt die genannten Felder an die Leserzeile und sagt, ob es die Zeile
// gibt. Geschrieben wird die Tabelle leser, nicht die Sicht schueler: In der Sicht steht ein
// Kollege nicht, die Änderung träfe ihn nie. Nennt die Änderung kein Feld, setzt die
// Anweisung nur den Zeitpunkt der Änderung.
//
// Ein geänderter Name geht in derselben Transaktion an das Konto der Person, wie umgekehrt
// KontoAbfragen.Aendere den Namen vom Konto an die Leserzeile gibt. Sonst hieße eine Kollegin
// nach der Heirat an der Theke anders als in der Benutzerverwaltung, im Protokoll und in der
// Auskunft.
func AendereLeser(ctx context.Context, q Datenbank, id string, a LeserAenderung) (bool, error) {
	tx, err := q.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer db.Verwerfe(ctx, tx)

	query, args := a.anweisung(id)
	tag, err := tx.Exec(ctx, query, args...)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	if a.Vorname != nil || a.Nachname != nil {
		if err := schreibeNamenAnsKonto(ctx, tx, id); err != nil {
			return false, err
		}
	}
	return true, tx.Commit(ctx)
}

// schreibeNamenAnsKonto gibt dem Konto des Lesers, wenn er eines hat, seinen Namen.
func schreibeNamenAnsKonto(ctx context.Context, tx pgx.Tx, leserID string) error {
	_, err := tx.Exec(ctx, `
		UPDATE benutzer b SET vorname = COALESCE(l.vorname, ''), nachname = l.nachname
		FROM leser l
		WHERE l.id = $1 AND b.leser_id = l.id`, leserID)
	return err
}
