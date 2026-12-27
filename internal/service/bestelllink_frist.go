package service

import (
	"context"
	"time"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/bestelllink"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

// LadeBestelllinkTage liest die Frist, die ein neuer Bestätigungs-Link bekommt. Lässt sich die
// Einstellung nicht lesen, gilt die Vorgabe: Die Bestellung scheitert daran nicht, und ein Link
// ohne Frist entsteht nicht.
func LadeBestelllinkTage(ctx context.Context, pool db.Pool) int {
	einstellungen, err := repository.NewEinstellungsAbfragen(pool).Lade(ctx)
	if err != nil || einstellungen == nil {
		return bestelllink.TageVorgabe
	}
	return bestelllink.Tage(einstellungen.BestelllinkGueltigkeitTage)
}

// ladeLinkEnde liefert das Ende des Links einer neuen Bestellung. Ohne öffentliche Adresse geht die
// Mail ohne ihn hinaus; er endet dann mit der Bestellung, damit an ihr steht, dass der Händler ihn
// nicht hat (repository.sqlBestelllinkNichtErhalten), und sich dort einer erzeugen lässt.
func ladeLinkEnde(ctx context.Context, pool db.Pool) time.Time {
	jetzt := schulzeit.Jetzt()
	einstellungen, err := repository.NewEinstellungsAbfragen(pool).Lade(ctx)
	if err != nil || einstellungen.AdresseFuerLinks() == "" {
		return jetzt
	}
	return bestelllink.GueltigBis(jetzt, bestelllink.Tage(einstellungen.BestelllinkGueltigkeitTage))
}
