package system

import (
	"strings"
	"testing"

	"bibliothek/internal/bereitschaft"
	"bibliothek/internal/repository"

	"github.com/google/go-cmp/cmp"
)

// Der Alarm-Formatter als reine Funktion: Kritisches kommt mit allen vier Angaben
// in die Mail, Warnungen nur als Zahl, und ohne Kritisches gibt es keine Mail —
// ein Alarm, der bei Warnungen feuert, wird stummgeschaltet.
func TestFormatiereAlarmMail(t *testing.T) {
	t.Run("ohne Kritisches keine Mail", func(t *testing.T) {
		betreff, _, n := formatiereAlarmMail([]bereitschaft.Befund{
			{Bereich: "Demo-Daten", Stufe: bereitschaft.StufeWarnung, Befund: "2000 Demo-Schüler"},
			{Bereich: "Anmeldung", Stufe: bereitschaft.StufeOK},
		}, fehlerImLogAntwort{Stufe: bereitschaft.StufeOK}, alarmWarnungen{})
		if n != 0 || betreff != "" {
			t.Fatalf("kritische = %d, Betreff %q, erwartet 0 und keine Mail", n, betreff)
		}
	})

	t.Run("Kritisches traegt Befund, Folge, Abhilfe und die Warnungs-Fussnote", func(t *testing.T) {
		betreff, text, n := formatiereAlarmMail([]bereitschaft.Befund{
			{Bereich: "Auslagerung der Backups", Stufe: bereitschaft.StufeKritisch,
				Befund: "Kein Ziel außer Haus eingerichtet.", Folge: "Ein Plattenausfall kostet alles.",
				Abhilfe: "S3_ENDPOINT setzen."},
			{Bereich: "Demo-Daten", Stufe: bereitschaft.StufeWarnung, Befund: "2000 Demo-Schüler"},
		}, fehlerImLogAntwort{Stufe: bereitschaft.StufeOK}, alarmWarnungen{})
		if n != 1 {
			t.Fatalf("kritische = %d, erwartet 1", n)
		}
		if !strings.Contains(betreff, "1 kritischer Befund der") {
			t.Errorf("Betreff nennt die Zahl nicht: %q", betreff)
		}
		for _, muss := range []string{
			"Auslagerung der Backups", "Kein Ziel außer Haus", "Plattenausfall", "S3_ENDPOINT",
			"Daneben steht 1 Warnung.", "Betriebsbereitschaft",
		} {
			if !strings.Contains(text, muss) {
				t.Errorf("Mail-Text ohne %q:\n%s", muss, text)
			}
		}
	})
}

