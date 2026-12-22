package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"bibliothek/internal/pkg/schulzeit"
)

// Eine Liste steht bei jedem Laden gleich da. Zeilen mit demselben Sortierwert (am selben Tag
// ausgeliehen, gleich benannt) liefert Postgres in der Lage, in der sie auf der Platte stehen,
// und jede Änderung legt eine Zeile woandershin: Nach „Verlängern" spränge das Buch in der
// Leserakte, und der Nachdruck eines Bescheids vertauschte zwei Positionen. Die bisherige Bibliothekssoftware kennt nur den
// Tag der Ausleihe, nach der Übernahme hat fast jeder Leser solche Zeilen. Deshalb endet jede
// dieser Ordnungen auf einem eindeutigen Wert.
func TestListen_GleicherSortierwert_ReihenfolgeBleibt(t *testing.T) {
	pool := pgTestPool(t)
	ctx := context.Background()
	g := legeGleichstaendeAn(t, pool)
	heute := schulzeit.Jetzt()

	lade := func(q listenAbfrage) string {
		t.Helper()
		ergebnis, err := q.lade()
		if err != nil {
			t.Fatalf("%s: %v", q.name, err)
		}
		text, err := json.Marshal(ergebnis)
		if err != nil {
			t.Fatalf("%s: %v", q.name, err)
		}
		return string(text)
	}

	abfragen := g.abfragen(ctx, pool, heute)
	vorher := map[string]string{}
	for _, q := range abfragen {
		vorher[q.name] = lade(q)
		if n := strings.Count(vorher[q.name], "{"); n < 3 {
			t.Errorf("%s: %d Zeilen, erwartet mindestens 3: Ohne Gleichstand prüft der Test nichts", q.name, n)
		}
	}
	vergleiche := func(abfragen []listenAbfrage) {
		t.Helper()
		for _, q := range abfragen {
			if nachher := lade(q); vorher[q.name] != "" && nachher != vorher[q.name] {
				t.Errorf("%s: andere Reihenfolge, obwohl sich kein Wert geändert hat — hinter den Sortierwert "+
					"gehört eine eindeutige Spalte (Kennung oder Barcode)", q.name)
				vorher[q.name] = ""
			}
		}
	}
	for runde := range 3 {
		mischeZeilenlage(t, pool, runde)
		vergleiche(abfragen)
	}
	vergleiche(g.abfragen(ctx, poolOhneVorsortieren(t, pool), heute))
}

// poolOhneVorsortieren öffnet einen zweiten Zugang, über den Postgres gruppiert, ohne vorher zu
// sortieren, wie es das bei vielen Zeilen von selbst tut. Bei wenigen sortiert es nach der
// Kennung, und eine Liste mit GROUP BY stünde auch ohne eindeutigen Wert still.
func poolOhneVorsortieren(t *testing.T, pool *pgxpool.Pool) *pgxpool.Pool {
	t.Helper()
	cfg := pool.Config()
	for _, weg := range []string{"enable_sort", "enable_mergejoin", "enable_nestloop"} {
		cfg.ConnConfig.RuntimeParams[weg] = "off"
	}
	anders, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(anders.Close)
	return anders
}

// listenAbfrage ist eine Liste oder ein Papier mit seiner Abfrage.
type listenAbfrage struct {
	name string
	lade func() (any, error)
}

// gleichstand nennt die Datensätze, an denen die Zeilen mit gleichem Sortierwert hängen.
type gleichstand struct {
	leser, titel, bestellung, bescheid, konto, leserDesKontos string
	ausleihen, exemplare, lmfPlaene                           []string
}

