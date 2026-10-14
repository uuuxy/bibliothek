package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"bibliothek/api/druck"
	"bibliothek/api/tuer"
	"bibliothek/db"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/service"
	"bibliothek/internal/smtptest"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"
	"bibliothek/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Die Etiketten-Kette: Wareneingang → Etikettenstatus → Nachdruck-Liste.
//
// Die Glieder sind einzeln geprüft, die ÜBERGÄNGE nicht — und dort sitzt hier eine ganze
// Reihe stiller Ausfälle:
//
//   - Der Wareneingang schreibt an denselben Zeilen (ist_ausleihbar, zustand_notiz). Nähme
//     er etikett_gedruckt mit, verschwänden frisch gelieferte Bücher ohne Aufkleber
//     lautlos aus der Nachdruck-Liste — niemand vermisst, was nie in der Liste stand.
//   - Liste und Zähler haben zwei getrennte Abfragen. Dass sie dieselbe Bedingung
//     benutzen, behauptet bisher nur ein Kommentar (repository.EtikettOffenBedingung); driften sie
//     auseinander, nennt der Hinweis im Bestellwesen eine Zahl, die zu keiner Liste passt.
//   - Der Hauptlieferant klebt selbst. Seine Exemplare dürfen nach dem Wareneingang NICHT
//     auf der Nachdruck-Liste stehen, sonst klebt die Bibliothek ein zweites Etikett auf
//     ein bereits beklebtes Buch.