// Die Fehler im Log haben einen eigenen Teil der Mail, jede Meldung unter dem Befund, die Ursache
// darunter, und der Betreff nennt sie. Schon sie allein lösen die Mail aus; ohne Fehler und ohne
// kritischen Befund geht keine hinaus, auch nicht, wenn der Server nicht zählt.
func TestFormatiereAlarmMail_FehlerImLog(t *testing.T) {
	fehler := fehlerImLogAntwort{
		Stufe: bereitschaft.StufeKritisch, Anzahl: 3,
		Befund: "3 Fehlermeldungen in den letzten 24 Stunden, zuletzt heute um 11:47.",
		Meldungen: []fehlerZeile{
			{Text: "Anfrage mit Serverfehler beendet", Zusatz: "2 × · zuletzt 11:47"},
			{Text: "Backup: S3 upload failed", Zusatz: "1 × · 02:31 · 403 AccessDenied"},
		},
		Folge: "Eine Fehlermeldung heißt: Etwas ist schiefgegangen.", Abhilfe: "Befehl im Betriebshandbuch.",
	}
	kritisch := bereitschaft.Befund{Bereich: "Auslagerung der Backups", Stufe: bereitschaft.StufeKritisch,
		Befund: "Kein Ziel außer Haus.", Folge: "Ein Plattenausfall kostet alles.", Abhilfe: "S3_ENDPOINT setzen."}

	betreff, text, n := formatiereAlarmMail(nil, fehler, alarmWarnungen{})
	if n != 0 || betreff != "Bibliothek: 3 Fehlermeldungen im Log" {
		t.Errorf("nur Fehler: kritische = %d, Betreff %q, erwartet 0 und den Betreff der Fehler", n, betreff)
	}
	want := "‼ Fehler im Log\n" +
		"   Befund:  3 Fehlermeldungen in den letzten 24 Stunden, zuletzt heute um 11:47.\n" +
		"            Anfrage mit Serverfehler beendet\n" +
		"              2 × · zuletzt 11:47\n" +
		"            Backup: S3 upload failed\n" +
		"              1 × · 02:31 · 403 AccessDenied\n" +
		"   Folge:   Eine Fehlermeldung heißt: Etwas ist schiefgegangen.\n" +
		"   Abhilfe: Befehl im Betriebshandbuch.\n"
	if !strings.Contains(text, want) {
		t.Errorf("Mail-Text ohne den Teil\n%s\nist:\n%s", want, text)
	}
	if !strings.HasPrefix(text, "Die tägliche Selbstprüfung meldet Zustände, die zu klären sind.\n") {
		t.Errorf("erster Satz der Mail: %q", strings.SplitN(text, "\n", 2)[0])
	}

	betreff, text, n = formatiereAlarmMail([]bereitschaft.Befund{kritisch}, fehler, alarmWarnungen{})
	if want := "Bibliothek: 1 kritischer Befund der Betriebsbereitschaft, 3 Fehlermeldungen im Log"; n != 1 || betreff != want {
		t.Errorf("beides: kritische = %d, Betreff %q, erwartet 1 und %q", n, betreff, want)
	}
	if i, j := strings.Index(text, "‼ Auslagerung der Backups"), strings.Index(text, "‼ Fehler im Log"); i < 0 || j < i {
		t.Errorf("beides: Befund an %d, Fehler an %d, erwartet erst den Befund, dann die Fehler:\n%s", i, j, text)
	}

	for _, stufe := range []string{bereitschaft.StufeOK, bereitschaft.StufeWarnung} {
		if betreff, _, _ := formatiereAlarmMail(nil, fehlerImLogAntwort{Stufe: stufe}, alarmWarnungen{}); betreff != "" {
			t.Errorf("Fehler im Log mit Stufe %q: Betreff %q, erwartet keine Mail", stufe, betreff)
		}
	}
}

