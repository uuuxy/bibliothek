package tuer

import (
	"context"

	"bibliothek/internal/db"
	"bibliothek/internal/pdf"
	"bibliothek/internal/repository"
)

// SchuleAus liefert Name und Anschrift der Schule für den Kopf eines Briefs. Jede Tür, die
// einen Brief druckt oder verschickt, nimmt sie von hier, damit alle Briefe denselben Kopf
// tragen.
func SchuleAus(e *repository.SystemEinstellungen) pdf.SchuleInfo {
	return pdf.SchuleInfo{Name: e.SchuleName, Strasse: e.SchuleStrasse, PLZ: e.SchulePLZ, Ort: e.SchuleOrt}
}

// LadeSchule liest Name und Anschrift der Schule für eine Tür, die sonst keine Einstellung braucht.
func LadeSchule(ctx context.Context, datenbank db.Pool) (pdf.SchuleInfo, error) {
	einstellungen, err := repository.NewEinstellungsAbfragen(datenbank).Lade(ctx)
	if err != nil {
		return pdf.SchuleInfo{}, err
	}
	return SchuleAus(einstellungen), nil
}
