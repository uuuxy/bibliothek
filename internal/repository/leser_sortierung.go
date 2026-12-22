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
	// SortiereStatus sortiert nach dem Status der Leserdatei: überfällig, gesperrt, Forderung offen,
	// alles ok.
	SortiereStatus LeserSortierspalte = "status"
	// SortiereAbgang sortiert die Ehemaligen nach dem Jahr ihres Abgangs.
	SortiereAbgang LeserSortierspalte = "abgang"
	// SortiereSperre sortiert nach der Spalte „Sperr-Status“ der Ehemaligen: gesperrt zuerst.
	SortiereSperre LeserSortierspalte = "sperre"
)

// LeserSortierspalten sind die erlaubten Werte, für die Prüfung an der API-Tür (tuer.LeseSortierung).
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

// sqlSortierung baut die Liste für ORDER BY.
//
// Eine gewählte Spalte ordnet alle Leser gemeinsam, wie ein Klick in Google Tabellen: Bei
// „Status“ stünden sonst erst alle Lehrkräfte und dann die überfälligen Schüler. Wer keine
// Klasse hat, steht bei „Klasse“ in beiden Richtungen am Ende.
//
// Der zweite Schlüssel ist immer der Name: Ohne ihn stünden bei gleicher Klasse (oder gleicher
// Ausleihzahl) die Zeilen in der Reihenfolge, die Postgres gerade liefert, und die Liste sähe
// bei jedem Laden anders aus.
func (s LeserSortierung) sqlSortierung(art listenArt, suchRang string) string {
	richtung := " ASC"
	if s.Absteigend {
		richtung = " DESC"
	}

	switch s.Spalte {
	case SortiereName:
		return "s.nachname COLLATE deutsch" + richtung + ", s.vorname COLLATE deutsch" + richtung + ", s.id"
	case SortiereKlasse:
		return "s.klasse COLLATE deutsch" + richtung + " NULLS LAST, " + sqlNamenfolge
	case SortiereAusgeliehen:
		return "ausgeliehen_anzahl" + richtung + ", " + sqlNamenfolge
	case SortiereStatus:
		return sqlStatusRang + richtung + ", " + sqlNamenfolge
	case SortiereAbgang:
		return "s.abgaenger_jahr" + richtung + ", " + sqlNamenfolge
	case SortiereSperre:
		return sqlSperrRang + richtung + ", " + sqlNamenfolge
	}

	// Vorgabe. Bei einer Suche zuerst die besten Treffer, aber nur, solange der Benutzer nicht
	// selbst eine Spalte gewählt hat: Wer auf „Name" klickt, will nach Namen sortiert werden
	// und nicht nach Trefferqualität.
	//
	// Ohne gewählte Spalte steht das Kollegium vorn: Die ungefilterte Liste ist bei 500 Zeilen
	// gekappt, und nach der Klasse geordnet stünde es dahinter. Das gilt auch bei einer Suche.
	gruppe := ""
	if art == listeAlleLeser {
		gruppe = "(s.art = 'schueler'), "
	}
	if suchRang != "" {
		return gruppe + suchRang + ", " + sqlNamenfolge
	}
	// Die Vorgabe der Ehemaligen ist die Spalte „Abgang“ absteigend: Die Liste zeigt sie am Pfeil
	// (EhemaligeListe.svelte).
	if art == listeEhemalige {
		return LeserSortierung{Spalte: SortiereAbgang, Absteigend: true}.sqlSortierung(art, "")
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

// sqlForderungOffen sagt, ob der Leser eine unbezahlte Forderung hat: dieselbe Bedingung, mit der
// die Theke die Ausleihe anhält (ZaehleOffeneSchaeden).
const sqlForderungOffen = `EXISTS (SELECT 1 FROM schadensfaelle f WHERE f.schueler_id = s.id AND f.ist_bezahlt = false)`

// sqlStatusRang ordnet nach dem Status, den die Leserdatei zeigt (leserStatus in
// frontend/src/lib/components/leser/sperrStatus.js): überfällig vor gesperrt vor offener Forderung
// vor alles ok. Einen Kollegen hält auch eine Forderung nicht an. testdata/leser_status.json hält
// beide Seiten gleich, wie für sqlSperrRang.
const sqlStatusRang = `CASE WHEN COALESCE(l.ueberfaellig_anzahl, 0) > 0 THEN 0
	WHEN ` + sqlLeserGesperrt + ` THEN 1
	WHEN s.art = 'schueler' AND ` + sqlForderungOffen + ` THEN 2 ELSE 3 END`

// sqlSperrRang ordnet nach der Spalte „Sperr-Status“ der Ehemaligen: gesperrt vor frei.
const sqlSperrRang = `CASE WHEN ` + sqlLeserGesperrt + ` THEN 0 ELSE 1 END`
