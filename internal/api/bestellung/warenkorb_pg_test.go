package bestellung

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/db"
	"bibliothek/internal/mailservice"
	"bibliothek/internal/pgtest"
	"bibliothek/internal/pkg/mitteltopf"
	"bibliothek/internal/repository"
	"bibliothek/internal/testdaten"
	"bibliothek/internal/tuertest"

	"github.com/jackc/pgx/v5/pgxpool"
)

// warenkorbSchritt ist ein Aufruf einer Tür des Warenkorbs mit dem, was danach gilt: Status,
// Meldung, die Zahl der Signale „warenkorb“ und der Warenkorb, wie ihn das nächste Laden zeigt.
type warenkorbSchritt struct {
	name             string
	methode, titelID string
	rumpf            string
	status           int
	meldung          string
	signale          int
	danach           []string
}

func baueWarenkorbTueren(t *testing.T) (*Tueren, *pgxpool.Pool, func(string) int) {
	t.Helper()
	pool := pgtest.Pool(t)
	testdaten.LeereBestandsdaten(t, pool)
	broker, signale := tuertest.BeobachteLeitung(t)
	return &Tueren{Basis: &tuer.Basis{DB: &db.Verbindung{Pool: pool}, Broker: broker}}, pool, signale
}

// rufeWarenkorb ruft die Tür zur Methode, wie das Fenster des Bestellwesens.
func rufeWarenkorb(srv *Tueren, methode, titelID, rumpf string) *httptest.ResponseRecorder {
	tueren := map[string]http.HandlerFunc{
		http.MethodGet: srv.Warenkorb(), http.MethodPost: srv.WarenkorbPositionAnlegen(),
		http.MethodPatch: srv.WarenkorbPositionAendern(), http.MethodDelete: srv.WarenkorbPositionLoeschen(),
	}
	req := httptest.NewRequest(methode, "/api/warenkorb", strings.NewReader(rumpf))
	req.Header.Set("Content-Type", "application/json")
	req.SetPathValue("id", titelID)
	rec := httptest.NewRecorder()
	tueren[methode](rec, req)
	return rec
}

// warenkorbZeilen liest den Warenkorb aus einer Antwort, je Zeile „Titel Menge Preis Vorschlag
// Etiketten Topf“.
func warenkorbZeilen(t *testing.T, rec *httptest.ResponseRecorder) []string {
	t.Helper()
	var positionen []repository.WarenkorbPosition
	if err := json.Unmarshal(rec.Body.Bytes(), &positionen); err != nil {
		t.Fatalf("Antwort %d %q: %v", rec.Code, rec.Body.String(), err)
	}
	zeilen := []string{}
	for _, p := range positionen {
		zeilen = append(zeilen, fmt.Sprintf("%s %d %s %s %t %s",
			p.Titel, p.Menge, p.Preis.Text(), p.PreisVorschlag.Text(), p.MitEtiketten, p.Mittel))
	}
	return zeilen
}

func pruefeWarenkorbSchritte(t *testing.T, srv *Tueren, signale func(string) int, schritte []warenkorbSchritt) {
	t.Helper()
	for _, s := range schritte {
		rec := rufeWarenkorb(srv, s.methode, s.titelID, s.rumpf)
		if rec.Code != s.status || !strings.Contains(rec.Body.String(), s.meldung) {
			t.Errorf("%s: %d %s, erwartet %d mit %q", s.name, rec.Code, rec.Body.String(), s.status, s.meldung)
		}
		if n := signale("warenkorb"); n != s.signale {
			t.Errorf("%s: %d Signale, erwartet %d", s.name, n, s.signale)
		}
		geladen := warenkorbZeilen(t, rufeWarenkorb(srv, http.MethodGet, "", ""))
		if !slices.Equal(geladen, s.danach) {
			t.Errorf("%s: Warenkorb %q, erwartet %q", s.name, geladen, s.danach)
		}
		if rec.Code == http.StatusOK && !slices.Equal(warenkorbZeilen(t, rec), geladen) {
			t.Errorf("%s: Antwort %q zeigt nicht den Warenkorb danach %q", s.name, warenkorbZeilen(t, rec), geladen)
		}
	}
}

func zugangsRumpf(titelID string, menge int, vorschlag string, etiketten bool, mittel string) string {
	return fmt.Sprintf(`{"titel_id":%q,"menge":%d,"preis_vorschlag":%s,"generate_barcodes":%t,"mittel":%q}`,
		titelID, menge, vorschlag, etiketten, mittel)
}

