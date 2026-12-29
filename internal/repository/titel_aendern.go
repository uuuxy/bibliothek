package repository

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/isbnutil"
)

// titelFeld ist ein Feld des Titels: der Name, unter dem die Eingabe es nennt, seine Spalte
// und der Ausdruck, der ihren Wert schreibt.
type titelFeld struct{ name, spalte, wert string }

// titelFelder sind die Felder, die AendereTitel schreibt, mit den Parametern seiner Anweisung.
// Geschrieben wird nur, was der Aufrufer nennt: Zwei Plätze, die denselben Titel offen haben,
// überschrieben sich sonst gegenseitig Felder, die keiner von beiden angefasst hat.
var titelFelder = []titelFeld{
	{"isbn", "isbn", "NULLIF($1, '')"},
	{"title", "titel", "$2"},
	{"author", "autor", "$3"},
	{"coverUrl", "cover_url", "$4"},
	{"subject", "subject", "NULLIF($5, '')"},
	{"track", "track", "$6"},
	{"lastCounted", "last_counted", "NULLIF($7::text, '')::date"},
	{"medientyp", "medientyp", "$8"},
	{"erweiterteEigenschaften", "erweiterte_eigenschaften", "$9"},
	// 0 heißt „unbekannt" und wird NULL.
	{"jahrgangVon", "jahrgang_von", "NULLIF($10, 0)"},
	{"jahrgangBis", "jahrgang_bis", "NULLIF($11, 0)"},
	{"untertitel", "untertitel", "$12"},
	{"verlag", "verlag", "$13"},
	{"erscheinungsjahr", "erscheinungsjahr", "$14"},
	// Ein leerer Wert lässt die verklebte Signatur unangetastet.
	{"signatur", "signatur", "COALESCE(NULLIF($16, ''), signatur)"},
	{"istLernmittel", "ist_lernmittel", "$17"},
	{"auflage", "auflage", "NULLIF($18, '')"},
	// Ein Listenpreis ohne Wert (nil) löscht ihn: „nicht erfasst" ist etwas anderes als 0.
	{"listenpreis", "listenpreis", "$19"},
	{"mehrjahresband", "mehrjahresband", "$20"},
	{"reihe", "reihe", "$22"},
	{"sprache", "sprache", "$23"},
}

// sqlTitelAendern setzt je Spalte den neuen Wert, wenn $21 ihr Feld nennt, und sonst den, der
// in der Zeile steht. Die Anweisung nennt jede Spalte (schema_paritaet_test.go) und ist für
// jede Änderung dieselbe.
//
// Die Erklärung steht hier und nicht als SQL-Kommentar: Der reiste bei jedem Aufruf zum
// Server mit und ließe jeden Test scheitern, der die Anweisung als Ganzes festhält.
var sqlTitelAendern = func() string {
	var b strings.Builder
	b.WriteString("UPDATE buecher_titel SET ")
	for _, f := range titelFelder {
		fmt.Fprintf(&b, "%[2]s = CASE WHEN '%[1]s' = ANY($21::text[]) THEN %[3]s ELSE %[2]s END, ", f.name, f.spalte, f.wert)
	}
	// Den Stand NOT_FOUND hat der Cover-Abgleich der alten ISBN gegeben; eine neue fragt er
	// wieder. Rechts vom Gleichheitszeichen trägt isbn noch den alten Wert, in Normalform wie
	// jede gespeicherte ISBN (trg_titel_isbn_normalform).
	b.WriteString("cover_status = CASE WHEN 'isbn' = ANY($21::text[]) AND cover_status = 'NOT_FOUND' " +
		"AND isbn_normalform(NULLIF($1, '')) IS DISTINCT FROM isbn THEN 'PENDING' ELSE cover_status END, ")
	b.WriteString("aktualisiert_am = NOW() WHERE id = $15")
	return b.String()
}()

// TitelFeldNamen nennt die Felder, die AendereTitel schreibt, unter den Namen, unter denen eine
// Änderung sie nennt.
func TitelFeldNamen() []string {
	namen := make([]string, 0, len(titelFelder))
	for _, f := range titelFelder {
		namen = append(namen, f.name)
	}
	return namen
}

