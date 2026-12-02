package theke

// Das Live-Signal der Meldungsliste.
//
// Die Liste hängt am Band jedes Arbeitsplatzes. Ohne Signal zeigte der zweite Arbeitsplatz
// seine Zahl bis zur nächsten Anmeldung weiter; bei einer Theke mit zwei Rechnern hieße das:
// Einer quittiert, der andere sieht die erledigte Meldung den ganzen Tag.
//
// Gemeldet wird an der Wirkung, nicht an einer Liste der Ergebnisse, die eine Meldung
// erzeugen: Welche das sind, weiß der Dienst; eine zweite Liste in der Tür stimmte genau bis
// zur nächsten Meldung, die jemand hinzufügt. Deshalb zählt die Tür vorher und nachher, und
// genau das prüft dieser Test: Ein Nachbuchen ohne Abweichung schweigt, eines mit Abweichung
// meldet sich.

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bibliothek/internal/repository"
	"bibliothek/internal/service"
	"bibliothek/internal/sse"
	"bibliothek/internal/tuertest"

	"github.com/google/uuid"
)

func TestNachbuchMeldungen_SSESignalBeiAenderung(t *testing.T) {
	w := baueNachbuchWelt(t)

	broker := sse.NewBroker()
	ctx, cancel := context.WithCancel(context.Background())
	go broker.FuehreAus(ctx)
	w.srv.Broker = broker

	stream := httptest.NewServer(broker.Tuer(func(*http.Request) bool { return true }, func(*http.Request) string { return "" }, func(*http.Request) bool { return true }))
	resp, err := http.Get(stream.URL)
	if err != nil {
		cancel()
		stream.Close()
		t.Fatalf("SSE-Strom nicht erreichbar: %v", err)
	}
	// Reihenfolge wie in internal/api/system/einstellungen_sse_test.go: erst den Client-Body schließen, dann den
	// Broker beenden — sonst wartet httptest.Server.Close auf eine Verbindung, die noch
	// auf Ereignisse horcht, und der Test hängt bis zum Paket-Timeout.
	t.Cleanup(func() {
		if cerr := resp.Body.Close(); cerr != nil {
			t.Logf("SSE-Strom schließen: %v", cerr)
		}
		cancel()
		stream.CloseClientConnections()
		stream.Close()
	})

	ereignisse := make(chan string, 8)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			if z := sc.Text(); strings.HasPrefix(z, "event: ") {
				ereignisse <- strings.TrimPrefix(z, "event: ")
			}
		}
	}()
	naechstes := func(was string) string {
		t.Helper()
		select {
		case e := <-ereignisse:
			return e
		case <-time.After(3 * time.Second):
			t.Fatalf("kein SSE-Ereignis innerhalb von 3 s (%s)", was)
			return ""
		}
	}
	// Auf der Leitung liegt mehr als diese eine Sorte: Der Online-Scan meldet `action`.
	// Gewartet wird deshalb auf dieses Ereignis, nicht auf das nächste.
	warteAuf := func(was string) {
		t.Helper()
		for i := 0; i < 8; i++ {
			if naechstes(was) == "nachbuch-meldungen" {
				return
			}
		}
		t.Fatalf("kein Ereignis nachbuch-meldungen (%s)", was)
	}
	// Kein Ereignis dieser Sorte in der kurzen Frist. Ein langsamer Broker macht das hier
	// grün, nie rot — die Zusage „wir melden nur bei einer Änderung" ist damit nicht
	// bewiesen, aber ein Dauersender fiele auf.
	stillFuer := func(dauer time.Duration, was string) {
		t.Helper()
		ende := time.After(dauer)
		for {
			select {
			case e := <-ereignisse:
				if e == "nachbuch-meldungen" {
					t.Fatalf("Ereignis nachbuch-meldungen, obwohl sich nichts geändert hat (%s)", was)
				}
			case <-ende:
				return
			}
		}
	}
	if e := naechstes("Handshake"); e != "connected" {
		t.Fatalf("erstes Ereignis = %q, erwartet den Handshake connected", e)
	}

	// Anna hat das Buch (online gebucht). Der Offline-Scan schreibt es Ben zu: Das ist die
	// Umbuchung — beim Vorbesitzer zurückgenommen, neu ausgeliehen — und genau die legt
	// eine Meldung an.
	if code, _ := w.onlineScan(t, uuid.NewString(), w.anna); code != http.StatusOK {
		t.Fatalf("Online-Ausleihe an Anna: Status %d", code)
	}
	schluessel := uuid.NewString()
	w.nachbuchenMit(t, w.nachbuch, w.eintrag(schluessel, "ausleihe", &w.ben, time.Now()))

	warteAuf("Umbuchung")

	// Quittieren ist die zweite Änderung: eine Meldung weniger.
	liste, err := repository.LadeNachbuchMeldungen(context.Background(), w.pool, true)
	if err != nil || len(liste) == 0 {
		t.Fatalf("Meldung nicht gefunden (err=%v, %d Zeilen)", err, len(liste))
	}
	rec := httptest.NewRecorder()
	req := w.sitzung(httptest.NewRequest(http.MethodPost,
		"/api/action/nachbuch-meldungen/"+liste[0].ID+"/quittieren", nil))
	req.SetPathValue("id", liste[0].ID)
	w.srv.NachbuchMeldungQuittieren()(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("Quittieren: Status %d, %s", rec.Code, rec.Body.String())
	}

	warteAuf("Quittieren")

	// Und die Gegenprobe: Ein Nachbuchen, das nichts ändert (derselbe Schlüssel noch
	// einmal), meldet sich nicht. Sonst holte jeder Arbeitsplatz bei jedem Sync eine Zahl,
	// die dieselbe ist.
	w.nachbuchenMit(t, w.nachbuch, w.eintrag(schluessel, "ausleihe", &w.ben, time.Now()))
	stillFuer(500*time.Millisecond, "zweites Nachbuchen mit demselben Schlüssel")
}

