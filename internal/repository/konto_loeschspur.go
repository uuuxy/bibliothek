package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// kontoLoeschung beschreibt ein Zugangskonto unmittelbar vor seiner Löschung und die Tür,
// über die es fällt.
type kontoLoeschung struct {
	kontoID, vorname, nachname, email, rolle string
	ldapKennung                              string
	leserID                                  *string
	bearbeiterID                             string // "" = der Lauf selbst (Akteur SYSTEM)
	kontext                                  *string
	// Nur Benutzer & Rechte: ob die unberührte Leserzeile mitging, und sonst warum nicht
	// (loescheUnberuehrteLeserzeile).
	ueberBenutzerverwaltung bool
	leserzeileGeloescht     bool
	leserzeileBleibtWegen   string
}

// protokolliereKontoLoeschung schreibt den Löscheintrag eines Zugangskontos in die
// Datensatz-Historie. Ein Konto fällt über zwei Türen: Benutzer & Rechte (LoescheKonto) und das
// Löschen der Leserzeile eines Kollegen (LegeLeserInPapierkorb); beide schreiben den Eintrag
// mit dem Konto und dem Leser. Nach dem Löschen führt kein Fremdschlüssel mehr vom Leser zum
// Konto (benutzer.leser_id und alle Verweise auf benutzer stehen auf SET NULL); dieser Eintrag
// ist der Weg dorthin.
//
// Die Leserkennung steht unter schueler_id wie in jedem anderen Protokolleintrag über einen
// Leser: Darüber findet die Auskunft das frühere Konto (LadeDSGVOFruehereZugangskonten), und
// darüber nimmt die Tilgung beim endgültigen Löschen des Lesers Name und Adresse heraus
// (protokollSchluesselMitPersonenbezug). Jeder Schlüssel steht wörtlich hier, damit das Gate in
// protokoll_personenbezug_test.go ihn sieht.
func protokolliereKontoLoeschung(ctx context.Context, tx pgx.Tx, l kontoLoeschung) error {
	details := map[string]any{
		"vorname":  l.vorname,
		"nachname": l.nachname,
		"email":    l.email,
		"rolle":    l.rolle,
	}
	if l.leserID != nil && *l.leserID != "" {
		details["schueler_id"] = *l.leserID
	}
	if l.ueberBenutzerverwaltung {
		details["leserzeile_geloescht"] = l.leserzeileGeloescht
		details["leserzeile_bleibt_wegen"] = l.leserzeileBleibtWegen
	}

	akteur := "SYSTEM"
	var bearbeiter *string
	if l.bearbeiterID != "" {
		akteur = "USER"
		bearbeiter = &l.bearbeiterID
	}
	if err := schreibeProtokollEintrag(ctx, tx, protokollEintrag{
		Tabelle: "benutzer", Aktion: "DELETE", DatensatzID: l.kontoID,
		BearbeiterID: bearbeiter, Akteur: akteur, Kontext: l.kontext,
		Details: details,
	}); err != nil {
		return fmt.Errorf("löschung des kontos protokollieren: %w", err)
	}
	return nil
}

// loescheKontenDerLeserzeile löscht die Zugangskonten, die auf eine Leserzeile zeigen, und
// schreibt je Konto den Löscheintrag: die Tür „Leserzeile eines Kollegen in den Papierkorb"
// (LegeLeserInPapierkorb). pruefeKonto sieht die gesperrten Konten, bevor eines fällt: Eine
// Prüfung vor der Transaktion sähe ein Konto nicht, das ein Zusammenführen gerade an die Zeile
// hängt.
func loescheKontenDerLeserzeile(ctx context.Context, tx pgx.Tx, leserID, bearbeiterID string, pruefeKonto func(KontoDerLeserzeile) error) (int64, error) {
	konten, err := ladeKontenDerLeserzeile(ctx, tx, leserID)
	if err != nil {
		return 0, err
	}
	if err := pruefeKonten(konten, pruefeKonto); err != nil {
		return 0, err
	}

	kontext := "Konto gelöscht, die Leserzeile liegt im Papierkorb"
	var geloescht int64
	for _, k := range konten {
		weg, err := entferneKonto(ctx, tx, k.kontoID, k.email)
		if err != nil {
			return geloescht, fmt.Errorf("deleting account of reader: %w", err)
		}
		// Nicht weg: Das Konto war zwischen Lesen und Löschen schon weg (FOR UPDATE hält das
		// in derselben Transaktion eigentlich fern). Dann gibt es auch nichts zu protokollieren.
		if !weg {
			continue
		}
		geloescht++
		leser := leserID
		k.leserID, k.bearbeiterID, k.kontext = &leser, bearbeiterID, &kontext
		if err := protokolliereKontoLoeschung(ctx, tx, k); err != nil {
			return geloescht, err
		}
	}
	return geloescht, nil
}

