package service

import (
	"strings"
	"testing"
	"time"

	"bibliothek/internal/pdf"
)

// Erreicht der Bestätigungs-Link die Bestellmail?
//
// Diese Tests bewachen die Stelle, an der das Feature still ausfallen kann, ohne dass
// irgendein anderer Test rot wird: Die öffentliche Seite funktioniert auch dann noch
// tadellos, wenn der Link gar nicht erst verschickt wurde — nur klickt ihn dann niemand.
// Das Projekt hat genau diese Bugklasse schon einmal getroffen (Commit „Signatur
// erreicht den Lieferanten-Mailanhang").
//
// Besonders wichtig, weil der Mailtext über den Vorlagen-Editor frei änderbar ist: Wer
// die Vorlage umformuliert und dabei den Platzhalter verliert, darf den Ablauf nicht
// mitnehmen.

const testLink = "https://bib.example.invalid/bestellung/TESTTOKEN"

// Vorlage ohne Platzhalter — der Normalfall, denn die ausgelieferte Vorlage aus
// Migration 052 kennt {{.BestaetigungsLink}} nicht. Der Link muss trotzdem mit.
func TestBestellmail_LinkWirdAngehaengtWennVorlageIhnNichtKennt(t *testing.T) {
	_, body := LoeseBestellMailAuf("Betreff", "Sehr geehrte Damen und Herren,\n\nanbei die Bestellung.",
		BestellMailWerte{Kundennummer: "K-1", AnzahlTitel: 2, AnzahlExemplare: 5, Link: testLink, GueltigBis: nil, Mittel: "", Nachlass: nil, Bestelldatum: testBestelldatum, Schule: pdf.SchuleInfo{}, EtikettenWeg: pdf.OhneEtiketten})

	if !strings.Contains(body, testLink) {
		t.Fatalf("Link fehlt in der Mail — der Lieferant bekäme nichts zum Anklicken.\nBody:\n%s", body)
	}
	if !strings.Contains(body, "anbei die Bestellung.") {
		t.Error("der ursprüngliche Vorlagentext wurde beim Anhängen verloren")
	}
}

// Die ausgelieferte Vorlage (Migration 052, derselbe Text wie die Vorgabe) enthält
// keinen Platzhalter. Fiele das eines Tages um, wäre der Anhänge-Pfad tot Code — und
// dieser Test der einzige Ort, an dem das auffällt.
func TestBestellmail_AusgelieferteVorlageBrauchtDenAnhaengePfad(t *testing.T) {
	if strings.Contains(bestellMailVorgabeText, "{{.BestaetigungsLink}}") {
		t.Skip("Vorlage trägt den Platzhalter jetzt selbst — Anhänge-Pfad nicht mehr nötig")
	}
	_, body := LoeseBestellMailAuf(bestellMailVorgabeBetreff, bestellMailVorgabeText,
		BestellMailWerte{Kundennummer: "K-1", AnzahlTitel: 2, AnzahlExemplare: 5, Link: testLink, GueltigBis: nil, Mittel: "", Nachlass: nil, Bestelldatum: testBestelldatum, Schule: pdf.SchuleInfo{}, EtikettenWeg: pdf.OhneEtiketten})
	if !strings.Contains(body, testLink) {
		t.Fatal("die ausgelieferte Vorlage verschickt den Link nicht")
	}
}

// Vorlage mit Platzhalter: Der Link gehört an die vorgesehene Stelle — und darf nicht
// zusätzlich unten angehängt werden.
func TestBestellmail_PlatzhalterWirdErsetztUndNichtVerdoppelt(t *testing.T) {
	vorlage := "Guten Tag,\n\nBestätigung hier: {{.BestaetigungsLink}}\n\nViele Grüße"
	_, body := LoeseBestellMailAuf("Betreff", vorlage,
		BestellMailWerte{Kundennummer: "K-1", AnzahlTitel: 2, AnzahlExemplare: 5, Link: testLink, GueltigBis: nil, Mittel: "", Nachlass: nil, Bestelldatum: testBestelldatum, Schule: pdf.SchuleInfo{}, EtikettenWeg: pdf.OhneEtiketten})

	if strings.Contains(body, "{{.BestaetigungsLink}}") {
		t.Error("Platzhalter blieb unersetzt im Text stehen")
	}
	if anzahl := strings.Count(body, testLink); anzahl != 1 {
		t.Errorf("Link steht %d× in der Mail, erwartet genau 1× (kein doppelter Anhang)", anzahl)
	}
}

