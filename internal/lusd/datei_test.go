package lusd

import (
	"testing"
	"time"
)

func TestLeseCSV_MitKommaGetrennt(t *testing.T) {
	csv := "lusd_id,vorname,nachname,klasse,geburtsdatum\n" +
		"L1,Max,Mustermann,5a,15.03.2010\n" +
		"L2,Erika,Musterfrau,7b,2009-06-01\n"

	rows, ids, err := leseCSV([]byte(csv))
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("erwartete 2 Zeilen, bekam %d", len(rows))
	}
	if len(ids) != 2 || ids[0] != "L1" || ids[1] != "L2" {
		t.Errorf("erwartete IDs [L1 L2], bekam %v", ids)
	}
	if rows[0].Vorname != "Max" || rows[0].Klasse != "5a" {
		t.Errorf("Zeile 0 falsch geparst: %+v", rows[0])
	}
	if rows[0].Geburtsdatum == nil || !rows[0].Geburtsdatum.Equal(time.Date(2010, 3, 15, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("Geburtsdatum 15.03.2010 falsch geparst: %v", rows[0].Geburtsdatum)
	}
	if rows[1].Geburtsdatum == nil || !rows[1].Geburtsdatum.Equal(time.Date(2009, 6, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("ISO-Geburtsdatum falsch geparst: %v", rows[1].Geburtsdatum)
	}
}

func TestLeseCSV_SemikolonWirdErkannt(t *testing.T) {
	csv := "lusd_id;vorname;nachname;klasse\n" +
		"L1;Max;Mustermann;5a\n"

	rows, _, err := leseCSV([]byte(csv))
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	if len(rows) != 1 || rows[0].Nachname != "Mustermann" {
		t.Errorf("Semikolon-Trennung nicht erkannt: %+v", rows)
	}
}

func TestLeseCSV_KopfUnabhaengigVonSchreibungUndLeerraum(t *testing.T) {
	csv := " LUSD_ID , Vorname ,NACHNAME, Klasse \n" +
		"L1,Max,Mustermann,5a\n"

	rows, _, err := leseCSV([]byte(csv))
	if err != nil {
		t.Fatalf("Header-Normalisierung soll greifen, Fehler: %v", err)
	}
	if len(rows) != 1 || rows[0].Vorname != "Max" {
		t.Errorf("normalisierte Header falsch zugeordnet: %+v", rows)
	}
}

func TestLeseCSV_FehlendePflichtspalte(t *testing.T) {
	// 'klasse' fehlt
	csv := "lusd_id,vorname,nachname\nL1,Max,Mustermann\n"

	_, _, err := leseCSV([]byte(csv))
	if err == nil {
		t.Fatal("fehlende Pflichtspalte 'klasse' soll Fehler liefern")
	}
}

func TestLeseCSV_LeererPflichtwertBrichtAb(t *testing.T) {
	// Nachname leer in Datenzeile
	csv := "lusd_id,vorname,nachname,klasse\nL1,Max,,5a\n"

	_, _, err := leseCSV([]byte(csv))
	if err == nil {
		t.Fatal("leerer Pflichtwert soll Import abbrechen")
	}
}

func TestLeseCSV_UnlesbaresDatumIstNilKeinFehler(t *testing.T) {
	csv := "lusd_id,vorname,nachname,klasse,geburtsdatum\n" +
		"L1,Max,Mustermann,5a,kein-datum\n"

	rows, _, err := leseCSV([]byte(csv))
	if err != nil {
		t.Fatalf("ungültiges Datum soll kein harter Fehler sein: %v", err)
	}
	if rows[0].Geburtsdatum != nil {
		t.Errorf("unparsbares Datum soll nil ergeben, bekam %v", rows[0].Geburtsdatum)
	}
}

func TestLeseCSV_DublettenNachLUSDIDLetzteGewinnt(t *testing.T) {
	// Gleiche LUSD-ID zweimal: spätere Zeile gewinnt, kein Duplikat in Ergebnis/IDs.
	csv := "lusd_id,vorname,nachname,klasse\n" +
		"L1,Max,Mustermann,5a\n" +
		"L1,Max,Mustermann,6a\n"

	rows, ids, err := leseCSV([]byte(csv))
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("Dedup nach LUSD-ID = %d, erwartet 1 Zeile", len(rows))
	}
	if rows[0].Klasse != "6a" {
		t.Errorf("spätere Zeile soll gewinnen (Klasse 6a), bekam %q", rows[0].Klasse)
	}
	if len(ids) != 1 {
		t.Errorf("LUSD-ID soll nur einmal gelistet sein, bekam %v", ids)
	}
}

func TestLeseCSV_IDSpalteOhneWerteUndOhneGeburtsdatumIstNurName(t *testing.T) {
	// Eine ID-Spalte, in der keine einzige ID steht, ist keine ID-Spalte (LUSD exportiert
	// sie mitunter leer). Ohne Geburtsdatum bleibt nur der Name als Schlüssel — dritte,
	// unsicherste Stufe, die Vorschau macht das sichtbar.
	csv := "lusd_id,vorname,nachname,klasse\n" +
		",Max,Mustermann,5a\n" +
		",Erika,Musterfrau,7b\n"

	datei, err := LeseDatei([]byte(csv))
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	if datei.Modus != ModusNurName || len(datei.Zeilen) != 2 {
		t.Fatalf("LeseDatei(csv) = Modus %v mit %d Zeilen, erwartet Nur-Name-Modus mit 2 Zeilen", datei.Modus, len(datei.Zeilen))
	}
}

