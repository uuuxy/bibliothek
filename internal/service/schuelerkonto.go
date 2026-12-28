package service

import (
	"context"
	"log/slog"
	"strings"

	"bibliothek/internal/db"
	"bibliothek/internal/lusd"
	"bibliothek/internal/repository"
)

// FindeSchuelerkonto sucht den aktiven Schüler, den der Verzeichnisdienst der Schule mit Name und
// Klasse nennt; eine gemeinsame Kennung haben er und die Leserdatei nicht. Passt nicht genau einer,
// ist gefunden false: Eine geratene Zuordnung zeigte einem Kind die Bücher eines anderen. Das Log
// nennt dann, wie viele Schüler den Nachnamen tragen.
func FindeSchuelerkonto(ctx context.Context, pool db.Pool, vorname, nachname, klasse string) (schueler repository.AktiverSchueler, gefunden bool, err error) {
	kandidaten, err := repository.FindeAktiveSchueler(ctx, pool, nachname)
	if err != nil {
		return repository.AktiverSchueler{}, false, err
	}
	schueler, gefunden = waehleSchueler(vorname, klasse, kandidaten)
	if !gefunden {
		slog.Info("Schülerkonto: Name und Klasse aus dem Verzeichnisdienst treffen nicht genau einen Schüler",
			"anzahl", len(kandidaten))
	}
	return schueler, gefunden, nil
}

// waehleSchueler wählt unter den Schülern mit dem Nachnamen den einen, zu dem Vornamen und Klasse
// passen; passen zwei, wählt es keinen. Als Klasse gilt auch derselbe Zug im Nachbarjahrgang: Nach
// den Sommerferien steht im Verzeichnisdienst schon die neue Klasse, in der Leserdatei bis zum
// LUSD-Import die alte.
func waehleSchueler(vorname, klasse string, kandidaten []repository.AktiverSchueler) (repository.AktiverSchueler, bool) {
	if klasse == "" {
		return repository.AktiverSchueler{}, false
	}
	var passend []repository.AktiverSchueler
	for _, k := range kandidaten {
		if lusd.IstKlassenNachbar(klasse, k.Klasse) && passenVornamen(vorname, k.Vorname) {
			passend = append(passend, k)
		}
	}
	if len(passend) != 1 {
		return repository.AktiverSchueler{}, false
	}
	return passend[0], true
}

// passenVornamen sagt, ob zwei Angaben dieselben Vornamen meinen, in der Normalform des Imports:
// gleich bis auf Bindestrich oder Leerzeichen, oder eine Seite lässt weitere Vornamen weg („Mia" und
// „Mia Sophie"). „Anna" und „Anna-Lena" sind zwei Namen, wie beim Import.
func passenVornamen(a, b string) bool {
	kurz, lang := repository.NamensteilNorm(a), repository.NamensteilNorm(b)
	if len(kurz) > len(lang) {
		kurz, lang = lang, kurz
	}
	ohneStrich := func(s string) string { return strings.ReplaceAll(s, "-", " ") }
	rest, beginntGleich := strings.CutPrefix(ohneStrich(lang), ohneStrich(kurz))
	return kurz != "" && beginntGleich && (rest == "" || lang[len(kurz)] == ' ')
}