func (g gleichstand) abfragen(ctx context.Context, pool *pgxpool.Pool, heute time.Time) []listenAbfrage {
	leserID := uuid.MustParse(g.leser)
	katalog, titel, leser := NewKatalogAbfragen(pool), NewTitelAbfragen(pool), NewLeserAbfragen(pool)
	mahnwesen, bescheide := NewMahnwesenAbfragen(pool), NewBescheidAbfragen(pool)
	nachName := LeserSortierung{Spalte: SortiereName}
	return []listenAbfrage{
		{"Leserakte", func() (any, error) { return leser.LadeLaufendeAusleihen(ctx, g.leser) }},
		{"Kontoauszug", func() (any, error) { return LadeKontoauszugBuecher(ctx, pool, leserID) }},
		{"Mahnbriefe", func() (any, error) {
			tx, err := pool.Begin(ctx)
			if err != nil {
				return nil, err
			}
			defer tx.Rollback(ctx) //nolint:errcheck
			return mahnwesen.LadeMahnbriefe(ctx, tx, g.ausleihen)
		}},
		{"Mahnliste", func() (any, error) { return mahnwesen.LadeUeberfaelligeNachKlasse(ctx, "") }},
		{"Abgänger", func() (any, error) { return LadeAbgaengerMitOffenenAusleihen(ctx, pool) }},
		{"Kontoauszüge der Abgänger", func() (any, error) { return LadeAbgaengerAusleihen(ctx, pool, "", nil) }},
		{"Ausleiher des Titels", func() (any, error) { return LadeAusleiherDesTitels(ctx, pool, g.titel) }},
		{"Historie des Titels", func() (any, error) { return LadeAusleihhistorieDesTitels(ctx, pool, g.titel) }},

		{"Forderungen des Lesers", func() (any, error) { return NewSchadensAbfragen(pool).LadeZuLeser(ctx, g.leser) }},
		{"Rechnung", func() (any, error) { return LadeOffeneForderungenOhneBescheid(ctx, pool, leserID) }},
		{"Bescheide", func() (any, error) { return bescheide.LadeListe(ctx, false) }},
		{"Bescheide des Schülers", func() (any, error) { return bescheide.LadeZuSchueler(ctx, g.leser) }},
		{"Positionen des Bescheids", func() (any, error) { return bescheide.LadePositionen(ctx, g.bescheid) }},
		{"Forderungen ohne Bescheid", func() (any, error) { return bescheide.LadeForderungenOhneBescheid(ctx) }},
		{"Vorschlag: Forderungen", func() (any, error) { return bescheide.LadeOffeneForderungen(ctx, g.leser) }},
		{"Vorschlag: überfällige Bücher", func() (any, error) { return bescheide.LadeUeberfaelligeAusleihen(ctx, g.leser) }},

		{"Bestellhistorie", func() (any, error) {
			liste, platz, err := LadeBestellVerlauf(ctx, pool, 50, "")
			if err != nil {
				return nil, err
			}
			return liste, LadeBestellVerlaufPositionen(ctx, pool, liste, platz)
		}},
		{"Bestellung", func() (any, error) { return NewBestelldetailAbfragen(pool).Lade(ctx, g.bestellung) }},
		{"Bestellbericht", func() (any, error) {
			liste, platz, err := LadeBerichtBestellungen(ctx, pool, heute.AddDate(-1, 0, 0), heute, "", "")
			if err != nil {
				return nil, err
			}
			return liste, LadeBerichtPositionen(ctx, pool, liste, platz)
		}},
		{"Bestellung beim Lieferanten", func() (any, error) { return LadeOeffentlichePositionen(ctx, pool, g.bestellung) }},
		{"Bestellmail", func() (any, error) { return ladeBestellmailPositionen(ctx, pool, g.bestellung) }},
		{"Exemplare im Zulauf", func() (any, error) { return LadeExemplareImZulauf(ctx, pool) }},
		{"Bestellbedarf", func() (any, error) { return LadeBestellbedarf(ctx, pool, heute) }},
		{"Lieferanten", func() (any, error) { return LadeLieferanten(ctx, pool) }},

		{"Titelsuche", func() (any, error) { return katalog.FindeTitel(ctx, "Gleicher") }},
		{"Titelsuche beim Tippen", func() (any, error) {
			liste, _, err := katalog.FindeTitelUnscharf(ctx, "Gleicher", 50)
			return liste, err
		}},
		{"Katalog", func() (any, error) {
			liste, _, err := FindeImKatalog(ctx, pool, KatalogSuche{Sichtbar: OeffentlichSichtbar("bt"), Suchtext: "Gleicher", Grenze: 50})
			return liste, err
		}},
		{"Titel zum Bestellen", func() (any, error) { return FindeTitelZumBestellen(ctx, pool, "Gleicher") }},
		{"Titel unter der Signatur", func() (any, error) { return LadeTitelUnterSignatur(ctx, pool, "Gl 1", 50, false, Sortierung{}) }},
		{"Klassensätze", func() (any, error) { return titel.LadeKlassensatzGruppen(ctx, "", "") }},
		{"Schulbücher", func() (any, error) { return titel.LadeLernmittelTitel(ctx, "", true, LernmittelFilter{}) }},
		{"Flur-Monitor", func() (any, error) { return NewMonitorAbfragen(pool).LadeFolien(ctx, heute) }},
		{"Bestand als CSV", func() (any, error) {
			type zeile struct{ Felder []string }
			var zeilen []zeile
			err := titel.LadeTitelFuerCSVExport(ctx, func() error { return nil }, func(felder []string) error {
				zeilen = append(zeilen, zeile{append([]string(nil), felder...)})
				return nil
			})
			return zeilen, err
		}},

		{"Geräte", func() (any, error) { return NewGeraeteAbfragen(pool).LadeAlle(ctx) }},
		{"Konten", func() (any, error) { return NewKontoAbfragen(pool).LadeAlle(ctx) }},
		{"Leserdatei", func() (any, error) { return leser.LadeLeserListe(ctx, nil, "", LeserSortierung{}) }},
		{"Leserdatei nach Namen", func() (any, error) { return leser.LadeLeserListe(ctx, nil, "", nachName) }},
		{"Lesersuche", func() (any, error) {
			liste, _, err := leser.FindeUnscharf(ctx, "Gleich", 50)
			return liste, err
		}},
		{"Ausweise", func() (any, error) { return leser.LadeEtikettZeilen(ctx, g.alleLeser(ctx, pool)) }},
		{"Auskunft: Ausleihen", func() (any, error) { return LadeDSGVOAusleihen(ctx, pool, g.leser) }},
		{"Auskunft: Forderungen", func() (any, error) { return LadeDSGVOSchadensfaelle(ctx, pool, g.leser) }},
		{"Auskunft: Bescheide", func() (any, error) { return LadeDSGVOBescheide(ctx, pool, g.leser) }},
		{"Auskunft: Vorgänge des Kontos", func() (any, error) { return ladeDSGVOEigeneVorgaenge(ctx, pool, g.konto) }},
		{"Auskunft: Datensatz-Historie", func() (any, error) { return LadeDSGVOProtokollEintraege(ctx, pool, g.leser) }},
		{"Auskunft: Verwaltungsprotokoll", func() (any, error) { return LadeDSGVOVerwaltungsEintraege(ctx, pool, g.leser) }},
		{"Auskunft: Zugangskonto", func() (any, error) { return LadeDSGVOZugangskonto(ctx, pool, g.leserDesKontos) }},
		{"Auskunft: frühere Zugangskonten", func() (any, error) { return LadeDSGVOFruehereZugangskonten(ctx, pool, g.leser) }},

		{"Protokoll", func() (any, error) { return LadeProtokoll(ctx, pool, 100) }},
		{"Protokoll der Verwaltung", func() (any, error) { return LadeAdminProtokoll(ctx, pool, 100) }},
		{"Auskunft zum Barcode", func() (any, error) { return FindeThekenEreignisse(ctx, pool, g.exemplare, 100) }},
		{"Abholfach", func() (any, error) { return LadeAbholbereiteTitel(ctx, pool, g.leser) }},
		{"Admin-Konten", func() (any, error) { return NewBetriebszustandAbfragen(pool).LadeAktiveAdmins(ctx) }},
		{"LMF-Plan", func() (any, error) {
			return NewLMFAbfragen(pool).LadeTermine(ctx, g.lmfPlaene)
		}},
	}
}