func TestLeseCSV_ZeilenOhneLUSDIDBleibenEinzeln(t *testing.T) {
	// ID-Modus (mindestens eine echte ID): Zeilen ohne ID bleiben erhalten — die
	// Klassifizierung zählt sie sichtbar als übersprungen — und werden nicht dedupliziert.
	csv := "lusd_id,vorname,nachname,klasse\n" +
		"L1,Lea,Lehmann,5a\n" +
		",Max,Mustermann,5a\n" +
		",Erika,Musterfrau,7b\n"

	rows, ids, err := leseCSV([]byte(csv))
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	if len(rows) != 3 {
		t.Errorf("Zeilen ohne LUSD-ID sollen erhalten bleiben, bekam %d", len(rows))
	}
	if len(ids) != 1 {
		t.Errorf("leseCSV([]byte(csv)) = %v, erwartet genau eine LUSD-ID", ids)
	}
}

func TestLeseCSV_WerteOhneRand(t *testing.T) {
	csv := "lusd_id,vorname,nachname,klasse\n" +
		"  L1 ,  Max , Mustermann ,  5a \n"

	rows, _, err := leseCSV([]byte(csv))
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	if rows[0].LUSDID != "L1" || rows[0].Vorname != "Max" || rows[0].Klasse != "5a" {
		t.Errorf("Werte sollen getrimmt werden: %+v", rows[0])
	}
}

func TestLeseCSV_LeererKopfIstFehler(t *testing.T) {
	_, _, err := leseCSV([]byte(""))
	if err == nil {
		t.Fatal("leerer Inhalt soll Fehler bei Kopfzeile liefern")
	}
}

func TestLeseCSV_AnschriftWirdGelesen(t *testing.T) {
	csv := "lusd_id,vorname,nachname,klasse,strasse,hausnummer,plz,ort,eltern_email\n" +
		"L1,Max,Mustermann,5a,Hauptstraße,12a,63500,Seligenstadt,eltern@example.de\n"

	rows, _, err := leseCSV([]byte(csv))
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	got := rows[0]
	if got.Strasse != "Hauptstraße" || got.Hausnummer != "12a" || got.PLZ != "63500" ||
		got.Ort != "Seligenstadt" || got.ElternEmail != "eltern@example.de" {
		t.Errorf("Adressspalten falsch geparst: %+v", got)
	}
}

func TestLeseCSV_AnschriftIstOptional(t *testing.T) {
	// Export ohne Adressspalten bleibt gültig; die Adressfelder sind dann leer.
	csv := "lusd_id,vorname,nachname,klasse\nL1,Max,Mustermann,5a\n"

	rows, _, err := leseCSV([]byte(csv))
	if err != nil {
		t.Fatalf("Adressspalten sind optional, Fehler: %v", err)
	}
	if rows[0].Strasse != "" || rows[0].ElternEmail != "" {
		t.Errorf("ohne Adressspalten sollen die Felder leer sein: %+v", rows[0])
	}
}

func TestLeseCSV_AnschriftTeilweise(t *testing.T) {
	// Nur ein Teil der optionalen Spalten vorhanden — der Rest bleibt leer.
	csv := "lusd_id,vorname,nachname,klasse,eltern_email\n" +
		"L1,Max,Mustermann,5a,eltern@example.de\n"

	rows, _, err := leseCSV([]byte(csv))
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	if rows[0].ElternEmail != "eltern@example.de" {
		t.Errorf("vorhandene E-Mail soll geparst werden: %+v", rows[0])
	}
	if rows[0].Strasse != "" || rows[0].PLZ != "" {
		t.Errorf("fehlende Adressspalten sollen leer bleiben: %+v", rows[0])
	}
}

// Ein unmöglicher Schuleintritt zählt als leer: Ein gleicher Eintritt trägt das Häkchen unter
// „Vermutlich dieselbe Person“, und ein Platzhalter wie der 01.01.1900 stünde bei vielen Kindern.
func TestPlausiblerEintritt(t *testing.T) {
	geb, eintritt := tag(2013, 5, 4), tag(2024, 8, 19)
	morgen := time.Now().UTC().AddDate(0, 0, 1)
	for _, f := range []struct {
		name          string
		eintritt, geb *time.Time
		gilt          bool
	}{
		{"nach der Geburt", eintritt, geb, true},
		{"ohne Geburtsdatum", eintritt, nil, true},
		{"am ersten Tag des Jahres 1990", tag(1990, 1, 1), nil, true},
		{"Platzhalter 01.01.1900", tag(1900, 1, 1), nil, false},
		{"in der Zukunft", &morgen, geb, false},
		{"am Tag der Geburt", geb, geb, false},
		{"vor der Geburt", tag(2012, 8, 13), geb, false},
		{"leer", nil, geb, false},
	} {
		soll := f.eintritt
		if !f.gilt {
			soll = nil
		}
		if ist := plausiblerEintritt(f.eintritt, f.geb); ist != soll {
			t.Errorf("%s: plausiblerEintritt(…) = %v, erwartet %v", f.name, ist, soll)
		}
	}
}
