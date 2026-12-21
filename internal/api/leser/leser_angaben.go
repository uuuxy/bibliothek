package leser

import (
	"fmt"
	"strings"

	"bibliothek/internal/api/tuer"
	"bibliothek/internal/apierrors"
	"bibliothek/internal/auth"
	"bibliothek/internal/pkg/leserart"
)

// pruefeKollegiumEmail prüft die Schuladresse eines Kollegen mit Zugang (leserart.HatKonto).
//
// Pflicht, und zwar aus einem Grund, der nichts mit Erreichbarkeit zu tun hat: Ohne sie
// entsteht kein Konto, und ohne Konto steht die Person zweimal in der Leserdatei, sobald
// sie sich über „Mein Portal" selbst anmeldet — einmal von Hand, einmal vom Wächter
// trg_benutzer_hat_leserzeile. Ausweis und Ausleihen hängen dann am ersten Eintrag, die
// Anmeldung am zweiten, und niemand merkt es.
//
// Die Domain wird geprüft, wenn eine freigegeben ist (SELBSTANMELDUNG_DOMAIN). Das ist
// keine Förmlichkeit: Angemeldet wird über IMAP gegen den Schulserver. Eine fremde
// Adresse ergäbe ein Konto, an dem sich niemand anmelden kann — besser jetzt eine klare
// Meldung als später eine unerklärliche Abweisung.
func pruefeKollegiumEmail(roh string) error {
	email := strings.TrimSpace(roh)
	if email == "" {
		return apierrors.BadRequest("Die Schul-E-Mail-Adresse ist Pflicht: An ihr erkennt die Anmeldung die Person, und sie verhindert einen zweiten Eintrag, wenn sie sich später selbst anmeldet", nil)
	}
	at := strings.LastIndex(email, "@")
	if at <= 0 || at == len(email)-1 || strings.ContainsAny(email, " \t") {
		return apierrors.BadRequest(fmt.Sprintf("„%s“ ist keine E-Mail-Adresse", email), nil).
			SetzeOhnePerson("Schul-E-Mail ist keine E-Mail-Adresse")
	}
	// Vergleich über das letzte „@" und die vollständige Domain — dieselbe Regel wie in
	// auth.darfSichSelbstAnmelden. Ein Suffix-Vergleich ließe „boesemusterschule.example"
	// durch.
	if freigegeben := auth.SelbstanmeldeDomain(); freigegeben != "" {
		if !strings.EqualFold(strings.TrimSpace(email[at+1:]), freigegeben) {
			return apierrors.BadRequest(fmt.Sprintf("Die Adresse muss auf @%s enden. Angemeldet wird über den Schulserver.", freigegeben), nil)
		}
	}
	return nil
}

// pruefeAbgangsjahr weist ab, was kein Jahr ist: Erst wenn es vorbei ist, löscht der Nachtlauf einen
// Ehemaligen (repository/loeschfristen.go), mit 20262 also nie. nil heißt, das Feld kam nicht mit.
func pruefeAbgangsjahr(jahr *int) error {
	if jahr != nil && (*jahr < 2000 || *jahr > 2100) {
		return apierrors.BadRequest("Das Abgangsjahr muss zwischen 2000 und 2100 liegen", nil)
	}
	return nil
}

// pruefeLeserAngaben verlangt die Namen und paart die übrigen Pflichtfelder an die Art —
// dieselbe Paarung, die chk_leser_schueler_pflichtfelder in der Datenbank hält.
//
// Die Paarung ist der Punkt und nicht der Wert: Ein Gate, das den Wert prüft und nicht die
// Paarung, übersieht genau diese Bugklasse. Ein Schüler ohne Klasse fällt in jeder
// Klassenliste und jeder Mahnung lautlos hinten runter; ein Kollege mit Klasse stünde
// umgekehrt in den Klassenlisten und im LUSD-Abgleich.
//
// Zur Ablehnung nennt feld den Schlüssel der Anfrage, an dem die Oberfläche ihren Satz zeigt.
func pruefeLeserAngaben(req *leserAnlegenAnfrage) (feld string, err error) {
	// Die Namen kommen gekürzt an; `validate:"required"` sah sie davor und ließ einen Namen aus
	// Leerzeichen durch, der dann leer in der Leserzeile stünde.
	if req.Vorname == "" {
		return "vorname", apierrors.BadRequest(meldungFeldLeer("Vorname"), nil)
	}
	if req.Nachname == "" {
		return "nachname", apierrors.BadRequest(meldungFeldLeer("Nachname"), nil)
	}
	if !leserart.IstBekannt(req.Art) {
		return "art", apierrors.BadRequest(meldungUnbekannteArt(req.Art), nil)
	}
	if err := pruefeEmailZurArt(req.Art, req.Email); err != nil {
		return "email", err
	}
	if err := pruefeLDAPKennungZurArt(req.Art, req.LDAPKennung); err != nil {
		return "ldap_kennung", err
	}
	if leserart.IstSchueler(req.Art) {
		if req.Klasse == "" {
			return "klasse", apierrors.BadRequest("Klasse fehlt. Ein Schüler ohne Klasse fällt aus jeder Klassenliste und jeder Mahnung.", nil)
		}
		if err := pruefeKlassenname(req.Klasse); err != nil {
			return "klasse", err
		}
		return "", nil
	}
	if req.Klasse != "" {
		return "klasse", apierrors.BadRequest(meldungNurSchuelerHatKlasse, nil)
	}
	// Wie beim Ändern (pruefeSchuelerfelder): Die Datenbank lehnte die Anschrift eines Kollegen
	// mit chk_leser_anschrift_nur_schueler als 500 ab.
	if feld := req.anschriftFeld(); feld != "" {
		return feld, apierrors.BadRequest(meldungNurSchuelerHatAnschrift, nil)
	}
	return "", nil
}

