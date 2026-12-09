// Package tuer trägt, was jede Tür braucht: Eingabe lesen und Antwort schreiben, die Sitzung
// und die Rechte einer Anfrage prüfen, einen Vorgang der Verwaltung ins Protokoll schreiben,
// die Uhr der Schule, den Kopf ihrer Briefe, den Versand von Mail und die Meldung nach einer
// Ausleihe oder Rückgabe an die übrigen Arbeitsplätze. Es steht unter den Türen, damit ein Paket
// mit den Türen eines Themas es einbinden kann; internal/api/ selbst ließe sich von dort nicht einbinden.
package tuer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"bibliothek/internal/auth"
	"bibliothek/internal/db"
	"bibliothek/internal/mailservice"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/sse"
)

// Basis hält, worauf jede Tür steht: Datenbank, Anmeldung, Live-Leitung, Uhr, Rechte und
// Mailversand. Der Server bettet sie ein, damit die Türen ihre Felder und Methoden unter
// demselben Namen erreichen.
type Basis struct {
	DB     *db.Verbindung
	Auth   *auth.Anmeldung
	Broker *sse.Broker
	// Uhr liefert „jetzt" aus Sicht der Schule; nil = internal/pkg/schulzeit. Nur Tests setzen
	// sie — für das, was am Kalender hängt (Saison der Abgängerliste): Sonst bewiese
	// derselbe Test im Oktober das Gegenteil von dem im Juni.
	Uhr func() time.Time
	// Rechte hält die Entscheidungen der Rechteprüfung; der Nullwert ist ein leerer Cache.
	Rechte RechteCache
	// Mail verschickt Mails; nil heißt, es ist kein Versand eingerichtet (siehe Post).
	Mail Mailversand
}

// Mailversand verschickt Mails für die Türen: im Betrieb ein *mailservice.Postausgang, in einem
// Test einer gegen seinen Testserver oder eine Attrappe.
type Mailversand interface {
	Sende(context.Context, mailservice.Nachricht) error
	IstKonfiguriert(context.Context) bool
}

// Post liefert, worüber die Tür Mails verschickt. Ohne eingerichteten Versand lehnt er jede Mail
// mit mailservice.ErrMailNichtKonfiguriert ab, wie ein Server ohne SMTP-Konfiguration.
func (b *Basis) Post() Mailversand { //nolint:ireturn // liefert eine von mehreren Umsetzungen: die eingesetzte oder den Ersatz ohne Versand
	if b.Mail != nil {
		return b.Mail
	}
	return ohneMailversand{}
}

type ohneMailversand struct{}

func (ohneMailversand) Sende(context.Context, mailservice.Nachricht) error {
	return fmt.Errorf("%w: kein Versand eingerichtet", mailservice.ErrMailNichtKonfiguriert)
}

func (ohneMailversand) IstKonfiguriert(context.Context) bool { return false }

// Jetzt ist die Uhr des Servers: in Tests setzbar (Basis.Uhr), sonst die Schulzeit.
func (b *Basis) Jetzt() time.Time {
	if b.Uhr != nil {
		return b.Uhr()
	}
	return schulzeit.Jetzt()
}

// thekenEreignis ist die Meldung „action" der Live-Leitung: An einer laufenden Ausleihe hat sich etwas geändert.
// Jedes angemeldete Konto bekommt sie, auch das Kollegium; sie trägt deshalb keinen Namen und
// kein Buch. Die Kennung des Lesers steht nur in der Fassung für Konten, die an der Theke buchen
// oder Leser einsehen dürfen (SiehtLeserKennung in rechte.go): Theke und Leserdatei laden damit die offene
// Akte neu (leserakteLive.js).
// Wer nur „Mein Portal" sieht, läse sonst mit, wann welches Kind ausleiht. Mit Titel oder Nummer
// des Buchs ergäbe die Kennung eine Lesehistorie neben der befristeten.
type thekenEreignis struct {
	Art       string `json:"event"` // "ausleihe", "rueckgabe", "fremdrueckgabe", "aenderung"
	LeserID   string `json:"student_id,omitempty"`
	Zeitpunkt int64  `json:"timestamp"`
}

