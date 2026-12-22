package repository

import (
	"context"
	"fmt"
	"strings"
)

// LeserListenZeile ist ein Leser in der Liste der Leserdatei, mit den Zahlen seiner Ausleihen.
type LeserListenZeile struct {
	ID            string `json:"id"`
	BarcodeID     string `json:"barcode_id"`
	Vorname       string `json:"vorname"`
	Nachname      string `json:"nachname"`
	Klasse        string `json:"klasse"`
	AbgaengerJahr int    `json:"abgaenger_jahr"`
	IstGesperrt   bool   `json:"ist_gesperrt"`
	// Art ist Schüler, Lehrkraft oder LiV. Die Leserdatei führt sie als eigene Spalte —
	// ein Kollege hat keine Klasse, und ohne die Art stünde er in der Liste wie ein
	// Schüler mit fehlender Angabe.
	Art                string `json:"art"`
	IstVonHandGesperrt bool   `json:"is_manually_blocked"`
	HatFoto            bool   `json:"-"`
	FotoURL            string `json:"foto_url"`
	AnzahlAusgeliehen  int    `json:"ausgeliehen_count"`
	AnzahlUeberfaellig int    `json:"ueberfaellig_count"`
	// ForderungOffen heißt: Es gibt eine unbezahlte Forderung. Sie hält einen Schüler an der Theke
	// an; ohne sie stünde er in der Leserdatei als „Alles ok“.
	ForderungOffen bool `json:"forderung_offen"`
	// AnzahlGeraete zählt die Geräte unter den Ausleihen: Ein Gerät ist kein Buch, und die
	// Rückfrage beim Löschen eines Ehemaligen nennt beide getrennt.
	AnzahlGeraete int `json:"geraete_count"`
	// AusweisGueltigBis ist das Jahr, bis zu dem der Schülerausweis gilt — aus dem
	// Bildungsgang der Klasse gerechnet, nicht aus AbgaengerJahr (siehe
	// internal/ausweis). nil heißt: aus dieser Klassenbezeichnung nicht ableitbar,
	// dann fragt der Druckdialog nach.
	AusweisGueltigBis *int `json:"ausweis_gueltig_bis,omitempty"`
}

// LadeKlassen liest die Klassen der aktiven Schüler, nach Namen geordnet. Ehemalige zählen nicht:
// Die Versetzung gibt ihnen die Klasse „ABG“, und die stünde sonst in jeder Klassenauswahl.
func (a *LeserAbfragen) LadeKlassen(ctx context.Context) ([]string, error) {
	rows, err := a.db.Query(ctx, "SELECT klasse FROM schueler WHERE klasse != '' AND deleted_at IS NULL AND ist_abgaenger = false GROUP BY klasse ORDER BY klasse COLLATE deutsch")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var klassen []string
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, zeileUnlesbar(err)
		}
		klassen = append(klassen, k)
	}
	return klassen, rows.Err()
}

// leserListeMax ist die Obergrenze der ungefilterten Schülerdatei. Sie
// existiert, damit eine Schule mit 20.000 Schülern nicht bei jedem Seitenaufruf die
// komplette Kartei über die Leitung schickt. Wer jemanden dahinter sucht, findet ihn
// über suche — die Suche läuft auf dem Server und kennt keine Grenze bei 500.
const leserListeMax = 500

// LeserListeGrenze ist die Obergrenze der Leserliste zu diesem Suchtext, 0 ohne Grenze: Nur die
// reine Liste wird gekappt, eine Suche muss jede Zeile erreichen. Ein Klassen- oder
// Jahrgangsfilter hebt sie nicht auf. Die Tür nennt sie der Oberfläche (tuer.AntworteListe),
// die Abfrage kappt mit ihr; beide lesen dieselbe Regel.
func LeserListeGrenze(suche string) int {
	if len(suchTokens(suche)) > 0 {
		return 0
	}
	return leserListeMax
}

// LadeSchuelerListe liefert die aktiven Schüler samt Ausleihzahlen, auf Wunsch auf Klassen
// eingegrenzt oder auf einen Suchtext (Name oder Ausweisnummer).
//
// Gesucht wird über dieselben SQL-Bausteine wie in der Omnibox an der Theke (leserSuchCTE,
// leserSuchBedingung und leserSuchRang in leser_suche.go): Tokens in beliebiger Reihenfolge,
// ohne Akzente, deutsche Ersatzschreibung in beide Richtungen. Die Suche läuft am Server über
// alle Zeilen: Ein Filter im Browser über die ersten 500 fände nicht, wer alphabetisch dahinter
// liegt.
//
// klassen grenzt auf eine oder mehrere Klassen ein (leer heißt alle). Mehrere, weil ein
// Jahrgang genau das ist: die Klassen, die zu ihm gehören. Die Zuordnung steht an einer Stelle
// in der API; sie braucht das Klassenschema der Schule („ET" ist Jahrgang 11), und das kann SQL
// nicht.
func (a *LeserAbfragen) LadeSchuelerListe(ctx context.Context, klassen []string, suche string, sortierung LeserSortierung) ([]LeserListenZeile, error) {
	return a.ladeListe(ctx, klassen, suche, listeAktiveSchueler, sortierung)
}

