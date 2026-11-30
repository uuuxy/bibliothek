package altsoftware

import (
	"context"
	"fmt"
	"time"

	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
	"bibliothek/internal/uebernahme"
)

// Barcodequelle bestimmt, was in buecher_exemplare.barcode_id landet.
type Barcodequelle string

const (
	// BarcodeAltsoftware übernimmt den EAN-13, den das Etikett am Buch trägt: Altsoftwares Spalte
	// Barcode (etikettZiffern), gerechnet aus Exemplar- und Bibliotheksnummer nur, wenn sie
	// fehlt (EtikettBarcode). Das ist der Wert, den der Scanner liest, nicht die daneben
	// gedruckte Exemplarnummer. Der Bestand bleibt damit ohne Neubeklebung scannbar.
	BarcodeAltsoftware Barcodequelle = "altsoftware"
	// BarcodeNeu vergibt B-XXXXX aus der Postgres-Sequenz barcode_seq — dieselbe Quelle,
	// aus der auch die Anwendung ihre Barcodes zieht (internal/repository/barcode_vergabe.go).
	// Damit sind Kollisionen ausgeschlossen, aber alle Bücher brauchen neue Etiketten.
	BarcodeNeu Barcodequelle = "neu"
)

// Optionen steuern den Lauf. Die Vorgaben stehen in OptionenVorgabe.
type Optionen struct {
	Barcodes      Barcodequelle
	BatchGroesse  int // Titel je Transaktion
	SchuljahrEnde int // Jahr, in dem das laufende Schuljahr endet (2026/27 → 2027)
	// LehrkraefteInaktiv legt Lehrkräfte auf aktiv=false. Das ist die Ausnahme, nicht die
	// Vorgabe: Die Ausweis-Abfrage der Omnibox verlangt aktiv=true, eine inaktive
	// Lehrkraft wäre also am Scanner unauffindbar. Den Login sperrt ohnehin schon die
	// Platzhalter-Adresse (siehe schreiber_personen.go).
	LehrkraefteInaktiv bool
	Jetzt              time.Time
}

// OptionenVorgabe liefert die Vorgaben für einen Lauf zum Zeitpunkt jetzt.
//
// Das Schuljahr endet im Sommer: Ab August zählt bereits das nächste Kalenderjahr.
// Dieselbe Auslegung wie im Versetzungslauf, am Kalendertag der Schule.
func OptionenVorgabe(jetzt time.Time) Optionen {
	// Jetzt wird zum Zugangsdatum, wo Altsoftware keins führt, und der Server läuft in UTC.
	jetzt = jetzt.In(schulzeit.Zone())
	return Optionen{
		Barcodes:           BarcodeAltsoftware,
		BatchGroesse:       200,
		SchuljahrEnde:      schulzeit.SchuljahrEnde(jetzt),
		LehrkraefteInaktiv: false,
		Jetzt:              jetzt,
	}
}

// schreiber überträgt einen gelesenen Altbestand nach PostgreSQL.
//
// Die Härtung steckt in internal/uebernahme: ein Savepoint je Datensatz, Postgres-Fehler nach SQLSTATE eingeordnet, Abwertungen
// getrennt von Ausfällen protokolliert.
type schreiber struct {
	db   repository.Datenbank
	prot *uebernahme.Protokoll
	opt  Optionen
}

// newSchreiber baut den Schreiber für einen Übernahmelauf. Eine BatchGroesse von 0
// bedeutet „Vorgabe nehmen" (200) — der Aufrufer muss die Zahl nicht kennen, und eine
// versehentliche 0 legt nicht den ganzen Lauf still.
func newSchreiber(db repository.Datenbank, prot *uebernahme.Protokoll, opt Optionen) *schreiber {
	if opt.BatchGroesse <= 0 {
		opt.BatchGroesse = 200
	}
	if opt.Barcodes == "" {
		opt.Barcodes = BarcodeAltsoftware
	}
	if opt.Jetzt.IsZero() {
		opt.Jetzt = schulzeit.Jetzt()
	}
	return &schreiber{db: db, prot: prot, opt: opt}
}

// PruefeZielbestand bricht ab, wenn schon einmal ein Altsoftware-Import gelaufen ist.
//
// Ein zweiter Lauf legte jeden Titel und jedes Exemplar ein weiteres Mal an: Es gibt keinen
// natürlichen Schlüssel, an dem Postgres das verhindern könnte, und der doppelte Bestand ließe
// sich nur über die Reihenfolge der UUIDs trennen. Deshalb wird vorher gezählt.
func PruefeZielbestand(ctx context.Context, db repository.Datenbank) error {
	var titel, exemplare, schueler int
	err := db.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM buecher_titel      WHERE erweiterte_eigenschaften ? 'altsoftware_id'),
		       (SELECT count(*) FROM buecher_exemplare  WHERE erweiterte_eigenschaften ? 'altsoftware_id'),
		       (SELECT count(*) FROM schueler           WHERE lusd_id LIKE 'altsoftware:%')
	`).Scan(&titel, &exemplare, &schueler)
	if err != nil {
		return fmt.Errorf("konnte den Zielbestand nicht prüfen: %w", err)
	}
	if titel+exemplare+schueler == 0 {
		return nil
	}
	return fmt.Errorf(
		"in der Zieldatenbank stehen bereits %d Titel, %d Exemplare und %d Schüler aus einem "+
			"früheren Altsoftware-Import. Ein zweiter Lauf legt sie ein weiteres Mal an. "+
			"Erst aufräumen (siehe docs/SCRIPTS.md), dann erneut starten",
		titel, exemplare, schueler)
}

// Bericht ist die Bilanz eines vollständigen Laufs.
//
// Gemeldet und Ist werden getrennt geführt und am Ende gegeneinander gehalten: Eine Zahl,
// die niemand gegen die Datenbank geprüft hat, ist keine Bilanz, sondern eine Behauptung.
type Bericht struct {
	Bestand     BestandBericht
	Schlagworte SchlagwortBericht
	Signaturen  SignaturBericht
	Personen    PersonenBericht
	Ausleihen   AusleihBericht
	Fotos       FotoBericht
	// Was nicht mehr läuft oder nicht mehr im Bestand ist, und der Rest.
	Ausgesondert AusgesondertBericht
	Bestellungen BestellungBericht
	Altdaten     AltdatenBericht

	Warnungen int
	Fehler    int
	Abbruch   error
}

// IstVollstaendig sagt, ob jeder Quelldatensatz angekommen ist.
func (b Bericht) IstVollstaendig() bool {
	return b.Abbruch == nil && b.Fehler == 0 && b.Bestand.AbgleichOK && b.Schlagworte.AbgleichOK &&
		b.Signaturen.AbgleichOK && b.Personen.AbgleichOK && b.Ausleihen.AbgleichOK && b.Fotos.AbgleichOK &&
		b.Ausgesondert.AbgleichOK && b.Bestellungen.AbgleichOK && b.Altdaten.AbgleichOK
}

// zaehle liest einen einzelnen Zählwert.
func (s *schreiber) zaehle(ctx context.Context, sql string) (int, error) {
	var n int
	if err := s.db.QueryRow(ctx, sql).Scan(&n); err != nil {
		return 0, fmt.Errorf("eine Zählung schlug fehl: %w", err)
	}
	return n, nil
}
