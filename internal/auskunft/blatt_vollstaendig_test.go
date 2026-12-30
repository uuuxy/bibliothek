package auskunft

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pdftest"
	"bibliothek/internal/pkg/schulzeit"
)

// Die gedruckte Auskunft enthält, was die abgerufene enthält: Die Person bekommt das PDF, nicht
// das JSON.
//
// Die Prüfung hängt am Merkmal, nicht an einer Liste: Es füllt jedes Feld der Auskunft
// (Antwort, per Reflexion) mit einem eigenen Prüfwert, erzeugt daraus das PDF
// und verlangt jeden Wert auf dem Blatt. Ein neues Feld oder ein neuer Teil der Auskunft ist
// damit geprüft, ohne dass jemand diese Prüfung anfasst.
//
// Zeitpunkte prüft es am Datum (TT.MM.JJJJ) in der Schulzeitzone: Jeder liegt auf 23:30 UTC,
// in Berlin also schon am nächsten Tag. Ein Abschnitt, der die Zone des Servers druckt (der
// Container läuft in UTC), nennt den Vortag und fällt auf.
//
// Ein Ja/Nein-Wert ist keinem Prüfwert zuzuordnen: Kippt er, muss sich das Blatt ändern, und zwar in die
// richtige Richtung (jaUndNein). „Dauerleihe“ an jeder gewöhnlichen Ausleihe wäre auch eine Änderung.
//
// Geprüft wird zweimal, mit und ohne die Tage, die fehlen dürfen: Ein Abschnitt, der eine Angabe nur
// neben ihrem Tag druckt, verschweigt eine übernommene Mahnstufe ohne Tag. Zuletzt fehlt alles, was
// fehlen darf; das Blatt entsteht auch dann.
func TestBlatt_DrucktJedeAngabeDerAuskunft(t *testing.T) {
	// Ausnahmen: Pfad → Begründung. Die Angaben der Protokolleinträge (details) sind keine mehr:
	// Das Blatt druckt jeden Schlüssel, den es nicht als Kennung des Programms oder als buchendes
	// Konto führt (internal/repository/protokoll_auskunft.go) — auch einen, den es nicht kennt, wie den
	// Prüfwert hier.
	ausnahmen := map[string]string{}
	ohneTag := map[string]string{
		"ausleihhistorie[].gesucht_grund":    "die Notiz einer Suche, und die trägt immer ihren Tag",
		"schadensfaelle[].stornierungsgrund": "der Grund eines Stornos, und das trägt immer seinen Tag",
	}

	var a Antwort
	w := &pruefwerte{pfade: map[string]bool{}, tage: map[string]reflect.Value{}}
	w.fuelle(t, reflect.ValueOf(&a).Elem(), "")
	// Selbstprobe: Läuft die Reflexion künftig leer, soll die Prüfung auffallen.
	if len(w.erwartet) < 50 || len(w.schalter) < 5 || len(w.tage) < 10 {
		t.Fatalf("Nicht-leer-Garantie: nur %d Angaben, %d Ja/Nein-Werte und %d Tage in der Auskunft gefunden",
			len(w.erwartet), len(w.schalter), len(w.tage))
	}

	drucke := func() string {
		roh, err := ErzeugeBlatt(a, pdf.SchuleInfo{Name: "Testschule", Ort: "Frankfurt"})
		if err != nil {
			t.Fatalf("ErzeugeBlatt: %v", err)
		}
		return strings.Join(pdftest.Texte(t, roh), "\n")
	}
	wirkt := map[string]bool{}
	pruefe := func(stand string, ausnahmen map[string]string) {
		blatt := drucke()
		if !strings.Contains(blatt, "Stammdaten") {
			t.Fatal("Nicht-leer-Garantie: der Leser findet nicht einmal die Überschrift „Stammdaten“")
		}
		for _, e := range w.erwartet {
			_, ausgenommen := ausnahmen[e.pfad]
			if tag, istTag := w.tage[e.pfad]; ausgenommen || istTag && tag.IsNil() {
				continue
			}
			if !strings.Contains(blatt, e.text) {
				t.Errorf("%s: %s steht in der abgerufenen Auskunft, aber nicht auf dem Blatt (Prüfwert %q) — "+
					"drucken (internal/auskunft/blatt.go) oder hier begründet ausnehmen", stand, e.pfad, e.text)
			}
		}
		for _, s := range w.schalter {
			s.feld.SetBool(false)
			beiNein := drucke()
			s.feld.SetBool(true)
			if beiNein == blatt {
				continue
			}
			wirkt[s.pfad] = true
			worte, eigene := jaUndNein[s.pfad]
			if !eigene {
				worte = [2]string{"Ja", "Nein"}
			}
			if !stehtOefter(worte[0], blatt, beiNein) || !stehtOefter(worte[1], beiNein, blatt) {
				t.Errorf("%s: %s steht falsch herum auf dem Blatt, oder seine Worte fehlen in jaUndNein (erwartet bei Ja %q, bei Nein %q)",
					stand, s.pfad, worte[0], worte[1])
			}
		}
	}
	pruefe("mit allen Tagen", ausnahmen)
	for _, tag := range w.tage {
		tag.SetZero()
	}
	pruefe("ohne Tage", ohneTag)
	for _, z := range w.zeiger {
		z.SetZero()
	}
	drucke()
	// Ein Tag darf den Wert überdecken: „storniert am …“ steht statt „bezahlt“.
	for _, s := range w.schalter {
		if !wirkt[s.pfad] {
			t.Errorf("%s steht in der abgerufenen Auskunft, ändert auf dem Blatt aber nichts — "+
				"drucken (internal/auskunft/blatt.go)", s.pfad)
		}
	}
	for _, liste := range []map[string]string{ausnahmen, ohneTag} {
		for pfad := range liste {
			if !w.pfade[pfad] {
				t.Errorf("Ausnahme %q nennt keine Angabe der Auskunft mehr — Eintrag entfernen", pfad)
			}
		}
	}
}

