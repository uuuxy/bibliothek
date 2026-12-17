package repository

// Die Sortierung der Leserliste.
//
// Eine geschlossene Menge und kein Text aus der Anfrage: Der Wert landet in einem ORDER BY. Ein
// durchgereichter String wäre eine SQL-Injektion mit Anlauf, und eine Prüfung „enthält keine
// Anführungszeichen" wäre die Art Schutz, die man einmal vergisst.

// LeserSortierspalte ist die Spalte, nach der der Benutzer sortiert hat.
type LeserSortierspalte string

const (
	// SortiereKartei ist die Vorgabe: die gewohnte Reihenfolge der Kartei (Klasse,
	// Nachname, Vorname) bzw. bei den Ehemaligen der jüngste Abgang zuerst.
	SortiereKartei LeserSortierspalte = ""
	// SortiereName sortiert nach Nachname, dann Vorname.
	SortiereName LeserSortierspalte = "name"
	// SortiereKlasse sortiert nach Klasse, innerhalb der Klasse nach Namen.
	SortiereKlasse LeserSortierspalte = "klasse"
	// SortiereAusgeliehen sortiert nach der Zahl der geliehenen Bücher — die Spalte,
	// nach der jemand sucht, der wissen will, wer viel draußen hat.
	SortiereAusgeliehen LeserSortierspalte = "ausgeliehen"
	// SortiereStatus sortiert nach dem Status der Leserdatei: überfällig, gesperrt, alles ok.
	SortiereStatus LeserSortierspalte = "status"
	// SortiereAbgang sortiert die Ehemaligen nach dem Jahr ihres Abgangs.
	SortiereAbgang LeserSortierspalte = "abgang"
	// SortiereSperre sortiert nach der Spalte „Sperr-Status“ der Ehemaligen: gesperrt zuerst.
	SortiereSperre LeserSortierspalte = "sperre"
)

// LeserSortierspalten sind die erlaubten Werte, für die Prüfung an der API-Tür.
// Eine Liste und keine 15 if-Zweige: Sie steht auch in der Fehlermeldung.
var LeserSortierspalten = []LeserSortierspalte{
	SortiereName, SortiereKlasse, SortiereAusgeliehen, SortiereStatus, SortiereAbgang, SortiereSperre,
}

// LeserSortierung ist Spalte und Richtung zusammen — ein Wert, weil die Richtung
// ohne Spalte nichts bedeutet.
type LeserSortierung struct {
	Spalte     LeserSortierspalte
	Absteigend bool
}

// IstErlaubt meldet, ob die Spalte eine der bekannten ist. Die leere Spalte (Vorgabe)
// gehört dazu.
func (s LeserSortierung) IstErlaubt() bool {
	if s.Spalte == SortiereKartei {
		return true
	}
	for _, erlaubt := range LeserSortierspalten {
		if s.Spalte == erlaubt {
			return true
		}
	}
	return false
}

// sqlSortierung baut die Liste für ORDER BY.
//
// Die Gruppe steht in der Leserdatei immer vorn, auch wenn der Benutzer sortiert: Die
// ungefilterte Liste ist bei 500 Zeilen gekappt, und ohne diesen Schlüssel fiele ein Kollege
// bei 875 Schülern lautlos hinten heraus. Sortiert wird also innerhalb der Gruppen.
//
// Der zweite Schlüssel ist immer der Name: Ohne ihn stünden bei gleicher Klasse (oder gleicher
// Ausleihzahl) die Zeilen in der Reihenfolge, die Postgres gerade liefert, und die Liste sähe
// bei jedem Laden anders aus.
func (s LeserSortierung) sqlSortierung(art listenArt, suchRang string) string {
	gruppe := ""
	if art == listeAlleLeser {
		gruppe = "(s.art = 'schueler'), "
	}

	richtung := " ASC"
	if s.Absteigend {
		richtung = " DESC"
	}

	switch s.Spalte {
	case SortiereName:
		return gruppe + "s.nachname COLLATE deutsch" + richtung + ", s.vorname COLLATE deutsch" + richtung + ", s.id"
	case SortiereKlasse:
		return gruppe + "s.klasse COLLATE deutsch" + richtung + ", " + sqlNamenfolge
	case SortiereAusgeliehen:
		return gruppe + "ausgeliehen_anzahl" + richtung + ", " + sqlNamenfolge
	case SortiereStatus:
		return gruppe + sqlStatusRang + richtung + ", " + sqlNamenfolge
	case SortiereAbgang:
		return gruppe + "s.abgaenger_jahr" + richtung + ", " + sqlNamenfolge
	case SortiereSperre:
		return gruppe + sqlSperrRang + richtung + ", " + sqlNamenfolge
	}

	// Vorgabe. Bei einer Suche zuerst die besten Treffer, aber nur, solange der Benutzer nicht
	// selbst eine Spalte gewählt hat: Wer auf „Name" klickt, will nach Namen sortiert werden
	// und nicht nach Trefferqualität.
	//
	// Die Gruppe steht auch hier vorn, obwohl die Kappung bei einer Suche nicht greift:
	// „Kollegium oben" ist eine Regel, die der Benutzer sieht, und eine Regel, die je nach
	// Suchfeld gilt oder nicht, ist keine.
	if suchRang != "" {
		return gruppe + suchRang + ", " + sqlNamenfolge
	}
	if art == listeEhemalige {
		return "s.abgaenger_jahr DESC, " + sqlNamenfolge
	}
	return gruppe + "s.klasse COLLATE deutsch, " + sqlNamenfolge
}

// sqlNamenfolge ordnet Leser nach Nachname und Vorname in der deutschen Kollation (Migration 165):
// In der Vorgabe der Datenbank stünde „Öztürk“ hinter „Zimmermann“. Die Kennung am Ende gibt
// zwei Lesern gleichen Namens eine feste Reihenfolge.
const sqlNamenfolge = "s.nachname COLLATE deutsch, s.vorname COLLATE deutsch, s.id"

// sqlLeserGesperrt ist der Hinweis „Sperre aktiv“ (ausleiheGesperrt in
// frontend/src/lib/components/leser/sperrStatus.js): Ein Kollege gilt nie als gesperrt.
const sqlLeserGesperrt = `s.art = 'schueler' AND (s.ist_gesperrt OR COALESCE(s.is_manually_blocked, false))`

// sqlStatusRang ordnet nach dem Status, den die Leserdatei zeigt (leserStatus in
// frontend/src/lib/components/leser/sperrStatus.js): überfällig vor gesperrt vor alles ok.
// testdata/leser_status.json hält beide Seiten gleich, wie für sqlSperrRang.
const sqlStatusRang = `CASE WHEN COALESCE(l.ueberfaellig_anzahl, 0) > 0 THEN 0
	WHEN ` + sqlLeserGesperrt + ` THEN 1 ELSE 2 END`

// sqlSperrRang ordnet nach der Spalte „Sperr-Status“ der Ehemaligen: gesperrt vor frei.
const sqlSperrRang = `CASE WHEN ` + sqlLeserGesperrt + ` THEN 0 ELSE 1 END`
