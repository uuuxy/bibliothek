package auskunft

import (
	"strings"

	"bibliothek/internal/pdf"
	"bibliothek/internal/pkg/betrag"
	"bibliothek/internal/pkg/schulzeit"
	"bibliothek/internal/repository"
)

// dsgvoKontoAbschnitt druckt das Zugangskonto samt Klassenleitungen, Anfragen und den
// Einträgen des Verwaltungsprotokolls über das Konto (internal/repository/dsgvo_konto.go). Bei
// Schülern zeigt in der Regel kein Konto auf den Leser; dann steht das hier in einem Satz.
func dsgvoKontoAbschnitt(b *pdf.AuskunftBlatt, k *repository.DSGVOZugangskonto) {
	b.ZeichneAbschnitt("10. Zugangskonto")
	if k == nil {
		b.ZeichneHinweis("Auf diesen Leserdatensatz zeigt kein Zugangskonto.")
		return
	}
	dsgvoZeile(b, "Interne ID", k.ID)
	dsgvoZeile(b, "E-Mail-Adresse", k.Email)
	dsgvoZeile(b, "Vorname", k.Vorname)
	dsgvoZeile(b, "Nachname", k.Nachname)
	dsgvoZeile(b, "Rolle", dsgvoRolle(k.Rolle))
	dsgvoZeile(b, "Anmeldung über", dsgvoAnmeldeverfahren(k.Anmeldeverfahren))
	dsgvoZeile(b, "LDAP-Kennung", k.LDAPKennung)
	dsgvoZeile(b, "Zuständig für", dsgvoBereiche(k.Zustaendig))
	dsgvoZeile(b, "Aktiv", dsgvoJaNein(k.Aktiv))
	dsgvoZeile(b, "Mit dem Abgang geschlossen", dsgvoJaNein(k.MitAbgangDeaktiviert))
	dsgvoZeile(b, "Zugang beantragt am", dsgvoZeitOderStrich(k.ZugangBeantragtAm))
	dsgvoZeile(b, "Angelegt am", dsgvoZeit(k.ErstelltAm))
	dsgvoZeile(b, "Zuletzt geändert", dsgvoZeit(k.AktualisiertAm))
	dsgvoZeile(b, "Klassenleitung", strings.Join(k.Klassenleitungen, ", "))

	b.ZeichneUnterabschnitt("Wünsche, Meldungen und Klassensatz-Reservierungen im Kollegiums-Portal: " + betrag.Ganzzahl(len(k.Anfragen)))
	if len(k.Anfragen) == 0 {
		dsgvoLeer(b)
	}
	for _, a := range k.Anfragen {
		dsgvoEintrag(b, a.Titel, dsgvoAnfrageZeile(a))
	}

	b.ZeichneUnterabschnitt("Einträge im Verwaltungsprotokoll zu diesem Konto: " + betrag.Ganzzahl(len(k.Ereignisse)))
	if len(k.Ereignisse) == 0 {
		dsgvoLeer(b)
	}
	dsgvoKontoEreignisse(b, k.Ereignisse)

	b.ZeichneUnterabschnitt("Vorgänge, die diese Person im System bearbeitet hat: " + betrag.Ganzzahl(len(k.EigeneVorgaenge)))
	b.ZeichneHinweis("Ohne Angaben zu anderen Personen (Art. 15 Abs. 4 DSGVO). Eine Buchung kann zweimal " +
		"stehen: als Ausleihvorgang, solange die bearbeitende Person daran gespeichert ist (bis 14 Tage nach " +
		"der Rückgabe), und als Protokolleintrag.")
	if len(k.EigeneVorgaenge) == 0 {
		dsgvoLeer(b)
	}
	for _, z := range dsgvoVorgaengeJeTag(k.EigeneVorgaenge) {
		dsgvoZeile(b, z.tag, z.handlung+": "+strings.Join(z.zeiten, ", "))
	}
}

