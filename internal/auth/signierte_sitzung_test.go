package auth

import (
	"testing"
	"time"
)

// Die Bremse vor den Türen zählt je Anmeldung, wenn das Token echt ist. Ein Token, das an der Tür
// an Signatur oder Laufzeit scheitern würde, nennt keine Anmeldung: Es bekäme sonst einen eigenen
// Vorrat, und wer fälscht, schriebe sich je Anfrage einen neuen.
func TestSignierteSitzung(t *testing.T) {
	anmeldung, err := NewAnmeldung(testSecret, nil, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	fremde, err := NewAnmeldung("ein-anderes-geheimnis-mit-mindestens-32-zeichen", nil, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	abgelaufene, err := NewAnmeldung(testSecret, nil, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	stelleAus := func(a *Anmeldung, sitzung string) string {
		token, err := a.ErzeugeToken("konto-1", RolleAdmin, sitzung)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}

	tests := []struct {
		name  string
		token string
		want  string
	}{
		{"echt", stelleAus(anmeldung, "sitzung-1"), "sitzung-1"},
		{"fremdes Geheimnis", stelleAus(fremde, "sitzung-1"), ""},
		{"abgelaufen", stelleAus(abgelaufene, "sitzung-1"), ""},
		{"ohne Kennung der Anmeldung", stelleAus(anmeldung, ""), ""},
		{"kein Token", "kein-token", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := anmeldung.SignierteSitzung(tt.token); got != tt.want {
				t.Errorf("SignierteSitzung(%s) = %q, erwartet %q", tt.name, got, tt.want)
			}
		})
	}
}