func (g gleichstand) alleLeser(ctx context.Context, pool *pgxpool.Pool) []string {
	var ids []string
	if err := pool.QueryRow(ctx, `SELECT array_agg(id::text ORDER BY id) FROM leser`).Scan(&ids); err != nil {
		return nil
	}
	return ids
}

// legeGleichstaendeAn legt je Liste mindestens drei Zeilen an, die im Sortierwert gleich sind und
// sich in Barcode, Autor oder Betrag unterscheiden.
func legeGleichstaendeAn(t *testing.T, pool *pgxpool.Pool) gleichstand {
	t.Helper()
	ctx := context.Background()
	for _, anweisung := range []string{
		`INSERT INTO systematik_kategorien (kuerzel, bezeichnung) VALUES ('Deu', 'Deutsch') ON CONFLICT DO NOTHING`,
		// Sechs Schulbücher und sechs Titel der Bücherei, alle gleich benannt; zwei Schulbücher
		// ohne ein Exemplar, das noch zum Bestand zählt (Bestellbedarf, Zeilen ohne Barcode im CSV).
		`INSERT INTO buecher_titel (titel, autor, signatur, subject, ist_lernmittel, jahrgang_von, jahrgang_bis, cover_url)
		 SELECT 'Gleicher Titel', 'Autor ' || n, 'Gl 1', 'Deutsch', n <= 6, 10, 10, '/uploads/gleich_' || n || '.webp'
		 FROM generate_series(1, 12) n`,
		`INSERT INTO buecher_titel (titel, autor, subject, ist_lernmittel)
		 SELECT 'Vergriffener Titel', 'Autor ' || n, 'Deutsch', true FROM generate_series(1, 4) n`,
		`INSERT INTO buecher_exemplare (titel_id, barcode_id, zugang_am)
		 SELECT id, 'GL-' || substr(autor, 7) || '-' || n, CURRENT_DATE - 60
		 FROM buecher_titel, generate_series(1, 8) n WHERE titel = 'Gleicher Titel'`,
		`INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausgesondert, aussonderung_grund)
		 SELECT id, 'WEG-' || substr(autor, 7) || '-' || n, true, 'AUSSORTIERT'
		 FROM buecher_titel, generate_series(1, 6) n WHERE titel = 'Vergriffener Titel'`,

		`INSERT INTO schueler (barcode_id, vorname, nachname, klasse, abgaenger_jahr)
		 SELECT 'S-GL-' || n, 'Kim', 'Gleich', '10R1', 2030 FROM generate_series(1, 6) n`,
		`INSERT INTO benutzer (vorname, nachname, email, rolle)
		 SELECT 'Kim', 'Gleich', rolle || n || '@example.org', rolle::benutzer_rolle
		 FROM generate_series(1, 4) n, unnest(ARRAY['mitarbeiter', 'admin']) rolle`,

		// Der erste Schüler hat von jedem Titel ein Buch, alle haben dasselbe Schulbuch; alles am
		// selben Tag ausgeliehen und am selben Tag fällig.
		`INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist)
		 SELECT e.id, s.id, date_trunc('day', now()) - interval '20 days', date_trunc('day', now()) - interval '5 days'
		 FROM buecher_exemplare e JOIN schueler s ON s.barcode_id = 'S-GL-1' WHERE e.barcode_id LIKE 'GL-%-1'`,
		`INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist)
		 SELECT e.id, s.id, date_trunc('day', now()) - interval '20 days', date_trunc('day', now()) - interval '5 days'
		 FROM schueler s JOIN buecher_exemplare e ON e.barcode_id = 'GL-1-' || substr(s.barcode_id, 6)
		 WHERE s.barcode_id <> 'S-GL-1'`,
		`INSERT INTO ausleihen (exemplar_id, schueler_id, ausgeliehen_am, rueckgabe_frist, rueckgabe_am)
		 SELECT e.id, s.id, date_trunc('day', now()) - interval '20 days', date_trunc('day', now()) - interval '5 days', now()
		 FROM schueler s JOIN buecher_exemplare e ON e.barcode_id LIKE 'WEG-%-' || substr(s.barcode_id, 6)`,
		`INSERT INTO class_books (class_name, book_id)
		 SELECT '10R1', id FROM buecher_titel WHERE titel = 'Gleicher Titel' AND ist_lernmittel`,

		`INSERT INTO schadensersatz_bescheide (schueler_id, mittel, kassenjahr, laufende_nr, referenznummer, frist_bis, erstellt_am)
		 SELECT s.id, 'land', 2030, n, 'GL-' || n, CURRENT_DATE + 28, date_trunc('day', now())
		 FROM schueler s, generate_series(1, 5) n WHERE s.barcode_id = 'S-GL-1'`,
		// Acht Forderungen zu demselben Titel mit acht Beträgen, vier davon auf dem ersten Bescheid.
		`INSERT INTO schadensfaelle (exemplar_id, schueler_id, beschreibung, betrag, art, erstellt_am, bescheid_id)
		 SELECT e.id, b.schueler_id, 'Wasserschaden', substr(e.barcode_id, 6)::int, 'beschaedigt', date_trunc('day', now()),
		        CASE WHEN substr(e.barcode_id, 6)::int <= 4 THEN b.id END
		 FROM buecher_exemplare e, schadensersatz_bescheide b
		 WHERE e.barcode_id LIKE 'GL-1-%' AND b.referenznummer = 'GL-1'`,
		// Je eine offene Forderung auf den anderen Bescheiden: Erledigte stehen nicht in der Liste.
		`INSERT INTO schadensfaelle (exemplar_id, schueler_id, beschreibung, betrag, art, erstellt_am, bescheid_id)
		 SELECT e.id, b.schueler_id, 'Wasserschaden', 5, 'beschaedigt', date_trunc('day', now()), b.id
		 FROM schadensersatz_bescheide b JOIN buecher_exemplare e ON e.barcode_id = 'GL-3-' || b.laufende_nr
		 WHERE b.referenznummer IN ('GL-2', 'GL-3', 'GL-4', 'GL-5')`,
		// Eine Forderung je weiterem Schüler, noch auf keinem Bescheid.
		`INSERT INTO schadensfaelle (exemplar_id, schueler_id, beschreibung, betrag, art, erstellt_am)
		 SELECT e.id, s.id, 'Verloren', 5, 'nicht_zurueckgegeben', date_trunc('day', now())
		 FROM schueler s JOIN buecher_exemplare e ON e.barcode_id = 'GL-2-' || substr(s.barcode_id, 6)
		 WHERE s.barcode_id <> 'S-GL-1'`,

		`INSERT INTO lieferanten (name, email, kundennummer)
		 SELECT 'Gleicher Name', 'lieferant' || n || '@example.org', 'K' || n FROM generate_series(1, 4) n`,
		`INSERT INTO bestellungen_verlauf (lieferant_name, lieferant_email, kundennummer, bestelldatum, mittel)
		 SELECT 'Gleicher Name', 'bestellung@example.org', 'K' || n, date_trunc('day', now()) - interval '30 days', 'land'
		 FROM generate_series(1, 5) n`,
		`INSERT INTO bestellungen_positionen (bestellung_id, titel_name, isbn, menge)
		 SELECT id, 'Gleicher Titel', 'ISBN ' || n, n FROM bestellungen_verlauf, generate_series(1, 5) n`,
		`INSERT INTO buecher_exemplare (titel_id, barcode_id, ist_ausleihbar, bestellstatus, bestellung_id, erstellt_am)
		 SELECT t.id, 'NEU-' || substr(t.autor, 7), false, 'bestellt', b.id, date_trunc('day', now())
		 FROM buecher_titel t, bestellungen_verlauf b WHERE t.titel = 'Gleicher Titel' AND b.kundennummer = 'K1'`,

		`INSERT INTO geraete (modellname, barcode_id, erstellt_am)
		 SELECT 'Gleiches Gerät', 'G-' || n, date_trunc('day', now()) FROM generate_series(1, 5) n`,

		// Acht Bücher, die das Nachbuchen vom zweiten Schüler auf den ersten umbucht.
		`INSERT INTO audit_log (tabelle, aktion, datensatz_id, bearbeiter_id, details)
		 SELECT 'ausleihen', vorgang.aktion, e.id, k.id, jsonb_build_object('schueler_id', s.id)
		 FROM buecher_exemplare e, benutzer k, schueler s,
		      (VALUES ('RETURN', 'S-GL-2'), ('CHECKOUT', 'S-GL-1')) AS vorgang(aktion, ausweis)
		 WHERE e.barcode_id LIKE 'GL-1-%' AND k.email = 'admin1@example.org' AND s.barcode_id = vorgang.ausweis`,
		`INSERT INTO audit_logs (admin_id, aktion, ip_adresse)
		 SELECT id, 'EINGRIFF_' || n, '127.0.0.' || n FROM benutzer, generate_series(1, 5) n WHERE email = 'admin1@example.org'`,
		// Einträge über den ersten Schüler, über ein Konto und über drei gelöschte Konten, je Gruppe in
		// einer Transaktion und damit zur selben Zeit.
		`INSERT INTO audit_logs (aktion, details)
		 SELECT 'EINTRAG_' || n, jsonb_build_object('schueler_id', s.id) FROM schueler s, generate_series(1, 5) n WHERE s.barcode_id = 'S-GL-1'`,
		`INSERT INTO audit_log (tabelle, aktion, datensatz_id, details)
		 SELECT 'benutzer', 'DELETE', gen_random_uuid(), jsonb_build_object('schueler_id', s.id, 'email', 'weg' || n || '@example.org')
		 FROM schueler s, generate_series(1, 3) n WHERE s.barcode_id = 'S-GL-1'`,
		`INSERT INTO audit_logs (aktion, details)
		 SELECT 'KONTO_' || n, jsonb_build_object('ziel_id', k.id)
		 FROM (SELECT id FROM benutzer WHERE email = 'admin1@example.org'
		       UNION ALL SELECT datensatz_id FROM audit_log WHERE tabelle = 'benutzer' AND aktion = 'DELETE') k, generate_series(1, 4) n`,
		`INSERT INTO vormerkungen (titel_id, schueler_id, status, bereitgestellt_bis)
		 SELECT t.id, s.id, 'abholbereit', date_trunc('day', now()) + interval '3 days'
		 FROM buecher_titel t, schueler s WHERE s.barcode_id = 'S-GL-1' AND t.autor IN ('Autor 1', 'Autor 2', 'Autor 3')`,
		// Rückgabe und Ausgabe am selben Tag zur selben Stunde.
		`INSERT INTO lmf_plaene (art, schuljahr_beginn, erster_tag, letzter_tag, letzte_stunde)
		 VALUES ('rueckgabe', CURRENT_DATE, CURRENT_DATE, CURRENT_DATE, 6), ('ausgabe', CURRENT_DATE, CURRENT_DATE, NULL, NULL)`,
		`INSERT INTO lmf_termine (plan_id, art, position, datum, stunde)
		 SELECT id, art, n, CURRENT_DATE, n FROM lmf_plaene, generate_series(1, 4) n`,
	} {
		if _, err := pool.Exec(ctx, anweisung); err != nil {
			t.Fatalf("Gleichstände anlegen: %v\n%s", err, anweisung)
		}
	}

	var g gleichstand
	if err := pool.QueryRow(ctx, `
		SELECT (SELECT id::text FROM schueler WHERE barcode_id = 'S-GL-1'),
		       (SELECT titel_id::text FROM buecher_exemplare WHERE barcode_id = 'GL-1-1'),
		       (SELECT id::text FROM bestellungen_verlauf WHERE kundennummer = 'K1'),
		       (SELECT id::text FROM schadensersatz_bescheide WHERE referenznummer = 'GL-1'),
		       (SELECT id::text FROM benutzer WHERE email = 'admin1@example.org'),
		       (SELECT leser_id::text FROM benutzer WHERE email = 'admin1@example.org'),
		       (SELECT array_agg(id::text) FROM ausleihen WHERE rueckgabe_am IS NULL),
		       (SELECT array_agg(id::text) FROM buecher_exemplare WHERE barcode_id LIKE 'GL-1-%'),
		       (SELECT array_agg(id::text) FROM lmf_plaene)`).
		Scan(&g.leser, &g.titel, &g.bestellung, &g.bescheid, &g.konto, &g.leserDesKontos, &g.ausleihen, &g.exemplare, &g.lmfPlaene); err != nil {
		t.Fatal(err)
	}
	return g
}

