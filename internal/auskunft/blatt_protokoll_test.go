package auskunft

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pdftest"
)

// Das Blatt nennt jeden Vorgang der Datensatz-Historie in Worten. Die Fälle sind die Einträge,
// die die Schreiber heute anlegen: Tabelle, Aktion, Merker und kontext stehen so in
// internal/repository/protokoll.go, titel_loeschen.go, exemplar_aussondern.go, leser_loeschen.go,
// forderung_erledigen.go, bescheid_rueckkehr.go, schueler_zusammenfuehren.go,
// titel_loeschen_wartende.go und internal/repository/titel_loeschen_spur.go.
func TestDSGVOVorgang(t *testing.T) {
	satz := func(s string) *string { return &s }
	faelle := []struct {
		name    string
		eintrag ProtokollEintrag
		details string
		worte   string
	}{
		{"Ausleihe", ProtokollEintrag{Tabelle: "ausleihen", Aktion: "CHECKOUT", Akteur: "USER"}, `{"exemplar_id":"x"}`, "Ausleihe"},
		{"Rückgabe", ProtokollEintrag{Tabelle: "ausleihen", Aktion: "RETURN", Akteur: "USER"}, `{}`, "Rückgabe"},
		{"Titel gelöscht bei laufender Ausleihe",
			ProtokollEintrag{Tabelle: "ausleihen", Aktion: "DELETE", Akteur: "SYSTEM", Kontext: satz("Titel gelöscht, Buch war zu diesem Zeitpunkt verliehen")},
			`{"action":"titel_geloescht_mit_offener_ausleihe"}`, "Titel gelöscht, während das Buch ausgeliehen war, automatisch"},
		{"Papierkorb", ProtokollEintrag{Tabelle: "schueler", Aktion: "UPDATE", Akteur: "USER", Kontext: satz("Soft-Delete Routine")},
			`{"action":"soft_delete"}`, "Leserdatensatz in den Papierkorb gelegt"},
		{"Zusammenführen", ProtokollEintrag{Tabelle: "schueler", Aktion: "ZUSAMMENGEFUEHRT", Akteur: "USER"},
			`{"action":"zusammenfuehren"}`, "Mit einem zweiten Datensatz derselben Person zusammengeführt"},
		{"Auskunft", ProtokollEintrag{Tabelle: "schueler", Aktion: "dsgvo_auskunft", Akteur: "USER"}, `null`, "Auskunft nach Art. 15 DSGVO erteilt"},
		{"Stornierung von Hand", ProtokollEintrag{Tabelle: "schadensfaelle", Aktion: "STORNIERUNG", Akteur: "USER", Kontext: satz("Gebühr storniert")},
			`{"betrag":12.5}`, "Forderung storniert"},
		{"Stornierung, weil das Buch zurück ist",
			ProtokollEintrag{Tabelle: "schadensfaelle", Aktion: "STORNIERUNG", Akteur: "USER", Kontext: satz("Forderung storniert: das Buch ist zurück")},
			`{"anlass":"rueckgabe"}`, "Forderung storniert, weil das Buch oder Gerät zurück ist"},
		{"Stornierung, weil das Gerät zurück ist",
			ProtokollEintrag{Tabelle: "schadensfaelle", Aktion: "STORNIERUNG", Akteur: "USER", Kontext: satz("Forderung storniert: das Gerät ist zurück")},
			`{"anlass":"rueckgabe"}`, "Forderung storniert, weil das Buch oder Gerät zurück ist"},
		{"Bezahlung", ProtokollEintrag{Tabelle: "schadensfaelle", Aktion: "ZAHLUNG", Akteur: "USER", Kontext: satz("Gebühr bezahlt")},
			`{"betrag":12.5}`, "Forderung bezahlt"},
		{"Rückgabe nach der Übergabe",
			ProtokollEintrag{Tabelle: "schadensersatz_bescheide", Aktion: "UPDATE", Akteur: "USER", Kontext: satz("Rückgabe nach Übergabe, die Schulaufsicht ist unverzüglich zu informieren")},
			`{"referenznummer":"x"}`, "Buch oder Gerät nach der Übergabe des Bescheids zurückgegeben"},
		{"gesucht", ProtokollEintrag{Tabelle: "ausleihen", Aktion: "UPDATE", Akteur: "USER", Kontext: satz("Als gesucht gemeldet")},
			`{"grund":"verlegt"}`, "Als gesucht gemeldet"},
		{"Titel gelöscht bei offener Forderung",
			ProtokollEintrag{Tabelle: "schadensfaelle", Aktion: "DELETE", Akteur: "SYSTEM", Kontext: satz("Titel gelöscht, es stand noch eine unbezahlte Forderung offen")},
			`{"action":"titel_geloescht_mit_offener_forderung"}`, "Titel gelöscht, während eine Forderung offen war, automatisch"},
		{"Titel gelöscht bei offener Vormerkung",
			ProtokollEintrag{Tabelle: "vormerkungen", Aktion: "DELETE", Akteur: "SYSTEM", Kontext: satz("Titel gelöscht, eine Vormerkung stand noch offen")},
			`{"action":"titel_geloescht_mit_offenem_bezug"}`, "Titel gelöscht, während eine Reservierung offen war, automatisch"},
		// Was das Blatt nicht kennt, bleibt stehen: Aktion, Tabelle, kontext, Akteur.
		{"unbekannter Vorgang", ProtokollEintrag{Tabelle: "neue_tabelle", Aktion: "NEUE_AKTION", Akteur: "DIENST", Kontext: satz("neuer Satz")},
			`{}`, "NEUE_AKTION (neue_tabelle): neuer Satz, DIENST"},
		{"bekannter Vorgang mit neuem kontext", ProtokollEintrag{Tabelle: "ausleihen", Aktion: "RETURN", Akteur: "USER", Kontext: satz("am Automaten")},
			`{}`, "Rückgabe: am Automaten"},
	}
	for _, fall := range faelle {
		t.Run(fall.name, func(t *testing.T) {
			details, _ := dsgvoDetails(json.RawMessage(fall.details))
			if ist := dsgvoVorgang(fall.eintrag, details); ist != fall.worte {
				t.Errorf("dsgvoVorgang = %q, erwartet %q", ist, fall.worte)
			}
		})
	}
}

