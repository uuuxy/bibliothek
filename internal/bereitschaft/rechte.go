package bereitschaft

import (
	"fmt"
	"sort"
	"strings"

	"bibliothek/internal/db"
	"bibliothek/internal/repository"
)

// pruefeAdminKonten zeigt, wer Vollzugriff hat und die Alarm-Mails erhält, damit ein
// unbekanntes Admin-Konto auffällt. Die Stufe bleibt ok, solange es Admins gibt: Mehrere
// können richtig sein, und die Seite zeigt, ohne zu urteilen.
func pruefeAdminKonten(l Lage) Befund {
	b := Befund{Bereich: "Admin-Konten"}
	switch {
	// Ohne Admin ist es kritisch, auch wenn sich die Einstellungen nicht lesen lassen.
	case l.AdminKonten != nil && len(l.AdminKonten) == 0:
		b.Stufe = StufeKritisch
		b.Befund = "Kein aktives Admin-Konto vorhanden"
		b.Folge = "Niemand kann das System verwalten"
		// Eingetragene Alarm-Empfänger erreicht der Alarm auch ohne Admin; unlesbar ist offen, ob es welche gibt.
		if adressen, _ := repository.LeseAlarmEmpfaenger(l.AlarmEmpfaenger); len(adressen) == 0 && !l.EinstellungenUnlesbar {
			b.Folge += ", und die Kritisch-Alarme erreichen niemanden"
		}
		b.Abhilfe = "Über die Datenbank bzw. INITIAL_ADMIN_EMAIL ein Admin-Konto herstellen"
	case l.AdminKonten == nil || l.EinstellungenUnlesbar:
		b.Stufe = StufeWarnung
		b.Befund = "Die Admin-Konten oder die Alarm-Empfänger konnten nicht gelesen werden"
		b.Folge = "Unbekannt, wer Vollzugriff hat und die Alarm-Mails erhält"
		b.Abhilfe = abhilfeDBNeuLaden
	default:
		b.Stufe = StufeOK
		konten, ziel := "Admin-Konten", "Die Kritisch-Alarme gehen an alle diese Konten"
		if len(l.AdminKonten) == 1 {
			konten, ziel = "Admin-Konto", "Die Kritisch-Alarme gehen an dieses Konto"
		}
		adressen, keineAdresse := repository.LeseAlarmEmpfaenger(l.AlarmEmpfaenger)
		if len(adressen) > 0 {
			ziel = "Die Kritisch-Alarme gehen an die konfigurierten Empfänger: " + strings.Join(adressen, ", ")
		}
		b.Befund = fmt.Sprintf("%d %s mit Vollzugriff: %s. %s.",
			len(l.AdminKonten), konten, strings.Join(l.AdminKonten, "; "), ziel)
		meldeAlarmAnNiemanden(&b, keineAdresse, len(adressen) > 0 || l.AdminErreichbar > 0)
	}
	return b
}

// meldeAlarmAnNiemanden warnt vor Einträgen, die der Versand verwirft, und davor, dass der Alarm niemanden
// erreicht: Konten aus der bisherigen Bibliothekssoftware ohne E-Mail tragen eine Adresse, die es nicht gibt.
func meldeAlarmAnNiemanden(b *Befund, keineAdresse []string, erreichtJemanden bool) {
	warne := func(satz string) {
		b.Stufe = StufeWarnung
		b.Befund = fmt.Sprintf("%s. %s.", strings.TrimSuffix(b.Befund, "."), satz)
	}
	if len(keineAdresse) > 0 {
		warne("Keine Mailadresse unter den Alarm-Empfängern: " + strings.Join(keineAdresse, ", "))
		b.Folge = "Dorthin geht keine Alarm-Mail"
	}
	if !erreichtJemanden {
		warne("Kein Admin-Konto hat eine Adresse, an die eine Mail geht")
		b.Folge = "Die Alarm-Mail erreicht niemanden"
	}
	if b.Stufe == StufeWarnung {
		b.Abhilfe = "Unter Einstellungen → Erreichbarkeit & Alarme die Alarm-Empfänger eintragen oder berichtigen"
	}
}

