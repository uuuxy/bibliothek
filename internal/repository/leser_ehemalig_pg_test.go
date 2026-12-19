package repository_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"bibliothek/internal/pgtest"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
)

// setzeEhemalig führt repository.SetzeEhemalig in einer eigenen Transaktion aus, wie die Tür.
func setzeEhemalig(t *testing.T, pool *pgxpool.Pool, a repository.EhemaligAenderung) (repository.EhemaligErgebnis, error) {
	t.Helper()
	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	erg, err := repository.SetzeEhemalig(ctx, tx, a)
	if err != nil {
		return erg, err
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	return erg, nil
}

// abgangsstand ist, was der Abgang an einer Leserzeile setzt.
type abgangsstand struct {
	Ehemalig  bool
	Jahr      int
	MitDatum  bool
	Gesperrt  bool
	Ausweis   string
	LiegtImPK bool
}

func ladeAbgangsstand(t *testing.T, pool *pgxpool.Pool, id string) abgangsstand {
	t.Helper()
	var s abgangsstand
	if err := pool.QueryRow(context.Background(), `
		SELECT ist_abgaenger, coalesce(abgaenger_jahr, 0), abgaenger_seit IS NOT NULL, ist_gesperrt,
		       coalesce(barcode_id, ''), deleted_at IS NOT NULL
		FROM leser WHERE id = $1`, id).Scan(&s.Ehemalig, &s.Jahr, &s.MitDatum, &s.Gesperrt, &s.Ausweis, &s.LiegtImPK); err != nil {
		t.Fatalf("Leserzeile lesen: %v", err)
	}
	return s
}

// kontostand ist, was der Abgang an einem Konto setzt, und die offenen Sitzungen.
type kontostand struct {
	Aktiv     bool
	MitAbgang bool
	Sitzungen int
}

func ladeKontostand(t *testing.T, pool *pgxpool.Pool, kontoID string) kontostand {
	t.Helper()
	var k kontostand
	if err := pool.QueryRow(context.Background(), `
		SELECT aktiv, mit_abgang_deaktiviert, (SELECT count(*) FROM sitzungen WHERE benutzer_id = b.id)
		FROM benutzer b WHERE id = $1`, kontoID).Scan(&k.Aktiv, &k.MitAbgang, &k.Sitzungen); err != nil {
		t.Fatalf("Konto lesen: %v", err)
	}
	return k
}

// legeKollegenMitKontoAn legt ein Konto samt Leserzeile (Trigger trg_benutzer_hat_leserzeile) und
// einer offenen Sitzung an.
func legeKollegenMitKontoAn(t *testing.T, pool *pgxpool.Pool, email string, aktiv bool) (leserID, kontoID string) {
	t.Helper()
	ctx := context.Background()
	kontoID = testdaten.LegeKontoAn(t, pool, "Kora", "Kollegin", email, "kollegium", aktiv)
	if err := pool.QueryRow(ctx, `SELECT leser_id::text FROM benutzer WHERE id = $1`, kontoID).Scan(&leserID); err != nil {
		t.Fatalf("Leserzeile des Kontos lesen: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO sitzungen (benutzer_id, passwort_pruefwert, laeuft_ab)
		VALUES ($1, 'probe', now() + interval '1 day')`, kontoID); err != nil {
		t.Fatalf("Sitzung anlegen: %v", err)
	}
	return leserID, kontoID
}

// Das Markieren setzt Kennzeichen, Abgangsjahr und Zeitpunkt, das Zurücksetzen nimmt alle drei.
// Ein zweites Markieren ändert nichts: Eine Akte, die an einem anderen Platz noch offen ist,
// überschriebe sonst das berichtigte Abgangsjahr. Gesperrt wird ein Kollege dabei nie.
func TestSetzeEhemalig_MarkiertUndSetztZurueck(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	leser := repository.NewLeserAbfragen(pool)

	id := testdaten.LegeLeserAn(t, pool, "EHM-1", "Lars", "Ehemprobe", "liv")
	aktiv := abgangsstand{Ausweis: "EHM-1"}
	gegangen := abgangsstand{Ehemalig: true, Jahr: 2026, MitDatum: true, Ausweis: "EHM-1"}

	// steht prüft die Zeile und, in welcher der beiden Listen der Leser steht.
	steht := func(t *testing.T, want abgangsstand) {
		t.Helper()
		if diff := cmp.Diff(want, ladeAbgangsstand(t, pool, id)); diff != "" {
			t.Errorf("Leserzeile (-erwartet +ist):\n%s", diff)
		}
		ehemalige, err := leser.LadeEhemaligenListe(ctx, "Ehemprobe", repository.LeserSortierung{})
		if err != nil {
			t.Fatalf("LadeEhemaligenListe: %v", err)
		}
		aktive, err := leser.LadeLeserListe(ctx, nil, "Ehemprobe", repository.LeserSortierung{})
		if err != nil {
			t.Fatalf("LadeLeserListe: %v", err)
		}
		inEhemalige, inAktive := 1, 0
		if !want.Ehemalig {
			inEhemalige, inAktive = 0, 1
		}
		if len(ehemalige) != inEhemalige || len(aktive) != inAktive {
			t.Errorf("unter „Ehemalige“ %d, unter „Aktive Leser“ %d, erwartet %d und %d",
				len(ehemalige), len(aktive), inEhemalige, inAktive)
		}
	}
	steht(t, aktiv)

	for _, schritt := range []struct {
		name     string
		ehemalig bool
		jahr     int
		geaend   bool
		danach   abgangsstand
	}{
		{"markieren", true, 2026, true, gegangen},
		{"noch einmal markieren", true, 2031, false, gegangen},
		{"wieder aktiv setzen", false, 2031, true, aktiv},
		{"noch einmal wieder aktiv setzen", false, 2031, false, aktiv},
	} {
		t.Run(schritt.name, func(t *testing.T) {
			erg, err := setzeEhemalig(t, pool, repository.EhemaligAenderung{
				LeserID: id, Ehemalig: schritt.ehemalig, Abgangsjahr: schritt.jahr})
			if err != nil {
				t.Fatalf("SetzeEhemalig: %v", err)
			}
			want := repository.EhemaligErgebnis{Geaendert: schritt.geaend, Abgangsjahr: schritt.danach.Jahr}
			if diff := cmp.Diff(want, erg); diff != "" {
				t.Errorf("Ergebnis (-erwartet +ist):\n%s", diff)
			}
			steht(t, schritt.danach)
		})
	}
}

// Einen Schüler stellt der LUSD-Import unter „Ehemalige“, mit Sperre und Karenz; von Hand geht es
// nicht, in keine Richtung. Wer im Papierkorb liegt, ist für das Markieren nicht da.
func TestSetzeEhemalig_NurFuerDasKollegium(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	geloescht := testdaten.LegeLeserAn(t, pool, "EHM-2", "Gerd", "Geloescht", "lehrkraft")
	if _, err := pool.Exec(context.Background(), `UPDATE leser SET deleted_at = now() WHERE id = $1`, geloescht); err != nil {
		t.Fatal(err)
	}
	for _, fall := range []struct {
		name, id string
		ehemalig bool
		want     error
	}{
		{"Schüler markieren", testdaten.LegeSchuelerAn(t, pool, "EHM-3", "Sami", "07A"), true, repository.ErrSchuelerNichtVonHandEhemalig},
		{"ehemaligen Schüler zurücksetzen", testdaten.LegeAbgaengerAn(t, pool, "EHM-4", "Aylin", "ABG"), false, repository.ErrSchuelerNichtVonHandEhemalig},
		{"im Papierkorb", geloescht, true, repository.ErrLeserNichtGefunden},
		{"unbekannt", "00000000-0000-0000-0000-000000000000", true, repository.ErrLeserNichtGefunden},
	} {
		t.Run(fall.name, func(t *testing.T) {
			_, err := setzeEhemalig(t, pool, repository.EhemaligAenderung{LeserID: fall.id, Ehemalig: fall.ehemalig, Abgangsjahr: 2026})
			if !errors.Is(err, fall.want) {
				t.Errorf("SetzeEhemalig = %v, erwartet %v", err, fall.want)
			}
		})
	}
}

// Das Konto folgt dem Abgang: Wer geht, meldet sich nicht mehr an, und seine offenen Sitzungen
// enden. Zurück öffnet sich nur, was der Abgang geschlossen hat; ein Konto, das schon vorher
// inaktiv war, bleibt zu.
func TestSetzeEhemalig_KontoGehtMit(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	for _, fall := range []struct {
		name, email  string
		vorherAktiv  bool
		nachAbgang   kontostand
		nachRueckweg kontostand
	}{
		{"aktives Konto", "offen@ehemalig.invalid", true,
			kontostand{MitAbgang: true}, kontostand{Aktiv: true}},
		// Die Sitzung bleibt hier nur stehen, weil der Test sie an ein inaktives Konto gehängt hat.
		{"schon vorher inaktiv", "zu@ehemalig.invalid", false,
			kontostand{Sitzungen: 1}, kontostand{Sitzungen: 1}},
		{"aus der Übernahme, ohne Zugang", "altsoftware-9001" + repository.PlatzhalterDomain, true,
			kontostand{MitAbgang: true}, kontostand{Aktiv: true}},
	} {
		t.Run(fall.name, func(t *testing.T) {
			leserID, kontoID := legeKollegenMitKontoAn(t, pool, fall.email, fall.vorherAktiv)
			for _, schritt := range []struct {
				ehemalig bool
				want     kontostand
			}{{true, fall.nachAbgang}, {false, fall.nachRueckweg}} {
				erg, err := setzeEhemalig(t, pool, repository.EhemaligAenderung{LeserID: leserID, Ehemalig: schritt.ehemalig, Abgangsjahr: 2026})
				if err != nil {
					t.Fatalf("SetzeEhemalig(%v): %v", schritt.ehemalig, err)
				}
				if diff := cmp.Diff(schritt.want, ladeKontostand(t, pool, kontoID)); diff != "" {
					t.Errorf("Konto nach SetzeEhemalig(%v) (-erwartet +ist):\n%s", schritt.ehemalig, diff)
				}
				// Das Ergebnis nennt das Konto nur, wenn es gewechselt hat; daran hängen Protokoll
				// und Meldung.
				if gewechselt := erg.Konto != nil; gewechselt != fall.vorherAktiv {
					t.Errorf("SetzeEhemalig(%v): Konto gewechselt = %v, erwartet %v", schritt.ehemalig, gewechselt, fall.vorherAktiv)
				} else if gewechselt && (erg.Konto.ID != kontoID || erg.Konto.Stand.Aktiv == schritt.ehemalig) {
					t.Errorf("SetzeEhemalig(%v): Konto %+v, erwartet %s mit aktiv=%v", schritt.ehemalig, erg.Konto, kontoID, !schritt.ehemalig)
				}
			}
		})
	}
}

// Der Einwand der Kontoregel bricht ab, ohne etwas zu ändern, in beide Richtungen.
func TestSetzeEhemalig_EinwandGegenDasKonto(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	leserID, kontoID := legeKollegenMitKontoAn(t, pool, "einwand@ehemalig.invalid", true)
	einwand := errors.New("darf keine Konten verwalten")
	abgelehnt := func(k repository.KontoDerLeserzeile) error {
		if k.Email != "einwand@ehemalig.invalid" {
			t.Errorf("geprüft wurde das Konto %q", k.Email)
		}
		return einwand
	}

	versuche := func(ehemalig bool) {
		t.Helper()
		zeile, konto := ladeAbgangsstand(t, pool, leserID), ladeKontostand(t, pool, kontoID)
		if _, err := setzeEhemalig(t, pool, repository.EhemaligAenderung{
			LeserID: leserID, Ehemalig: ehemalig, Abgangsjahr: 2026, PruefeKonto: abgelehnt}); !errors.Is(err, einwand) {
			t.Errorf("SetzeEhemalig(%v) = %v, erwartet den Einwand", ehemalig, err)
		}
		if diff := cmp.Diff(zeile, ladeAbgangsstand(t, pool, leserID)); diff != "" {
			t.Errorf("Leserzeile nach dem Einwand (-vorher +nachher):\n%s", diff)
		}
		if diff := cmp.Diff(konto, ladeKontostand(t, pool, kontoID)); diff != "" {
			t.Errorf("Konto nach dem Einwand (-vorher +nachher):\n%s", diff)
		}
	}
	versuche(true)
	if _, err := setzeEhemalig(t, pool, repository.EhemaligAenderung{LeserID: leserID, Ehemalig: true, Abgangsjahr: 2026}); err != nil {
		t.Fatalf("SetzeEhemalig ohne Einwand: %v", err)
	}
	versuche(false)
}

// Die Benutzerverwaltung öffnet das Konto eines Ehemaligen nicht: Sonst meldete sich jemand an, der
// unter „Ehemalige“ steht. Die übrigen Felder bleiben dort änderbar. Schließt sie ein Konto von
// Hand, gilt das auch nach dem Rückweg in der Akte.
func TestKontoAendern_EhemaligerBleibtZu(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	ctx := context.Background()
	konten := repository.NewKontoAbfragen(pool)
	leserID, kontoID := legeKollegenMitKontoAn(t, pool, "verwaltung@ehemalig.invalid", true)
	markiere := func(ehemalig bool) {
		t.Helper()
		if _, err := setzeEhemalig(t, pool, repository.EhemaligAenderung{LeserID: leserID, Ehemalig: ehemalig, Abgangsjahr: 2026}); err != nil {
			t.Fatalf("SetzeEhemalig(%v): %v", ehemalig, err)
		}
	}
	markiere(true)

	an, aus, neuerName := true, false, "Neuname"
	if _, err := konten.Aendere(ctx, repository.KontoAenderung{ID: kontoID, Aktiv: &an, Nachname: &neuerName}); !errors.Is(err, repository.ErrKontoEinesEhemaligen) {
		t.Errorf("Konto eines Ehemaligen einschalten = %v, erwartet ErrKontoEinesEhemaligen", err)
	}
	if diff := cmp.Diff(kontostand{MitAbgang: true}, ladeKontostand(t, pool, kontoID)); diff != "" {
		t.Errorf("Konto nach der Ablehnung (-erwartet +ist):\n%s", diff)
	}
	stand, err := konten.Aendere(ctx, repository.KontoAenderung{ID: kontoID, Nachname: &neuerName})
	if err != nil || stand.Aktiv {
		t.Errorf("Nachname am Konto eines Ehemaligen ändern = %+v, %v, erwartet ein inaktives Konto und keinen Fehler", stand, err)
	}
	if diff := cmp.Diff(kontostand{MitAbgang: true}, ladeKontostand(t, pool, kontoID)); diff != "" {
		t.Errorf("Konto nach dem Namen (-erwartet +ist):\n%s", diff)
	}

	if _, err := konten.Aendere(ctx, repository.KontoAenderung{ID: kontoID, Aktiv: &aus}); err != nil {
		t.Fatalf("Konto von Hand schließen: %v", err)
	}
	markiere(false)
	if diff := cmp.Diff(kontostand{}, ladeKontostand(t, pool, kontoID)); diff != "" {
		t.Errorf("von Hand geschlossenes Konto nach „Wieder aktiv setzen“ (-erwartet +ist):\n%s", diff)
	}
	// Ist die Person wieder aktiv, öffnet die Benutzerverwaltung ihr Konto wie jedes andere.
	if stand, err := konten.Aendere(ctx, repository.KontoAenderung{ID: kontoID, Aktiv: &an}); err != nil || !stand.Aktiv {
		t.Errorf("Konto eines aktiven Kollegen einschalten = %+v, %v", stand, err)
	}
}

// Zwei Akten derselben Person: War nur eine als ehemalig markiert, ist die Person da, und ihr
// Zugang öffnet sich wieder. Waren es beide, bleibt sie ehemalig, mit dem Abgangsjahr, und der
// Zugang bleibt zu.
func TestZusammenfuehren_EhemaligeKollegen(t *testing.T) {
	pool := pgtest.Pool(t)
	ctx := context.Background()

	for _, fall := range []struct {
		name         string
		beide        bool
		zeile        abgangsstand
		konto        kontostand
		kontoGenannt bool
	}{
		{"eine Akte aktiv", false, abgangsstand{Ausweis: "EHM-ZF"}, kontostand{Aktiv: true}, true},
		{"beide ehemalig", true, abgangsstand{Ehemalig: true, Jahr: 2025, MitDatum: true, Ausweis: "EHM-ZF"}, kontostand{MitAbgang: true}, false},
	} {
		t.Run(fall.name, func(t *testing.T) {
			testdaten.LeereBestandsdaten(t, pool)
			ziel := testdaten.LegeLeserAn(t, pool, "EHM-ZF", "Kora", "Kollegin", "lehrkraft")
			quelle, kontoID := legeKollegenMitKontoAn(t, pool, "zwei-akten@ehemalig.invalid", true)
			markiert := []string{quelle}
			if fall.beide {
				markiert = append(markiert, ziel)
			}
			for _, id := range markiert {
				if _, err := setzeEhemalig(t, pool, repository.EhemaligAenderung{LeserID: id, Ehemalig: true, Abgangsjahr: 2025}); err != nil {
					t.Fatalf("SetzeEhemalig: %v", err)
				}
			}

			erg, err := repository.FuehreLeserZusammen(ctx, pool, repository.ZusammenfuehrenAuftrag{ZielID: ziel, QuelleID: quelle})
			if err != nil {
				t.Fatalf("FuehreLeserZusammen: %v", err)
			}
			if diff := cmp.Diff(fall.zeile, ladeAbgangsstand(t, pool, ziel)); diff != "" {
				t.Errorf("Leserzeile (-erwartet +ist):\n%s", diff)
			}
			if diff := cmp.Diff(fall.konto, ladeKontostand(t, pool, kontoID)); diff != "" {
				t.Errorf("Konto (-erwartet +ist):\n%s", diff)
			}
			if genannt := erg.Konto != nil; genannt != fall.kontoGenannt {
				t.Errorf("das Ergebnis nennt das Konto: %v, erwartet %v", genannt, fall.kontoGenannt)
			}
		})
	}
}
