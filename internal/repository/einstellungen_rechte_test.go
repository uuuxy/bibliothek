package repository

import (
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// Jedes Feld nennt das Recht, das sein Speichern verlangt. Ein Feld ohne Kennzeichen hinge an
// keinem Recht, und PUT /api/einstellungen schriebe es für jeden, den die Route hereinlässt.
func TestEinstellungenPatch_JedesFeldNenntEinRechtDerEinstellungen(t *testing.T) {
	typ := reflect.TypeFor[EinstellungenPatch]()
	for i := range typ.NumField() {
		feld := typ.Field(i)
		switch recht := feld.Tag.Get("recht"); recht {
		case "manage_school_settings", "manage_settings":
		default:
			t.Errorf("%s: recht %q, erwartet manage_school_settings oder manage_settings", feld.Name, recht)
		}
	}
}

func TestEinstellungenPatch_RechteNenntJedesRechtEinmal(t *testing.T) {
	frist, name, adresse := 14, "Schule", "https://bibliothek.example"
	patch := EinstellungenPatch{FristBuchTage: &frist, SchuleName: &name, OeffentlicheAdresse: &adresse}
	if diff := cmp.Diff([]string{"manage_school_settings", "manage_settings"}, patch.Rechte()); diff != "" {
		t.Errorf("Rechte (-soll +ist):\n%s", diff)
	}
	if rechte := (&EinstellungenPatch{}).Rechte(); len(rechte) != 0 {
		t.Errorf("leerer Patch verlangt %v", rechte)
	}
}