// pruefeRechteVorgabe vergleicht die Rechte in der Datenbank mit der Vorgabe im Code
// (db.RechteVorgabe). Der Seed schreibt nur fehlende Zeilen, eine geänderte Vorgabe
// erreicht eine bestehende Anlage also nie von selbst.
//
// Eine Abweichung ist eine Warnung und wird nicht repariert: role_permissions lässt sich in
// der Oberfläche einstellen, und die Abweichung kann eine Entscheidung der Verwaltung sein.
func pruefeRechteVorgabe(l Lage) Befund {
	b := Befund{Bereich: "Rechte-Vorgabe"}
	if l.RechteLive == nil {
		b.Stufe = StufeWarnung
		b.Befund = "Die Live-Rechte aus role_permissions konnten nicht gelesen werden"
		b.Folge = "Ob Menü und API der aktuellen Vorgabe folgen, ist unbekannt"
		b.Abhilfe = abhilfeDBNeuLaden
		return b
	}

	abweichungen := rechteAbweichungen(l.RechteLive)
	if len(abweichungen) == 0 {
		b.Stufe = StufeOK
		b.Befund = fmt.Sprintf("Alle %d Zeilen der Live-Rechte decken sich mit der Code-Vorgabe", len(db.RechteVorgabe))
		return b
	}

	// Die Reihenfolge einer Map ist Zufall; sortiert bleiben Anzeige und Tests stabil.
	sort.Strings(abweichungen)
	const zeigeMax = 6
	gezeigt := abweichungen
	if len(gezeigt) > zeigeMax {
		gezeigt = append(append([]string{}, gezeigt[:zeigeMax]...),
			fmt.Sprintf("… und %d weitere", len(abweichungen)-zeigeMax))
	}
	b.Stufe = StufeWarnung
	b.Befund = fmt.Sprintf("%s von der Code-Vorgabe: %s",
		abweichungenText(len(abweichungen)), strings.Join(gezeigt, "; "))
	b.Folge = "Menü und API richten sich nach der Live-Tabelle, nicht nach dem Code. " +
		"Nach einer Code-Änderung bleibt die alte Einstellung bestehen. Eine Rolle sieht " +
		"dann mehr oder weniger, als die aktuelle Vorgabe vorsieht, ohne dass es auffällt."
	b.Abhilfe = "Jede Zeile prüfen. Bewusste Admin-Entscheidung: so lassen, die Warnung " +
		"dokumentiert sie. Drift nach Code-Änderung: unter Benutzer & Rechte → Rollen & Rechte angleichen."
	return b
}

// abweichungenText nennt die Zahl der Abweichungen, bei einer in der Einzahl.
func abweichungenText(n int) string {
	if n == 1 {
		return "1 Abweichung"
	}
	return fmt.Sprintf("%d Abweichungen", n)
}

// rechteAbweichungen vergleicht die Live-Rechte in beiden Richtungen mit der Vorgabe und
// nennt jede Abweichung; die Reihenfolge ist die der Maps und damit zufällig.
func rechteAbweichungen(live map[string]map[string]bool) []string {
	var abweichungen []string
	vorgabe := map[string]map[string]bool{}
	for _, v := range db.RechteVorgabe {
		if vorgabe[v.Rolle] == nil {
			vorgabe[v.Rolle] = map[string]bool{}
		}
		vorgabe[v.Rolle][v.Recht] = v.Erlaubt
		zeile, bekannt := live[v.Rolle]
		liveWert, vorhanden := false, false
		if bekannt {
			liveWert, vorhanden = zeile[v.Recht]
		}
		switch {
		case !vorhanden:
			abweichungen = append(abweichungen,
				fmt.Sprintf("%s für %s fehlt live, Vorgabe %s", v.Recht, v.Rolle, anAus(v.Erlaubt)))
		// Bei einem freigestellten Paar (db.RechteOptional) ist der Haken in der
		// Rechte-Matrix der vorgesehene Gebrauch; nur ob die Zeile da ist, zählt.
		case db.RechteOptional[v.Rolle+"/"+v.Recht]:
		case liveWert != v.Erlaubt:
			abweichungen = append(abweichungen,
				fmt.Sprintf("%s für %s live %s, Vorgabe %s", v.Recht, v.Rolle, anAus(liveWert), anAus(v.Erlaubt)))
		}
	}
	// Gegenrichtung: Zeilen, deren Rolle oder Recht die Vorgabe nicht kennt, etwa eine
	// umbenannte Rolle oder ein Tippfehler im Editor.
	for rolle, zeile := range live {
		for recht, erlaubt := range zeile {
			if _, kennt := vorgabe[rolle][recht]; !kennt {
				abweichungen = append(abweichungen,
					fmt.Sprintf("%s für %s live %s, in der Vorgabe unbekannt", recht, rolle, anAus(erlaubt)))
			}
		}
	}
	return abweichungen
}

func anAus(erlaubt bool) string {
	if erlaubt {
		return "an"
	}
	return "aus"
}