// pruefeFeldnamen lehnt einen Namen ab, den titelFelder nicht kennt: Die Anweisung überginge
// ihn, und der Aufrufer hielte sein Feld für gespeichert.
func pruefeFeldnamen(felder []string) error {
	for _, name := range felder {
		if !slices.ContainsFunc(titelFelder, func(f titelFeld) bool { return f.name == name }) {
			return fmt.Errorf("buch konnte nicht aktualisiert werden: unbekanntes feld %q", name)
		}
	}
	return nil
}

// AendereTitel schreibt die genannten Felder eines Titels (felder, Namen wie in titelFelder)
// und gleicht auf Wunsch den Bestand an, beides in einer Transaktion: Scheitert der Abgleich,
// bleibt auch der Titel, wie er war. Ein Feld, das felder nicht nennt, bleibt, wie es in der
// Datenbank steht. bestand ist ein Zeiger: nil heißt, der Aufrufer hat zum Bestand nichts
// gesagt, und lässt die Exemplare unangetastet — eine fehlende Angabe käme sonst als 0 an und
// sonderte jedes Exemplar aus. angabe ebenso: nil lässt Standort und Hinweis der Exemplare, wie sie sind.
// aktualisiert_am wird bei jedem Speichern gesetzt.
func (a *TitelAbfragen) AendereTitel(ctx context.Context, id string, eintrag KatalogTitel, felder []string, bestand *Bestandsangabe, angabe *Exemplarangabe) error {
	werte, err := a.titelWerte(ctx, id, eintrag, felder)
	if err != nil {
		return err
	}

	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("buch konnte nicht aktualisiert werden: %w", err)
	}
	defer db.Verwerfe(ctx, tx)

	if err := pruefeAenderung(ctx, tx, id, eintrag, felder); err != nil {
		return err
	}

	ergebnis, err := tx.Exec(ctx, sqlTitelAendern, werte...)
	if err != nil {
		return fmt.Errorf("buch konnte nicht aktualisiert werden: %w", uebersetzeDatenbankfehler(err))
	}

	if ergebnis.RowsAffected() == 0 {
		return ErrTitelNichtGefunden
	}

	// Schlagworte in derselben Transaktion. nil heißt „nicht
	// mitgeschickt" und lässt die vorhandenen stehen — wie beim Bestand oben.
	if eintrag.Schlagworte != nil {
		if _, err := SetzeSchlagworte(ctx, tx, id, eintrag.Schlagworte); err != nil {
			return fmt.Errorf("schlagworte konnten nicht gespeichert werden: %w", err)
		}
	}

	// Nach dem UPDATE des Titels: Dessen Zeilensperre lässt einen zweiten Speichervorgang
	// warten, bis dieser festgeschrieben ist, und erst dann zählen.
	if bestand != nil {
		if err := a.setzeBestand(ctx, tx, id, *bestand); err != nil {
			return err
		}
	}
	// Nach dem Bestand: Auch die Exemplare, die er eben angelegt hat, bekommen Standort und Hinweis.
	if angabe != nil {
		if err := setzeExemplarangabe(ctx, tx, id, *angabe); err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("buch konnte nicht aktualisiert werden: %w", err)
	}
	return nil
}

// titelWerte sind die Parameter von sqlTitelAendern, der letzte nennt die Felder. Ein genanntes
// Fach wird vorher eingetragen, wenn die Systematik es nicht kennt (subject ist ein
// Fremdschlüssel), und in ihrer Schreibweise geschrieben; ein Leerwert wird NULL.
func (a *TitelAbfragen) titelWerte(ctx context.Context, id string, eintrag KatalogTitel, felder []string) ([]any, error) {
	if err := pruefeFeldnamen(felder); err != nil {
		return nil, err
	}
	fach := ""
	if slices.Contains(felder, "subject") {
		kanonisch, err := StelleFaecherSicher(ctx, a.pool, []string{eintrag.Fach})
		if err != nil {
			return nil, err
		}
		fach = kanonisch[eintrag.Fach]
	}
	medientyp := eintrag.Medientyp
	if medientyp == "" {
		medientyp = "Buch"
	}
	eigenschaften := eintrag.ErweiterteEigenschaften
	if eigenschaften == nil {
		eigenschaften = make(map[string]any)
	}
	if felder == nil {
		felder = []string{}
	}
	return []any{
		eintrag.ISBN, eintrag.Titel, eintrag.Autor, eintrag.CoverURL, fach, eintrag.Zweig,
		eintrag.ZuletztGezaehlt, medientyp, eigenschaften, eintrag.JahrgangVon, eintrag.JahrgangBis,
		eintrag.Untertitel, eintrag.Verlag, eintrag.Erscheinungsjahr, id, eintrag.Signatur,
		eintrag.IstLernmittel, eintrag.Auflage, eintrag.Listenpreis, eintrag.Mehrjahresband, felder,
		eintrag.Reihe, eintrag.Sprache,
	}, nil
}