// jaUndNein nennt je Schalter das Wort, das bei Ja, und das, das bei Nein auf dem Blatt steht; leer heißt,
// davon steht nichts da. Wer hier fehlt, steht als „Ja“ und „Nein“ da.
var jaUndNein = map[string][2]string{
	"ausleihhistorie[].ist_fremdrueckgabe":                {"gebracht", ""},
	"ausleihhistorie[].ist_handapparat":                   {"Dauerleihe", ""},
	"schadensfaelle[].ist_bezahlt":                        {"bezahlt", "offen"},
	"schadensersatz_bescheide[].rueckgabe_nach_uebergabe": {"danach", ""},
	"zugangskonto.anfragen[].erledigt":                    {"erledigt", "offen"},
}

// stehtOefter sagt, ob das Wort in a öfter steht als in b; ein leeres ist nicht gefragt.
func stehtOefter(wort, a, b string) bool {
	return wort == "" || strings.Count(a, wort) > strings.Count(b, wort)
}

// pruefwerte füllt die Auskunft und merkt sich, welcher Text wofür auf dem Blatt stehen muss.
type pruefwerte struct {
	n        int
	erwartet []pruefwert
	schalter []schalter
	tage     map[string]reflect.Value // Zeiger auf Zeitpunkte: Angaben, die fehlen dürfen
	zeiger   []reflect.Value          // alle Zeiger auf eine einzelne Angabe
	pfade    map[string]bool
}

type pruefwert struct{ pfad, text string }

type schalter struct {
	pfad string
	feld reflect.Value
}

var (
	zeitTyp     = reflect.TypeOf(time.Time{})
	rohdatenTyp = reflect.TypeOf(json.RawMessage(nil))
)

func (w *pruefwerte) merke(pfad, text string) {
	w.pfade[pfad] = true
	w.erwartet = append(w.erwartet, pruefwert{pfad, text})
}

// fuelle setzt jedes Feld auf einen eigenen Wert: Texte auf „PruefwertNNN", Zeitpunkte auf
// je einen eigenen Tag, Zahlen auf je eine eigene Zahl; Listen bekommen genau einen Eintrag.
func (w *pruefwerte) fuelle(t *testing.T, v reflect.Value, pfad string) {
	t.Helper()
	w.n++
	switch {
	case v.Type() == zeitTyp:
		// Drei Tage Abstand: Der UTC-Tag eines Feldes ist nie der Berliner Tag eines anderen.
		zeitpunkt := time.Date(1990, 1, 1, 23, 30, 0, 0, time.UTC).AddDate(0, 0, 3*w.n)
		v.Set(reflect.ValueOf(zeitpunkt))
		w.merke(pfad, zeitpunkt.In(schulzeit.Zone()).Format(dsgvoDatumFormat))
	case v.Type() == rohdatenTyp:
		wort := fmt.Sprintf("Pruefwert%03d", w.n)
		v.Set(reflect.ValueOf(json.RawMessage(`{"pruefwert":"` + wort + `"}`)))
		w.merke(pfad, wort)
	case v.Kind() == reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		if v.Type().Elem() == zeitTyp {
			w.tage[pfad] = v
		}
		if v.Type().Elem() == zeitTyp || v.Type().Elem().Kind() != reflect.Struct {
			w.zeiger = append(w.zeiger, v)
		}
		w.fuelle(t, v.Elem(), pfad)
	case v.Kind() == reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if f := v.Type().Field(i); f.IsExported() {
				w.fuelle(t, v.Field(i), strings.TrimPrefix(pfad+"."+jsonName(f), "."))
			}
		}
	case v.Kind() == reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		w.fuelle(t, v.Index(0), pfad+"[]")
	case v.Kind() == reflect.String:
		wort := fmt.Sprintf("Pruefwert%03d", w.n)
		v.SetString(wort)
		w.merke(pfad, wort)
	case v.Kind() == reflect.Int:
		// Unter tausend: Darüber trägt eine Anzahl einen Punkt und ein Jahr keinen.
		v.SetInt(int64(700 + w.n))
		w.merke(pfad, fmt.Sprint(700+w.n))
	case v.Kind() == reflect.Bool:
		v.SetBool(true)
		w.pfade[pfad] = true
		w.schalter = append(w.schalter, schalter{pfad, v})
	default:
		t.Fatalf("%s: den Typ %s kennt die Prüfung nicht — in fuelle ergänzen", pfad, v.Type())
	}
}

// jsonName ist der Name des Feldes in der abgerufenen Auskunft.
func jsonName(f reflect.StructField) string {
	if name, _, _ := strings.Cut(f.Tag.Get("json"), ","); name != "" && name != "-" {
		return name
	}
	return f.Name
}
