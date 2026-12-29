package repository

import (
	"context"
	"fmt"
)

// Bestandsangabe ist, was eine Maske zum Bestand eines vorhandenen Titels sagt: die Zahl,
// die gelten soll, und die Zahl, die sie beim Öffnen geladen hat. Gesehen ist nil bei einem
// Aufrufer, der die zweite Zahl nicht kennt (eine vor dem Update geladene Seite).
type Bestandsangabe struct {
	Soll    int
	Gesehen *int
	// BearbeiterID nennt, wer speichert. Ein kleinerer Bestand verlangt sie: Die überzähligen
	// Exemplare stehen mit der Person im Protokoll.
	BearbeiterID string
}

// IstSenkung sagt, ob die Angabe den Bestand senkt und damit Exemplare aussondert, die aus dem
// Abholfach zuletzt (gleicheExemplareAn). Ohne gesehene Zahl ändert sie ihn nie (setzeBestand).
func (b *Bestandsangabe) IstSenkung() bool {
	return b != nil && b.Gesehen != nil && b.Soll < *b.Gesehen
}

// BestandVeraltet lehnt eine Bestandsänderung ab, deren Maske einen anderen Stand gesehen
// hat, als jetzt gilt: Zwischen Öffnen und Speichern hat jemand Exemplare angelegt,
// ausgesondert oder eingebucht. Die Tür antwortet mit 409 und nennt den Stand.
type BestandVeraltet struct {
	Gesehen *int
	Aktuell int
}

func (e *BestandVeraltet) Error() string {
	if e.Gesehen == nil {
		return fmt.Sprintf("bestand ohne gesehenen stand geändert, aktuell %d", e.Aktuell)
	}
	return fmt.Sprintf("bestand veraltet: gesehen %d, aktuell %d", *e.Gesehen, e.Aktuell)
}

// BestandVerliehen lehnt eine Bestandsänderung ab, die verliehene Exemplare aussondern müsste:
// Ihre Ausleihe bliebe offen und mahnte weiter. Die Tür antwortet mit 409.
type BestandVerliehen struct {
	Verliehen int
	Moeglich  int
}

func (e *BestandVerliehen) Error() string {
	return fmt.Sprintf("bestand: %d exemplare verliehen, höchstens %d aussonderbar", e.Verliehen, e.Moeglich)
}

// Meldung ist der Satz für die Maske.
func (e *BestandVerliehen) Meldung() string {
	verliehen := fmt.Sprintf("%d Exemplare sind verliehen", e.Verliehen)
	if e.Verliehen == 1 {
		verliehen = "1 Exemplar ist verliehen"
	}
	if e.Moeglich == 0 {
		return "Nichts gespeichert: " + verliehen + ", der Bestand kann nicht sinken. Verliehene Exemplare erst zurücknehmen."
	}
	return fmt.Sprintf("Nichts gespeichert: %s, der Bestand sinkt höchstens um %d. Verliehene Exemplare erst zurücknehmen.",
		verliehen, e.Moeglich)
}

// Meldung ist der Satz für die Maske. Ohne gesehene Zahl kommt die Anfrage von einer Seite,
// die vor dem Update geladen wurde: Sie kann die Zahl nicht mitschicken, bis sie neu lädt.
func (e *BestandVeraltet) Meldung() string {
	if e.Gesehen == nil {
		return fmt.Sprintf("Der Bestand steht inzwischen bei %d und lässt sich mit dieser Fassung der Seite nicht ändern. "+
			"Nichts gespeichert: bitte die Seite neu laden und den Titel neu öffnen.", e.Aktuell)
	}
	return fmt.Sprintf("Der Bestand wurde inzwischen an anderer Stelle geändert: jetzt %d statt %d. "+
		"Nichts gespeichert: bitte die gewünschte Zahl neu eintragen.", e.Aktuell, *e.Gesehen)
}

