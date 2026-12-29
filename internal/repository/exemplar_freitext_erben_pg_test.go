package repository_test

import (
	"context"
	"fmt"
	"testing"

	"bibliothek/internal/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Ein neues Exemplar erbt den Standort und den Hinweis, die alle Exemplare seines Titels im Bestand
// tragen (repository.sqlGeerbteTexte), jeden für sich. Ein Exemplar kommt auf drei Wegen zu einem
// vorhandenen Titel; jede Ausgangslage läuft deshalb über jeden Weg.

// erbTitel ist ein Titel der Probe: Die Wege finden ihn über Kennung, Namen oder ISBN.
type erbTitel struct{ id, name, isbn string }

// erbWeg legt zwei neue Exemplare an einem vorhandenen Titel an.
type erbWeg struct {
	name       string
	legeZweiAn func(t *testing.T, pool *pgxpool.Pool, titel erbTitel)
}

func erbWege() []erbWeg {
	ctx := context.Background()
	return []erbWeg{
		{"Bestand in der Titelmaske erhöht", func(t *testing.T, pool *pgxpool.Pool, titel erbTitel) {
			repo := repository.NewTitelAbfragen(pool)
			buecher, err := repo.LadeTitelNachIDs(ctx, []string{titel.id})
			if err != nil || len(buecher) != 1 {
				t.Fatalf("Titel lesen: %v, %d Titel", err, len(buecher))
			}
			gesehen := buecher[0].Bestand
			if err := repo.AendereTitel(ctx, titel.id, buecher[0], nil,
				&repository.Bestandsangabe{Soll: gesehen + 2, Gesehen: &gesehen}, nil); err != nil {
				t.Fatalf("Bestand erhöhen: %v", err)
			}
		}},
		{"Listenimport mit Stückzahl", func(t *testing.T, pool *pgxpool.Pool, titel erbTitel) {
			if _, err := repository.NewTitelAbfragen(pool).
				SchreibeTitelStapel(ctx, []repository.KatalogTitel{{ISBN: titel.isbn, Bestand: 2}}); err != nil {
				t.Fatalf("Listenimport: %v", err)
			}
		}},
		{"Bestellung", func(t *testing.T, pool *pgxpool.Pool, titel erbTitel) {
			svc := service.NewBestellDienst(&db.Verbindung{Pool: pool}, repository.NewKatalogAbfragen(pool))
			testdaten.LegeInWarenkorb(t, pool, mitteltopf.Land, 2, titel.id)
			if _, err := svc.LegeAn(ctx, service.BestellAuftrag{
				Mittel:      mitteltopf.Land,
				LieferantID: testdaten.LegeLieferantAn(t, pool, "Händler "+titel.isbn, false),
				Positionen:  []service.BestellAuftragPosition{{TitelID: titel.id, Menge: 2, Preis: 1000, MitVorabBarcode: true}},
			}); err != nil {
				t.Fatalf("Bestellung: %v", err)
			}
		}},
	}
}

// erbLage ist der Titel vor dem neuen Exemplar: die Werte seiner Exemplare im Bestand
// („" = keiner), mitRand dazu ein ausgesondertes im „Keller" und ein bestelltes ohne Wert.
type erbLage struct {
	name      string
	imBestand []string
	mitRand   bool
	erbe      string
}

// erbSpalten sind die beiden Texte am Exemplar. Trägt der eine einen Wert, bleibt der andere leer: So
// fällt auf, wer sie vertauscht.
var erbSpalten = []struct{ spalte, andere string }{{"standort", "hinweis"}, {"hinweis", "standort"}}

func TestExemplarFreitext_NeuesExemplarErbt(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()

	// Ein Nachbar mit eigenen Werten: Die Regel liest nur die Exemplare des eigenen Titels.
	nachbar := testdaten.LegeTitelMitSignaturAn(t, pool, "Nachbar im Keller", "Ju Nac")
	for i := range 2 {
		id := testdaten.LegeExemplarAn(t, pool, nachbar, fmt.Sprintf("ERB-NACHBAR-%d", i), true, "")
		if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET standort = 'Keller', hinweis = 'Keller' WHERE id = $1`, id); err != nil {
			t.Fatalf("Nachbar: %v", err)
		}
	}

	lagen := []erbLage{
		{"alle tragen denselben", []string{"Regal 11", "Regal 11"}, false, "Regal 11"},
		{"eines trägt keinen", []string{"Regal 11", ""}, false, "(NULL)"},
		{"zwei verschiedene", []string{"Regal 11", "Lehrerschrank"}, false, "(NULL)"},
		{"kein Exemplar im Bestand", nil, false, "(NULL)"},
		{"ausgesonderte und bestellte zählen nicht", []string{"Regal 11"}, true, "Regal 11"},
	}
	nr := 0
	for _, weg := range erbWege() {
		for _, lage := range lagen {
			for _, s := range erbSpalten {
				nr++
				titel := erbTitel{name: fmt.Sprintf("Erbprobe %d", nr), isbn: fmt.Sprintf("978999400%04d", nr)}
				t.Run(weg.name+"/"+s.spalte+"/"+lage.name, func(t *testing.T) {
					if err := pool.QueryRow(ctx, `INSERT INTO buecher_titel (titel, autor, isbn) VALUES ($1, 'Probe', $2)
						RETURNING id::text`, titel.name, titel.isbn).Scan(&titel.id); err != nil {
						t.Fatalf("Titel anlegen: %v", err)
					}
					stelleErbLageHer(t, pool, titel, s.spalte, lage)

					weg.legeZweiAn(t, pool, titel)

					pruefeGeerbt(t, pool, titel, s.spalte, s.andere, lage.erbe)
				})
			}
		}
	}
}

// pruefeGeerbt vergleicht die zwei neuen Exemplare des Titels: in spalte das Erbe, in andere nichts.
func pruefeGeerbt(t *testing.T, pool *pgxpool.Pool, titel erbTitel, spalte, andere, erbe string) {
	t.Helper()
	rows, err := pool.Query(context.Background(), `SELECT coalesce(`+spalte+`, '(NULL)'), coalesce(`+andere+`, '(NULL)')
		FROM buecher_exemplare WHERE titel_id = $1 AND barcode_id NOT LIKE 'ERB-ALT-%'`, titel.id)
	if err != nil {
		t.Fatalf("neue Exemplare lesen: %v", err)
	}
	defer rows.Close()
	neue := 0
	for rows.Next() {
		var wert, daneben string
		if err := rows.Scan(&wert, &daneben); err != nil {
			t.Fatalf("neue Exemplare lesen: %v", err)
		}
		neue++
		if wert != erbe || daneben != "(NULL)" {
			t.Errorf("neues Exemplar trägt %s %q und %s %q, erwartet %q und (NULL)", spalte, wert, andere, daneben, erbe)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("neue Exemplare lesen: %v", err)
	}
	if neue != 2 {
		t.Fatalf("%d neue Exemplare, erwartet 2 — der Test misst nicht, was er soll", neue)
	}
}

// stelleErbLageHer legt die Exemplare an, die der Titel vor dem neuen trägt. Ihre Nummern
// beginnen mit ERB-ALT, daran trennt der Test sie von den neuen.
func stelleErbLageHer(t *testing.T, pool *pgxpool.Pool, titel erbTitel, spalte string, lage erbLage) {
	t.Helper()
	ctx := context.Background()
	setze := func(id, zusatz string, werte ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, `UPDATE buecher_exemplare SET `+zusatz+` WHERE id = $1`, append([]any{id}, werte...)...); err != nil {
			t.Fatalf("Ausgangslage: %v", err)
		}
	}
	for i, wert := range lage.imBestand {
		id := testdaten.LegeExemplarAn(t, pool, titel.id, fmt.Sprintf("ERB-ALT-%s-%d", titel.isbn, i), true, "")
		if wert != "" {
			setze(id, spalte+` = $2`, wert)
		}
	}
	if !lage.mitRand {
		return
	}
	weg := testdaten.LegeExemplarAn(t, pool, titel.id, "ERB-ALT-"+titel.isbn+"-WEG", true, "")
	setze(weg, spalte+` = 'Keller', ist_ausgesondert = true, ist_ausleihbar = false, aussonderung_grund = 'AUSSORTIERT'`)
	bestellt := testdaten.LegeExemplarAn(t, pool, titel.id, "ERB-ALT-"+titel.isbn+"-BESTELLT", false, "")
	setze(bestellt, `bestellstatus = 'bestellt'`)
}
