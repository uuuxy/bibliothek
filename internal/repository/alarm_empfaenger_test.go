package repository

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// Der Verteiler gilt, wie ein Mailprogramm ihn schreibt: mit Komma, Strichpunkt oder Leerraum. Was keine
// Adresse ist, nähme der Versand nicht an; gespeichert wird es deshalb nicht.
func TestAlarmEmpfaenger(t *testing.T) {
	for _, f := range []struct {
		text           string
		adressen, rest []string
		normal         string
	}{
		{"", nil, nil, ""},
		{" , ;\n", nil, nil, ""},
		{"it@schule.example", []string{"it@schule.example"}, nil, "it@schule.example"},
		{" it@schule.example ,leitung@schule.example ", []string{"it@schule.example", "leitung@schule.example"}, nil, "it@schule.example, leitung@schule.example"},
		{"it@schule.example; leitung@schule.example", []string{"it@schule.example", "leitung@schule.example"}, nil, "it@schule.example, leitung@schule.example"},
		{"it@schule.example leitung@schule.example\nit@schule.example", []string{"it@schule.example", "leitung@schule.example"}, nil, "it@schule.example, leitung@schule.example"},
		{"it@schule.example, IT@schule.example; it@SCHULE.example", []string{"it@schule.example"}, nil, "it@schule.example"},
		{"it@schule.example, leitung", []string{"it@schule.example"}, []string{"leitung"}, ""},
		{"it.schule.example", nil, []string{"it.schule.example"}, ""},
		{"it@, @schule.example", nil, []string{"it@", "@schule.example"}, ""},
		{"<it@schule.example>", nil, []string{"<it@schule.example>"}, ""},
	} {
		adressen, rest := LeseAlarmEmpfaenger(f.text)
		if diff := cmp.Diff(f.adressen, adressen); diff != "" {
			t.Errorf("LeseAlarmEmpfaenger(%q), Adressen (-erwartet +ist):\n%s", f.text, diff)
		}
		if diff := cmp.Diff(f.rest, rest); diff != "" {
			t.Errorf("LeseAlarmEmpfaenger(%q), keine Adresse (-erwartet +ist):\n%s", f.text, diff)
		}
		normal, err := NormalisiereAlarmEmpfaenger(f.text)
		var ungueltig *EinstellungUngueltigFehler
		if normal != f.normal || errors.As(err, &ungueltig) != (len(f.rest) > 0) {
			t.Errorf("NormalisiereAlarmEmpfaenger(%q) = %q, %v, erwartet %q", f.text, normal, err, f.normal)
		}
	}
}