// jsonHolen ruft einen Handler und liest die Antwort in ziel.
func jsonHolen(t *testing.T, handler http.HandlerFunc, pfad string, ziel any) {
	t.Helper()
	rec := httptest.NewRecorder()
	handler(rec, httptest.NewRequest(http.MethodGet, pfad, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: Status %d — %s", pfad, rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), ziel); err != nil {
		t.Fatalf("GET %s: Antwort unlesbar: %v", pfad, err)
	}
}

// offeneEtikettenUeberHandler liefert Liste und Zähler — die beiden Wege zur selben Frage.
//
// Bewusst über die HTTP-Handler und nicht über eigenes SQL: Der Helfer in
// internal/service/haendler_beklebt_pg_test.go schreibt die Bedingung noch einmal selbst hin
// ("bewusst dieselbe wie EtikettOffenBedingung") und kann eine Abweichung im Produktivcode
// deshalb gar nicht sehen — er würde mitwandern, nur eben nur im Test.
func offeneEtikettenUeberHandler(t *testing.T, srv *Server) (liste []druck.ExemplarOhneEtikett, anzahl int) {
	t.Helper()
	jsonHolen(t, srv.druck().EtikettenOffenHandler(), "/api/exemplare/etiketten-offen", &liste)

	var zaehler struct {
		Anzahl int `json:"anzahl"`
	}
	jsonHolen(t, srv.druck().EtikettenOffenAnzahlHandler(), "/api/exemplare/etiketten-offen/anzahl", &zaehler)
	return liste, zaehler.Anzahl
}

func enthaeltBarcode(liste []druck.ExemplarOhneEtikett, barcode string) bool {
	for _, e := range liste {
		if e.BarcodeID == barcode {
			return true
		}
	}
	return false
}

// wareneingang bucht alle noch nicht freigegebenen Exemplare ein — wie der Knopf im
// Bestellwesen, über denselben Dienst.
func wareneingang(t *testing.T, pool *pgxpool.Pool) []service.EingebuchtesExemplar {
	t.Helper()
	ctx := context.Background()
	ids := testdaten.LadeExemplarIDsDerBestellung(t, pool)
	if len(ids) == 0 {
		t.Fatal("nichts einzubuchen — der Testaufbau hat keine Exemplare erzeugt")
	}
	items, err := service.BucheWareneingang(ctx, pool, repository.NewProtokollAbfragen(pool), service.WareneingangAngaben{
		ExemplarIDs:  ids,
		BearbeiterID: "",
		IPAdresse:    "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("Wareneingang: %v", err)
	}
	return items
}

func TestEtikettenkette_NormalerLieferantBleibtAufDerListeBisGedruckt(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	testdaten.SetzeOeffentlicheAdresse(t, pool, "")
	sitzungen := tuertest.MailAbfangen(t)

	srv := &Server{Basis: tuer.Basis{DB: &db.Database{Pool: pool}}}
	lieferant := testdaten.LegeLieferantAn(t, pool, "Cornelsen-Kette", false)
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Etikettenkette", 0)

	bestellTuer := srv.bestellung().SubmitOrderHandler(service.NewBestellDienst(srv.DB, repository.NewKatalogAbfragen(pool)))
	if rec := tuertest.Bestelle(t, bestellTuer, lieferant, titel); rec.Code != http.StatusOK {
		t.Fatalf("Bestellung: Status %d — %s", rec.Code, rec.Body.String())
	}
	smtptest.WarteAufMail(t, sitzungen)

	barcodes := testdaten.LadeBarcodesDerBestellung(t, pool)
	if len(barcodes) != 2 {
		t.Fatalf("Exemplare = %v, erwartet 2", barcodes)
	}

	// Wareneingang: freigeben, ohne den Etikettenstatus anzufassen.
	items := wareneingang(t, pool)
	for _, item := range items {
		if item.EtikettGedruckt {
			t.Errorf("%s kommt aus dem Wareneingang als 'Etikett gedruckt' zurück — der Druckvorschlag "+
				"nach der Lieferung würde dieses Buch überspringen", item.BarcodeID)
		}
	}

	// Nachdruck-Liste UND Zähler müssen dasselbe sagen.
	liste, anzahl := offeneEtikettenUeberHandler(t, srv)
	if anzahl != len(liste) {
		t.Errorf("Zähler nennt %d, die Liste hat %d Zeilen — zwei Abfragen, zwei Wahrheiten", anzahl, len(liste))
	}
	for _, barcode := range barcodes {
		if !enthaeltBarcode(liste, barcode) {
			t.Errorf("%s fehlt in der Nachdruck-Liste, obwohl das Etikett noch aussteht", barcode)
		}
	}

	// Druck gegenbuchen — der Weg, über den die Liste überhaupt leer werden kann.
	gedruckt := postJSON(t, srv.druck().EtikettenGedrucktHandler(), "/api/exemplare/etiketten-gedruckt",
		map[string]any{"barcode_ids": barcodes})
	if gedruckt["markiert"] != float64(len(barcodes)) {
		t.Errorf("vermerkt wurden %v Etiketten, erwartet %d", gedruckt["markiert"], len(barcodes))
	}

	liste, anzahl = offeneEtikettenUeberHandler(t, srv)
	if anzahl != len(liste) {
		t.Errorf("nach dem Druck: Zähler %d, Liste %d Zeilen", anzahl, len(liste))
	}
	for _, barcode := range barcodes {
		if enthaeltBarcode(liste, barcode) {
			t.Errorf("%s steht nach dem Gegenbuchen weiter auf der Nachdruck-Liste", barcode)
		}
	}

	// Und der Weg zurück (Papierstau): Zurücksetzen bringt sie wieder.
	postJSON(t, srv.druck().EtikettenZuruecksetzenHandler(), "/api/exemplare/etiketten-zuruecksetzen",
		map[string]any{"barcode_ids": barcodes})
	liste, _ = offeneEtikettenUeberHandler(t, srv)
	for _, barcode := range barcodes {
		if !enthaeltBarcode(liste, barcode) {
			t.Errorf("%s kam nach dem Zurücksetzen nicht auf die Liste zurück — der Papierstau-Fall "+
				"wäre eine Einbahnstrasse", barcode)
		}
	}
}

// Die Gegenrichtung: Beim Hauptlieferanten klebt der Händler. Seine Exemplare dürfen die
// Nachdruck-Liste zu keinem Zeitpunkt sehen — auch nicht nach dem Wareneingang, der die
// Zeilen erneut anfasst.
func TestEtikettenkette_HauptlieferantErscheintNieAufDerNachdruckListe(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	testdaten.SetzeOeffentlicheAdresse(t, pool, "https://bib.example.invalid")
	sitzungen := tuertest.MailAbfangen(t)

	srv := &Server{Basis: tuer.Basis{DB: &db.Database{Pool: pool}}}
	lieferant := testdaten.LegeLieferantAn(t, pool, "Musterbuch-Etikettenkette", true)
	titel := testdaten.LegeTitelAn(t, pool, "LMF-Beklebt", 0)

	bestellTuer := srv.bestellung().SubmitOrderHandler(service.NewBestellDienst(srv.DB, repository.NewKatalogAbfragen(pool)))
	if rec := tuertest.Bestelle(t, bestellTuer, lieferant, titel); rec.Code != http.StatusOK {
		t.Fatalf("Bestellung: Status %d — %s", rec.Code, rec.Body.String())
	}
	smtptest.WarteAufMail(t, sitzungen)

	barcodes := testdaten.LadeBarcodesDerBestellung(t, pool)
	liste, anzahl := offeneEtikettenUeberHandler(t, srv)
	if anzahl != 0 || len(liste) != 0 {
		t.Fatalf("vor dem Wareneingang stehen %d Zeilen (Zähler %d) auf der Nachdruck-Liste — "+
			"der Händler klebt selbst", len(liste), anzahl)
	}

	items := wareneingang(t, pool)
	for _, item := range items {
		if !item.EtikettGedruckt {
			t.Errorf("%s meldet nach dem Wareneingang 'Etikett fehlt' — die Bibliothek bekäme einen "+
				"Druckvorschlag für ein bereits beklebtes Buch", item.BarcodeID)
		}
	}

	liste, anzahl = offeneEtikettenUeberHandler(t, srv)
	if anzahl != 0 || len(liste) != 0 {
		t.Errorf("nach dem Wareneingang stehen %d Zeilen (Zähler %d) auf der Liste: %v",
			len(liste), anzahl, barcodes)
	}
}

// postJSON ruft einen schreibenden Handler mit JSON-Body und liefert die Antwort.
func postJSON(t *testing.T, handler http.HandlerFunc, pfad string, body map[string]any) map[string]any {
	t.Helper()
	roh, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("Body bauen: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, pfad, strings.NewReader(string(roh)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST %s: Status %d — %s", pfad, rec.Code, rec.Body.String())
	}
	var antwort map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &antwort); err != nil {
		t.Fatalf("POST %s: Antwort unlesbar: %v", pfad, err)
	}
	return antwort
}

