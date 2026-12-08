package tuer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"time"

	"bibliothek/internal/apierrors"
	"bibliothek/internal/pkg/kennung"
	"bibliothek/internal/service"

	"github.com/go-playground/validator/v10"
)

// Pruefer prüft die Felder einer Anfrage nach ihren validate-Tags. Es gibt nur diesen einen:
// validator.New() legt bei jedem Aufruf einen eigenen Cache der Regeln an.
var Pruefer = newPruefer()

// regelUUIDOderLeer verlangt eine UUID oder nichts. Eine Kennung, die als UUID in die Datenbank
// geht, muss eine sein, sonst kommt `invalid input syntax for type uuid` (22P02) als 500
// zurück; uuid_eingaben_test.go hält das an jeder Tür. Leer bleibt erlaubt, weil die Türen „…
// fehlt“ selbst melden und optionale Felder von der Oberfläche auch als "" kommen; das
// eingebaute `uuid` kann das nicht, `omitempty,uuid` weist einen *string, der auf "" zeigt, mit
// 400 ab.
//
// Am Feld steht `validate:"omitempty,uuid_oder_leer"`, an einer Liste
// `validate:"omitempty,dive,required,uuid_oder_leer"`: Ohne `required` ginge ein leeres Element
// durch. Braucht die Tür die Kennung und meldet ihr Fehlen nicht selbst, steht am Feld
// `validate:"required,uuid_oder_leer"`; sonst erreicht "" die Datenbank.
const regelUUIDOderLeer = "uuid_oder_leer"

func newPruefer() *validator.Validate {
	v := validator.New()
	// Die Meldung nennt ein Feld so, wie die Anfrage es schickt.
	v.RegisterTagNameFunc(func(feld reflect.StructField) string {
		name, _, _ := strings.Cut(feld.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			return feld.Name
		}
		return name
	})
	if err := v.RegisterValidation(regelUUIDOderLeer, func(fl validator.FieldLevel) bool {
		wert := fl.Field().String()
		return wert == "" || kennung.IstUUID(wert)
	}); err != nil {
		panic(err)
	}
	return v
}

// Pruefmeldung macht aus dem Fehler der Prüfung einen Satz für die Oberfläche. Sie nennt das
// erste abgelehnte Feld mit seinem Pfad in der Anfrage, in einer Liste mit der Stelle
// (items[1].titel_id), und sagt, was dort stehen muss (M3, Text fields: „error text should
// describe how to avoid the error").
func Pruefmeldung(err error) string {
	f, ok := abgelehnteRegel(err)
	if !ok {
		return apierrors.MeldungAnfrageUnlesbar
	}
	feld := "„" + pfadInDerAnfrage(f) + "“"
	switch f.Tag() {
	case "required":
		return "Bitte das Feld " + feld + " ausfüllen"
	case regelUUIDOderLeer, "uuid":
		return "Ungültige Kennung im Feld " + feld
	case "email":
		return fmt.Sprintf("„%v“ ist keine E-Mail-Adresse", f.Value())
	case "oneof":
		return "Im Feld " + feld + " ist nur einer dieser Werte möglich: " + strings.ReplaceAll(f.Param(), " ", ", ")
	case "min", "max":
		return grenzmeldung(f, feld)
	}
	return fmt.Sprintf("Das Feld %s ist ungültig", feld)
}

// abgelehnteRegel liefert die erste verletzte Regel; ok ist false, wenn err kein Fehler der
// Prüfung ist.
func abgelehnteRegel(err error) (validator.FieldError, bool) {
	var fehler validator.ValidationErrors
	if !errors.As(err, &fehler) || len(fehler) == 0 {
		return nil, false
	}
	return fehler[0], true
}

// pfadInDerAnfrage nennt das Feld der Regel f mit seinem Pfad in der Anfrage, in einer Liste mit
// der Stelle (items[1].titel_id).
func pfadInDerAnfrage(f validator.FieldError) string {
	// Bei einer Anfrage mit eigenem Typ beginnt der Pfad mit dessen Namen, den die Anfrage nicht
	// kennt; einer anonymen Struktur fehlt er. Der Typ heißt in beiden Pfaden gleich, ein Feld
	// nicht (JSON-Name gegen Go-Name).
	pfad := f.Namespace()
	if typ, rest, gefunden := strings.Cut(pfad, "."); gefunden && strings.HasPrefix(f.StructNamespace(), typ+".") {
		return rest
	}
	return pfad
}

