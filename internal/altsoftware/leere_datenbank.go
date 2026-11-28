package altsoftware

import (
	"context"
	"fmt"

	"bibliothek/internal/repository"
)

// BelegteDatenbankFehler nennt, was schon in der Datenbank steht und deshalb eine Übernahme anhält.
type BelegteDatenbankFehler struct {
	Titel, Exemplare, Schueler, Ausleihen int
}

func (f *BelegteDatenbankFehler) Error() string {
	return fmt.Sprintf("in der datenbank stehen schon %d Titel, %d Exemplare, %d Schüler und %d Ausleihen",
		f.Titel, f.Exemplare, f.Schueler, f.Ausleihen)
}

// PruefeLeereDatenbank lässt eine Übernahme nur in eine Datenbank ohne Bücher, Schüler und
// Ausleihen: Nach einem LUSD-Import legte sie jeden Schüler ein zweites Mal an, neben einem Bestand
// jedes Buch. Konten stören nicht; mit einem beginnt jede Anlage. Mitgezählt wird auch, was im
// Papierkorb liegt. scripts/altsoftware_uebernahme.sh hält an denselben Zahlen an.
func PruefeLeereDatenbank(ctx context.Context, db repository.Datenbank) error {
	var f BelegteDatenbankFehler
	err := db.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM buecher_titel), (SELECT count(*) FROM buecher_exemplare),
		       (SELECT count(*) FROM schueler), (SELECT count(*) FROM ausleihen)`).
		Scan(&f.Titel, &f.Exemplare, &f.Schueler, &f.Ausleihen)
	if err != nil {
		return fmt.Errorf("konnte die Datenbank nicht prüfen: %w", err)
	}
	if f != (BelegteDatenbankFehler{}) {
		return &f
	}
	return nil
}
