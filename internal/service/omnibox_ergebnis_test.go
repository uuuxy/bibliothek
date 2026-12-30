package service

import (
	"reflect"
	"testing"
)

// Jede Angabe eines Ergebnisses der Ausleihe kommt unter demselben Namen in der Antwort der Omnibox an.
// Fehlte eine, bliebe es still: Der Dienst meldet sie, und die Theke erfährt sie nie.
func TestOmniboxErgebnisAus_NimmtJedeAngabeMit(t *testing.T) {
	var quelle AusleihErgebnis
	von := reflect.ValueOf(&quelle).Elem()
	for i := range von.NumField() {
		switch feld := von.Field(i); feld.Kind() {
		case reflect.String:
			feld.SetString(von.Type().Field(i).Name)
		case reflect.Bool:
			feld.SetBool(true)
		case reflect.Int:
			feld.SetInt(int64(i + 1))
		case reflect.Pointer:
			feld.Set(reflect.New(feld.Type().Elem()))
		default:
			t.Fatalf("%s: für %s hat dieser Test keinen Wert", von.Type().Field(i).Name, feld.Kind())
		}
	}
	nach := reflect.ValueOf(OmniboxErgebnisAus(&quelle)).Elem()
	for i := range von.NumField() {
		name := von.Type().Field(i).Name
		if feld := nach.FieldByName(name); !feld.IsValid() || feld.Interface() != von.Field(i).Interface() {
			t.Errorf("%s kommt nicht in der Antwort der Omnibox an", name)
		}
	}
}