// Lieferant ohne Bestätigungsschritt (oder keine öffentliche Adresse hinterlegt): Es
// darf weder ein Anhang noch ein sichtbarer Platzhalter-Rest in der Mail landen.
func TestBestellmail_OhneLinkBleibtDieMailSauber(t *testing.T) {
	faelle := map[string]string{
		"Vorlage ohne Platzhalter": "Sehr geehrte Damen und Herren,\n\nanbei die Bestellung.",
		"Vorlage mit Platzhalter":  "Bestätigung: {{.BestaetigungsLink}}",
	}
	for name, vorlage := range faelle {
		t.Run(name, func(t *testing.T) {
			_, body := LoeseBestellMailAuf("Betreff", vorlage,
				BestellMailWerte{Kundennummer: "K-1", AnzahlTitel: 2, AnzahlExemplare: 5, Link: "", GueltigBis: nil, Mittel: "", Nachlass: nil, Bestelldatum: testBestelldatum, Schule: pdf.SchuleInfo{}, EtikettenWeg: pdf.OhneEtiketten})

			if strings.Contains(body, "{{.BestaetigungsLink}}") {
				t.Error("unaufgelöster Platzhalter in der Mail an den Lieferanten")
			}
			if strings.Contains(body, "Bestellung bestätigen:") {
				t.Error("Link-Absatz angehängt, obwohl es gar keinen Link gibt")
			}
		})
	}
}

// Die Frist steht als Datum in der Mail — sowohl im angehängten Absatz als auch über den
// Platzhalter {{.LinkGueltigBis}} in einer eigenen Vorlage.
func TestBestellmail_FristStehtAlsDatumInDerMail(t *testing.T) {
	bis := time.Date(2026, 9, 29, 12, 0, 0, 0, time.UTC)
	_, body := LoeseBestellMailAuf("Betreff", "anbei die Bestellung.",
		BestellMailWerte{Kundennummer: "K-1", AnzahlTitel: 2, AnzahlExemplare: 5, Link: testLink, GueltigBis: &bis, Mittel: "", Nachlass: nil, Bestelldatum: testBestelldatum, Schule: pdf.SchuleInfo{}, EtikettenWeg: pdf.OhneEtiketten})
	if !strings.Contains(body, "bis zum 29.09.2026 gültig") {
		t.Errorf("Ablaufdatum fehlt im angehängten Absatz:\n%s", body)
	}
	_, body = LoeseBestellMailAuf("Betreff", "Link: {{.BestaetigungsLink}} (gültig bis {{.LinkGueltigBis}})",
		BestellMailWerte{Kundennummer: "K-1", AnzahlTitel: 2, AnzahlExemplare: 5, Link: testLink, GueltigBis: &bis, Mittel: "", Nachlass: nil, Bestelldatum: testBestelldatum, Schule: pdf.SchuleInfo{}, EtikettenWeg: pdf.OhneEtiketten})
	if !strings.Contains(body, "(gültig bis 29.09.2026)") {
		t.Errorf("Platzhalter {{.LinkGueltigBis}} nicht ersetzt:\n%s", body)
	}

	// Ohne öffentliche Adresse steht kein Link in der Mail, also auch kein Ablauf.
	_, body = LoeseBestellMailAuf("Betreff", "Gültig bis: {{.LinkGueltigBis}}.",
		BestellMailWerte{Kundennummer: "K-1", AnzahlTitel: 2, AnzahlExemplare: 5, Link: "", GueltigBis: &bis, Mittel: "", Nachlass: nil, Bestelldatum: testBestelldatum, Schule: pdf.SchuleInfo{}, EtikettenWeg: pdf.OhneEtiketten})
	if !strings.Contains(body, "Gültig bis: .") {
		t.Errorf("Die Mail nennt einen Ablauf, aber keinen Link:\n%s", body)
	}
}

// Die Frist ist der Kalendertag der Schule. Der Ablauf kommt als TIMESTAMPTZ aus der
// Datenbank und trägt die Zone des Servers (im Container UTC): 22:30 UTC am 29.09. ist in
// Beispielhausen schon der 30.09., und den muss die Mail nennen.
func TestBestellmail_FristIstDerKalendertagDerSchule(t *testing.T) {
	bis := time.Date(2026, 9, 29, 22, 30, 0, 0, time.UTC)
	_, body := LoeseBestellMailAuf("Betreff", "anbei die Bestellung.",
		BestellMailWerte{Kundennummer: "K-1", AnzahlTitel: 2, AnzahlExemplare: 5, Link: testLink, GueltigBis: &bis, Mittel: "", Nachlass: nil, Bestelldatum: testBestelldatum, Schule: pdf.SchuleInfo{}, EtikettenWeg: pdf.OhneEtiketten})
	if !strings.Contains(body, "bis zum 30.09.2026 gültig") {
		t.Errorf("Frist steht nicht als Schultag (30.09.2026) in der Mail:\n%s", body)
	}
}