// Mit dem Schalter alarm_warnungen nennt die Mail auch Warnungen der Betriebsbereitschaft und
// des Logs, mit „⚠" hinter dem Kritischen; schon sie allein lösen sie dann aus. Je Meldung stehen
// Zeitraum und letzte Logzeile darunter. Ohne den Schalter bleibt es bei der Fußnote.
func TestFormatiereAlarmMail_Warnungen(t *testing.T) {
	warnBefund := bereitschaft.Befund{Bereich: "Demo-Daten", Stufe: bereitschaft.StufeWarnung,
		Befund: "2000 Demo-Schüler", Folge: "Echte und Demo-Daten mischen sich.", Abhilfe: "Demo-Daten löschen."}
	imLog := fehlerImLogAntwort{
		Stufe: bereitschaft.StufeWarnung, Anzahl: 2, Befund: "2 Warnungen in den letzten 24 Stunden, zuletzt heute um 11:59.",
		Meldungen: []fehlerZeile{{
			Text: "LUSD-Abgleich abgewiesen: POST /api/lusd/import", Zusatz: "2 × · zuletzt 11:59 · Pflichtspalte fehlt",
			Zeitraum: "erstmals gegen 24.10.2026 11:00, zuletzt 24.10.2026 11:59:00",
			Logzeile: `{"level":"WARN","msg":"LUSD-Abgleich abgewiesen"}`,
		}},
		Folge: "Eine Warnung heißt: Das Programm hat sich selbst geholfen.", Abhilfe: "Befehl mit WARN.",
	}
	ohneFehler := fehlerImLogAntwort{Stufe: bereitschaft.StufeOK}

	if betreff, _, _ := formatiereAlarmMail([]bereitschaft.Befund{warnBefund}, ohneFehler, alarmWarnungen{imLog: imLog}); betreff != "" {
		t.Errorf("Schalter aus: Betreff %q, erwartet keine Mail", betreff)
	}

	betreff, text, n := formatiereAlarmMail([]bereitschaft.Befund{warnBefund}, ohneFehler, alarmWarnungen{an: true, imLog: imLog})
	if want := "Bibliothek: 1 Warnung der Betriebsbereitschaft, 2 Warnungen im Log"; n != 0 || betreff != want {
		t.Errorf("Schalter an: kritische = %d, Betreff %q, erwartet 0 und %q", n, betreff, want)
	}
	for _, muss := range []string{
		"⚠ Demo-Daten\n   Befund:  2000 Demo-Schüler\n",
		"⚠ Warnungen im Log\n",
		"              Zeit: erstmals gegen 24.10.2026 11:00, zuletzt 24.10.2026 11:59:00\n",
		"              Letzte Zeile im Log: {\"level\":\"WARN\",\"msg\":\"LUSD-Abgleich abgewiesen\"}\n",
	} {
		if !strings.Contains(text, muss) {
			t.Errorf("Mail ohne %q:\n%s", muss, text)
		}
	}
	if strings.Contains(text, "Daneben steh") {
		t.Errorf("Schalter an: Die Warnungen stehen ausgeschrieben, nicht als Fußnote:\n%s", text)
	}

	kritisch := bereitschaft.Befund{Bereich: "Auslagerung der Backups", Stufe: bereitschaft.StufeKritisch, Befund: "Kein Ziel."}
	_, text, _ = formatiereAlarmMail([]bereitschaft.Befund{warnBefund, kritisch}, ohneFehler, alarmWarnungen{an: true, imLog: imLog})
	if i, j := strings.Index(text, "‼ Auslagerung der Backups"), strings.Index(text, "⚠ Demo-Daten"); i < 0 || j < i {
		t.Errorf("Kritisches an %d, Warnung an %d, erwartet erst das Kritische:\n%s", i, j, text)
	}
	_, text, _ = formatiereAlarmMail([]bereitschaft.Befund{warnBefund, kritisch}, ohneFehler, alarmWarnungen{imLog: imLog})
	if !strings.Contains(text, "Daneben steht 1 Warnung.") || strings.Contains(text, "⚠") {
		t.Errorf("Schalter aus: erwartet nur die Fußnote:\n%s", text)
	}
	_, text, _ = formatiereAlarmMail([]bereitschaft.Befund{warnBefund, warnBefund, kritisch}, ohneFehler, alarmWarnungen{imLog: imLog})
	if !strings.Contains(text, "Daneben stehen 2 Warnungen.") {
		t.Errorf("Schalter aus, zwei Warnungen: erwartet die Fußnote in der Mehrzahl:\n%s", text)
	}
}

// Der Betreff nennt jede Zahl mit ihrem Wort, bei 1 in der Einzahl.
func TestAlarmBetreff_EinzahlUndMehrzahl(t *testing.T) {
	for _, fall := range []struct {
		kritische, warnBefunde int
		want                   string
	}{
		{1, 1, "Bibliothek: 1 kritischer Befund der Betriebsbereitschaft, 1 Warnung der Betriebsbereitschaft"},
		{2, 3, "Bibliothek: 2 kritische Befunde der Betriebsbereitschaft, 3 Warnungen der Betriebsbereitschaft"},
	} {
		if got := alarmBetreff(fall.kritische, 0, fall.warnBefunde, 0); got != fall.want {
			t.Errorf("alarmBetreff(%d, 0, %d, 0) = %q, erwartet %q", fall.kritische, fall.warnBefunde, got, fall.want)
		}
	}
}

// Die Mail verlässt den Server: Mailadressen in Ursache und Logzeile einer Meldung stehen nur mit
// ihrer Domain darin, etwa die Adresse eines gescheiterten Versands im Feld empfaenger. Die volle
// Adresse bleibt im Log am Server.
func TestFormatiereAlarmMail_OhneMailadressen(t *testing.T) {
	fehler := fehlerImLogAntwort{
		Stufe: bereitschaft.StufeKritisch, Anzahl: 1, Befund: "1 Fehlermeldung in den letzten 24 Stunden.",
		Meldungen: []fehlerZeile{{
			Text:     "Anliegen-Mail fehlgeschlagen",
			Zusatz:   "1 × · 02:31 · 550 5.1.1 <anna.lehrer@schule.de>: Recipient address rejected",
			Logzeile: `{"msg":"Anliegen-Mail fehlgeschlagen","empfaenger":"b.vater@mail.eltern-net.de","konto":"7f3c"}`,
		}},
	}
	_, text, _ := formatiereAlarmMail(nil, fehler, alarmWarnungen{})
	for _, muss := range []string{"<…@schule.de>: Recipient address rejected", `"empfaenger":"…@mail.eltern-net.de"`, `"konto":"7f3c"`} {
		if !strings.Contains(text, muss) {
			t.Errorf("Mail ohne %q:\n%s", muss, text)
		}
	}
	for _, darfNicht := range []string{"anna.lehrer", "b.vater"} {
		if strings.Contains(text, darfNicht) {
			t.Errorf("Mail nennt %q:\n%s", darfNicht, text)
		}
	}
}