// Der Zähler muss dieselben Filter verstehen wie die Liste.
//
// Anlass (04.09.2026): Die Liste ist bei 300 Zeilen gedeckelt, sagte das aber nicht — am
// Reiter stand "30674", darunter lagen 300 Zeilen, und nichts verband die beiden Zahlen.
// Seitdem nennt die Fusszeile beide ("300 von 30.674"), und dafuer muss der Zaehler
// dieselbe Menge zaehlen, die die Liste zeigt. Verstuende er status/q nicht, stuende unter
// einer gefilterten Liste die Zahl des ungefilterten Bestands — eine Angabe, die
// schlimmer ist als gar keine, weil sie glaubwuerdig aussieht.
func TestEtikettenkette_ZaehlerFolgtDenFilternDerListe(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	srv := &Server{Basis: tuer.Basis{DB: &db.Database{Pool: pool}}}
	ctx := context.Background()

	// Drei offene und zwei erledigte Exemplare unter einer eigenen Marke, dazu ein
	// Fremdkoerper ohne die Marke: Ohne den waere ein Zaehler, der `q` schlicht ignoriert,
	// zufaellig richtig.
	if _, err := pool.Exec(ctx, `
		WITH t AS (
			INSERT INTO buecher_titel (titel, autor) VALUES ('ZAEHLERMARKE Titel', 'A') RETURNING id
		), f AS (
			INSERT INTO buecher_titel (titel, autor) VALUES ('Anderer Titel', 'B') RETURNING id
		), a AS (
			INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
			SELECT t.id, 'ZM-OFFEN-' || g, false, CURRENT_DATE FROM t, generate_series(1, 3) AS g
		), b AS (
			INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
			SELECT t.id, 'ZM-FERTIG-' || g, true, CURRENT_DATE FROM t, generate_series(1, 2) AS g
		)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
		SELECT f.id, 'ZM-FREMD-1', false, CURRENT_DATE FROM f
	`); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	faelle := []struct {
		name    string
		query   string
		erwarte int
	}{
		{"offen mit Marke", "?q=ZAEHLERMARKE", 3},
		{"erledigt mit Marke", "?q=ZAEHLERMARKE&status=erledigt", 2},
		{"alle mit Marke", "?q=ZAEHLERMARKE&status=alle", 5},
		{"offen ueber Barcode", "?q=ZM-FREMD", 1},
	}

	for _, f := range faelle {
		t.Run(f.name, func(t *testing.T) {
			var liste []druck.ExemplarOhneEtikett
			jsonHolen(t, srv.druck().EtikettenOffenHandler(), "/api/exemplare/etiketten-offen"+f.query, &liste)

			var zaehler struct {
				Anzahl int `json:"anzahl"`
			}
			jsonHolen(t, srv.druck().EtikettenOffenAnzahlHandler(),
				"/api/exemplare/etiketten-offen/anzahl"+f.query, &zaehler)

			if len(liste) != f.erwarte {
				t.Errorf("Liste hat %d Zeilen, erwartet %d", len(liste), f.erwarte)
			}
			if zaehler.Anzahl != f.erwarte {
				t.Errorf("Zaehler nennt %d, erwartet %d — die Fusszeile der Liste zeigte damit "+
					"eine Zahl aus einer anderen Menge als die Zeilen darueber", zaehler.Anzahl, f.erwarte)
			}
		})
	}

	// Der Stichtag bleibt, was er war: die Zahl fuer das Altbestand-Aufraeumen, also
	// ausschliesslich OFFENE Etiketten. Ein `bis`, das ploetzlich auch Erledigte zaehlte,
	// wuerde im Dialog eine zu grosse Zahl versprechen.
	var mitStichtag struct {
		Anzahl int `json:"anzahl"`
	}
	jsonHolen(t, srv.druck().EtikettenOffenAnzahlHandler(),
		"/api/exemplare/etiketten-offen/anzahl?bis="+time.Now().Format(tuer.DatumsformatISO), &mitStichtag)
	if mitStichtag.Anzahl != 4 {
		t.Errorf("Stichtag-Zaehler nennt %d, erwartet 4 (drei markierte + ein fremdes offenes)",
			mitStichtag.Anzahl)
	}
}