// pruefeAenderung hält die genannten Felder gegen den gespeicherten Titel und prüft, was sich
// ändert. Ein leerer Autor ist nur ein Fehler, wenn der Titel einen trägt: Dann hat jemand das
// Feld geleert. Die ISBN wird nur geprüft, wenn sie eine andere ist als die gespeicherte: Ein
// Titel ohne ISBN oder mit einer Nummer, die keine ISBN ist, bleibt speicherbar, wenn ein
// anderes Feld geändert wird. Die Sperre hält die Zeile bis zum UPDATE derselben Transaktion.
func pruefeAenderung(ctx context.Context, tx Datenbank, id string, eintrag KatalogTitel, felder []string) error {
	nennt := func(name string) bool { return slices.Contains(felder, name) }
	var isbn, autor string
	var lernmittel, mehrjahresband bool
	var von, bis int
	err := tx.QueryRow(ctx,
		`SELECT COALESCE(isbn, ''), COALESCE(autor, ''), ist_lernmittel, mehrjahresband, COALESCE(jahrgang_von, 0), COALESCE(jahrgang_bis, 0) FROM buecher_titel WHERE id = $1 FOR UPDATE`, id).
		Scan(&isbn, &autor, &lernmittel, &mehrjahresband, &von, &bis)
	switch {
	case istKeineZeile(err):
		return ErrTitelNichtGefunden
	case err != nil:
		return fmt.Errorf("buch konnte nicht aktualisiert werden: %w", err)
	case nennt("author") && eintrag.Autor == "" && autor != "":
		return ErrAutorGeleert
	}
	if err := pruefeSpanneNachAenderung(eintrag, nennt, titelSpanne{lernmittel, mehrjahresband, von, bis}); err != nil {
		return err
	}
	switch {
	case !nennt("isbn") || eintrag.ISBN == "" || isbnutil.Normalform(eintrag.ISBN) == isbnutil.Normalform(isbn):
		return nil
	case !isbnutil.HatForm(eintrag.ISBN):
		return ErrISBNFormat
	}
	return isbnVergeben(ctx, tx, eintrag.ISBN, id)
}

// titelSpanne ist, woran das Mehrjahresband hängt: Lernmittel, der Schalter und die Jahrgänge.
type titelSpanne struct {
	lernmittel, mehrjahresband bool
	von, bis                   int
}

// pruefeSpanneNachAenderung prüft Spanne und Mehrjahresband am Stand nach der Änderung: die
// genannten Felder aus der Eingabe, die übrigen vom Titel (stand). Nennt die Änderung keins der
// vier, prüft sie nichts: Was unverändert am Titel steht, hindert das Speichern eines anderen
// Felds nicht.
func pruefeSpanneNachAenderung(eintrag KatalogTitel, nennt func(string) bool, stand titelSpanne) error {
	if !nennt("istLernmittel") && !nennt("mehrjahresband") && !nennt("jahrgangVon") && !nennt("jahrgangBis") {
		return nil
	}
	if nennt("istLernmittel") {
		stand.lernmittel = eintrag.IstLernmittel
	}
	if nennt("mehrjahresband") {
		stand.mehrjahresband = eintrag.Mehrjahresband
	}
	if nennt("jahrgangVon") {
		stand.von = eintrag.JahrgangVon
	}
	if nennt("jahrgangBis") {
		stand.bis = eintrag.JahrgangBis
	}
	if err := PruefeJahrgangsSpanne(stand.von, stand.bis); err != nil {
		return err
	}
	return PruefeMehrjahresband(stand.lernmittel, stand.mehrjahresband, stand.von, stand.bis)
}
