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
// der Stufe der ganzen Seite und nicht in der Alarm-Mail, eine Warnung so wenig wie ein kritischer.
func TestPruefe_IgnorierterBefundBleibtStehenUndZaehltNicht(t *testing.T) {
	for _, f := range []struct {
		bereich, stufe string
		aendere        func(*Lage)
	}{
		{"Auslagerung der Backups", StufeKritisch, func(l *Lage) { l.S3Bucket = "" }},
		{"Demo-Daten", StufeWarnung, func(l *Lage) { l.DemoSchueler = zahl(2000) }},
	} {
		lage := lageEingerichtet()
		f.aendere(&lage)
		befunde := Pruefe(lage)
		if b := befundZu(t, befunde, f.bereich); b.IgnoriertSeit != nil {
			t.Fatalf("%s: ohne Klick ignoriert seit %v", f.bereich, b.IgnoriertSeit)
		}
		if got := Gesamt(befunde); got != f.stufe {
			t.Fatalf("%s: Gesamt = %q, erwartet %q: Der Test misst so nichts", f.bereich, got, f.stufe)
		}

		lage.Ignorierte = Ignorierte{f.bereich: {Seit: testJetzt, Stufe: f.stufe}}
		befunde = Pruefe(lage)
		b := befundZu(t, befunde, f.bereich)
		if b.IgnoriertSeit == nil || !b.IgnoriertSeit.Equal(testJetzt) {
			t.Errorf("%s: IgnoriertSeit = %v, erwartet %v", f.bereich, b.IgnoriertSeit, testJetzt)
		}
		if b.Stufe != f.stufe || b.Befund == "" {
			t.Errorf("%s steht mit Stufe %q und Text %q da, erwartet unverändert", f.bereich, b.Stufe, b.Befund)
		}
		if got := Gesamt(befunde); got != StufeOK {
			t.Errorf("%s: Gesamt = %q, erwartet %q: Der einzige Befund ist ignoriert", f.bereich, got, StufeOK)
		}
		if got := AlarmPunkte(NichtIgnorierte(befunde), nil, true); len(got) != 0 {
			t.Errorf("%s: AlarmPunkte = %q, erwartet keine", f.bereich, got)
		}
		if got := len(NichtIgnorierte(befunde)); got != len(befunde)-1 {
			t.Errorf("%s: NichtIgnorierte liefert %d von %d Befunden, erwartet alle bis auf einen", f.bereich, got, len(befunde))
		}
	}
}

// Ignoriert wird der Bereich, nicht der einzelne Mangel: Fehlt erst der Schlüssel und danach das
// Backup selbst, bleibt „Nächtliches Backup“ still.
func TestPruefe_IgnoriertIstDerGanzeBereich(t *testing.T) {
	lage := lageEingerichtet()
	lage.Ignorierte = Ignorierte{BereichBackup: {Seit: testJetzt, Stufe: StufeKritisch}}
	lage.BackupSchluesselGesetzt = false
	ohneSchluessel := befundZu(t, Pruefe(lage), BereichBackup)
	lage.BackupSchluesselGesetzt, lage.LetztesBackup = true, nil
	ohneBackup := befundZu(t, Pruefe(lage), BereichBackup)
	if ohneSchluessel.Befund == ohneBackup.Befund || ohneBackup.Stufe != StufeKritisch {
		t.Fatalf("zweimal derselbe Mangel (%q) oder nicht kritisch: Der Test misst so nichts", ohneBackup.Befund)
	}
	if ohneSchluessel.IgnoriertSeit == nil || ohneBackup.IgnoriertSeit == nil {
		t.Errorf("ignoriert seit %v und %v, erwartet beide Male gesetzt", ohneSchluessel.IgnoriertSeit, ohneBackup.IgnoriertSeit)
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