// antworteUngueltig lehnt eine Anfrage ab, deren Felder ihre Regeln verletzen (400). Die Antwort
// nennt das Feld, damit die Oberfläche den Satz dort zeigt; ins Log geht die Ursache, nicht der
// abgelehnte Wert.
func antworteUngueltig(w http.ResponseWriter, err error) {
	pfad := ""
	if f, ok := abgelehnteRegel(err); ok {
		pfad = pfadInDerAnfrage(f)
	}
	apierrors.AntworteFeldFehler(w, http.StatusBadRequest, pfad, Pruefmeldung(err), err)
}

// grenzmeldung nennt die Grenze aus min oder max: bei einer Liste die Zahl der Einträge, sonst
// den Wert.
func grenzmeldung(f validator.FieldError, feld string) string {
	liste := f.Kind() == reflect.Slice || f.Kind() == reflect.Array || f.Kind() == reflect.Map
	switch {
	case liste && f.Tag() == "min":
		return fmt.Sprintf("Das Feld %s braucht mindestens %s Einträge", feld, f.Param())
	case liste:
		return fmt.Sprintf("Das Feld %s hat höchstens %s Einträge", feld, f.Param())
	case f.Tag() == "min":
		return fmt.Sprintf("Das Feld %s muss mindestens %s sein", feld, f.Param())
	}
	return fmt.Sprintf("Das Feld %s darf höchstens %s sein", feld, f.Param())
}

// LeseUUIDParameter liest einen Parameter der Adresse, der eine UUID sein muss. Leer bleibt
// leer; ein anderer Wert, der keine UUID ist, wird ein Bedienfehler mit Meldung statt eines 500
// aus Postgres.
func LeseUUIDParameter(r *http.Request, name string) (string, error) {
	wert := r.URL.Query().Get(name)
	if wert != "" && !kennung.IstUUID(wert) {
		return "", apierrors.BadRequest(fmt.Sprintf("In der Adresse ist „%s“ keine gültige Kennung", name), nil)
	}
	return wert, nil
}

