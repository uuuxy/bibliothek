// Package druck trägt die Türen des Druck-Centers: die Suche nach einem Titel und die Etiketten
// aller seiner Exemplare oder eines Druckauftrags als PDF, die Liste der Exemplare ohne Etikett
// mit ihrem Zähler, der Vermerk „gedruckt" und sein Rückweg,
// die Etiketten für Schüler, das Design der Ausweise und ein Strichcode als Bild; dazu Listen und
// Zettel, wie eine Seite sie zeigt, als Blatt.
package druck

import "bibliothek/internal/api/tuer"

// Tueren sind die Türen dieses Themas. Sie stehen auf der Basis des Servers und halten sie als
// Zeiger: Datenbank, Anmeldung, Live-Leitung und Uhr gibt es so einmal, für jedes Thema dieselben.
type Tueren struct {
	*tuer.Basis
}