// Ein zweites Hineinlegen zählt die Menge dazu bis zur Grenze einer Position; Topf und ein Preis
// bleiben, Etiketten schaltet es nur ein, und ein leerer Preis nimmt den Ladenpreis an.
func TestWarenkorb_HineinlegenZaehltZusammen(t *testing.T) {
	srv, pool, signale := baueWarenkorbTueren(t)
	a, b := testdaten.LegeTitelAn(t, pool, "Warenkorb A"), testdaten.LegeTitelAn(t, pool, "Warenkorb B")
	if leer := rufeWarenkorb(srv, http.MethodGet, "", ""); strings.TrimSpace(leer.Body.String()) != "[]" {
		t.Fatalf("leerer Warenkorb: %d %q, erwartet []", leer.Code, leer.Body.String())
	}
	post, ok := http.MethodPost, http.StatusOK
	a3 := []string{"Warenkorb A 3 12,50 12,50 false land"}
	a5 := []string{"Warenkorb A 5 12,50 12,50 true land"}
	ab := append(slices.Clone(a5), "Warenkorb B 2 9,99 9,99 true spende")
	pruefeWarenkorbSchritte(t, srv, signale, []warenkorbSchritt{
		{"A hinein", post, "", zugangsRumpf(a, 3, "12.5", false, mitteltopf.Land), ok, "", 1, a3},
		{"A noch einmal", post, "", zugangsRumpf(a, 2, "15", true, mitteltopf.Schultraeger), ok, "", 1, a5},
		{"B ohne Ladenpreis", post, "", zugangsRumpf(b, 1, "0", true, mitteltopf.Spende), ok, "", 1,
			append(slices.Clone(a5), "Warenkorb B 1 0,00 0,00 true spende")},
		{"B mit Ladenpreis", post, "", zugangsRumpf(b, 1, "9.99", false, mitteltopf.Spende), ok, "", 1, ab},
		{"A über die Grenze", post, "", zugangsRumpf(a, 196, "0", false, mitteltopf.Land), http.StatusBadRequest,
			meldungWarenkorbMengeSumme, 0, ab},
		{"Menge 0", post, "", zugangsRumpf(a, 0, "0", false, mitteltopf.Land), http.StatusBadRequest, meldungMengeUngueltig, 0, ab},
		{"Menge 201", post, "", zugangsRumpf(a, 201, "0", false, mitteltopf.Land), http.StatusBadRequest, meldungMengeUngueltig, 0, ab},
		{"Preis negativ", post, "", zugangsRumpf(a, 1, "-1", false, mitteltopf.Land), http.StatusBadRequest, meldungPreisUngueltig, 0, ab},
		{"Topf unbekannt", post, "", zugangsRumpf(a, 1, "0", false, "x"), http.StatusBadRequest, mitteltopf.MeldungUngueltig, 0, ab},
		{"Kennung ungültig", post, "", zugangsRumpf("x", 1, "0", false, mitteltopf.Land), http.StatusBadRequest, "", 0, ab},
		{"Feld unbekannt", post, "", `{"titel_id":"` + a + `","menge":1,"mittel":"land","preis":3}`, http.StatusBadRequest, "", 0, ab},
		{"Titel unbekannt", post, "", zugangsRumpf("00000000-0000-4000-8000-000000000000", 1, "0", false, mitteltopf.Land),
			http.StatusNotFound, tuer.MeldungTitelNichtGefunden, 0, ab},
		{"A bis zur Grenze", post, "", zugangsRumpf(a, 195, "0", false, mitteltopf.Land), ok, "", 1,
			[]string{"Warenkorb A 200 12,50 12,50 true land", "Warenkorb B 2 9,99 9,99 true spende"}},
	})
}

