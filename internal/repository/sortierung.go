package repository

// Sortierung ist Spalte und Richtung, nach denen der Benutzer eine gekappte Liste ordnet. Die
// Spalte ist ein Name aus der Liste der Tür (sortierSpalte.name), nie ein Stück SQL: Der Wert
// landet in einem ORDER BY. Die Leserdatei hat ihre eigene Form (LeserSortierung), weil ihre
// Vorgabe das Kollegium voranstellt und nach Suchrang ordnet.
type Sortierung struct {
	Spalte     string
	Absteigend bool
}

// sortierSpalte verbindet den Namen einer Spalte, wie ihn die Oberfläche schickt, mit dem
// Ausdruck, nach dem die Abfrage ordnet.
type sortierSpalte struct {
	name, sql string
}

// sqlOrdnung baut die Liste für ORDER BY: die gewählte Spalte in ihrer Richtung, dahinter immer
// aufsteigend die Vorgabe der Liste. Ohne diesen zweiten Schlüssel stünden gleiche Werte in der
// Reihenfolge, die Postgres gerade liefert. Leer bleibt die Vorgabe allein; eine unbekannte
// Spalte weist die Tür vorher ab (tuer.LeseSortierung).
func sqlOrdnung(s Sortierung, spalten []sortierSpalte, vorgabe string) string {
	for _, sp := range spalten {
		if sp.name != s.Spalte {
			continue
		}
		richtung := " ASC"
		if s.Absteigend {
			richtung = " DESC"
		}
		return sp.sql + richtung + ", " + vorgabe
	}
	return vorgabe
}

// spaltenNamen sind die Namen, die die Tür einer Liste annimmt, in der Reihenfolge der Liste.
func spaltenNamen(spalten []sortierSpalte) []string {
	namen := make([]string, 0, len(spalten))
	for _, sp := range spalten {
		namen = append(namen, sp.name)
	}
	return namen
}
