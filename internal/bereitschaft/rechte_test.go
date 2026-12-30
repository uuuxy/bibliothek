package bereitschaft

import (
	"strings"
	"testing"
)

// Freigestellte Rechte (db.RechteOptional) sind zum Umschalten da: Schaltet ein Admin dem
// Helfer die Vormerkungen zu, ist das keine Abweichung, sonst stünde jede Anlage, die das
// nutzt, dauerhaft auf Warnung. Verschwindet die Zeile ganz, fehlt die Tür in der
// Rechte-Matrix, und die Warnung kommt.
func TestBetriebsbereitschaft_OptionalesRechtIstKeineDrift(t *testing.T) {
	t.Run("eingeschaltet ist kein Befund", func(t *testing.T) {
		l := lageEingerichtet()
		l.RechteLive["HELFER"]["manage_vormerkungen"] = true
		b := befundZu(t, Pruefe(l), "Rechte-Vorgabe")
		if b.Stufe != StufeOK {
			t.Errorf("optionales Recht eingeschaltet → %q statt OK: %s", b.Stufe, b.Befund)
		}
	})
	t.Run("fehlende Zeile warnt weiterhin", func(t *testing.T) {
		l := lageEingerichtet()
		delete(l.RechteLive["HELFER"], "manage_vormerkungen")
		b := befundZu(t, Pruefe(l), "Rechte-Vorgabe")
		if b.Stufe != StufeWarnung || !strings.Contains(b.Befund+b.Folge, "manage_vormerkungen für HELFER fehlt live") {
			t.Errorf("Befund Rechte-Vorgabe = %q: %s, erwartet eine Warnung über die fehlende optionale Zeile", b.Stufe, b.Befund)
		}
		if !strings.HasPrefix(b.Befund, "1 Abweichung von der Code-Vorgabe: ") {
			t.Errorf("Befund Rechte-Vorgabe = %q, erwartet die Einzahl „1 Abweichung von …“", b.Befund)
		}
	})
}

// Viele Abweichungen dürfen die Auskunft nicht fluten: Gezeigt werden sechs, der Rest wird
// gezählt. Eine leere, aber lesbare Tabelle meldet jede Zeile der Vorgabe als fehlend.
func TestBetriebsbereitschaft_RechteAbweichungenWerdenGekappt(t *testing.T) {
	l := lageEingerichtet()
	l.RechteLive = map[string]map[string]bool{}

	b := befundZu(t, Pruefe(l), "Rechte-Vorgabe")
	if b.Stufe != StufeWarnung {
		t.Fatalf("Stufe %q statt Warnung: %s", b.Stufe, b.Befund)
	}
	if !strings.Contains(b.Befund, " Abweichungen von der Code-Vorgabe: ") {
		t.Errorf("Befund Rechte-Vorgabe = %q, erwartet die Mehrzahl „… Abweichungen von …“", b.Befund)
	}
	if !strings.Contains(b.Befund, "weitere") {
		t.Errorf("die Kappung fehlt — der Befund listet alles: %s", b.Befund)
	}
	if strings.Count(b.Befund, ";") > 6 {
		t.Errorf("mehr als sechs Einträge gezeigt: %s", b.Befund)
	}
}

// Ohne Admin-Konto geht der Alarm weiter an eingetragene Empfänger. Ob es welche gibt, ist offen, solange
// sich die Einstellungen nicht lesen lassen.
func TestPruefeAdminKonten_OhneAdminStimmtDieFolge(t *testing.T) {
	const niemandVerwaltet = "Niemand kann das System verwalten"
	for _, f := range []struct {
		name, empfaenger string
		unlesbar         bool
		want             string
	}{
		{"kein Empfänger eingetragen", "", false, niemandVerwaltet + ", und die Kritisch-Alarme erreichen niemanden"},
		{"nur ein Eintrag, der keine Adresse ist", "it", false, niemandVerwaltet + ", und die Kritisch-Alarme erreichen niemanden"},
		{"Empfänger eingetragen", "it@schule.example", false, niemandVerwaltet},
		{"Einstellungen nicht lesbar", "", true, niemandVerwaltet},
	} {
		b := pruefeAdminKonten(Lage{AdminKonten: []string{}, AlarmEmpfaenger: f.empfaenger, EinstellungenUnlesbar: f.unlesbar})
		if b.Stufe != StufeKritisch || b.Folge != f.want {
			t.Errorf("%s: %s, Folge %q, erwartet %q", f.name, b.Stufe, b.Folge, f.want)
		}
	}
}