// mischeZeilenlage legt die Zeilen der Tabellen in eine andere Reihenfolge auf die Platte, ohne
// einen Wert zu ändern: dasselbe, was im Betrieb jede Änderung mit einer einzelnen Zeile tut.
func mischeZeilenlage(t *testing.T, pool *pgxpool.Pool, runde int) {
	t.Helper()
	for tabelle, kennung := range map[string]string{
		"audit_log": "id", "audit_logs": "id", "ausleihen": "id", "bestellungen_positionen": "id", "bestellungen_verlauf": "id", "benutzer": "id",
		"buecher_exemplare": "id", "buecher_titel": "id", "class_books": "book_id", "geraete": "id", "leser": "id",
		"lieferanten": "id", "lmf_termine": "id", "schadensersatz_bescheide": "id", "schadensfaelle": "id", "vormerkungen": "id",
	} {
		if _, err := pool.Exec(context.Background(), fmt.Sprintf(`
			CREATE INDEX probe_zeilenlage ON %[1]s (md5(%[2]s::text || '%[3]d'));
			CLUSTER %[1]s USING probe_zeilenlage;
			DROP INDEX probe_zeilenlage`, tabelle, kennung, runde)); err != nil {
			t.Fatalf("Zeilen von %s mischen: %v", tabelle, err)
		}
	}
}