// setzeBestand gleicht die Exemplare nur an, wenn die Maske den Stand gesehen hat, der jetzt
// gilt. Ohne den Vergleich setzte eine länger offene Maske den Bestand auf ihre alte Zahl
// zurück und sonderte aus, was ein anderer Platz inzwischen angelegt hatte.
//
// Ein Aufrufer ohne gesehene Zahl darf den Stand bestätigen (Soll gleich Stand, nichts
// geschieht), aber nicht ändern.
func (a *TitelAbfragen) setzeBestand(ctx context.Context, q Datenbank, titelID string, angabe Bestandsangabe) error {
	aktuell, err := zaehleBestand(ctx, q, titelID)
	if err != nil {
		return fmt.Errorf("exemplare konnten nicht synchronisiert werden: %w", err)
	}
	if angabe.Gesehen == nil && angabe.Soll == aktuell {
		return nil
	}
	if angabe.Gesehen == nil || *angabe.Gesehen != aktuell {
		return &BestandVeraltet{Gesehen: angabe.Gesehen, Aktuell: aktuell}
	}
	if err := a.gleicheExemplareAn(ctx, q, titelID, aktuell, angabe.Soll, angabe.BearbeiterID); err != nil {
		return fmt.Errorf("exemplare konnten nicht synchronisiert werden: %w", err)
	}
	return nil
}

// zaehleBestand zählt die Exemplare im Bestand (SQLExemplarImBestand), die Zahl,
// die die Maske zeigt. Bestellte Exemplare gehören dem Wareneingang und zählen nicht mit.
func zaehleBestand(ctx context.Context, q Datenbank, titelID string) (int, error) {
	var bestand int
	err := q.QueryRow(ctx, `SELECT COUNT(*) FROM buecher_exemplare e WHERE e.titel_id = $1 AND `+SQLExemplarImBestand, titelID).Scan(&bestand)
	if err != nil {
		return 0, fmt.Errorf("fehler beim ermitteln des aktuellen bestands: %w", err)
	}
	return bestand, nil
}

// legeBestandAn legt beim Anlegen eines Titels die Exemplare seines Bestands an, in der
// Transaktion des Anlegens, und gibt ihnen Standort und Hinweis der Maske.
func (a *TitelAbfragen) legeBestandAn(ctx context.Context, q Datenbank, titelID string, eintrag KatalogTitel) error {
	if eintrag.Bestand > 0 {
		if err := a.gleicheBestandAb(ctx, q, titelID, eintrag.Bestand, ""); err != nil {
			return fmt.Errorf("exemplare konnten nicht angelegt werden: %w", err)
		}
	}
	if err := standortText.setzeBeimAnlegen(ctx, q, titelID, zeigerText(eintrag.Standort)); err != nil {
		return err
	}
	return hinweisText.setzeBeimAnlegen(ctx, q, titelID, zeigerText(eintrag.Hinweis))
}

// gleicheBestandAb gleicht die Zeilen in buecher_exemplare an den erwarteten Bestand an.
//
// q ist Datenbank, weil die Vergabe der Nummern (barcode_seq beim Abgleich des
// Bestands) Query braucht; pgx.Tx und der Pool erfüllen es. bearbeiterID darf
// leer sein, solange der Bestand nicht sinkt: Das Anlegen eines Titels sondert nichts aus.
func (a *TitelAbfragen) gleicheBestandAb(ctx context.Context, q Datenbank, titelID string, erwarteterBestand int, bearbeiterID string) error {
	aktuellerBestand, err := zaehleBestand(ctx, q, titelID)
	if err != nil {
		return err
	}
	return a.gleicheExemplareAn(ctx, q, titelID, aktuellerBestand, erwarteterBestand, bearbeiterID)
}

