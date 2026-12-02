package auth

import (
	"sync"
	"time"
)

// fehlversuche zählt die gescheiterten Anmeldungen eines Schlüssels in seinem Zeitfenster.
type fehlversuche struct {
	anzahl      int
	fensterEnde time.Time
}

// fehlversuchsBremse lässt je Schlüssel höchstens maxFehlversuche gescheiterte Anmeldungen im
// Zeitfenster zu. Sie schützt Mailserver und Verzeichnisdienst vor dem Durchprobieren von
// Passwörtern.
type fehlversuchsBremse struct {
	mu        sync.Mutex
	eintraege map[string]*fehlversuche
	// laufend zählt je Schlüssel die Versuche, deren Prüfung am Server noch aussteht.
	laufend         map[string]int
	maxFehlversuche int
	fenster         time.Duration
}

func newFehlversuchsBremse(maxFehlversuche int, fenster time.Duration) *fehlversuchsBremse {
	return &fehlversuchsBremse{
		eintraege:       make(map[string]*fehlversuche),
		laufend:         make(map[string]int),
		maxFehlversuche: maxFehlversuche,
		fenster:         fenster,
	}
}

// belege meldet einen Versuch an und sagt, ob er laufen darf. Die Fehlversuche des laufenden
// Fensters und die laufenden Versuche teilen sich die Grenze: Ein Fehlversuch steht erst nach der
// Antwort des Servers fest, und sonst gingen beliebig viele gleichzeitige Versuche durch. Wer
// true bekommt, ruft am Ende gibFrei.
func (b *fehlversuchsBremse) belege(schluessel string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	gezaehlt := 0
	if e, ok := b.eintraege[schluessel]; ok {
		if time.Now().After(e.fensterEnde) {
			delete(b.eintraege, schluessel)
		} else {
			gezaehlt = e.anzahl
		}
	}
	if gezaehlt+b.laufend[schluessel] >= b.maxFehlversuche {
		return false
	}
	b.laufend[schluessel]++
	return true
}

// gibFrei meldet einen Versuch ab, gleich wie er ausging.
func (b *fehlversuchsBremse) gibFrei(schluessel string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.laufend[schluessel] <= 1 {
		delete(b.laufend, schluessel)
		return
	}
	b.laufend[schluessel]--
}

// raeumenAbEintraegen ist die Größe, ab der ein neuer Eintrag die abgelaufenen wegräumt.
const raeumenAbEintraegen = 2000

// merkeFehlversuch zählt einen Fehlversuch; der erste beginnt ein neues Fenster. Vor einem neuen
// Eintrag räumt sie die abgelaufenen weg: Nur neue Schlüssel lassen die Map wachsen, und jeder
// Fehlversuch mit einer neuen Adresse oder E-Mail bliebe sonst bis zum Neustart liegen.
func (b *fehlversuchsBremse) merkeFehlversuch(schluessel string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	jetzt := time.Now()
	if e, ok := b.eintraege[schluessel]; ok && !jetzt.After(e.fensterEnde) {
		e.anzahl++
		return
	}
	if len(b.eintraege) >= raeumenAbEintraegen {
		for k, v := range b.eintraege {
			if jetzt.After(v.fensterEnde) {
				delete(b.eintraege, k)
			}
		}
	}
	b.eintraege[schluessel] = &fehlversuche{anzahl: 1, fensterEnde: jetzt.Add(b.fenster)}
}
