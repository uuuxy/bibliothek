package bereitschaft

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// Ignoriert wird, was beim Klick auf der Seite stand. Wird aus der Warnung ein kritischer Befund,
// meldet er sich wieder; wird aus dem kritischen eine Warnung, bleibt es dabei.
func TestIgnorierte_Seit(t *testing.T) {
	seit := time.Date(2026, 12, 28, 20, 0, 0, 0, time.UTC)
	ignorierte := Ignorierte{
		"als Warnung":  {Seit: seit, Stufe: StufeWarnung},
		"als kritisch": {Seit: seit, Stufe: StufeKritisch},
	}
	for _, f := range []struct {
		bereich, stufe string
		want           *time.Time
	}{
		{"als Warnung", StufeWarnung, &seit},
		{"als Warnung", StufeKritisch, nil},
		{"als Warnung", StufeOK, nil},
		{"als kritisch", StufeKritisch, &seit},
		{"als kritisch", StufeWarnung, &seit},
		{"als kritisch", StufeOK, nil},
		{"nie ignoriert", StufeKritisch, nil},
	} {
		if diff := cmp.Diff(f.want, ignorierte.Seit(f.bereich, f.stufe)); diff != "" {
			t.Errorf("Seit(%q, %q) (-erwartet +ist):\n%s", f.bereich, f.stufe, diff)
		}
	}
	if got := Ignorierte(nil).Seit("als Warnung", StufeWarnung); got != nil {
		t.Errorf("Seit ohne ignorierte Bereiche = %v, erwartet nil", got)
	}
}

// Ein ignorierter Befund bleibt in der Liste, mit seinem Text; er zählt nur nicht mehr: nicht in
// der Stufe der ganzen Seite und nicht in der Alarm-Mail.
func TestPruefe_IgnorierterBefundBleibtStehenUndZaehltNicht(t *testing.T) {
	const auslagerung = "Auslagerung der Backups"
	lage := lageEingerichtet()
	lage.S3Bucket = ""
	befunde := Pruefe(lage)
	if b := befundZu(t, befunde, auslagerung); b.IgnoriertSeit != nil {
		t.Fatalf("ohne Klick ist der Befund ignoriert seit %v", b.IgnoriertSeit)
	}
	if got := Gesamt(befunde); got != StufeKritisch {
		t.Fatalf("Gesamt = %q, erwartet %q: Der Test misst so nichts", got, StufeKritisch)
	}

	seit := testJetzt
	lage.Ignorierte = Ignorierte{auslagerung: {Seit: seit, Stufe: StufeKritisch}}
	befunde = Pruefe(lage)
	b := befundZu(t, befunde, auslagerung)
	if b.IgnoriertSeit == nil || !b.IgnoriertSeit.Equal(seit) {
		t.Errorf("IgnoriertSeit = %v, erwartet %v", b.IgnoriertSeit, seit)
	}
	if b.Stufe != StufeKritisch || b.Befund == "" {
		t.Errorf("der ignorierte Befund steht mit Stufe %q und Text %q da, erwartet unverändert", b.Stufe, b.Befund)
	}
	if got := Gesamt(befunde); got != StufeOK {
		t.Errorf("Gesamt = %q, erwartet %q: Der einzige Befund ist ignoriert", got, StufeOK)
	}
	if got := AlarmPunkte(NichtIgnorierte(befunde), nil, true); len(got) != 0 {
		t.Errorf("AlarmPunkte = %q, erwartet keine", got)
	}
	if got := len(NichtIgnorierte(befunde)); got != len(befunde)-1 {
		t.Errorf("NichtIgnorierte liefert %d von %d Befunden, erwartet alle bis auf einen", got, len(befunde))
	}
}

// Das Ignorieren endet, sobald der Bereich in Ordnung ist: Kommt der Mangel später wieder, ist er
// neu. Ein Bereich, den es nicht mehr gibt, fällt mit weg.
func TestIgnorierte_Erledigte(t *testing.T) {
	ignorierte := Ignorierte{
		"steht noch":     {Stufe: StufeWarnung},
		"wurde schärfer": {Stufe: StufeWarnung},
		"ist behoben":    {Stufe: StufeKritisch},
		"heißt anders":   {Stufe: StufeWarnung},
	}
	befunde := []Befund{
		{Bereich: "steht noch", Stufe: StufeWarnung},
		{Bereich: "wurde schärfer", Stufe: StufeKritisch},
		{Bereich: "ist behoben", Stufe: StufeOK},
		{Bereich: "nie ignoriert", Stufe: StufeOK},
	}
	want := []string{"heißt anders", "ist behoben"}
	if diff := cmp.Diff(want, ignorierte.Erledigte(befunde)); diff != "" {
		t.Errorf("Erledigte (-erwartet +ist):\n%s", diff)
	}
}

// Ignorieren lässt sich nur, was die Selbstprüfung als Bereich kennt. Die Fehler im Log gehören
// nicht dazu; sie kommen weiter per Mail.
func TestIstBereich(t *testing.T) {
	for name, want := range map[string]bool{
		BereichBackup:              true,
		"Mailversand im Mahnwesen": true,
		"Fehler im Log":            false,
		"":                         false,
	} {
		if got := IstBereich(name); got != want {
			t.Errorf("IstBereich(%q) = %v, erwartet %v", name, got, want)
		}
	}
}