// Die Angaben eines Eintrags stehen mit Bezeichnung da, die Kennungen des Programms und das
// buchende Konto nicht.
func TestDSGVOAngabenZeilen(t *testing.T) {
	const kennung = "3f2a9c1e-0000-4000-8000-000000000001"
	faelle := []struct {
		name    string
		aktion  string
		details string
		amLeser bool
		zeilen  []string
	}{
		{"Stornierung", "STORNIERUNG",
			`{"betrag":24.5,"grund":"Buch im Regal gefunden","storniert_am":"2026-10-08T10:15:00Z","bearbeiter_id":"` + kennung + `","schueler_id":"` + kennung + `"}`,
			false, []string{"Betrag: 24,50 € · Grund: Buch im Regal gefunden · storniert am: 08.10.2026, 12:15 Uhr"}},
		{"Sperre aufgehoben", "LESER_ENTSPERRT",
			`{"schueler_id":"` + kennung + `","grund":"Buch überfällig","von_hand":true,"vom_programm":false}`,
			false, []string{"Grund der aufgehobenen Sperre: Buch überfällig · Sperre war von Hand gesetzt: Ja · Sperre kam vom Programm: Nein"}},
		{"Sperre gesetzt", "LESER_GESPERRT", `{"schueler_id":"` + kennung + `","grund":"Buch überfällig"}`, false, []string{"Sperrgrund: Buch überfällig"}},
		{"Bescheid", "SCHADENSERSATZ_BESCHEID_ERSTELLT",
			`{"bescheid_id":"` + kennung + `","schueler_id":"` + kennung + `","referenznummer":"LMF-2026-0007","mittel":"land","gesamtbetrag":31,"positionen":2}`,
			false, []string{"Gesamtbetrag: 31,00 € · Referenznummer: LMF-2026-0007 · Mittel: land · Positionen: 2"}},
		{"Spur einer gelöschten Forderung", "DELETE",
			`{"schadensfall_id":"` + kennung + `","barcode_id":"2424","titel":"Mathematik heute 6","schuldner":"Erika Muster","betrag":"12.50","beschreibung":"Wasserschaden","erstellt_am":"2026-09-17","action":"titel_geloescht_mit_offener_forderung","schueler_id":"` + kennung + `"}`,
			false, []string{"Titel: Mathematik heute 6 · Buchnummer: 2424 · Name: Erika Muster · Beschreibung: Wasserschaden · Betrag: 12,50 € · erfasst am: 17.09.2026"}},
		{"das Buch heißt, wie sein altes Etikett gedruckt ist", "DELETE", `{"barcode_id":"7688700012351","titel":"Zeitreise 2"}`,
			false, []string{"Titel: Zeitreise 2 · Buchnummer: 76887"}},
		{"eine Ausweisnummer bleibt, wie sie ist", "UPDATE", `{"barcode_id":"7688700012351","vorname":"Erika"}`,
			true, []string{"Ausweisnummer: 7688700012351 · Vorname: Erika"}},
		{"Papierkorb: barcode_id ist die Ausweisnummer", "UPDATE",
			`{"vorname":"Erika","nachname":"Muster","klasse":"07A","barcode_id":"S-1001","abgaenger_jahr":2030,"grund":"Manuelle Löschung","action":"soft_delete","art":"schueler","konten_geloescht":0}`,
			true, []string{"Ausweisnummer: S-1001 · Vorname: Erika · Nachname: Muster · Klasse: 07A · Art des Lesers: Schülerin oder Schüler · Grund: Manuelle Löschung · Abgangsjahr: 2030 · gelöschte Zugangskonten: 0"}},
		{"Zusammenführen: Abbild und Umgehängtes je in einer Zeile, Listen als Zahl", "ZUSAMMENGEFUEHRT",
			`{"action":"zusammenfuehren","aufgeloest_id":"` + kennung + `","aufgeloest_barcode":"S-2002",` +
				`"quelle":{"id":"` + kennung + `","barcode_id":"S-2002","vorname":"Erica","nachname":"Muster","geburtsdatum":"2014-05-01","ist_gesperrt":false},` +
				`"gewandert":{"ausleihen":["` + kennung + `","` + kennung + `"],"foto":true}}`,
			true, []string{
				"Ausweisnummer des zweiten Datensatzes: S-2002",
				"Zweiter Datensatz: Ausweisnummer: S-2002 · Vorname: Erica · Nachname: Muster · Geburtsdatum: 01.05.2014 · Gesperrt: Nein",
				"Vom zweiten Datensatz: umgehängte Ausleihen: 2 · Foto übernommen: Ja",
			}},
		{"ein Schlüssel ohne Bezeichnung steht mit seinem Namen da", "NEUE_AKTION",
			`{"schueler_id":"` + kennung + `","neuer_schluessel":"Wert","grund":"x"}`,
			false, []string{"Grund: x · neuer_schluessel: Wert"}},
		{"nur Kennungen: keine Zeile", "CHECKOUT", `{"schueler_id":"` + kennung + `","exemplar_id":"` + kennung + `","zeitpunkt":"2026-10-08T10:15:00Z"}`, false, nil},
	}
	for _, fall := range faelle {
		t.Run(fall.name, func(t *testing.T) {
			details, rest := dsgvoDetails(json.RawMessage(fall.details))
			if len(rest) != 0 {
				t.Fatalf("die Angaben wurden nicht gelesen: %v", rest)
			}
			zeilen := dsgvoAngabenZeilen(details, fall.amLeser, fall.aktion)
			if strings.Join(zeilen, "\n") != strings.Join(fall.zeilen, "\n") {
				t.Errorf("Zeilen:\n%s\nerwartet:\n%s", strings.Join(zeilen, "\n"), strings.Join(fall.zeilen, "\n"))
			}
			if strings.Contains(strings.Join(zeilen, "\n"), kennung) {
				t.Errorf("eine Kennung des Programms steht auf dem Blatt: %v", zeilen)
			}
		})
	}
}

