package repository

import (
	"testing"

	"github.com/jackc/pgx/v5"
)

const testQUpdate = "UPDATE"

func newTitelSchreibLauf() *titelSchreibLauf {
	return &titelSchreibLauf{
		bestand:       NewTitelBestand(),
		geseheneISBN:  map[string]bool{},
		geseheneTitel: map[string]bool{},
	}
}

// Regressionstest für den Dubletten-Bug beim Katalogisat-Import: Die Bestands-CSV
// legt Titel ohne ISBN an. Kommt danach das MAB2-XML mit ISBN, muss der Datensatz
// über den Titel gematcht werden (UPDATE mit ISBN-Nachtrag) — vor dem Fix wurde
// nur über die ISBN gematcht und für jeden CSV-Titel eine Dublette angelegt.
func TestReiheTitelEin_TitelFallbackBeiUnbekannterISBN(t *testing.T) {
	c := newTitelSchreibLauf()
	c.bestand.Merke("", "LMF-Deutschbuch 9", "id-bestand") // aus der Bestands-CSV, ohne ISBN

	batch := &pgx.Batch{}
	ok := reiheTitelEin(batch, Titel{
		Titel: "LMF-Deutschbuch 9", ISBN: "9783060619000", Signatur: "De 9",
	}, c, testQUpdate)

	if !ok {
		t.Fatal("Titel wurde übersprungen, erwartet war ein UPDATE über den Titel-Fallback")
	}
	q := batch.QueuedQueries[0]
	if q.SQL != testQUpdate {
		t.Fatalf("SQL = %q, erwartet UPDATE (Titel-Fallback statt INSERT-Dublette)", q.SQL)
	}
	if q.Arguments[0] != "id-bestand" {
		t.Errorf("Update-ID = %v, erwartet id-bestand", q.Arguments[0])
	}
	if q.Arguments[6] != "9783060619000" {
		t.Errorf("ISBN-Nachtrag fehlt im Update: args = %v", q.Arguments)
	}
}

// Eine Datei mit ISBN-Variante und ISBN-loser Variante desselben Titels darf nur
// einen Insert erzeugen.
func TestReiheTitelEin_InBatchDedupUeberVarianten(t *testing.T) {
	c := newTitelSchreibLauf()
	batch := &pgx.Batch{}

	if ok := reiheTitelEin(batch, Titel{Titel: "Faust", ISBN: "978-1"}, c, testQUpdate); !ok {
		t.Fatal("erster Datensatz muss eingereiht werden")
	}
	if ok := reiheTitelEin(batch, Titel{Titel: "Faust"}, c, testQUpdate); ok {
		t.Error("ISBN-lose Variante desselben Titels muss als In-Batch-Dublette übersprungen werden")
	}
	if ok := reiheTitelEin(batch, Titel{Titel: "Faust", ISBN: "978-1"}, c, testQUpdate); ok {
		t.Error("identische ISBN muss als In-Batch-Dublette übersprungen werden")
	}
	if len(batch.QueuedQueries) != 1 {
		t.Errorf("QueuedQueries = %d, erwartet 1", len(batch.QueuedQueries))
	}
}

// Altsoftware kodiert Anführungszeichen je nach Exportweg unterschiedlich
// (PDF-CSV: `""South Africa"""`, XML: `"South Africa"`). Der Matching-Schlüssel
// muss beide Varianten auf denselben Wert abbilden — sonst legt jeder Import
// eine Dublette an. Der gespeicherte Titel bleibt davon unberührt.
func TestNormalisiereTitelSchluessel(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{`"Kein Bock auf Lernen?"`, "Kein Bock auf Lernen?"},
		{`""Kein Bock auf Lernen?"""`, "Kein Bock auf Lernen?"},
		{`LMF-Green Line - Topic zum country of reference ""South Africa`, "LMF-Green Line - Topic zum country of reference South Africa"},
		{`LMF-"Green Line - Topic zum country of reference "South Africa"`, "LMF-Green Line - Topic zum country of reference South Africa"},
		{"  Faust   Teil 1 ", "Faust Teil 1"},
		{"Faust", "Faust"},
		// Zerlegt wie aus der DNB („a" + U+0308): derselbe Schlüssel wie zusammengesetzt,
		// denn gespeichert wird seit Migration 154 zusammengesetzt.
		{"Anha\u0308nge und Register", "Anh\u00e4nge und Register"},
	}
	for _, tt := range tests {
		if got := NormalisiereTitelSchluessel(tt.in); got != tt.want {
			t.Errorf("NormalisiereTitelSchluessel(%+q) = %+q, erwartet %+q", tt.in, got, tt.want)
		}
	}
}

// Titel, die sich nur in der Anführungszeichen-Kodierung unterscheiden, müssen
// dieselbe Bestandszeile treffen (UPDATE statt INSERT-Dublette).
func TestReiheTitelEin_QuoteVariantenMatchen(t *testing.T) {
	c := newTitelSchreibLauf()
	c.bestand.nachTitel[NormalisiereTitelSchluessel(`"Kein Bock auf Lernen?"`)] = "id-quoted"

	batch := &pgx.Batch{}
	ok := reiheTitelEin(batch, Titel{Titel: `Kein Bock auf Lernen?`}, c, testQUpdate)

	if !ok || batch.QueuedQueries[0].SQL != testQUpdate || batch.QueuedQueries[0].Arguments[0] != "id-quoted" {
		t.Errorf("reiheTitelEin(Quote-Variante) = %v, %v, erwartet UPDATE der bestehenden Zeile", ok, batch.QueuedQueries[0])
	}
}

// ISBN-Match hat Vorrang vor dem Titel-Match: existieren beide, gewinnt die ISBN-Zeile.
func TestReiheTitelEin_ISBNVorTitel(t *testing.T) {
	c := newTitelSchreibLauf()
	c.bestand.nachISBN["978-1"] = "id-isbn"
	c.bestand.nachTitel["Faust"] = "id-titel"

	batch := &pgx.Batch{}
	reiheTitelEin(batch, Titel{Titel: "Faust", ISBN: "978-1"}, c, testQUpdate)

	if q := batch.QueuedQueries[0]; q.SQL != testQUpdate || q.Arguments[0] != "id-isbn" {
		t.Errorf("reiheTitelEin(…) = %q mit %v, erwartet UPDATE auf id-isbn", q.SQL, q.Arguments[0])
	}
}