// Eine Änderung nimmt nur die genannten Felder. Den Ladenpreis nimmt eine Zeile nur an, solange
// sie keinen Preis trägt; eine Zeile, die es nicht mehr gibt, ist 404 ohne Signal.
func TestWarenkorb_AendernNimmtNurGenannteFelder(t *testing.T) {
	srv, pool, signale := baueWarenkorbTueren(t)
	a, b := testdaten.LegeTitelAn(t, pool, "Warenkorb A"), testdaten.LegeTitelAn(t, pool, "Warenkorb B")
	if rec := rufeWarenkorb(srv, http.MethodPost, "", zugangsRumpf(a, 3, "12.5", true, mitteltopf.Land)); rec.Code != http.StatusOK {
		t.Fatalf("hineinlegen: %d %s", rec.Code, rec.Body.String())
	}
	signale("warenkorb")
	patch, ok, falsch := http.MethodPatch, http.StatusOK, http.StatusBadRequest
	a10 := []string{"Warenkorb A 7 10,00 12,50 true land"}
	a14 := []string{"Warenkorb A 7 14,00 14,00 true land"}
	a8 := []string{"Warenkorb A 8 14,00 14,00 false spende"}
	pruefeWarenkorbSchritte(t, srv, signale, []warenkorbSchritt{
		{"Menge", patch, a, `{"menge":7}`, ok, "", 1, []string{"Warenkorb A 7 12,50 12,50 true land"}},
		{"Preis", patch, a, `{"preis":10}`, ok, "", 1, a10},
		{"Vorschlag bei Preis", patch, a, `{"preis_vorschlag":14}`, ok, "", 1, a10},
		{"Preis leer", patch, a, `{"preis":0}`, ok, "", 1, []string{"Warenkorb A 7 0,00 12,50 true land"}},
		{"Vorschlag ohne Preis", patch, a, `{"preis_vorschlag":14}`, ok, "", 1, a14},
		{"Etiketten und Topf", patch, a, `{"generate_barcodes":false,"mittel":"spende"}`, ok, "", 1,
			[]string{"Warenkorb A 7 14,00 14,00 false spende"}},
		{"Menge danach", patch, a, `{"menge":8}`, ok, "", 1, a8},
		{"Menge 0", patch, a, `{"menge":0}`, falsch, meldungMengeUngueltig, 0, a8},
		{"Menge 201", patch, a, `{"menge":201}`, falsch, meldungMengeUngueltig, 0, a8},
		{"Preis negativ", patch, a, `{"preis":-0.01}`, falsch, meldungPreisUngueltig, 0, a8},
		{"Topf unbekannt", patch, a, `{"mittel":""}`, falsch, mitteltopf.MeldungUngueltig, 0, a8},
		{"Feld unbekannt", patch, a, `{"titel_id":"` + b + `"}`, falsch, "", 0, a8},
		{"Kennung ungültig", patch, "x", `{"menge":1}`, falsch, meldungWarenkorbKennung, 0, a8},
		{"nicht im Warenkorb", patch, b, `{"menge":1}`, http.StatusNotFound, meldungWarenkorbOhneZeile, 0, a8},
	})
}

// Entfernen ist erledigt, auch wenn die Zeile schon fort ist; gemeldet wird nur, was wegfiel.
func TestWarenkorb_EntfernenMeldetNurWasWegfiel(t *testing.T) {
	srv, pool, signale := baueWarenkorbTueren(t)
	a, b := testdaten.LegeTitelAn(t, pool, "Warenkorb A"), testdaten.LegeTitelAn(t, pool, "Warenkorb B")
	for _, titel := range []string{a, b} {
		if rec := rufeWarenkorb(srv, http.MethodPost, "", zugangsRumpf(titel, 1, "0", true, mitteltopf.Land)); rec.Code != http.StatusOK {
			t.Fatalf("hineinlegen: %d %s", rec.Code, rec.Body.String())
		}
	}
	signale("warenkorb")
	nurB := []string{"Warenkorb B 1 0,00 0,00 true land"}
	pruefeWarenkorbSchritte(t, srv, signale, []warenkorbSchritt{
		{"A entfernen", http.MethodDelete, a, "", http.StatusOK, "", 1, nurB},
		{"A noch einmal", http.MethodDelete, a, "", http.StatusOK, "", 0, nurB},
		{"Kennung ungültig", http.MethodDelete, "x", "", http.StatusBadRequest, meldungWarenkorbKennung, 0, nurB},
	})
}

// Eine Bestellung nimmt genau ihre Titel aus dem Warenkorb, in ihrer Transaktion; eine
// abgewiesene nimmt nichts.
func TestWarenkorb_BestellungNimmtGenauIhreTitel(t *testing.T) {
	srv, pool, signale := baueWarenkorbTueren(t)
	lieferant := testdaten.LegeLieferantAn(t, pool, "Warenkorb-Händler", false)
	a, b := testdaten.LegeTitelAn(t, pool, "Warenkorb A"), testdaten.LegeTitelAn(t, pool, "Warenkorb B")
	for _, titel := range []string{a, b} {
		if rec := rufeWarenkorb(srv, http.MethodPost, "", zugangsRumpf(titel, 2, "9.5", false, mitteltopf.Land)); rec.Code != http.StatusOK {
			t.Fatalf("hineinlegen: %d %s", rec.Code, rec.Body.String())
		}
	}
	signale("bestellstand")
	if rec := bestelleMitTopf(t, srv, lieferant, b, ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("Bestellung ohne Topf: %d %s, erwartet 400", rec.Code, rec.Body.String())
	}
	if rec := bestelleMitTopf(t, srv, lieferant, a, mitteltopf.Land); rec.Code != http.StatusOK {
		t.Fatalf("Bestellung: %d %s", rec.Code, rec.Body.String())
	}
	if n := signale("bestellstand"); n != 2 {
		t.Errorf("%d Signale „bestellstand“, erwartet 2: vor der Mail und mit ihrem Stand", n)
	}
	want := []string{"Warenkorb B 2 9,50 9,50 false land"}
	if got := warenkorbZeilen(t, rufeWarenkorb(srv, http.MethodGet, "", "")); !slices.Equal(got, want) {
		t.Errorf("Warenkorb nach der Bestellung %q, erwartet %q", got, want)
	}
}