// Liste und Zähler vergleichen den Suchtext mit dem Wortlaut des Titels. Die Datenbank
// speichert Titeltexte mit einem Leerzeichen zwischen den Wörtern (Migration 160), und beide
// lesen den Suchtext in derselben Form (etikettenSuchtext): Wer den Titel tippt, wie er in
// Altsoftware stand, findet seine Etiketten trotzdem.
func TestEtikettenkette_LeerraumInFolgeTrenntSuchtextUndTitelNicht(t *testing.T) {
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)

	srv := &Server{Basis: tuer.Basis{DB: &db.Database{Pool: pool}}}
	ctx := context.Background()
	geschuetzt := string(rune(0x00A0))

	// Zwei offene Exemplare am Titel, dazu ein fremdes: Ohne das wäre eine Suche, die
	// alles trifft, zufällig richtig.
	if _, err := pool.Exec(ctx, `
		WITH t AS (
			INSERT INTO buecher_titel (titel) VALUES ($1) RETURNING id
		), f AS (
			INSERT INTO buecher_titel (titel) VALUES ('Anderer Titel') RETURNING id
		), a AS (
			INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
			SELECT t.id, 'LR-OFFEN-' || g, false, CURRENT_DATE FROM t, generate_series(1, 2) AS g
		)
		INSERT INTO buecher_exemplare (titel_id, barcode_id, etikett_gedruckt, erworben_am)
		SELECT f.id, 'LR-FREMD-1', false, CURRENT_DATE FROM f
	`, "La  Peste"); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	for _, suchtext := range []string{"La Peste", "La  Peste", "la" + geschuetzt + "pes"} {
		query := "?q=" + url.QueryEscape(suchtext)
		var liste []druck.ExemplarOhneEtikett
		jsonHolen(t, srv.druck().EtikettenOffenHandler(), "/api/exemplare/etiketten-offen"+query, &liste)
		var zaehler struct {
			Anzahl int `json:"anzahl"`
		}
		jsonHolen(t, srv.druck().EtikettenOffenAnzahlHandler(), "/api/exemplare/etiketten-offen/anzahl"+query, &zaehler)
		if len(liste) != 2 || zaehler.Anzahl != 2 {
			t.Errorf("Suche %+q: Liste %d Zeilen, Zähler %d — erwartet je 2", suchtext, len(liste), zaehler.Anzahl)
		}
	}
}