// LeseUUIDListe liest einen Parameter der Adresse mit Kennungen, durch Komma getrennt. Leere Teile
// fallen weg, ein fehlender Parameter ist eine leere Liste; ein Teil, der keine UUID ist, wird ein
// Bedienfehler mit Meldung statt eines 500 aus Postgres. Was eine leere Liste bedeutet, entscheidet
// die Tür.
func LeseUUIDListe(q url.Values, name string) ([]string, error) {
	var ids []string
	for _, teil := range strings.Split(q.Get(name), ",") {
		id := strings.TrimSpace(teil)
		if id == "" {
			continue
		}
		if !kennung.IstUUID(id) {
			return nil, apierrors.BadRequest(fmt.Sprintf("„%s“ ist keine gültige Kennung", id), nil)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// maxRumpfJSON ist die Grenze für den Rumpf einer JSON-Anfrage. Der größte ist das Ausweisfoto
// als Base64, gut 1 MB; Listen wie die Etiketten eines ganzen Bestands bleiben darunter. Der
// Decoder hält etwa das Dreifache des Rumpfs im Speicher, eine Anfrage also höchstens rund 16 MB.
// Die Grenze aller Anfragen (100 MB) gilt den Dateien der Importe.
const maxRumpfJSON = 5 << 20

// begrenzterDecoder liest den Rumpf der Anfrage, höchstens maxRumpfJSON.
func begrenzterDecoder(w http.ResponseWriter, r *http.Request) *json.Decoder {
	r.Body = http.MaxBytesReader(w, r.Body, maxRumpfJSON)
	return json.NewDecoder(r.Body)
}

// DekodiereRumpf liest den JSON-Rumpf der Anfrage in das Ziel, höchstens maxRumpfJSON. Eine Tür
// liest ihren Rumpf hierüber oder über LeseAnfrage: Ein eigener Decoder am Rumpf hätte die Grenze
// nicht (rumpfgrenze_ratsche_test.go).
func DekodiereRumpf(w http.ResponseWriter, r *http.Request, ziel any) error {
	return begrenzterDecoder(w, r).Decode(ziel)
}

// LeseFreiwilligeAnfrage liest einen Rumpf, den eine Tür nicht verlangt, wie LeseAnfrage; ohne
// Rumpf bleibt ziel, wie es ist. Ob einer kommt, sagt erst das Lesen: Bei HTTP/2 oder chunked steht
// keine Länge im Kopf (ContentLength -1), und eine Prüfung auf > 0 verwürfe den Rumpf still.
func LeseFreiwilligeAnfrage[T any](w http.ResponseWriter, r *http.Request, ziel *T) bool {
	if r.Body == nil || r.ContentLength == 0 {
		return true
	}
	if err := DekodiereRumpf(w, r, ziel); err != nil {
		if errors.Is(err, io.EOF) {
			return true
		}
		AntworteUnlesbar(w, err)
		return false
	}
	if err := Pruefer.Struct(ziel); err != nil {
		antworteUngueltig(w, err)
		return false
	}
	return true
}

// AntworteUnlesbar antwortet auf einen Rumpf, der sich nicht lesen ließ: mit 413 und der Grenze,
// wenn er zu groß war, sonst mit 400.
func AntworteUnlesbar(w http.ResponseWriter, err error) {
	var zuGross *http.MaxBytesError
	if errors.As(err, &zuGross) {
		apierrors.AntworteFehlerMitMeldung(w, http.StatusRequestEntityTooLarge, meldungAnfrageZuGross(), err)
		return
	}
	apierrors.AntworteFehlerMitMeldung(w, http.StatusBadRequest, apierrors.MeldungAnfrageUnlesbar, err)
}

// meldungAnfrageZuGross nennt die Grenze eines JSON-Rumpfs.
func meldungAnfrageZuGross() string {
	return fmt.Sprintf("Die Anfrage ist zu groß. Möglich sind höchstens %d MB.", maxRumpfJSON>>20)
}

// LeseAnfrageStreng liest wie LeseAnfrage, lehnt aber ein Feld, das das Ziel nicht kennt, mit
// 400 ab, statt es still zu verwerfen.
//
// Nicht jede Tür liest streng: Das Anlegen eines Titels etwa bekommt die ganze Maske samt
// `id`, die nur der Server vergibt; dort brächte Strenge nur ein 400. Schreibt eine Tür dagegen
// nur die genannten Felder (Leser, Titel) oder entsteht der Rumpf aus einer geschlossenen Liste
// benannter Schlüssel, wie bei den Kategorien der Einstellungen, ist ein unbekanntes Feld
// immer ein Fehler. Ohne Strenge verschwände es still, und die Oberfläche
// meldete „gespeichert“: 200 trotz Datenverlust, die teuerste Klasse von Fehlern im Projekt.
func LeseAnfrageStreng[T any](w http.ResponseWriter, r *http.Request, ziel *T) bool {
	dec := begrenzterDecoder(w, r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(ziel); err != nil {
		AntworteUnlesbar(w, err)
		return false
	}
	if err := Pruefer.Struct(ziel); err != nil {
		antworteUngueltig(w, err)
		return false
	}
	return true
}

// LeseAnfrage liest den JSON-Rumpf der Anfrage in das Ziel und prüft seine Felder. Bei einem
// Fehler hat sie die Antwort (400) schon geschrieben und liefert false. Ein Feld, das das Ziel
// nicht kennt, verwirft sie still; wo das nicht genügt, gilt LeseAnfrageStreng.
func LeseAnfrage[T any](w http.ResponseWriter, r *http.Request, ziel *T) bool {
	if err := DekodiereRumpf(w, r, ziel); err != nil {
		AntworteUnlesbar(w, err)
		return false
	}
	if err := Pruefer.Struct(ziel); err != nil {
		antworteUngueltig(w, err)
		return false
	}
	return true
}

// PruefeFristObergrenze weist eine Frist von Hand hinter service.LetzteFristVonHand ab (400) und
// nennt das späteste mögliche Datum.
func PruefeFristObergrenze(frist, jetzt time.Time) error {
	if grenze := service.LetzteFristVonHand(jetzt); frist.After(grenze) {
		return apierrors.BadRequest(fmt.Sprintf("Das Rückgabedatum liegt zu weit in der Zukunft. Möglich ist höchstens der %s.",
			grenze.Format(DatumsformatDE)), nil)
	}
	return nil
}