// dsgvoAnfrageZeile nennt zu einem Wunsch, einer Meldung oder einer Reservierung die
// gespeicherten Angaben in einer Zeile; leere Angaben fallen weg.
func dsgvoAnfrageZeile(a repository.DSGVOAnfrage) string {
	teile := []string{dsgvoAnfrageArt(a.Art)}
	if a.ISBN != "" {
		teile = append(teile, "ISBN: "+a.ISBN)
	}
	if a.Klasse != "" {
		teile = append(teile, "Klasse: "+a.Klasse)
	}
	if a.Anzahl > 0 {
		teile = append(teile, "Anzahl: "+betrag.Ganzzahl(a.Anzahl))
	}
	teile = append(teile, "gestellt: "+dsgvoDatum(a.ErstelltAm))
	switch {
	case a.ErledigtAm != nil:
		teile = append(teile, "erledigt: "+dsgvoDatum(*a.ErledigtAm))
	case a.Erledigt:
		teile = append(teile, "erledigt")
	default:
		teile = append(teile, "offen")
	}
	if a.Kommentar != "" {
		teile = append(teile, "Kommentar: "+a.Kommentar)
	}
	if a.ErledigtNotiz != "" {
		teile = append(teile, "Notiz der Bibliothek: "+a.ErledigtNotiz)
	}
	return strings.Join(teile, " · ")
}

// dsgvoFruehereKontenAbschnitt druckt die gelöschten Konten, die auf diesen Leser zeigten, als
// Teil von Abschnitt 10 (repository.LadeDSGVOFruehereZugangskonten). Gab es keine, bleibt es
// beim Abschnitt darüber.
func dsgvoFruehereKontenAbschnitt(b *pdf.AuskunftBlatt, konten []repository.DSGVOFrueheresZugangskonto) {
	if len(konten) == 0 {
		return
	}
	b.ZeichneUnterabschnitt("Frühere Zugangskonten: " + betrag.Ganzzahl(len(konten)))
	b.ZeichneHinweis("Gelöschte Konten, die auf diesen Leserdatensatz zeigten, mit den Einträgen im " +
		"Verwaltungsprotokoll über das Konto. Was die Person mit einem solchen Konto selbst bearbeitet hat, " +
		"ist ihr nach dem Löschen nicht mehr zuzuordnen.")
	for _, k := range konten {
		dsgvoEintrag(b, k.Email, strings.Join([]string{
			"Interne ID: " + k.ID,
			"Rolle: " + dsgvoRolle(k.Rolle),
			"gelöscht: " + dsgvoZeit(k.GeloeschtAm),
		}, " · "))
		dsgvoKontoEreignisse(b, k.Ereignisse)
	}
}

// dsgvoVorgangsZeile fasst die Vorgänge eines Tages mit derselben Handlung zusammen.
type dsgvoVorgangsZeile struct {
	tag, handlung string
	zeiten        []string
}

// dsgvoVorgaengeJeTag fasst die selbst bearbeiteten Vorgänge je Tag und Handlung zusammen und
// behält jede Uhrzeit. Bei einer Bibliothekskraft sind es Tausende Vorgänge; eine Zeile je
// Vorgang wären Hunderte Seiten. Die Reihenfolge folgt der Abfrage (neueste zuerst); innerhalb
// eines Tages stehen die Handlungen in der Reihenfolge, in der sie zuerst vorkommen.
func dsgvoVorgaengeJeTag(vorgaenge []repository.DSGVOEigenerVorgang) []dsgvoVorgangsZeile {
	var zeilen []dsgvoVorgangsZeile
	index := map[[2]string]int{}
	for _, v := range vorgaenge {
		tag, zeit := "ohne gespeicherten Zeitpunkt", "–"
		if v.Zeitpunkt != nil {
			lokal := v.Zeitpunkt.In(schulzeit.Zone())
			tag, zeit = lokal.Format(dsgvoDatumFormat), lokal.Format("15:04")
		}
		if v.IPAdresse != nil && *v.IPAdresse != "" {
			zeit += " (IP " + *v.IPAdresse + ")"
		}
		schluessel := [2]string{tag, v.Handlung}
		i, gibtEs := index[schluessel]
		if !gibtEs {
			i = len(zeilen)
			index[schluessel] = i
			zeilen = append(zeilen, dsgvoVorgangsZeile{tag: tag, handlung: v.Handlung})
		}
		zeilen[i].zeiten = append(zeilen[i].zeiten, zeit)
	}
	return zeilen
}

