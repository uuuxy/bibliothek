package repository

import (
	"context"
	"errors"
	"slices"
	"testing"

	"bibliothek/internal/db"
	"bibliothek/internal/pkg/mitteltopf"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// zusammenfuehrenWartetAmExemplar startet das Zusammenführen von klein in gross, während ein
// Halter ein Exemplar der Quelle sperrt: Es hat dann beide Titel gesperrt und steht vor dem
// Warenkorb. Geliefert werden der Halter, der Kanal des Zusammenführens und die Kennung seiner
// Sitzung.
func zusammenfuehrenWartetAmExemplar(t *testing.T, pool *pgxpool.Pool, p zusammenfuehrenProbe) (halter pgx.Tx, zusammen chan error, pid int) {
	t.Helper()
	ctx := context.Background()
	halter = beginne(t, pool)
	t.Cleanup(func() { db.Verwerfe(ctx, halter) })
	if _, err := SperreExemplarzeile(ctx, halter, p.exemplarKlein); err != nil {
		t.Fatal(err)
	}
	zusammen = make(chan error, 1)
	go func() {
		_, err := FuehreTitelZusammen(ctx, pool, TitelZusammenfuehrenAuftrag{ZielID: p.gross, QuelleID: p.klein, BearbeiterID: p.bearbeiter})
		zusammen <- err
	}()
	ueberschneidung(t, pool, halter, zusammen)
	var halterPID int
	if err := halter.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&halterPID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT pid FROM pg_stat_activity WHERE $1 = ANY (pg_blocking_pids(pid))`, halterPID).Scan(&pid); err != nil {
		t.Fatalf("das Zusammenführen wartet nicht am Exemplar: %v", err)
	}
	return halter, zusammen, pid
}

// Wer einen Titel in den Warenkorb legt, während er mit einem anderen zusammengeführt wird, wartet
// auf das Zusammenführen und legt danach dazu. Legte er die Zeile an, bevor er den Titel sperrt,
// wartete er in der Prüfung des Fremdschlüssels auf das Zusammenführen und das Zusammenführen an
// seiner Zeile auf ihn; die Datenbank bräche eines von beiden ab (40P01).
func TestLegeInWarenkorb_VerklemmtSichNichtMitDemZusammenfuehren(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	p := legeZusammenfuehrenProbeAn(t, pool)
	legeInWarenkorbOderStirb(t, pool, WarenkorbZugang{TitelID: p.klein, Menge: 3, Mittel: mitteltopf.Land})

	halter, zusammen, pid := zusammenfuehrenWartetAmExemplar(t, pool, p)
	legen := make(chan error, 1)
	go func() {
		legen <- LegeInWarenkorb(ctx, pool, WarenkorbZugang{TitelID: p.gross, Menge: 2, Mittel: mitteltopf.Land})
	}()
	ueberschneidungAn(t, pool, pid, legen)
	if err := halter.Commit(ctx); err != nil {
		t.Fatalf("Halter festschreiben: %v", err)
	}
	if err := wartet(t, zusammen); err != nil {
		t.Errorf("das Zusammenführen: %v", err)
	}
	if err := wartet(t, legen); err != nil {
		t.Errorf("das Hineinlegen: %v", err)
	}
	want := []string{"Ziel 5 0,00 0,00 false land"}
	if got := warenkorbNachNamen(t, pool, map[string]string{p.gross: "Ziel"}); !slices.Equal(got, want) {
		t.Errorf("Warenkorb %q, erwartet %q", got, want)
	}
}

// Wer die Quelle hineinlegt, während sie im Ziel aufgeht, erfährt, dass es den Titel nicht mehr
// gibt; die Grenze einer Position meldet etwas anderes.
func TestLegeInWarenkorb_QuelleNachDemZusammenfuehrenUnbekannt(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	p := legeZusammenfuehrenProbeAn(t, pool)

	halter, zusammen, pid := zusammenfuehrenWartetAmExemplar(t, pool, p)
	legen := make(chan error, 1)
	go func() {
		legen <- LegeInWarenkorb(ctx, pool, WarenkorbZugang{TitelID: p.klein, Menge: 2, Mittel: mitteltopf.Land})
	}()
	ueberschneidungAn(t, pool, pid, legen)
	if err := halter.Commit(ctx); err != nil {
		t.Fatalf("Halter festschreiben: %v", err)
	}
	if err := wartet(t, zusammen); err != nil {
		t.Errorf("das Zusammenführen: %v", err)
	}
	if err := wartet(t, legen); !errors.Is(err, ErrWarenkorbTitelUnbekannt) {
		t.Errorf("das Hineinlegen der Quelle: %v, erwartet ErrWarenkorbTitelUnbekannt", err)
	}
	if got := warenkorbNachNamen(t, pool, nil); len(got) != 0 {
		t.Errorf("Warenkorb %q, erwartet leer", got)
	}
}