// Angaben, die kein Objekt sind, stehen als Text da.
func TestDSGVODetails_KeinObjekt(t *testing.T) {
	for roh, soll := range map[string]string{`null`: "", ``: "", `"frei getippt"`: `"frei getippt"`, `[1,2]`: `[1,2]`} {
		details, rest := dsgvoDetails(json.RawMessage(roh))
		if details != nil || strings.Join(rest, "") != soll {
			t.Errorf("dsgvoDetails(%q) = %v, %v; erwartet Text %q", roh, details, rest, soll)
		}
	}
}

func TestDSGVOProtokollZeit(t *testing.T) {
	for text, soll := range map[string]string{
		"2026-10-08T10:15:00Z":          "08.10.2026, 12:15 Uhr",
		"2026-01-08T23:30:00Z":          "09.01.2026, 00:30 Uhr",
		"2026-10-08 10:15:00.123456+00": "08.10.2026, 12:15 Uhr",
		"2026-10-08 12:15:00+02:00":     "08.10.2026, 12:15 Uhr",
		"2026-09-17":                    "17.09.2026",
		"17.09.2026":                    "17.09.2026",
		"irgendwann":                    "irgendwann",
	} {
		if ist := dsgvoProtokollZeit(text); ist != soll {
			t.Errorf("dsgvoProtokollZeit(%q) = %q, erwartet %q", text, ist, soll)
		}
	}
}

