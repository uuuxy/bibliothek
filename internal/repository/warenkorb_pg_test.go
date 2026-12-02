package repository

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/testdaten"

	"github.com/jackc/pgx/v5/pgxpool"
)

// warenkorbNachNamen liest den Warenkorb, je Zeile „Name Menge Preis Vorschlag Etiketten Topf“; der
// Name steht für die Kennung des Titels.
func warenkorbNachNamen(t *testing.T, pool *pgxpool.Pool, namen map[string]string) []string {
	t.Helper()
	positionen, err := LadeWarenkorb(context.Background(), pool)
	if err != nil {
		t.Fatalf("LadeWarenkorb: %v", err)
	}
	zeilen := []string{}
	for _, p := range positionen {
		zeilen = append(zeilen, fmt.Sprintf("%s %d %s %s %t %s",
			namen[p.TitelID], p.Menge, p.Preis.Text(), p.PreisVorschlag.Text(), p.MitEtiketten, p.Mittel))
	}
	return zeilen
}

func legeInWarenkorbOderStirb(t *testing.T, pool *pgxpool.Pool, z WarenkorbZugang) {
	t.Helper()
	if err := LegeInWarenkorb(context.Background(), pool, z); err != nil {
		t.Fatalf("LegeInWarenkorb %+v: %v", z, err)
	}
}

// Beim Zusammenführen nimmt das Ziel die Zeile der Quelle an ihrem Platz ein; die Vorschau lässt
// den Warenkorb, wie er war.
func TestFuehreTitelZusammen_WarenkorbZeileWandert(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	p := legeZusammenfuehrenProbeAn(t, pool)
	andere := testdaten.LegeTitelAn(t, pool, "Ein anderes Buch")
	namen := map[string]string{p.gross: "Ziel", p.klein: "Quelle", andere: "Anderes"}
	legeInWarenkorbOderStirb(t, pool, WarenkorbZugang{TitelID: p.klein, Menge: 3, PreisVorschlag: 2899, MitEtiketten: true, Mittel: mitteltopf.Land})
	legeInWarenkorbOderStirb(t, pool, WarenkorbZugang{TitelID: andere, Menge: 1, Mittel: mitteltopf.Schultraeger})
	vorher := []string{"Quelle 3 28,99 28,99 true land", "Anderes 1 0,00 0,00 false schultraeger"}

	auftrag := TitelZusammenfuehrenAuftrag{ZielID: p.gross, QuelleID: p.klein, BearbeiterID: p.bearbeiter, NurVorschau: true}
	if _, err := FuehreTitelZusammen(ctx, pool, auftrag); err != nil {
		t.Fatalf("Vorschau: %v", err)
	}
	if got := warenkorbNachNamen(t, pool, namen); !slices.Equal(got, vorher) {
		t.Errorf("Warenkorb nach der Vorschau %q, erwartet %q", got, vorher)
	}

	auftrag.NurVorschau = false
	if _, err := FuehreTitelZusammen(ctx, pool, auftrag); err != nil {
		t.Fatalf("FuehreTitelZusammen: %v", err)
	}
	want := []string{"Ziel 3 28,99 28,99 true land", "Anderes 1 0,00 0,00 false schultraeger"}
	if got := warenkorbNachNamen(t, pool, namen); !slices.Equal(got, want) {
		t.Errorf("Warenkorb danach %q, erwartet %q", got, want)
	}
}

// Liegen beide Titel im Warenkorb, zählt die Zeile der Quelle wie ein zweites Hineinlegen: Menge
// dazu bis zur Grenze einer Position, Topf und Preis des Ziels bleiben, ein leerer Preis nimmt den
// der Quelle an, Etiketten schaltet sie nur ein.
func TestFuehreTitelZusammen_WarenkorbZaehltBeideZeilen(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	for _, fall := range []struct {
		name         string
		ziel, quelle WarenkorbZugang
		zielPreis    int64
		want         string
	}{
		{"leerer Preis, über der Grenze",
			WarenkorbZugang{Menge: 150, Mittel: mitteltopf.Schultraeger},
			WarenkorbZugang{Menge: 60, PreisVorschlag: 2899, MitEtiketten: true, Mittel: mitteltopf.Land}, 0,
			"Ziel 200 28,99 28,99 true schultraeger"},
		{"getippter Preis",
			WarenkorbZugang{Menge: 2, PreisVorschlag: 2500, Mittel: mitteltopf.Land},
			WarenkorbZugang{Menge: 3, PreisVorschlag: 2899, Mittel: mitteltopf.Spende}, 1990,
			"Ziel 5 19,90 25,00 false land"},
	} {
		p := legeZusammenfuehrenProbeAn(t, pool)
		fall.ziel.TitelID, fall.quelle.TitelID = p.gross, p.klein
		legeInWarenkorbOderStirb(t, pool, fall.ziel)
		legeInWarenkorbOderStirb(t, pool, fall.quelle)
		if fall.zielPreis > 0 {
			if _, err := pool.Exec(ctx, `UPDATE warenkorb SET preis = $2::numeric / 100 WHERE titel_id = $1`, p.gross, fall.zielPreis); err != nil {
				t.Fatalf("%s: Preis tippen: %v", fall.name, err)
			}
		}
		if _, err := FuehreTitelZusammen(ctx, pool, TitelZusammenfuehrenAuftrag{ZielID: p.gross, QuelleID: p.klein, BearbeiterID: p.bearbeiter}); err != nil {
			t.Fatalf("%s: FuehreTitelZusammen: %v", fall.name, err)
		}
		got := warenkorbNachNamen(t, pool, map[string]string{p.gross: "Ziel", p.klein: "Quelle"})
		if want := []string{fall.want}; !slices.Equal(got, want) {
			t.Errorf("%s: Warenkorb danach %q, erwartet %q", fall.name, got, want)
		}
	}
}