// dabeiGeschieht bucht nach, nachdem anderswo etwas geschehen ist: Ein anderer Arbeitsplatz
// quittiert eine Meldung, oder der Nachtlauf löscht eine alte.
type dabeiGeschieht struct {
	nachbuchung
	geschieht func()
}

func (d dabeiGeschieht) BucheNach(ctx context.Context, e service.NachbuchEintrag) (*service.NachbuchErgebnis, error) {
	d.geschieht()
	return d.nachbuchung.BucheNach(ctx, e)
}

// Quittiert während der Portion ein anderer Platz eine alte Meldung, ist danach dieselbe Zahl
// offen wie davor. Die neue Meldung muss trotzdem auf die Bänder.
func TestNachbuchMeldungen_SSESignalAuchBeiGleicherZahl(t *testing.T) {
	w := baueNachbuchWelt(t)
	ctx := context.Background()
	broker, zaehleBisMarke := tuertest.BeobachteLeitung(t)
	w.srv.Broker = broker

	if code, _ := w.onlineScan(t, uuid.NewString(), w.anna); code != http.StatusOK {
		t.Fatalf("Online-Ausleihe an Anna: Status %d", code)
	}
	w.nachbuchen(t, w.eintrag(uuid.NewString(), "ausleihe", &w.ben, time.Now()))
	if n := zaehleBisMarke("nachbuch-meldungen"); n != 1 {
		t.Fatalf("%d Ereignisse nach der ersten Umbuchung, erwartet 1", n)
	}

	neu := uuid.NewString()
	w.nachbuchenMit(t, dabeiGeschieht{w.nachbuch, func() {
		liste, err := repository.LadeNachbuchMeldungen(ctx, w.pool, false)
		if err != nil || len(liste) != 1 {
			t.Fatalf("eine offene Meldung erwartet (err=%v, %d Zeilen)", err, len(liste))
		}
		if err := repository.QuittiereNachbuchMeldung(ctx, w.pool, liste[0].ID, w.bearbeiter); err != nil {
			t.Fatalf("Quittieren: %v", err)
		}
	}}, w.eintrag(neu, "ausleihe", &w.anna, time.Now()))

	if n := w.meldungen(t, neu); n != 1 {
		t.Fatalf("%d Meldungen zur zweiten Umbuchung, erwartet 1", n)
	}
	if n := zaehleBisMarke("nachbuch-meldungen"); n != 1 {
		t.Errorf("%d Ereignisse nach der zweiten Umbuchung, erwartet 1: Die neue Meldung stünde auf keinem Band", n)
	}
}

// Löscht der Nachtlauf während der Portion eine alte quittierte Meldung, stehen danach so viele
// Meldungen da wie davor. Die neue Meldung muss trotzdem auf die Bänder.
func TestNachbuchMeldungen_SSESignalAuchWennDerNachtlaufLoescht(t *testing.T) {
	w := baueNachbuchWelt(t)
	ctx := context.Background()
	broker, zaehleBisMarke := tuertest.BeobachteLeitung(t)
	w.srv.Broker = broker

	if code, _ := w.onlineScan(t, uuid.NewString(), w.anna); code != http.StatusOK {
		t.Fatalf("Online-Ausleihe an Anna: Status %d", code)
	}
	w.nachbuchen(t, w.eintrag(uuid.NewString(), "ausleihe", &w.ben, time.Now()))
	if n := zaehleBisMarke("nachbuch-meldungen"); n != 1 {
		t.Fatalf("%d Ereignisse nach der ersten Umbuchung, erwartet 1", n)
	}
	if _, err := w.pool.Exec(ctx, `UPDATE nachbuch_meldungen
		SET quittiert_am = NOW() - interval '400 days', quittiert_von = $1`, w.bearbeiter); err != nil {
		t.Fatalf("Meldung vor 400 Tagen quittieren: %v", err)
	}

	neu := uuid.NewString()
	w.nachbuchenMit(t, dabeiGeschieht{w.nachbuch, func() {
		if n, err := repository.LoescheQuittierteNachbuchMeldungen(ctx, w.pool, 30); err != nil || n != 1 {
			t.Fatalf("Nachtlauf: %d Meldungen gelöscht, erwartet 1 (err=%v)", n, err)
		}
	}}, w.eintrag(neu, "ausleihe", &w.anna, time.Now()))

	if n := w.meldungen(t, neu); n != 1 {
		t.Fatalf("%d Meldungen zur zweiten Umbuchung, erwartet 1", n)
	}
	if n := zaehleBisMarke("nachbuch-meldungen"); n != 1 {
		t.Errorf("%d Ereignisse nach der zweiten Umbuchung, erwartet 1: Die neue Meldung stünde auf keinem Band", n)
	}
}
