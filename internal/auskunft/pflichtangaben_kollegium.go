package auskunft

import (
	"fmt"

	"bibliothek/internal/repository"
)

// dsgvoVerarbeitungsangabenKollegium sind die Pflichtangaben nach Art. 15 Abs. 1 DSGVO für
// jeden Leser, der kein Schüler ist. Grundlage ist das Verzeichnis von Verarbeitungstätigkeiten
// (docs/datenschutz/vvt_entwurf.md, Tätigkeit 3: Benutzerkonten und Protokollierung des
// Personals); die Angaben für Schüler (Lernmittelfreiheit, Eltern, LUSD, Karenz nach dem Abgang)
// treffen auf einen Kollegen nicht zu.
//
// Woran jede Aussage im Code hängt:
//   - Klassenleitung: klassen_lehrer_mapping speist die Mahnliste der Klasse und den Versand
//     der Abgänger-Kontoauszüge (internal/api/mahnwesen/abgaenger_mail.go); gefüllt wird sie von
//     Hand und vom LUSD-Import (internal/lusd/klassenleitungen.go).
//   - Namen am Anliegen und an der Reservierung sieht das Bibliothekspersonal
//     (internal/repository/anliegen.go, reservierung.go); die Kontenliste verlangt
//     manage_users, das Protokoll audit_logs (internal/api/routen_system.go).
//   - Trennen der Ausleihen: praedikatLesehistorieAusleihen fragt nicht nach der Art.
//   - Erledigte Klassensatz-Reservierungen fallen nach derselben Frist wie erledigte Wünsche
//     und Meldungen (FuehreKlassensatzBefristungAus). Ein gelöschter Kollege fällt nach 180 Tagen im
//     Papierkorb endgültig (FuehrePapierkorbLoeschungAus, über LoescheLeserEndgueltig); offene
//     Ausleihen und unbezahlte Forderungen halten ihn. Sein Zugangskonto geht schon beim
//     Löschen (LegeLeserInPapierkorb).
//   - Als ehemalig markiert, behält der Leser seinen Datensatz; inaktiv wird nur das Konto
//     (SetzeEhemalig).
//
// Die Fristen sind die eingestellten, mit denen auch die Jobs rechnen (FristWerte), damit
// eine geänderte Frist hier nicht als Werksvorgabe stehen bleibt.
func dsgvoVerarbeitungsangabenKollegium(f FristWerte) Verarbeitungsangaben {
	const abgeschaltet = "ohne Frist, weil die Befristung in dieser Installation abgeschaltet ist"
	nachRueckgabe := func(tage int) string {
		if tage <= 0 {
			return abgeschaltet
		}
		return repository.TageMitZahl(tage) + " nach Rückgabe"
	}
	anliegen := abgeschaltet
	if f.AnliegenTage > 0 {
		anliegen = fmt.Sprintf("%d Tage nach der Erledigung", f.AnliegenTage)
	}
	return Verarbeitungsangaben{
		Zwecke: []string{
			"Zugangskontrolle: Anmeldung mit der dienstlichen E-Mail-Adresse und Rolle im System",
			"Nachvollziehbarkeit von Änderungen an Schülerdaten und Einstellungen für die Rechenschaftspflicht nach Art. 5 Abs. 2 DSGVO",
			"Wünsche, Meldungen und Klassensatz-Reservierungen im Kollegiums-Portal",
			"Versand an die Klassenleitung: Liste der überfälligen Medien der Klasse und Kontoauszüge der Abgänger",
			"Ausleihe von Büchern und Medien an die Person selbst",
		},
		Rechtsgrundlage: "Zugangskonto, Protokolle und Anfragen: Art. 6 Abs. 1 lit. e DSGVO i. V. m. § 83 HSchG; für Beschäftigte § 23 HDSIG zur Datenverarbeitung im Beschäftigungsverhältnis. " +
			"Eigene Ausleihen: dieselben Grundlagen wie bei der Ausleihe an Schülerinnen und Schüler. Maßgeblich ist das Verzeichnis von Verarbeitungstätigkeiten der Schule.",
		Empfaenger: "Keine Übermittlung an Dritte. Das Bibliothekspersonal der Schule sieht die eigenen Ausleihen sowie Wünsche, Meldungen und Klassensatz-Reservierungen mit dem Namen der anfragenden Person; " +
			"die Liste der Zugangskonten und die Protokolle sehen nur Personen, denen die Schule deren Verwaltung übertragen hat. Helfer an der Theke sehen vom Leserdatensatz nur Name, Art, Ausweisnummer, Sperrstatus und ob die Person ehemalig ist. " + dsgvoThekeRueckgabe,
		Speicherdauer: "Ausleihvorgänge bleiben der Person zugeordnet: Schülerbücherei " + nachRueckgabe(f.LesehistorieTage) + ", Lernmittel " + nachRueckgabe(f.LernmittelTage) + "; danach automatisch getrennt. " +
			"Bearbeitende Person einer Ausleihe nach 14 Tagen entfernt. Erledigte Wünsche, Meldungen und Klassensatz-Reservierungen: " + anliegen + ". " +
			"Protokolle " + fmt.Sprintf("%d", f.ProtokollMonate) + " Monate. Leserdatensatz und Zugangskonto bis zum Ausscheiden; gelöscht werden sie von Hand durch die Schule, das Zugangskonto dabei sofort. Bis dahin kann der Datensatz als ehemalig geführt werden; das Zugangskonto ist dann inaktiv. " +
			"Der gelöschte Leserdatensatz liegt 180 Tage im Papierkorb und wird danach automatisch endgültig gelöscht, solange keine Ausleihe und keine unbezahlte Forderung offen ist. " +
			dsgvoSicherungen,
		Herkunft:          "Anlage durch die Bibliothek oder die Verwaltung der Zugangskonten, die eigene Anmeldung mit der dienstlichen E-Mail-Adresse oder die Übernahme aus dem bisherigen Bibliotheksprogramm mit Name, Ausweisnummer, Kürzel, Geburtsdatum, Telefon, E-Mail, Bemerkung, Foto, Ausleihen und allen weiteren Angaben, die dort standen; welche Klasse die Person leitet, aus der Schülerliste des Schulverwaltungsprogramms oder von Hand eingetragen; Protokolleinträge entstehen bei der Arbeit im System",
		Betroffenenrechte: dsgvoBetroffenenrechte,
	}
}
