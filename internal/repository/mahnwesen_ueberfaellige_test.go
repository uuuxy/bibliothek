package repository

import (
	"testing"
	"time"

	"github.com/pashagolub/pgxmock/v6"
)

// medienAnzahl liefert die Anzahl der Medien des Schülers mit der gegebenen ID
// (0, wenn nicht in der Liste).
func medienAnzahl(schueler []UeberfaelligerSchueler, id string) int {
	for _, sch := range schueler {
		if sch.SchuelerID == id {
			return len(sch.Medien)
		}
	}
	return 0
}

// T4 (Fahrplan): Die Gruppierung der Mahnliste ist geldrelevant — verlorene
// Medien bedeuten nicht gemahnte Bücher. Der Test deckt insbesondere den Fall
// zweier gleichnamiger Schüler ab, deren Zeilen durch die Sortierung
// (nachname, vorname, frist) verzahnt eintreffen.
func TestLadeUeberfaelligeNachKlasse_GruppiertKorrekt(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}
	defer mock.Close()

	repo := NewMahnwesenAbfragen(mock)
	frist := time.Date(2026, 6, 20, 12, 0, 0, 0, time.UTC)

	// 22:30 Uhr UTC ist in Berlin schon der nächste Kalendertag.
	gemahnt := time.Date(2026, 9, 25, 22, 30, 0, 0, time.UTC)
	var ohneDatum *time.Time

	rows := pgxmock.NewRows([]string{
		"id", "s_id", "name", "nachname", "klasse", "ist_abgaenger", "ausweis",
		"titel", "autor", "isbn", "cover_url", "barcode",
		"rueckgabe_frist", "tage_ueberfaellig", "mahnstufe", "letztes_mahndatum",
	}).
		// Klasse 7A: zwei verschiedene Schülerinnen mit identischem Namen,
		// deren Ausleihen nach Frist verzahnt sortiert sind.
		AddRow("a1", "s1", "Anna Müller", "Müller", "7A", false, "A-1", "Faust", "Goethe", "978-1", "", "B-1", frist, 17, 2, &gemahnt).
		AddRow("a2", "s2", "Anna Müller", "Müller", "7A", false, "A-2", "Die Räuber", "Schiller", "978-2", "", "B-2", frist.AddDate(0, 0, 1), 16, 0, ohneDatum).
		AddRow("a3", "s1", "Anna Müller", "Müller", "7A", false, "A-1", "Woyzeck", "Büchner", "978-3", "", "B-3", frist.AddDate(0, 0, 2), 15, 0, ohneDatum).
		// Zweite Klasse — löst die Reallokation des klassen-Slices aus. Die Mahnstufe ohne
		// Datum ist der Fall einer aus der bisherigen Bibliothekssoftware übernommenen Ausleihe.
		AddRow("a4", "s3", "Ben Yilmaz", "Yilmaz", "8B", false, "A-3", "Effi Briest", "Fontane", "978-4", "", "B-4", frist, 17, 1, ohneDatum)

	mock.ExpectQuery(`SELECT a\.id, s\.id, s\.vorname \|\| ' ' \|\| s\.nachname, s\.nachname, s\.klasse`).
		WillReturnRows(rows)

	mock.ExpectQuery(`SELECT m.klasse, m.lehrer_email FROM klassen_lehrer_mapping`).
		WillReturnRows(pgxmock.NewRows([]string{"klasse", "lehrer_email"}).
			AddRow("7A", "lehrer7a@schule.de"))

	klassen, err := repo.LadeUeberfaelligeNachKlasse(t.Context(), "")
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}

	if len(klassen) != 2 {
		t.Fatalf("len(klassen) = %d, erwartet 2 Klassen", len(klassen))
	}

	k7a := klassen[0]
	if k7a.Klasse != "7A" || len(k7a.Schueler) != 2 {
		t.Fatalf("7A = %+v, erwartet 2 Schüler", k7a)
	}
	// Die Ausweisnummer kommt mit: Die Suche im Mahnwesen findet den Schüler über den Scan.
	if k7a.Schueler[0].BarcodeID != "A-1" {
		t.Errorf("BarcodeID = %q, erwartet die Ausweisnummer A-1", k7a.Schueler[0].BarcodeID)
	}
	// Der Nachname kommt mit: Die Spalte „Schüler“ ordnet nach ihm wie die Leserdatei.
	if k7a.Schueler[0].Nachname != "Müller" {
		t.Errorf("Nachname = %q, erwartet Müller", k7a.Schueler[0].Nachname)
	}
	if k7a.LehrerEmail != "lehrer7a@schule.de" {
		t.Errorf("LehrerEmail nicht zugeordnet: %q", k7a.LehrerEmail)
	}

	// s1 hat zwei Medien — das zweite kam nach dem Einschub von s2.
	// Verliert die Gruppierung es, wird das Buch nie angemahnt.
	if n := medienAnzahl(k7a.Schueler, "s1"); n != 2 {
		t.Errorf("s1 = %d, erwartet 2 Medien (Medium bei Slice-Reallokation verloren?)", n)
	}
	if n := medienAnzahl(k7a.Schueler, "s2"); n != 1 {
		t.Errorf("s2 = %d, erwartet 1 Medium", n)
	}

	k8b := klassen[1]
	if k8b.Klasse != "8B" || len(k8b.Schueler) != 1 || len(k8b.Schueler[0].Medien) != 1 {
		t.Fatalf("8B falsch gruppiert: %+v", k8b)
	}
	if k8b.LehrerEmail != "" {
		t.Errorf("8B hat kein Mapping, LehrerEmail muss leer sein: %q", k8b.LehrerEmail)
	}

	// Formatierung ist Teil des Mahnschreibens (deutsches Datumsformat).
	m := k8b.Schueler[0].Medien[0]
	if m.FaelligAm != "20.06.2026" || m.TageUeberfaellig != 17 {
		t.Errorf("Medium falsch gemappt: %+v", m)
	}

	// Wie oft und wann zuletzt gemahnt wurde, steht je Buch in der Liste; das Datum ist
	// der Kalendertag der Schule.
	if m.Mahnstufe != 1 || m.LetztesMahndatum != "" {
		t.Errorf("Mahnstufe ohne Datum: bekam %d und %q, erwartet 1 und kein Datum", m.Mahnstufe, m.LetztesMahndatum)
	}
	var faust UeberfaelligesMedium
	for _, sch := range k7a.Schueler {
		for _, med := range sch.Medien {
			if med.AusleiheID == "a1" {
				faust = med
			}
		}
	}
	if faust.Mahnstufe != 2 || faust.LetztesMahndatum != "2026-09-26" {
		t.Errorf("zweimal gemahntes Buch: bekam %d und %q, erwartet 2 und 2026-09-26", faust.Mahnstufe, faust.LetztesMahndatum)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("offene Erwartungen: %v", err)
	}
}

func TestLadeUeberfaelligeNachKlasse_MitKlassenfilter(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("pgxmock: %v", err)
	}
	defer mock.Close()

	repo := NewMahnwesenAbfragen(mock)

	mock.ExpectQuery(`AND s\.klasse = \$1 AND s\.ist_abgaenger = false`).
		WithArgs("7A").
		WillReturnRows(pgxmock.NewRows([]string{
			"id", "s_id", "name", "nachname", "klasse", "ist_abgaenger", "ausweis",
			"titel", "autor", "isbn", "cover_url", "barcode",
			"rueckgabe_frist", "tage_ueberfaellig", "mahnstufe", "letztes_mahndatum",
		}))

	klassen, err := repo.LadeUeberfaelligeNachKlasse(t.Context(), "7A")
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	if len(klassen) != 0 {
		t.Errorf("len(klassen) = %d Klassen, erwartet leere Liste", len(klassen))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("offene Erwartungen: %v", err)
	}
}