// entferneKonto löscht die Zeile eines Kontos, für beide Türen, über die ein Konto fällt, und mit
// ihr die Klassen, deren Leitung seine Adresse ist (dieselbe Bedingung wie LadeKontoAuskunft):
// Sonst ginge die Mahnliste der Klasse weiter an die Adresse einer gelöschten Person. false heißt,
// das Konto gab es nicht.
func entferneKonto(ctx context.Context, tx pgx.Tx, kontoID, email string) (bool, error) {
	tag, err := tx.Exec(ctx, `DELETE FROM benutzer WHERE id = $1`, kontoID)
	if err != nil || tag.RowsAffected() == 0 {
		return false, err
	}
	if email == "" {
		return true, nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM klassen_lehrer_mapping WHERE lower(lehrer_email) = lower($1)`, email); err != nil {
		return false, fmt.Errorf("klassenleitungen des kontos löschen: %w", err)
	}
	return true, nil
}

// ladeKontenDerLeserzeile liest und sperrt die Konten, die auf eine Leserzeile zeigen.
func ladeKontenDerLeserzeile(ctx context.Context, tx pgx.Tx, leserID string) ([]kontoLoeschung, error) {
	rows, err := tx.Query(ctx, `
		SELECT id::text, coalesce(vorname, ''), coalesce(nachname, ''), coalesce(email, ''), coalesce(rolle::text, ''),
		       coalesce(ldap_kennung, '')
		FROM benutzer WHERE leser_id = $1 FOR UPDATE`, leserID)
	if err != nil {
		return nil, fmt.Errorf("konten der leserzeile lesen: %w", err)
	}
	defer rows.Close()
	var konten []kontoLoeschung
	for rows.Next() {
		var k kontoLoeschung
		if err := rows.Scan(&k.kontoID, &k.vorname, &k.nachname, &k.email, &k.rolle, &k.ldapKennung); err != nil {
			return nil, fmt.Errorf("konto der leserzeile lesen: %w", err)
		}
		konten = append(konten, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("konten der leserzeile lesen: %w", err)
	}
	return konten, nil
}

// pruefeKontenDerLeserzeilen sperrt die Konten der Leserzeilen und hält pruefeKonto an jedes.
func pruefeKontenDerLeserzeilen(ctx context.Context, tx pgx.Tx, pruefeKonto func(KontoDerLeserzeile) error, leserIDs ...string) error {
	for _, id := range leserIDs {
		konten, err := ladeKontenDerLeserzeile(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := pruefeKonten(konten, pruefeKonto); err != nil {
			return err
		}
	}
	return nil
}

// pruefeKonten legt jedes Konto pruefeKonto vor; der erste Einwand gilt. Ohne Prüfung ist jedes
// erlaubt.
func pruefeKonten(konten []kontoLoeschung, pruefeKonto func(KontoDerLeserzeile) error) error {
	if pruefeKonto == nil {
		return nil
	}
	for _, k := range konten {
		if err := pruefeKonto(KontoDerLeserzeile{Rolle: k.rolle, Email: k.email, LDAPKennung: k.ldapKennung}); err != nil {
			return err
		}
	}
	return nil
}
