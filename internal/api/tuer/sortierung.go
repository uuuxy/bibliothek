package tuer

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"bibliothek/internal/apierrors"
	"bibliothek/internal/repository"
)

// LeseSortierung liest Spalte und Richtung einer sortierbaren Liste aus ?sortierung= und
// ?richtung=. erlaubt sind die Spalten der Liste, vorgabe sagt in der Meldung, was „leer“ heißt.
//
// Eine unbekannte Spalte ist ein 400 und keine stille Vorgabe: Die Liste käme nach irgendetwas
// geordnet zurück, die Oberfläche zeigte ihren Pfeil an der geklickten Spalte, und niemand
// erführe, dass beides nicht zusammenpasst. Die Meldung nennt die erlaubten Werte.
func LeseSortierung(r *http.Request, erlaubt []string, vorgabe string) (repository.Sortierung, *apierrors.Fehler) {
	spalte := strings.TrimSpace(r.URL.Query().Get("sortierung"))
	richtung := strings.TrimSpace(r.URL.Query().Get("richtung"))
	if spalte != "" && !slices.Contains(erlaubt, spalte) {
		return repository.Sortierung{}, apierrors.BadRequest(fmt.Sprintf(
			"Die Sortierung „%s“ gibt es nicht. Möglich sind %s oder leer für %s.",
			spalte, strings.Join(erlaubt, ", "), vorgabe), errors.New("unbekannte sortierspalte"))
	}
	// „ab“ oder leer/„auf“: Ein dritter Wert ist ein Tippfehler des Aufrufers und bekommt dieselbe
	// Antwort wie eine unbekannte Spalte.
	if richtung != "" && richtung != "auf" && richtung != "ab" {
		return repository.Sortierung{}, apierrors.BadRequest(fmt.Sprintf(
			"Die Richtung „%s“ gibt es nicht. Möglich sind auf und ab.", richtung),
			errors.New("unbekannte sortierrichtung"))
	}
	return repository.Sortierung{Spalte: spalte, Absteigend: richtung == "ab"}, nil
}