// dsgvoRolle schreibt die Rolle eines Kontos mit denselben Wörtern wie die
// Benutzerverwaltung (KontoBearbeitenDialog.svelte). Ein unbekannter Wert bleibt stehen.
func dsgvoRolle(rolle string) string {
	switch rolle {
	case "kollegium":
		return "Kollegium · keine Rolle, nur Portal"
	case "helfer":
		return "Helfer"
	case "mitarbeiter":
		return "Mitarbeiter"
	case "leitung":
		return "Leitung"
	case "admin":
		return "Administrator"
	}
	return rolle
}

// dsgvoAnfrageArt schreibt die Art einer Anfrage wie das Kollegiums-Portal
// (PortalMeldungen.svelte). Ein unbekannter Wert bleibt stehen.
func dsgvoAnfrageArt(art string) string {
	switch art {
	case "wunsch":
		return "Wunsch"
	case "meldung":
		return "Meldung"
	case "klassensatz":
		return "Klassensatz-Reservierung"
	}
	return art
}

// dsgvoKontoAktion schreibt die Aktion eines Kontoereignisses aus (Schreiber:
// internal/api/benutzer/konto_anlegen_aendern.go, internal/auth/selbstanmeldung.go, internal/api/leser/leser_aendern.go,
// internal/api/system/adressabgleich_lauf.go). Ein unbekannter Wert bleibt stehen.
func dsgvoKontoAktion(aktion string) string {
	switch aktion {
	case "USER_CREATE":
		return "Konto angelegt"
	case "USER_UPDATE":
		return "Konto geändert"
	case "SELBSTANMELDUNG":
		return "Zugang über die eigene Anmeldung beantragt"
	case "KOLLEGIUMSKONTO_NACHGETRAGEN":
		return "Konto angelegt: Schul-E-Mail in der Leserakte nachgetragen"
	case "ADRESSE_AUS_WEBMAIL":
		return "Adresse der Schule aus dem Webmail übernommen"
	}
	return aktion
}

// dsgvoBereiche nennt die Bereiche, für die ein Konto zuständig ist, in den Worten der Maske;
// einen unbekannten Wert so, wie er gespeichert ist.
func dsgvoBereiche(bereiche []string) string {
	worte := make([]string, 0, len(bereiche))
	for _, bereich := range bereiche {
		switch bereich {
		case repository.BereichBuecherei:
			worte = append(worte, "Bibliotheksbücher")
		case repository.BereichLernmittel:
			worte = append(worte, "Lernmittel bis Jahrgang 10")
		case repository.BereichOberstufe:
			worte = append(worte, "Lernmittel der Oberstufe")
		default:
			worte = append(worte, bereich)
		}
	}
	return strings.Join(worte, ", ")
}

// dsgvoAnmeldeverfahren nennt den Server, der das Passwort prüft, in Worten; einen unbekannten
// Wert so, wie er gespeichert ist.
func dsgvoAnmeldeverfahren(verfahren string) string {
	switch verfahren {
	case repository.AnmeldeverfahrenIMAP:
		return "Mailserver der Schule (IMAP)"
	case repository.AnmeldeverfahrenLDAP:
		return "Verzeichnisdienst (LDAP)"
	}
	return verfahren
}