// SendeThekenEreignis schickt nach einer Ausleihe oder Rückgabe die Meldung „action" über die
// Live-Leitung, damit die übrigen Arbeitsplätze die offene Akte neu laden. Theke und Inventur
// buchen beide zurück und melden es hier, in derselben Form.
func (b *Basis) SendeThekenEreignis(art, leserID string) {
	if b.Broker == nil {
		return
	}
	jetzt := time.Now().Unix()
	mitLeser, err := json.Marshal(thekenEreignis{Art: art, LeserID: leserID, Zeitpunkt: jetzt})
	if err != nil {
		return
	}
	ohneLeser, err := json.Marshal(thekenEreignis{Art: art, Zeitpunkt: jetzt})
	if err != nil {
		return
	}
	b.Broker.VerteileNachVertrauen("action", string(mitLeser), string(ohneLeser))
}

// MeldeAusleihAenderung sagt den übrigen Arbeitsplätzen, dass sich an laufenden Ausleihen etwas geändert
// hat, das weder Ausleihe noch Rückgabe ist: Frist, Mahnstufe, Verlust, Leser, Titel, eine Forderung,
// ein Bescheid oder eine Vormerkung. Eine Meldung je Vorgang, nach dem Commit. leserID nennt den Betroffenen; leer sind
// es mehrere, oder die Tür kennt ihn nicht (die Rückkehr eines Verlusts), und jede offene Akte lädt neu.
func (b *Basis) MeldeAusleihAenderung(leserID string) {
	b.SendeThekenEreignis("aenderung", leserID)
}

// MeldeLMFPlanAenderung sagt allen offenen Ansichten, dass sie den LMF-Plan neu holen sollen,
// und wenn er Fristen bewegt hat, auch Akten und Mahnliste. Aufrufen nach dem erfolgreichen
// Schreiben: Ein Signal auf einen Schreibweg, der noch scheitern kann, schickte alle Ansichten
// auf den alten Stand zurück. Das Signal trägt keine Daten, nur den Anlass: Auf der Leitung
// hängen auch Sitzungen des Kollegiums, und ein Entwurf geht sie nichts an. Jede Ansicht fragt
// danach ihren eigenen Endpunkt, das Portal GET /api/lmf-termine (nur veröffentlichte Pläne), der
// Planer GET /api/lmf-plan/{art} hinter edit_lmf_plan.
func (b *Basis) MeldeLMFPlanAenderung(fristenAngepasst int64) {
	if b.Broker != nil {
		b.Broker.Verteile("lmf-plan", "{}")
	}
	if fristenAngepasst > 0 {
		b.MeldeAusleihAenderung("")
	}
}

// MeldeBestellstand sagt allen offenen Ansichten, dass sie ihre Bestellungen und den Wareneingang neu
// holen sollen. Das Signal trägt keine Daten: Auf der Leitung hängen auch Sitzungen des Kollegiums, und jede
// Ansicht fragt danach ihren eigenen Endpunkt.
func (b *Basis) MeldeBestellstand() {
	if b.Broker != nil {
		b.Broker.Verteile("bestellstand", "{}")
	}
}

// MeldeWarenkorb sagt den offenen Ansichten des Bestellwesens, dass sich der Warenkorb der Bücherei
// geändert hat. Ein gelöschter Titel nimmt seine Zeile mit und meldet sich mit MeldeBestellstand;
// auf beide Signale holt der Warenkorb neu.
func (b *Basis) MeldeWarenkorb() {
	if b.Broker != nil {
		b.Broker.Verteile("warenkorb", "{}")
	}
}

// Datumsformate (Go-Referenzzeit "Mon Jan 2 15:04:05 MST 2006").
const (
	DatumsformatDE  = "02.01.2006" // TT.MM.JJJJ
	DatumsformatISO = "2006-01-02" // JJJJ-MM-TT
)