// LadeEhemaligenListe liefert alle, die die Schule verlassen haben (ist_abgaenger = true, nicht
// gelöscht, noch nicht anonymisiert), für den Reiter „Ehemalige" der Schülerdatei: Schüler aus dem
// LUSD-Import oder der Versetzung und Kollegen, die jemand von Hand markiert hat (SetzeEhemalig).
// Die Abgängerliste meint die Abschlussklassen, die noch an der Schule sind; die Weggegangenen
// haben deshalb ihre eigene Liste, mit denselben Zeilen und derselben Suche wie die Aktiven
// (ladeListe). Jüngster Abgang zuerst, dann Name.
func (a *LeserAbfragen) LadeEhemaligenListe(ctx context.Context, suche string, sortierung LeserSortierung) ([]LeserListenZeile, error) {
	return a.ladeListe(ctx, nil, suche, listeEhemalige, sortierung)
}

// LadeLeserListe liefert alle Leser, Schüler und Kollegium, für die Leserdatei: dieselben
// Zeilen und dieselbe Suche wie die Schülerliste, nur über die Tabelle `leser` statt über die
// Sicht `schueler`. Ohne sie stünde ein Kollege in keiner Liste; man sähe an der Theke, dass er
// ein Buch bekommen hat, aber nirgends, welche er hat.
func (a *LeserAbfragen) LadeLeserListe(ctx context.Context, klassen []string, suche string, sortierung LeserSortierung) ([]LeserListenZeile, error) {
	return a.ladeListe(ctx, klassen, suche, listeAlleLeser, sortierung)
}

// listenArt sagt, welche Zeilen eine Liste zeigt. Die drei Fälle sind die drei Reiter
// bzw. Ansichten und schließen einander aus; als zwei bool-Schalter nebeneinander wäre
// die vierte, sinnlose Kombination („ehemalige und alle Leser") jederzeit tippbar.
type listenArt int

const (
	// listeAktiveSchueler: die Schülerdatei, wie sie war — die Sicht `schueler`.
	listeAktiveSchueler listenArt = iota
	// listeEhemalige: der Reiter „Ehemalige", Schüler und Kollegium.
	listeEhemalige
	// listeAlleLeser: die Leserdatei über die Tabelle `leser`.
	listeAlleLeser
)

