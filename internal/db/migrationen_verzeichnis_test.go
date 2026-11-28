package db

import (
	"os"
	"path/filepath"
	"testing"
)

// Ohne eine einzige Migrationsdatei hält der Start an. Fehlte der Ordner im Abbild, liefe nach einem
// Update sonst der neue Code auf dem alten Schema, und keine Prüfung sähe es: Die CI startet mit einer
// frischen Datenbank, die aus schema.sql entsteht.
func TestMigrationsverzeichnisOhneDateienIstEinFehler(t *testing.T) {
	fehlend := filepath.Join(t.TempDir(), "migrations")
	if dateien, err := findeMigrationsdateien(fehlend); err == nil {
		t.Errorf("fehlender Ordner: %d Dateien ohne Fehler, erwartet einen Fehler", len(dateien))
	}

	leer := t.TempDir()
	if err := os.WriteFile(filepath.Join(leer, "liesmich.txt"), []byte("keine Migration"), 0o600); err != nil {
		t.Fatal(err)
	}
	if dateien, err := findeMigrationsdateien(leer); err == nil {
		t.Errorf("Ordner ohne SQL-Datei: %d Dateien ohne Fehler, erwartet einen Fehler", len(dateien))
	}
}

// Ein verknüpfter Ordner ist derselbe Ordner: Seine Dateien zählen, in der Folge ihrer Namen.
func TestMigrationsverzeichnisAlsVerknuepfung(t *testing.T) {
	ordner := t.TempDir()
	for _, name := range []string{"002_b.sql", "001_a.sql"} {
		if err := os.WriteFile(filepath.Join(ordner, name), []byte("SELECT 1;"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	verknuepfung := filepath.Join(t.TempDir(), "migrations")
	if err := os.Symlink(ordner, verknuepfung); err != nil {
		t.Fatal(err)
	}
	dateien, err := findeMigrationsdateien(verknuepfung)
	if err != nil {
		t.Fatalf("findeMigrationsdateien: %v", err)
	}
	if len(dateien) != 2 || filepath.Base(dateien[0]) != "001_a.sql" || filepath.Base(dateien[1]) != "002_b.sql" {
		t.Errorf("Dateien = %v, erwartet 001_a.sql vor 002_b.sql", dateien)
	}
}
