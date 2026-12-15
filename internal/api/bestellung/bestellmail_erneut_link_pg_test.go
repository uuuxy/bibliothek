package bestellung

import (
	"context"
	"fmt"
	"testing"
	"time"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// Ohne öffentliche Adresse führte ein Link ins Leere: Auch eine Bestellung im Bestätigungsweg
// bekommt beim erneuten Versand keinen, und an ihr wird kein Hash gespeichert.
func TestBaueBestellmailErneut_OhneAdresseKeinLink(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()
	srv := &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}}}
	if a := srv.oeffentlicheAdresse(ctx); a != "" {
		t.Fatalf("Voraussetzung: keine öffentliche Adresse eingestellt, gefunden %q", a)
	}

	haupt := testdaten.LegeLieferantAn(t, pool, fmt.Sprintf("Erneut-Haupt-%d", time.Now().UnixNano()), true)
	var id string
	if err := pool.QueryRow(ctx, `INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, lieferant_id)
		VALUES ('Erneut', 'erneut@example.invalid', $1) RETURNING id`, haupt).Scan(&id); err != nil {
		t.Fatalf("Bestellung anlegen: %v", err)
	}

	daten, err := srv.baueBestellmailErneut(ctx, id, &repository.BestellmailAuftrag{Empfaenger: "erneut@example.invalid"})
	if err != nil {
		t.Fatalf("baueBestellmailErneut: %v", err)
	}
	if daten.Token != "" || daten.LinkGueltigBis != nil {
		t.Errorf("Link in der Mail ohne öffentliche Adresse: Token %q, gültig bis %v", daten.Token, daten.LinkGueltigBis)
	}
	var mitHash bool
	if err := pool.QueryRow(ctx, `SELECT bestaetigungs_token_hash IS NOT NULL FROM bestellungen_verlauf WHERE id = $1`, id).
		Scan(&mitHash); err != nil {
		t.Fatalf("Bestellung lesen: %v", err)
	}
	if mitHash {
		t.Error("die Bestellung hat ohne öffentliche Adresse einen Link-Hash bekommen")
	}

	// Ein Link, der mit der gescheiterten Mail nie ankam, läuft ab: An der Bestellung steht keiner mehr
	// als gültig, und der Bestätigungsblock bleibt.
	var mitLink string
	if err := pool.QueryRow(ctx, `INSERT INTO bestellungen_verlauf
		(lieferant_name, lieferant_email, lieferant_id, bestaetigungs_token_hash, token_gueltig_bis, mail_gescheitert_am)
		VALUES ('Erneut', 'erneut@example.invalid', $1, $2, now() + interval '21 days', now()) RETURNING id`,
		haupt, fmt.Sprintf("hash-erneut-%d", time.Now().UnixNano())).Scan(&mitLink); err != nil {
		t.Fatalf("Bestellung mit Link anlegen: %v", err)
	}
	if _, err := srv.baueBestellmailErneut(ctx, mitLink, &repository.BestellmailAuftrag{Empfaenger: "erneut@example.invalid"}); err != nil {
		t.Fatalf("baueBestellmailErneut: %v", err)
	}
	var gilt, hashDa bool
	if err := pool.QueryRow(ctx, `SELECT token_gueltig_bis > now(), bestaetigungs_token_hash IS NOT NULL
		FROM bestellungen_verlauf WHERE id = $1`, mitLink).Scan(&gilt, &hashDa); err != nil {
		t.Fatalf("Bestellung lesen: %v", err)
	}
	if gilt || !hashDa {
		t.Errorf("nach dem Versand ohne Link: Link gilt %v, Hash da %v; erwartet abgelaufen, Hash da", gilt, hashDa)
	}
}