func (a *LeserAbfragen) ladeListe(ctx context.Context, klassen []string, suche string, art listenArt, sortierung LeserSortierung) ([]LeserListenZeile, error) {
	// Die Bedingungen werden zusammengesetzt, weil jede für sich optional ist. Die Nummern der
	// Platzhalter stehen fest ($1/$2 Suche, $3 Klasse), und die Argumente dazu werden nur
	// angehängt, wenn ihre Bedingung im SQL steht: Postgres lehnt überzählige Parameter ab.
	//
	// Weggegangene (ist_abgaenger) gehören nicht in „Aktive Schüler": Sie stünden als
	// „Gesperrt" ohne erkennbaren Grund zwischen den Aktiven, nach einem Schuljahreswechsel ein
	// ganzer Jahrgang. Sie haben den Reiter „Ehemalige", der über dieselbe Abfrage mit
	// umgekehrtem Vorzeichen läuft. Eine anonymisierte Zeile ist keine Person mehr und hat
	// nichts Offenes (PraedikatAnonymisierung); sie bleibt nur bis zur endgültigen Löschung
	// stehen und gehört in keine Liste.
	statusBedingung := "COALESCE(s.ist_abgaenger, false) = false"
	if art == listeEhemalige {
		statusBedingung = "s.ist_abgaenger = true AND s.anonymized_at IS NULL"
	}
	// Nur die Liste der aktiven Schüler liest die Sicht; in den beiden anderen steht auch das
	// Kollegium. Das ist der einzige Unterschied im Rumpf — alles andere (Suche, Ausleihzahlen,
	// Foto) gilt für einen Kollegen genauso.
	quelle := "leser"
	if art == listeAktiveSchueler {
		quelle = "schueler"
	}
	bedingungen := []string{"s.deleted_at IS NULL", statusBedingung}
	args := []any{}
	praefix := ""
	limit := ""

	if tokens := suchTokens(suche); len(tokens) > 0 {
		praefix = leserSuchCTE
		// mitKlasse: Die Schülerdatei durchsuchte schon immer auch die Klasse ("10a"
		// listet die Klasse). Das darf die Serversuche nicht stillschweigend verlieren.
		bedingungen = append(bedingungen, leserSuchBedingung(true))
		args = append(args, tokens, tokens[0])
	}
	if grenze := LeserListeGrenze(suche); grenze > 0 {
		limit = fmt.Sprintf(" LIMIT %d", grenze)
	}

	// = ANY statt =, weil der Filter auch einen ganzen Jahrgang meinen kann. Eine Klasse ist
	// der Sonderfall mit einem Element; die leere Liste filtert nicht. Ein Jahrgang ohne
	// Klassen zeigte damit alle Leser statt keinem, deshalb fängt die API ihn ab: Ein Jahrgang,
	// den es nicht gibt, kommt gar nicht erst hierher.
	if len(klassen) > 0 {
		args = append(args, klassen)
		bedingungen = append(bedingungen, fmt.Sprintf("s.klasse = ANY($%d)", len(args)))
	}

	// Die Reihenfolge — Vorgabe, Suchrang oder die vom Benutzer gewählte Spalte. Die
	// Regeln stehen in leser_sortierung.go, samt der Begründung, warum das Kollegium
	// nur ohne gewählte Spalte oben steht.
	suchRang := ""
	if praefix != "" {
		suchRang = leserSuchRang
	}
	sqlReihenfolge := sortierung.sqlSortierung(art, suchRang)

	// coalesce auf Ausweis, Klasse und Abgängerjahr: Die drei sind nullbar (ein Kollege hat
	// keine Klasse und oft keinen gedruckten Ausweis). Ohne das zerbricht der Scan an der
	// ersten Lehrkraft; wo eben noch eine Liste stand, stünde ein 500.
	rows, err := a.db.Query(ctx, praefix+`
		SELECT s.id, COALESCE(s.barcode_id, ''), s.vorname, s.nachname, COALESCE(s.klasse, ''),
			COALESCE(s.abgaenger_jahr, 0), s.ist_gesperrt, s.art,
			COALESCE(s.is_manually_blocked, false) as is_manually_blocked,
			COALESCE(l.ausgeliehen_anzahl, 0) as ausgeliehen_anzahl,
			COALESCE(l.geraete_anzahl, 0) as geraete_anzahl,
			COALESCE(l.ueberfaellig_anzahl, 0) as ueberfaellig_anzahl,
			`+sqlForderungOffen+` as forderung_offen,
			EXISTS(SELECT 1 FROM schueler_fotos sf WHERE sf.schueler_id = s.id) as has_foto
		FROM `+quelle+` s
		LEFT JOIN LATERAL (
			SELECT
				COUNT(*) as ausgeliehen_anzahl,
				COUNT(*) FILTER (WHERE a.geraet_id IS NOT NULL) as geraete_anzahl,
				-- Dauerleihen werden nicht überfällig. Das ist keine neue Regel, sondern
				-- dieselbe, nach der die Sperr-Automatik seit jeher zählt
				-- (ZaehleUeberfaelligeAusleihen: ist_handapparat = false). Hier fehlte sie:
				-- Ein Kollege stand nach einem Jahr mit roter Zahl in der Leserdatei,
				-- während die Theke ihn anstandslos bediente — zwei Wahrheiten über
				-- dieselbe Ausleihe. Entschieden: „kollegen haben keine
				-- frist bzw werden einfach nie gesperrt!"
				COUNT(*) FILTER (WHERE a.rueckgabe_frist < CURRENT_TIMESTAMP
				                   AND a.ist_handapparat = false) as ueberfaellig_anzahl
			FROM ausleihen a
			WHERE a.schueler_id = s.id AND a.rueckgabe_am IS NULL
		) l ON true
		WHERE `+strings.Join(bedingungen, " AND ")+`
		ORDER BY `+sqlReihenfolge+limit, args...)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []LeserListenZeile
	for rows.Next() {
		var s LeserListenZeile
		if err := rows.Scan(&s.ID, &s.BarcodeID, &s.Vorname, &s.Nachname, &s.Klasse, &s.AbgaengerJahr, &s.IstGesperrt, &s.Art, &s.IstVonHandGesperrt, &s.AnzahlAusgeliehen, &s.AnzahlGeraete, &s.AnzahlUeberfaellig, &s.ForderungOffen, &s.HatFoto); err != nil {
			return nil, err
		}
		if s.BarcodeID != "" && s.HatFoto {
			s.FotoURL = fmt.Sprintf("/api/schueler/%s/photo", s.BarcodeID)
		}
		// Wie in leseLeserMitZusatz: Die Ausweisgültigkeit wird beim Lesen gerechnet,
		// nicht gespeichert. Der Klassensatz-Druck im Ausweis-Designer liest über diese
		// Liste — ohne die Zeile trüge dort jede Karte "Gültig bis: –".
		s.AusweisGueltigBis = ausweisGueltigBis(s.Klasse)
		stats = append(stats, s)
	}
	return stats, rows.Err()
}
