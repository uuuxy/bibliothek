package main

import (
	"context"
	"log/slog"
	"os"

	"bibliothek/internal/altsoftware"
	"bibliothek/internal/db"
)

// richteDatenbankEin verbindet die Datenbank, fährt die Migrationen, schreibt die Vorgabe der
// Rechte, legt bei leerer Datenbank den ersten Admin an, übernimmt die Mail-Konfiguration und trägt
// den Bestellungen aus der Übernahme Ladenpreis und Nachlass nach.
func richteDatenbankEin(ctx context.Context, dsn string) *db.Verbindung {
	slog.Info("Establishing database connection pool...")
	verbindung, err := db.Verbinde(ctx, dsn)
	if err != nil {
		slog.Error("Database connection pool failed", "fehler", err)
		os.Exit(1)
	}
	slog.Info("Database connection pool successfully initialized.")

	slog.Info("Running database migrations...")
	if err := verbindung.FuehreMigrationenAus(ctx, "migrations"); err != nil {
		slog.Error("Database migration failed", "fehler", err)
		os.Exit(1)
	}

	slog.Info("Initializing role permissions...")
	if err := verbindung.SchreibeRechteVorgabe(ctx); err != nil {
		slog.Error("Database permission initialization failed", "fehler", err)
		os.Exit(1)
	}

	slog.Info("Bootstrapping initial admin (if database is empty)...")
	if err := verbindung.LegeErstenAdminAn(ctx); err != nil {
		slog.Error("Admin bootstrapping failed", "fehler", err)
		os.Exit(1)
	}

	// Muss vor dem ersten Versand laufen: Übernimmt die Zugangsdaten für SMTP aus der Umgebung in die
	// Datenbank, solange dort die Vorgabe des Schemas steht. Danach gilt die Konfiguration aus der
	// Oberfläche; ohne diese Übernahme gingen die Mahnungen nach dem Umstieg an localhost:1025. Die
	// Meldung kommt nur, wenn wirklich übernommen wurde, sonst stünde sie bei jedem Start da.
	slog.Info("Prüfe gespeicherte SMTP-Konfiguration...")
	if err := verbindung.UebernimmMailKonfig(ctx); err != nil {
		slog.Error("Übernahme der Mail-Konfiguration fehlgeschlagen", "fehler", err)
		os.Exit(1)
	}

	// Ein Fehler hält den Start nicht an: Die Bestellungen behalten ihre Preise nach Rabatt, und der
	// nächste Start versucht es wieder. Die Meldung kommt nur, wenn nachgetragen wurde.
	if n, err := altsoftware.TrageBestellpreiseNach(ctx, verbindung.Pool); err != nil {
		slog.Error("Preise der übernommenen Bestellungen nicht nachgetragen", "fehler", err)
	} else if n > 0 {
		slog.Info("Preise der übernommenen Bestellungen nachgetragen", "bestellungen", n)
	}

	return verbindung
}