// gleicheExemplareAn legt fehlende Exemplare an oder sondert überzählige aus, bis der Bestand
// erwarteterBestand erreicht. Ausgesondert wird nur aus dem Bestand und nur, was nicht verliehen
// ist: Bestellte und verliehene Exemplare lassen sich über die Zahl nicht aussondern. Das zuletzt
// Angelegte geht zuerst, ein Exemplar im Abholfach zuletzt. Ein neues Exemplar erbt Standort und Hinweis
// der vorhandenen (sqlGeerbteTexte). Jedes ausgesonderte Exemplar steht mit bearbeiterID im
// Protokoll (protokolliereAussonderung); ohne sie sondert der Abgleich nichts aus.
func (a *TitelAbfragen) gleicheExemplareAn(ctx context.Context, q Datenbank, titelID string, aktuellerBestand, erwarteterBestand int, bearbeiterID string) error {
	if erwarteterBestand > aktuellerBestand {
		// Nummern aus barcode_seq, dieselbe Quelle wie Bestellwesen, Vergabe von Hand und Import aus
		// der bisherigen Bibliothekssoftware: eine Quelle für alle Wege.
		barcodes, err := zieheFreieExemplarBarcodes(ctx, q, erwarteterBestand-aktuellerBestand)
		if err != nil {
			return fmt.Errorf("fehler beim generieren von exemplaren im batch: %w", err)
		}
		_, err = q.Exec(ctx, `
				INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar, zustand_notiz, standort, hinweis)
				SELECT $1, unnest($2::text[]), true, 'Automatisch generiert', `+sqlGeerbteTexte("$1::uuid")+`
			`, titelID, barcodes)
		if err != nil {
			return fmt.Errorf("fehler beim generieren von exemplaren im batch: %w", err)
		}
		return nil
	}
	if erwarteterBestand == aktuellerBestand {
		return nil
	}
	if bearbeiterID == "" {
		return ErrAussonderungOhneBearbeiter
	}
	auszusondern := aktuellerBestand - erwarteterBestand
	if err := sperreExemplareDerTitel(ctx, q, []string{titelID}); err != nil {
		return err
	}

	// 1. Nicht ausgeliehene Exemplare aussondern
	//
	// ist_ausleihbar = false gehört dazu, wie in den anderen Aussonderungswegen
	// (internal/repository/exemplar_aussondern.go, schaden.go, exemplar_status.go): Ein ausgesondertes
	// Exemplar, das sich weiterhin „ausleihbar" nennt, verleiht der erste Leser, der nur
	// diese Spalte prüft.
	abfrage := `
			UPDATE buecher_exemplare
			SET ist_ausgesondert = true, ist_ausleihbar = false, aussonderung_grund = 'BESTANDSKORREKTUR', bestellstatus = NULL, letzte_bewegung_am = ` + sqlStempelJetzt + `,
			    zustand_notiz = COALESCE(zustand_notiz || ' | ', '') || 'Automatisch ausgesondert'
			WHERE id IN (
				SELECT e.id
				FROM buecher_exemplare e
				LEFT JOIN ausleihen a ON a.exemplar_id = e.id AND a.rueckgabe_am IS NULL
				WHERE e.titel_id = $1 AND ` + SQLExemplarImBestand + ` AND a.id IS NULL
				-- Ein Exemplar im Abholfach liegt für einen Leser bereit und kommt zuletzt. Sonst geht
				-- zuerst, was zuletzt angelegt wurde: Es ist das Versehen, das die Zahl berichtigt.
				ORDER BY (` + sqlExemplarNichtImAbholfach + `) DESC, e.erstellt_am DESC, e.barcode_id DESC
				LIMIT $2
			)
			RETURNING id::text
		`
	ausgesondert, err := sondereAus(ctx, q, abfrage, titelID, auszusondern)
	if err != nil {
		return fmt.Errorf("fehler beim aussondern von exemplaren: %w", err)
	}

	// Verliehene Exemplare sondert die Zahl nicht aus: Ihre Ausleihe bliebe offen. Die Ablehnung
	// rollt mit der Transaktion des Aufrufers auch Schritt 1 zurück.
	if len(ausgesondert) < auszusondern {
		return &BestandVerliehen{Verliehen: aktuellerBestand - len(ausgesondert), Moeglich: len(ausgesondert)}
	}
	return protokolliereAussonderung(ctx, q, ausgesondert, bearbeiterID, AussonderungsWegBestandskorrektur, nil)
}

// sondereAus führt eine der beiden Anweisungen von gleicheExemplareAn aus und nennt die
// Exemplare, die sie ausgesondert hat.
func sondereAus(ctx context.Context, q Datenbank, anweisung, titelID string, anzahl int) ([]string, error) {
	zeilen, err := q.Query(ctx, anweisung, titelID, anzahl)
	if err != nil {
		return nil, err
	}
	defer zeilen.Close()
	var ids []string
	for zeilen.Next() {
		var id string
		if err := zeilen.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, zeilen.Err()
}
