package leser

import (
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Gate gegen die andere Hälfte der Datenverlust-Bugklasse — hier am dynamischen
// UPDATE der Schülerdatei.
//
// internal/repository/schema_paritaet_test.go bewacht die eine Seite: eine Spalte, die kein Schreiber
// füllt. Diese Seite ist die gefährlichere, weil sie täglich benutzt wird: ein Feld im
// Anfrage-Typ, das baueLeserAenderung in der Änderung der Leserzeile nicht nennt.
//
// Was dann passiert, ist genau das Muster, das in diesem Projekt schon mehrfach zugeschlagen
// hat: Das Formular schickt den Wert, der Server nimmt ihn an, antwortet mit HTTP 200 — und
// speichert ihn nicht. Kein Fehler, keine Lücke im Bildschirm, der alte Wert bleibt stehen.
// Auffallen kann das nur jemandem, der die Daten hinterher von Hand ansieht.
//
// Der Test füllt den Anfrage-Typ per Reflexion — deshalb ist ein neues Feld automatisch
// mitgeprüft, ohne dass jemand daran denken muss. Genau das unterscheidet ihn von einem
// Test, der zwölf Felder aufzählt: Der wäre grün geblieben, als das dreizehnte dazukam.

// Felder des Anfrage-Typs, die absichtlich in keine SET-Zuweisung münden. Jedes braucht
// einen Grund, der über „steht sonst rot" hinausgeht.
var nichtInsUpdate = map[string]string{
	// lusd_id hat einen eigenen kontrollierten Pfad (pruefeUndSetzeLUSDID in der Tür): nur
	// nachtragbar, wenn leer, eindeutig und im Protokoll. Ungeprüft in der Änderung genannt,
	// verknüpfte der Wert den Datensatz mit einer fremden LUSD-Identität. Das Feld wird also sehr
	// wohl geschrieben, nur nicht hier, sondern nach eigener Prüfung. Test:
	// TestLUSDIDKontrolliertNachtragbar.
	"lusd_id": "kontrollierter Pfad pruefeUndSetzeLUSDID (nur nachtragbar wenn leer, eindeutig, auditiert)",
	// art ebenso (pruefeUndSetzeArt in der Tür): Ein Wechsel der Art verschiebt die Zeile
	// zwischen zwei Pflichtfeld-Welten. Schüler -> Kollege nähme ihr die LUSD-Bindung und
	// ließe sie beim nächsten Import als Abgänger durchlaufen; Kollege -> Schüler bricht
	// chk_leser_schueler_pflichtfelder (Klasse, Abgängerjahr, Ausweis). Ungeprüft in der
	// Änderung genannt, käme beides als CHECK-500 zurück statt als Auskunft. Erlaubt ist nur der
	// Wechsel zwischen Lehrkraft und LiV; geschrieben wird das Feld sehr wohl, nur nach
	// eigener Prüfung. Test: TestLeserArtAendern (PG).
	"art": "kontrollierter Pfad pruefeUndSetzeArt (nur zwischen Lehrkraft und LiV, nie über die Schüler-Grenze)",
	// email steht überhaupt nicht in `leser`, sondern am Konto (benutzer.email). Sie ist
	// keine Kontaktangabe, sondern der Schlüssel der Anmeldung — geschrieben wird sie
	// deshalb nicht als Spalte dieser Zeile, sondern indem ein Konto entsteht
	// (pruefeSchulEmail + trageKontoNach, internal/api/leser/leser_schul_email.go): nachtragbar,
	// solange keins da ist; danach ist das Feld eine Anzeige und wird in der
	// Benutzerverwaltung geändert. Verworfen wird sie also nie — ein stilles 200 ohne
	// Wirkung gibt es hier nicht, jeder andere Fall kommt als 400 oder 409 zurück.
	// Test: TestSchulEmailNachtragen (PG).
	"email": "eigener Pfad pruefeSchulEmail (Adresse am Konto, nicht an der Leserzeile — nachtragbar, nicht änderbar)",
	// ist_abgaenger setzt mehr als eine Spalte: Abgangsjahr und Abgangszeit gehören dazu, und das
	// Konto der Person schließt oder öffnet sich mit (setzeEhemalig, repository.SetzeEhemalig).
	// Als eine Zuweisung unter anderen bliebe der Zugang eines Ehemaligen offen.
	// Test: TestLeserEhemalig_ZugangEndet (PG).
	"ist_abgaenger": "eigener Pfad setzeEhemalig (Abgangsjahr, Abgangszeit und Konto gehen mit)",
}

// beispielwert liefert einen Wert, den jedes Feld dieses Typs verträgt.
//
// „2010-05-04" ist bewusst für alle Strings gewählt: Geburtsdatum wird geparst
// (leseGeburtsdatum, erwartet JJJJ-MM-TT) und würde bei „x" die Anfrage mit 400 abbrechen —
// der Test hätte dann nichts geprüft und wäre trotzdem an der Zusage unten vorbeigelaufen.
func beispielwert(t reflect.Type) reflect.Value {
	switch t.Kind() {
	case reflect.String:
		return reflect.ValueOf("2010-05-04")
	case reflect.Int:
		return reflect.ValueOf(2030)
	case reflect.Bool:
		return reflect.ValueOf(true)
	default:
		return reflect.Value{}
	}
}

// alleFelderGesetzt baut einen leserAendernAnfrage, in dem jedes Feld belegt ist.
func alleFelderGesetzt(t *testing.T) (*leserAendernAnfrage, []string) {
	t.Helper()

	req := &leserAendernAnfrage{}
	v := reflect.ValueOf(req).Elem()
	typ := v.Type()

	var jsonNamen []string
	for i := 0; i < typ.NumField(); i++ {
		feld := typ.Field(i)
		name := strings.Split(feld.Tag.Get("json"), ",")[0]
		if name == "" || name == "-" {
			continue
		}
		jsonNamen = append(jsonNamen, name)

		if feld.Type.Kind() != reflect.Pointer {
			t.Fatalf("Feld %s ist kein Zeiger — der PATCH unterscheidet „nicht geschickt“ "+
				"von „auf leer gesetzt“ über nil, das muss so bleiben", feld.Name)
		}
		wert := beispielwert(feld.Type.Elem())
		if !wert.IsValid() {
			t.Fatalf("Feld %s hat den Typ %s, für den beispielwert() keinen Wert kennt — "+
				"bitte dort ergänzen, sonst prüft dieser Test das Feld nicht", feld.Name, feld.Type.Elem())
		}
		zeiger := reflect.New(feld.Type.Elem())
		zeiger.Elem().Set(wert)
		v.Field(i).Set(zeiger)
	}
	return req, jsonNamen
}

func TestLeserAendernVerwirftKeinFeld(t *testing.T) {
	req, jsonNamen := alleFelderGesetzt(t)

	w := httptest.NewRecorder()
	b, ok := baueLeserAenderung(w, req)
	if !ok {
		t.Fatalf("baueLeserAenderung hat abgelehnt (HTTP %d): %s", w.Code, w.Body.String())
	}
	// Die Spalten, die die Anweisung setzt (repository.LeserAenderung).
	spalten := b.Spalten()
	geschrieben := func(spalte string) bool {
		return slices.Contains(spalten, spalte)
	}

	// Drei Gegenproben gegen den stillen Nulllauf. Ohne sie wäre der Test auch dann grün,
	// wenn die Reflexion nichts fände oder die Erkennung alles bejahte.
	if len(jsonNamen) < 8 {
		t.Fatalf("nur %d Felder im Request-Typ gefunden — die Reflexion ist kaputt: %v", len(jsonNamen), jsonNamen)
	}
	if !geschrieben("vorname") {
		t.Fatalf("„vorname“ gilt als nicht geschrieben — die Erkennung der SET-Liste ist kaputt.\nGesetzte Spalten: %v", spalten)
	}
	if geschrieben("gibtesnicht") {
		t.Fatal("eine erfundene Spalte gilt als geschrieben — die Erkennung ist zu großzügig")
	}

	var verworfen []string
	for _, name := range jsonNamen {
		if geschrieben(name) {
			continue
		}
		if _, bekannt := nichtInsUpdate[name]; bekannt {
			continue
		}
		verworfen = append(verworfen, name)
	}

	if len(verworfen) > 0 {
		t.Errorf(
			"leserAendernAnfrage nimmt %d Feld(er) entgegen, die in KEINE SET-Zuweisung münden: %s\n"+
				"Das Formular schickt sie, der Server antwortet 200 — und speichert sie nicht.\n"+
				"Entweder das Feld in baueLeserAenderung und in repository.LeserAenderung nennen\n"+
				"oder in nichtInsUpdate eintragen, MIT dem Grund und dem Weg, der stattdessen\n"+
				"zuständig ist. Gesetzte Spalten: %v",
			len(verworfen), strings.Join(verworfen, ", "), spalten)
	}

	// Die Ausnahmeliste darf nicht verwildern.
	vorhanden := map[string]bool{}
	for _, n := range jsonNamen {
		vorhanden[n] = true
	}
	for name := range nichtInsUpdate {
		if !vorhanden[name] {
			t.Errorf("Ausnahme für %q, aber das Feld gibt es in leserAendernAnfrage nicht mehr", name)
		}
	}
}
