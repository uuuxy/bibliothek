package bereitschaft

import "testing"

// Bei abgeschalteter Sicherung schreibt niemand in den Ordner der Backups; die tägliche Alarm-Mail
// soll ihn dann nicht melden.
func TestSchreibrecht_BackupsZaehlenNurBeiEigenerSicherung(t *testing.T) {
	l := lageEingerichtet()
	l.SicherungAus = true
	l.SchreibprobeBackups.Grund = "permission denied"
	if b := pruefeSchreibrecht(l); b.Stufe != StufeOK {
		t.Errorf("Sicherung aus, Ordner der Backups gesperrt: Stufe %q statt ok (%s)", b.Stufe, b.Befund)
	}

	l.SchreibprobeCover.Grund = "permission denied"
	b := pruefeSchreibrecht(l)
	if b.Stufe != StufeKritisch || b.Befund != "Der Server darf nicht schreiben in /app/uploads (permission denied)" {
		t.Errorf("Ordner der Cover gesperrt: %q, %q", b.Stufe, b.Befund)
	}
}
