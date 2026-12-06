package repository

import (
	"context"
	"slices"
	"testing"
	"time"

	"bibliothek/internal/testdaten"
)

// Deaktivieren und ein neuer Zugang (Verfahren, bei IMAP die Adresse, bei LDAP die Kennung)
// beenden die Sitzungen des Kontos; die des Aufrufers bleibt. Alles andere lässt sie stehen.
func TestAendere_BeendetSitzungenMitDemZugang(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	id := testdaten.LegeKontoAn(t, pool, "Sitzung", "Probe", "sitzung.probe@schule.example", "kollegium", true)
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), `DELETE FROM benutzer WHERE id = $1`, id); err != nil {
			t.Logf("Aufräumen: %v", err)
		}
	})
	repo := NewKontoAbfragen(pool)
	oeffne := func() string {
		t.Helper()
		s, err := LegeSitzungAn(ctx, pool, id, "pruefwert", time.Now().Add(time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	bestehende := func() []string {
		t.Helper()
		rows, err := pool.Query(ctx, `SELECT id::text FROM sitzungen WHERE benutzer_id = $1 ORDER BY id`, id)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var ids []string
		for rows.Next() {
			var s string
			if err := rows.Scan(&s); err != nil {
				t.Fatal(err)
			}
			ids = append(ids, s)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return ids
	}
	aendere := func(a KontoAenderung) {
		t.Helper()
		a.ID = id
		if _, err := repo.Aendere(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	text := func(s string) *string { return &s }

	eigene, fremde := oeffne(), oeffne()
	aendere(KontoAenderung{Vorname: text("Anders")})
	aendere(KontoAenderung{Email: text("Sitzung.Probe@schule.example")})
	if got := bestehende(); len(got) != 2 {
		t.Fatalf("Name und Schreibweise der Adresse geändert: %d Sitzungen, erwartet beide", len(got))
	}

	aendere(KontoAenderung{Email: text("neu.probe@schule.example"), SitzungBehalten: eigene})
	if got := bestehende(); !slices.Equal(got, []string{eigene}) {
		t.Errorf("neue Adresse: Sitzungen %v, erwartet nur die des Aufrufers %s (nicht %s)", got, eigene, fremde)
	}

	aus := false
	aendere(KontoAenderung{Aktiv: &aus})
	if got := bestehende(); len(got) != 0 {
		t.Errorf("deaktiviert: %d Sitzungen, erwartet keine", len(got))
	}

	an, ldap := true, AnmeldeverfahrenLDAP
	aendere(KontoAenderung{Aktiv: &an, Anmeldeverfahren: &ldap, LDAPKennung: text("sprobe")})
	oeffne()
	aendere(KontoAenderung{Email: text("dritte.probe@schule.example")})
	if got := bestehende(); len(got) != 1 {
		t.Errorf("LDAP-Konto mit neuer Adresse: %d Sitzungen, erwartet eine (es meldet sich mit der Kennung an)", len(got))
	}
	aendere(KontoAenderung{LDAPKennung: text("sprobe2")})
	if got := bestehende(); len(got) != 0 {
		t.Errorf("neue LDAP-Kennung: %d Sitzungen, erwartet keine", len(got))
	}
}