// errKlasseLehrerVerboten lehnt den historischen Spezialwert ab, mit Wegweiser.
var errKlasseLehrerVerboten = apierrors.BadRequest("Lehrkräfte werden nicht als Schüler angelegt. Bitte unter System → Benutzer & Rechte ein Konto mit der Rolle Kollegium anlegen; an der Theke findet man die Lehrkraft dann über ihren Ausweis.", nil)

// pruefeKlassenname verteidigt die Trennung aus Migration 072: 'lehrer' als Klassenname
// machte eine Schülerzeile heimlich zur Lehrkraft, mit eigener Mahnschiene, still
// übersprungenem Versetzungslauf und dem LUSD-Abgleich als tickender Löschfalle. Der Wert
// ist gesperrt.
func pruefeKlassenname(klasse string) error {
	if strings.EqualFold(strings.TrimSpace(klasse), "lehrer") {
		return errKlasseLehrerVerboten
	}
	return nil
}

// meldungNurSchuelerHatKlasse weist eine Klasse an einem Leser ab, der kein Schüler ist, beim
// Anlegen wie in der Akte (pruefeSchuelerfelder).
const meldungNurSchuelerHatKlasse = "Nur ein Schüler hat eine Klasse. Mit einer Klasse stünde die Person in den Klassenlisten und im LUSD-Abgleich."

// meldungKeinZugang weist eine Schul-E-Mail bei Praktikum und Fachbereich ab. Aus der Adresse
// entstünde ein Zugang zu „Mein Portal", und den bekommen sie nicht (leserart.HatKonto).
const meldungKeinZugang = "Praktikum und Fachbereich bekommen keinen Zugang zu „Mein Portal“ und deshalb keine Schul-E-Mail"

// pruefeEmailZurArt paart die Schul-E-Mail an die Art: Pflicht, wo ein Zugang dazugehört;
// sonst muss sie leer bleiben. Dieselbe Regel gilt beim Nachtragen in der Akte
// (pruefeSchulEmail).
func pruefeEmailZurArt(art, email string) error {
	switch {
	case leserart.HatKonto(art):
		return pruefeKollegiumEmail(email)
	case strings.TrimSpace(email) == "":
		return nil
	case leserart.IstSchueler(art):
		return apierrors.BadRequest(meldungSchuelerOhneZugang, nil)
	}
	return apierrors.BadRequest(meldungKeinZugang, nil)
}

// meldungKennungOhneLDAP weist eine LDAP-Kennung ab, wo die Art keine bekommt.
const meldungKennungOhneLDAP = "Eine LDAP-Kennung bekommen nur Lehrkraft, LiV und Sekretariat. U-plus meldet sich mit der Schul-E-Mail an; Schüler, Praktikum und Fachbereich bekommen keinen Zugang."

// pruefeLDAPKennungZurArt paart die LDAP-Kennung an die Art: nur, wo die Anmeldung über den
// Verzeichnisdienst geht (leserart.HatLDAPKennung). Leer ist sie überall erlaubt; das Konto meldet
// sich dann am Mailserver an.
func pruefeLDAPKennungZurArt(art, kennung string) error {
	switch {
	case kennung == "":
		return nil
	case !leserart.HatLDAPKennung(art):
		return apierrors.BadRequest(meldungKennungOhneLDAP, nil)
	case tuer.IstLDAPKennungZuLang(kennung):
		return apierrors.BadRequest(tuer.MeldungLDAPKennungZuLang, nil)
	}
	return nil
}

// meldungSchuelerOhneZugang weist eine Schul-E-Mail bei einem Schüler ab, beim Anlegen wie in der
// Akte.
const meldungSchuelerOhneZugang = "Ein Schüler bekommt kein Konto und keine E-Mail-Adresse"

// meldungUnbekannteArt nennt zu einer Art, die es nicht gibt, die möglichen, beim Anlegen wie in
// der Akte.
func meldungUnbekannteArt(art string) string {
	return fmt.Sprintf("Unbekannte Art %q. Möglich sind: %s.", art, leserart.Moegliche())
}

// meldungGeburtsdatumPflicht erklärt dem Sekretariat, warum das Datum nicht fehlen darf —
// eine nackte Validierungsmeldung würde als Schikane gelesen und umgangen.
const meldungGeburtsdatumPflicht = "Geburtsdatum fehlt. Es ist der einzige Schlüssel, über den der LUSD-Import diesen Schüler später wiedererkennt. Ohne Geburtsdatum würde er beim nächsten Import doppelt angelegt."
