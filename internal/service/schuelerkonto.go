package service

import (
	"context"
	"log/slog"
	"slices"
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

// waehleSchueler wählt unter den Schülern mit dem Nachnamen den, zu dem Vornamen und Klasse passen.
// Als Klasse gilt auch derselbe Zug im Nachbarjahrgang: Nach den Sommerferien steht im
// Verzeichnisdienst schon die neue Klasse, in der Leserdatei bis zum LUSD-Import die alte. Passen
// zwei, gilt der mit genau denselben Vornamen.
func waehleSchueler(vorname, klasse string, kandidaten []repository.AktiverSchueler) (repository.AktiverSchueler, bool) {
	gesucht := vornamenWoerter(vorname)
	if klasse == "" || len(gesucht) == 0 {
		return repository.AktiverSchueler{}, false
	}
	var passend, genau []repository.AktiverSchueler
	for _, k := range kandidaten {
		vornamen := vornamenWoerter(k.Vorname)
		if !lusd.IstKlassenNachbar(klasse, k.Klasse) || !beginntGleich(gesucht, vornamen) {
			continue
		}
		passend = append(passend, k)
		if slices.Equal(gesucht, vornamen) {
			genau = append(genau, k)
		}
	}
	switch {
	case len(passend) == 1:
		return passend[0], true
	case len(genau) == 1:
		return genau[0], true
	}
	return repository.AktiverSchueler{}, false
}

// vornamenWoerter zerlegt Vornamen in der Normalform des Imports in Wörter: „Anna-Lena" und „Anna
// Lena" sind gleich, „Anna" und „Annalena" nicht.
func vornamenWoerter(vorname string) []string {
	return strings.FieldsFunc(repository.NamensteilNorm(vorname), func(z rune) bool { return z == ' ' || z == '-' })
}

// beginntGleich sagt, ob die kürzere der beiden Listen der Anfang der längeren ist: Oft nennt nur
// eine Seite den zweiten Vornamen.
func beginntGleich(a, b []string) bool {
	n := min(len(a), len(b))
	return n > 0 && slices.Equal(a[:n], b[:n])
}
