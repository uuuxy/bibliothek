package katalogdienste

import "testing"

// Das Anlegen über die ISBN und der Abgleich der Angaben lesen das Jahr nach dieser einen Regel.
func TestErscheinungsjahr(t *testing.T) {
	faelle := []struct {
		jahr     string
		erwartet int // 0 = keins
	}{
		{"2021", 2021},
		{"2021-", 2021},
		{"1001", 1001},
		{"2099", 2099},
		{"", 0},
		{"c2021", 0},
		{"1000", 0},
		{"2100", 0},
	}
	for _, f := range faelle {
		got := (&MetadatenErgebnis{Jahr: f.jahr}).Erscheinungsjahr()
		switch {
		case f.erwartet == 0 && got != nil:
			t.Errorf("Erscheinungsjahr(%q) = %d, erwartet keins", f.jahr, *got)
		case f.erwartet != 0 && (got == nil || *got != f.erwartet):
			t.Errorf("Erscheinungsjahr(%q) = %v, erwartet %d", f.jahr, got, f.erwartet)
		}
	}
}
