package repository

import (
	"fmt"
	"net/mail"
	"slices"
	"strings"
	"unicode"
)

// LeseAlarmEmpfaenger liest die Einstellung alarm_empfaenger: die Adressen, an die der Alarm geht, und was
// keine Adresse ist. Getrennt wird an Komma, Strichpunkt und Leerraum, wie ein Mailprogramm Verteiler
// schreibt; als eine Adresse gelesen, nähme der Versand sie nicht an, und der Alarm erreichte niemanden.
// Dieselbe Adresse in anderer Groß- und Kleinschreibung ist ein Empfänger, wie beim Konto.
func LeseAlarmEmpfaenger(text string) (adressen, keineAdresse []string) {
	trenner := func(r rune) bool { return r == ',' || r == ';' || unicode.IsSpace(r) }
	for _, teil := range strings.FieldsFunc(text, trenner) {
		if gelesen, err := mail.ParseAddress(teil); err != nil || gelesen.Address != teil {
			keineAdresse = append(keineAdresse, teil)
		} else if !slices.ContainsFunc(adressen, func(a string) bool { return strings.EqualFold(a, teil) }) {
			adressen = append(adressen, teil)
		}
	}
	return adressen, keineAdresse
}

// NormalisiereAlarmEmpfaenger prüft die Eingabe und gibt sie in Normalform zurück.
func NormalisiereAlarmEmpfaenger(text string) (string, error) {
	adressen, keineAdresse := LeseAlarmEmpfaenger(text)
	if len(keineAdresse) > 0 {
		return "", &EinstellungUngueltigFehler{Feld: "Alarm-Empfänger",
			Grund: fmt.Sprintf("%q ist keine Mailadresse, erwartet wird etwa „it@schule.de, leitung@schule.de“", keineAdresse[0])}
	}
	return strings.Join(adressen, ", "), nil
}