// Auf dem gedruckten Blatt: Worte statt der Schreibweise des Programms, Titel und Barcode des
// Buchs, keine Kennung und kein buchendes Konto.
func TestBlatt_ProtokollzeilenInWorten(t *testing.T) {
	const kennung = "3f2a9c1e-0000-4000-8000-000000000001"
	zeit := time.Date(2026, 10, 8, 10, 15, 0, 0, time.UTC)
	a := Antwort{
		Art:        "Auskunft nach Art. 15 DSGVO",
		ErstelltAm: zeit,
		Stammdaten: Stammdaten{ID: "leser-1", Vorname: "Erika", Nachname: "Muster", Klasse: "07A"},
		ProtokollEintraege: []ProtokollEintrag{
			{Tabelle: "ausleihen", Aktion: "CHECKOUT", Akteur: "USER", Zeitpunkt: zeit, Gegenstand: "Mathematik heute 6", Barcode: "2424",
				Details: json.RawMessage(`{"exemplar_id":"` + kennung + `","schueler_id":"` + kennung + `","zeitpunkt":"2026-10-08T10:15:00Z"}`)},
			{Tabelle: "ausleihen", Aktion: "RETURN", Akteur: "USER", Zeitpunkt: zeit,
				Details: json.RawMessage(`{"exemplar_id":"` + kennung + `","schueler_id":"` + kennung + `"}`)},
			{Tabelle: "schadensfaelle", Aktion: "STORNIERUNG", Akteur: "USER", Zeitpunkt: zeit,
				Details: json.RawMessage(`{"betrag":24.5,"grund":"Buch im Regal gefunden","bearbeiter_id":"` + kennung + `","schueler_id":"` + kennung + `"}`)},
		},
		Verwaltung: []VerwaltungsEintrag{
			{Aktion: "LESER_GESPERRT", Zeitpunkt: zeit, Details: json.RawMessage(`{"schueler_id":"` + kennung + `","grund":"Buch seit Mai überfällig"}`)},
			{Aktion: "LUSD_ID_NACHGETRAGEN", Zeitpunkt: zeit, Details: json.RawMessage(`{"schueler_id":"` + kennung + `","lusd_id":"4711"}`)},
			{Aktion: "LESER_EHEMALIG", Zeitpunkt: zeit, Details: json.RawMessage(`{"schueler_id":"` + kennung + `","abgaenger_jahr":2026}`)},
			{Aktion: "LESER_WIEDER_AKTIV", Zeitpunkt: zeit, Details: json.RawMessage(`{"schueler_id":"` + kennung + `"}`)},
			{Aktion: "FRIST_OVERRIDE", Zeitpunkt: zeit, Gegenstand: "Erdkunde 7", Barcode: "3535",
				Details: json.RawMessage(`{"ausleihe_id":"` + kennung + `","neue_frist":"2027-01-14T23:59:59+01:00"}`)},
			{Aktion: "UEBERFAELLIG_VERLAENGERT", Zeitpunkt: zeit, Gegenstand: "Erdkunde 8", Barcode: "3636",
				Details: json.RawMessage(`{"ausleihe_id":"` + kennung + `","bisherige_frist":"2026-10-01T23:59:59+02:00","neue_frist":"2026-10-29T23:59:59+01:00"}`)},
			{Aktion: "SCHADENSERSATZ_BESCHEID_UEBERGEBEN", Zeitpunkt: zeit, Details: json.RawMessage(`{"bescheid_id":"` + kennung + `"}`)},
		},
	}
	roh, err := ErzeugeBlatt(a, pdf.SchuleInfo{Name: "Testschule"})
	if err != nil {
		t.Fatal(err)
	}
	blatt := strings.Join(pdftest.Texte(t, roh), "\n")
	for _, soll := range []string{
		"Ausleihe", "Mathematik heute 6, Barcode 2424", "Rückgabe", "nicht mehr im Bestand",
		"Forderung storniert", "Betrag: 24,50 €", "Grund: Buch im Regal gefunden",
		"Von Hand gesperrt", "Sperrgrund: Buch seit Mai überfällig", "LUSD-ID nachgetragen", "LUSD-ID: 4711",
		"Als ehemalig markiert", "Abgangsjahr: 2026", "Wieder aktiv gesetzt",
		"Frist von Hand gesetzt", "Erdkunde 7, Barcode 3535", "neue Frist: 14.01.2027",
		"Überfällige Ausleihe verlängert", "Erdkunde 8, Barcode 3636", "bisherige Frist: 01.10.2026", "neue Frist: 29.10.2026",
		"Schadensersatz-Bescheid übergeben",
		"Art. 15 Abs. 4 DSGVO",
	} {
		if !strings.Contains(blatt, soll) {
			t.Errorf("auf dem Blatt fehlt %q", soll)
		}
	}
	for _, nicht := range []string{"CHECKOUT", "RETURN", "STORNIERUNG", "LESER_GESPERRT", "LESER_EHEMALIG", "LESER_WIEDER_AKTIV", "LUSD_ID_NACHGETRAGEN", "FRIST_OVERRIDE", "UEBERFAELLIG_VERLAENGERT", "UEBERGEBEN", "USER", kennung, "schueler_id", "bearbeiter_id"} {
		if strings.Contains(blatt, nicht) {
			t.Errorf("auf dem Blatt steht %q", nicht)
		}
	}
}
