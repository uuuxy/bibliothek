package service

import (
	"time"

	"bibliothek/internal/repository"
)

// OmniboxErgebnis ist die Antwort der Omnibox auf einen Scan oder eine Suche.
type OmniboxErgebnis struct {
	// Art ist "student", "ausleihe", "rueckgabe", "abholfach", "search_results", "info" oder beim
	// Gerät "geraet_check". Ein gescannter Ausweis liefert immer "student", auch für einen Kollegen;
	// ob er Schüler oder Kollege ist, steht als Art am Leser.
	Art string
	// Meldung ist ein Satz für die Theke, etwa nach der Rückkehr eines abgeschriebenen Buchs.
	Meldung string
	// Leser ist der Leser, dessen Ausweis gescannt oder auf den gebucht wurde.
	Leser *repository.Leser
	// Exemplar ist das gebuchte Exemplar.
	Exemplar *repository.Exemplar
	// Geraet ist das gebuchte Gerät.
	Geraet *repository.Geraet
	// Frist ist die Rückgabefrist einer Ausleihe.
	Frist *time.Time
	// AusleiheID ist die Kennung der gebuchten Ausleihe.
	AusleiheID *string
	// Fremdrueckgabe sagt, ob jemand anderes als der Ausleiher zurückgebracht hat.
	Fremdrueckgabe bool
	// Vorbesitzer ist bei einer Fremdrückgabe der Leser, der das Buch oder Gerät ausgeliehen
	// hatte.
	Vorbesitzer *repository.Leser
	// Treffer sind die Titel einer Suche.
	Treffer []repository.Titel
	// HatVormerkung sagt, dass das gescannte Buch jetzt für einen wartenden Schüler bereitliegt.
	HatVormerkung bool
	// LagSchonImAbholfach heißt, der Scan hat nichts geändert (AusleihErgebnis).
	LagSchonImAbholfach bool
	// VormerkungTitel ist der Titel des vorgemerkten Buchs.
	VormerkungTitel string
	// VorgemerktFuer nennt Name und Klasse des Schülers, für den das Buch bereitliegt.
	VorgemerktFuer string
	// RegalfreigabeBarcode ist das Exemplar im Abholfach, das zurück ins Regal muss, weil der
	// Schüler ein anderes Exemplar desselben Titels genommen hat; außer AbholfachJetztFuer nennt
	// den Nächsten in der Warteschlange, dann bleibt es im Fach.
	RegalfreigabeBarcode string
	// AbholfachJetztFuer nennt Name und Klasse des Nachrückers (AusleihErgebnis).
	AbholfachJetztFuer string
	// AufsichtInformieren ist gesetzt, wenn das zurückgebrachte Buch auf einem Bescheid steht,
	// der schon bei der Schulaufsicht liegt; sie ist unverzüglich zu informieren. Es ist ein
	// eigenes Feld und keine Meldung, weil die Theke es als Aufgabe sehen muss.
	AufsichtInformieren string
	// ForderungGeaendert: Die Rückkehr hat eine Forderung storniert oder einen Bescheid markiert.
	ForderungGeaendert bool
	// Abholbereit nennt die Vormerkungen des gescannten Schülers, deren Buch im Abholfach
	// liegt. Der Hinweis sagt der Kraft an der Theke, dass sie ins Fach greifen soll, solange
	// der Schüler vor ihr steht; sonst läge das Buch dort, bis die Abholfrist
	// (repository.BestimmeAbholfrist) es still an den Nächsten weiterreicht.
	Abholbereit []AbholbereiteVormerkung
	// AuflagenHinweis ist gesetzt, wenn Kinder derselben Klasse eine andere Auflage des eben
	// ausgeliehenen Schulbuchs haben.
	AuflagenHinweis *repository.AuflagenMischung
	// KlassenHinweis ist gesetzt, wenn kein anderes Kind der Klasse das eben ausgeliehene
	// Schulbuch hat, obwohl mehr als die Hälfte ihre Schulbücher für das Schuljahr hat.
	KlassenHinweis *repository.BuchFremdInKlasse
	// DoppeltAnzahl sagt, wie viele Exemplare des eben ausgeliehenen Schulbuchs das Kind jetzt hat; 0,
	// wenn es nur dieses eine ist.
	DoppeltAnzahl int
}

// AbholbereiteVormerkung ist ein Eintrag des Hinweises auf das Abholfach: Titel und Abholfrist,
// ohne Kennungen, weil die Theke nur den Griff ins Fach braucht.
type AbholbereiteVormerkung struct {
	Titel             string
	BereitgestelltBis *time.Time
}

// uebernimmGeraeteErgebnis überträgt das Ergebnis des Geräts in die Antwort der Omnibox.
func (d *OmniboxDienst) uebernimmGeraeteErgebnis(geraeteErg *geraeteErgebnis, erg *OmniboxErgebnis) {
	if geraeteErg == nil {
		return
	}
	erg.Art = geraeteErg.Art
	erg.Geraet = geraeteErg.Geraet
	erg.Leser = geraeteErg.Leser
	erg.Frist = geraeteErg.Frist
	erg.AusleiheID = geraeteErg.AusleiheID
	erg.Fremdrueckgabe = geraeteErg.Fremdrueckgabe
	erg.Vorbesitzer = geraeteErg.Vorbesitzer
}

// uebernimmAusleihErgebnis überträgt das Ergebnis der Ausleihe in die Antwort der Omnibox.
func (d *OmniboxDienst) uebernimmAusleihErgebnis(ausleihErg *AusleihErgebnis, erg *OmniboxErgebnis) {
	if ausleihErg == nil {
		return
	}
	erg.Art = ausleihErg.Art
	erg.Exemplar = ausleihErg.Exemplar
	erg.Leser = ausleihErg.Leser
	erg.Frist = ausleihErg.Frist
	erg.AusleiheID = ausleihErg.AusleiheID
	erg.Fremdrueckgabe = ausleihErg.Fremdrueckgabe
	erg.Vorbesitzer = ausleihErg.Vorbesitzer
	erg.HatVormerkung = ausleihErg.HatVormerkung
	erg.LagSchonImAbholfach = ausleihErg.LagSchonImAbholfach
	erg.VormerkungTitel = ausleihErg.VormerkungTitel
	erg.VorgemerktFuer = ausleihErg.VorgemerktFuer
	erg.RegalfreigabeBarcode = ausleihErg.RegalfreigabeBarcode
	erg.AbholfachJetztFuer = ausleihErg.AbholfachJetztFuer
	erg.AuflagenHinweis = ausleihErg.AuflagenHinweis
	erg.KlassenHinweis = ausleihErg.KlassenHinweis
	erg.DoppeltAnzahl = ausleihErg.DoppeltAnzahl
}

// OmniboxErgebnisAus überträgt ein Ergebnis der Ausleihe in die Form der Omnibox, mit derselben
// Abbildung wie der Scan am Netz (uebernimmAusleihErgebnis), damit die Antwort des Nachbuchens
// dieselbe Gestalt hat.
func OmniboxErgebnisAus(ausleihErg *AusleihErgebnis) *OmniboxErgebnis {
	erg := &OmniboxErgebnis{}
	(&OmniboxDienst{}).uebernimmAusleihErgebnis(ausleihErg, erg)
	return erg
}
