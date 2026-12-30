package repository

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"bibliothek/internal/testdaten"
)

// Spalten-Gate der Auskunft nach Art. 15 DSGVO: Jede Spalte jeder Tabelle, aus der die Auskunft über
// eine Person liest, steht in der Abfrage oder hier mit Begründung. Dass es keine Tabelle auslässt,
// sagt testdaten.DSGVOLeserQuellen.
//
// Geprüft wird die Spaltenliste vor FROM, nicht die ganze Abfrage: Der Verweis auf die Person steht im
// WHERE und wäre sonst „gelesen“, ohne in der Auskunft zu stehen.
func TestDSGVOAuskunft_KenntJedeSpalte(t *testing.T) {
	const (
		kennung    = "Kennung der Zeile im Programm"
		person     = "die Person, um die es geht"
		gegenstand = "Titel oder Modell und die Nummer stehen ausgeschrieben da"
		personal   = "das Konto, das gebucht hat: Angabe über eine andere Person"
		umfang     = "der Bestand, den die Inventur zählt; er steht als scope_label da"
		inventur   = "das Ergebnis der Inventur, keine Angabe über die Person"
	)
	_, reservierungen, _ := strings.Cut(dsgvoAnfragenSQL, "UNION ALL")
	quellen := map[string]struct {
		abfrage   string
		ausnahmen map[string]string
	}{
		"leser": {dsgvoStammdatenSQL, nil},
		"schueler_fotos": {dsgvoFotoSQL, map[string]string{
			"schueler_id":    person,
			"foto_encrypted": "das Bild selbst; der Hinweis nennt, wo es eine Kopie gibt",
		}},
		"ausleihen": {dsgvoAusleihenSQL, map[string]string{
			"id": kennung, "schueler_id": person, "exemplar_id": gegenstand, "geraet_id": gegenstand,
			"erfasst_am":    "wann das Programm die Zeile schrieb; ausgeliehen wurde am ausgeliehen_am",
			"bearbeiter_id": personal, "rueckgabe_bearbeiter_id": personal,
		}},
		"schadensfaelle": {dsgvoSchadensfaelleSQL, map[string]string{
			"id": kennung, "schueler_id": person, "exemplar_id": gegenstand, "geraet_id": gegenstand,
			"ausleihe_id":     "die Ausleihe steht mit demselben Gegenstand bei den Ausleihen",
			"bescheid_id":     "der Bescheid steht mit Nummer und Betrag bei den Bescheiden",
			"aktualisiert_am": "wann das Programm die Zeile zuletzt schrieb",
			"storniert_von":   personal,
		}},
		"vormerkungen": {dsgvoVormerkungenSQL, map[string]string{
			"id": kennung, "schueler_id": person, "titel_id": gegenstand,
			"bereitgestellt_exemplar_id": "welches Exemplar des genannten Titels bereitliegt",
		}},
		"schadensersatz_bescheide": {dsgvoBescheideSQL, map[string]string{
			"id": kennung, "schueler_id": person,
			"mittel":            "aus welchem Topf die Bücher bezahlt wurden",
			"kassenjahr":        "steht in der Referenznummer",
			"laufende_nr":       "steht in der Referenznummer",
			"absender_snapshot": "die Angaben der Schule auf dem Brief",
			"erstellt_von":      personal,
			"erstellt_am":       "derselbe Tag wie brief_datum",
		}},
		"nachbuch_meldungen": {dsgvoNachbuchSQL, map[string]string{
			"id": kennung, "idempotency_key": kennung,
			"exemplar_id":             "die gescannte Nummer steht ausgeschrieben da",
			"vorbesitzer_schueler_id": "steht als Rolle da",
			"erstellt_am":             "wann das Programm die Zeile schrieb; gescannt wurde am gescannt_am",
			"quittiert_von":           personal,
		}},
		"benutzer": {dsgvoKontoSQL, map[string]string{
			"leser_id": "die Verknüpfung zum Leser; sie steht als hat_zugangskonto in den Stammdaten",
		}},
		"leser_nicht_doppelt": {dsgvoStammdatenSQL, map[string]string{
			"leser_id": person, "anderer_leser_id": "eine andere Person",
		}},
		"audit_log": {dsgvoProtokollSQL, map[string]string{
			"id": kennung, "datensatz_id": gegenstand, "bearbeiter_id": personal,
		}},
		"audit_logs": {dsgvoVerwaltungSQL, map[string]string{
			"id": kennung, "admin_id": personal, "ip_adresse": "der Arbeitsplatz des Kontos, das gebucht hat",
		}},
		"lehrer_anliegen": {dsgvoAnfragenSQL, map[string]string{
			"id": kennung, "titel_id": gegenstand, "angefordert_von": person,
		}},
		"klassensatz_reservierungen": {reservierungen, map[string]string{
			"id": kennung, "titel_id": gegenstand, "angefordert_von": person, "idempotenz_schluessel": kennung,
		}},
		"klassen_lehrer_mapping": {dsgvoKlassenleitungenSQL, map[string]string{
			"lehrer_email": "steht als E-Mail beim Konto", "erstellt_am": "wann das Programm die Zeile schrieb",
		}},
		"inventur_sessions": {dsgvoEigeneVorgaengeSQL, map[string]string{
			"id": kennung, "gestartet_von": person, "scope_type": umfang, "scope_signatur": umfang,
			"scope_genau": umfang, "scope_subject": umfang, "scope_grade": umfang,
			"abgeschlossen_am": inventur, "verloren_gemeldet": inventur, "erfasst_gemeldet": inventur, "verworfen": inventur,
		}},
		"sitzungen": {dsgvoEigeneVorgaengeSQL, map[string]string{
			"id": kennung, "benutzer_id": person,
			"passwort_pruefwert":   "das Geheimnis, an dem der Server die Anmeldung prüft",
			"laeuft_ab":            "wann die Anmeldung von selbst endet; mit ihr verschwindet die Zeile",
			"passwort_geprueft_am": "wann der Server das Passwort zuletzt beim Anmeldedienst prüfte",
		}},
	}
	for _, q := range testdaten.DSGVOLeserQuellen {
		if _, ok := quellen[q.Tabelle]; !ok {
			t.Errorf("Tabelle %s nennt einen Leser und fehlt in dieser Prüfung", q.Tabelle)
		}
	}

	pool := pgTestPool(t)
	for tabelle, q := range quellen {
		rows, err := pool.Query(t.Context(), `SELECT column_name FROM information_schema.columns
			WHERE table_schema = 'public' AND table_name = $1`, tabelle)
		if err != nil {
			t.Fatal(err)
		}
		spalten, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		// „FROM ausleihen a“: Dann heißt die Spalte a.mahnstufe, und e.barcode_id ist die einer anderen Tabelle.
		aus := regexp.MustCompile(`FROM ` + tabelle + `\b(?: ([a-z])\b)?`).FindStringSubmatch(q.abfrage)
		if len(spalten) < 3 || aus == nil {
			t.Errorf("Liveness: %s hat %d Spalten, gelesen von der Abfrage: %t", tabelle, len(spalten), aus != nil)
			continue
		}
		liste, _, _ := strings.Cut(q.abfrage, aus[0])
		davor := `(?:^|[^.\w])`
		if aus[1] != "" {
			davor = `\b` + aus[1] + `\.`
		}
		for _, spalte := range spalten {
			if _, ausgenommen := q.ausnahmen[spalte]; ausgenommen {
				continue
			}
			if !regexp.MustCompile(davor + spalte + `\b`).MatchString(liste) {
				t.Errorf("Spalte %s.%s fehlt in der Auskunft — aufnehmen oder begründet ausnehmen", tabelle, spalte)
			}
		}
		for spalte := range q.ausnahmen {
			if !slices.Contains(spalten, spalte) {
				t.Errorf("Ausnahme %s.%s nennt keine Spalte mehr — entfernen", tabelle, spalte)
			}
		}
	}
}