// Die Wahl der Empfänger: konfiguriert schlägt Verteiler, Müll ohne @ fällt raus, und ganz
// ohne Konfiguration greift der Admin-Rückfall; ein Alarm, der niemanden erreicht, ist keiner.
func TestWaehleAlarmEmpfaenger(t *testing.T) {
	admins := []repository.AdminKonto{
		{Name: "Nina Berger", Email: "nberger@musterschule.example"},
		{Name: "Jonas Keller", Email: "jkeller@musterschule.example"},
	}

	t.Run("konfigurierte Adressen gewinnen", func(t *testing.T) {
		an, beschreibung := waehleAlarmEmpfaenger(" nberger@musterschule.example , it@schule.de ", admins)
		if len(an) != 2 || an[0] != "nberger@musterschule.example" || an[1] != "it@schule.de" {
			t.Fatalf("Empfänger: %v", an)
		}
		if !strings.Contains(beschreibung, "konfigurierten") {
			t.Errorf("Beschreibung nennt den Modus nicht: %q", beschreibung)
		}
	})

	t.Run("leer -> alle aktiven Admins", func(t *testing.T) {
		an, beschreibung := waehleAlarmEmpfaenger("", admins)
		if len(an) != 2 || an[1] != "jkeller@musterschule.example" {
			t.Fatalf("Rückfall-Empfänger: %v", an)
		}
		if !strings.Contains(beschreibung, "alle aktiven Admin-Konten") ||
			!strings.Contains(beschreibung, "Jonas Keller") {
			t.Errorf("Beschreibung unvollständig: %q", beschreibung)
		}
	})

	// Der Versand nimmt je Mail eine Adresse an: Ungetrennt käme der Alarm bei niemandem an.
	for _, verteiler := range []string{"it@schule.de; leitung@schule.de", "it@schule.de leitung@schule.de", "it@schule.de, leitung, leitung@schule.de"} {
		t.Run(verteiler, func(t *testing.T) {
			an, beschreibung := waehleAlarmEmpfaenger(verteiler, admins)
			if diff := cmp.Diff([]string{"it@schule.de", "leitung@schule.de"}, an); diff != "" {
				t.Errorf("waehleAlarmEmpfaenger (-erwartet +ist):\n%s", diff)
			}
			if want := "die konfigurierten Alarm-Empfänger: it@schule.de; leitung@schule.de"; beschreibung != want {
				t.Errorf("waehleAlarmEmpfaenger: Beschreibung %q, erwartet %q", beschreibung, want)
			}
		})
	}

	// Ein Admin aus der bisherigen Bibliothekssoftware ohne E-Mail trägt eine Adresse, die es nicht gibt.
	t.Run("Ersatzadresse aus der bisherigen Bibliothekssoftware fällt weg", func(t *testing.T) {
		mitErsatz := append([]repository.AdminKonto{{Name: "Lea Altsoftware", Email: "Altsoftware-42@altsoftware.invalid"}}, admins[0])
		an, beschreibung := waehleAlarmEmpfaenger("", mitErsatz)
		if len(an) != 1 || an[0] != "nberger@musterschule.example" || strings.Contains(beschreibung, "Lea") {
			t.Errorf("waehleAlarmEmpfaenger = %v, %q, erwartet nur Nina Berger", an, beschreibung)
		}
	})

	t.Run("nur Müll ohne At -> Rückfall statt stummem Verteiler", func(t *testing.T) {
		an, _ := waehleAlarmEmpfaenger("kaputt, nochkaputter", admins)
		if len(an) != 2 || an[0] != "nberger@musterschule.example" {
			t.Fatalf("Rückfall griff nicht: %v", an)
		}
	})
}