// beimSenden ist ein Versand, der jede Mail annimmt und dabei den Test aufruft.
type beimSenden func()

func (f beimSenden) Sende(context.Context, mailservice.Nachricht) error {
	f()
	return nil
}

func (beimSenden) IstKonfiguriert(context.Context) bool { return true }

// Zwei Plätze zeigen denselben Warenkorb. Bestellt der zweite, nachdem der erste bestellt hat, geht
// keine zweite Bestellung samt Mail hinaus: Die Titel liegen nicht mehr im Warenkorb. Warenkorb und
// Bestellbedarf der übrigen Fenster laden, bevor die Mail des ersten hinausgeht: Auf dem alten Bedarf
// stünde der Titel so lange wieder als fehlend da.
func TestWarenkorb_ZweiterPlatzBestelltNichtNochEinmal(t *testing.T) {
	srv, pool, signale := baueWarenkorbTueren(t)
	lieferant := testdaten.LegeLieferantAn(t, pool, "Warenkorb-Händler", false)
	titel := testdaten.LegeTitelAn(t, pool, "Warenkorb Doppelt")
	if rec := rufeWarenkorb(srv, http.MethodPost, "", zugangsRumpf(titel, 2, "9.5", false, mitteltopf.Land)); rec.Code != http.StatusOK {
		t.Fatalf("hineinlegen: %d %s", rec.Code, rec.Body.String())
	}
	signale("bestellstand")

	vorDerMail := 0
	srv.Mail = beimSenden(func() { vorDerMail = signale("bestellstand") })
	if rec := bestelleMitTopf(t, srv, lieferant, titel, mitteltopf.Land); rec.Code != http.StatusOK {
		t.Fatalf("erste Bestellung: %d %s", rec.Code, rec.Body.String())
	}
	if vorDerMail != 1 {
		t.Errorf("%d Signale „bestellstand“ vor der Mail, erwartet 1", vorDerMail)
	}
	if n := signale("bestellstand"); n != 1 {
		t.Errorf("%d Signale „bestellstand“ nach der Mail, erwartet 1 mit ihrem Stand", n)
	}
	rec := bestelleMitTopf(t, srv, lieferant, titel, mitteltopf.Land)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), meldungNichtImWarenkorb) {
		t.Errorf("zweite Bestellung: %d %s, erwartet 409 mit %q", rec.Code, rec.Body.String(), meldungNichtImWarenkorb)
	}
	var bestellungen int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM bestellungen_verlauf`).Scan(&bestellungen); err != nil {
		t.Fatal(err)
	}
	if bestellungen != 1 {
		t.Errorf("%d Bestellungen, erwartet 1", bestellungen)
	}
}

// Ein Fenster bestellt, was es zeigt. Hat ein anderer Platz gerade Menge oder Topf geändert, ginge
// sonst der alte Stand an den Händler: Die Bestellung wird abgewiesen, und die Zeile bleibt liegen.
func TestWarenkorb_GeaenderteZeileWirdNichtBestellt(t *testing.T) {
	srv, pool, _ := baueWarenkorbTueren(t)
	lieferant := testdaten.LegeLieferantAn(t, pool, "Warenkorb-Händler", false)
	titel := testdaten.LegeTitelAn(t, pool, "Warenkorb Geändert")
	if rec := rufeWarenkorb(srv, http.MethodPost, "", zugangsRumpf(titel, 2, "9.5", false, mitteltopf.Land)); rec.Code != http.StatusOK {
		t.Fatalf("hineinlegen: %d %s", rec.Code, rec.Body.String())
	}
	for _, aenderung := range []string{`{"menge":3}`, `{"mittel":"spende"}`} {
		if rec := rufeWarenkorb(srv, http.MethodPatch, titel, aenderung); rec.Code != http.StatusOK {
			t.Fatalf("ändern %s: %d %s", aenderung, rec.Code, rec.Body.String())
		}
		rec := bestelleMitTopf(t, srv, lieferant, titel, mitteltopf.Land)
		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), meldungNichtImWarenkorb) {
			t.Errorf("Bestellung nach %s: %d %s, erwartet 409 mit %q", aenderung, rec.Code, rec.Body.String(), meldungNichtImWarenkorb)
		}
		if rec := rufeWarenkorb(srv, http.MethodPatch, titel, `{"menge":2,"mittel":"land"}`); rec.Code != http.StatusOK {
			t.Fatalf("zurücksetzen: %d %s", rec.Code, rec.Body.String())
		}
	}
	if rec := bestelleMitTopf(t, srv, lieferant, titel, mitteltopf.Land); rec.Code != http.StatusOK {
		t.Errorf("Bestellung mit dem Stand des Warenkorbs: %d %s, erwartet 200", rec.Code, rec.Body.String())
	}
}
