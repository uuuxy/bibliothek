package theke

import (
	"context"
	"errors"
	"testing"

	"bibliothek/internal/pkg/lmfplan"
	"bibliothek/internal/repository"
)

// nichtLesbar ist ein Abruf der Einstellungen, der immer scheitert.
type nichtLesbar struct{}

func (nichtLesbar) Lade(context.Context) (*repository.SystemEinstellungen, error) {
	return nil, errors.New("einstellungen nicht lesbar")
}

// ohneTage sind lesbare Einstellungen, in denen beide Leihfristen auf 0 stehen.
type ohneTage struct{}

func (ohneTage) Lade(context.Context) (*repository.SystemEinstellungen, error) {
	return &repository.SystemEinstellungen{}, nil
}

// Sind die Einstellungen nicht lesbar, verlängert die Theke um die Vorgaben der Leihfristen, mit
// denen dann auch die Ausleihe rechnet (internal/service/frist.go, geraet.go), und nicht um eine
// eigene Zahl. Sie gelten auch für eine Leihfrist von 0 Tagen. Die Ferien des Programms gelten weiter.
func TestVerlaengerungsRegel_VorgabeWieDieAusleihe(t *testing.T) {
	for name, abruf := range map[string]einstellungsAbruf{"nicht lesbar": nichtLesbar{}, "ohne Tage": ohneTage{}} {
		angaben := verlaengerungsRegel(context.Background(), abruf)
		if angaben.buchTage != repository.FristBuchTageVorgabe || angaben.geraeteTage != repository.FristGeraeteTageVorgabe {
			t.Errorf("%s: Buch %d und Gerät %d Tage, erwartet %d und %d",
				name, angaben.buchTage, angaben.geraeteTage, repository.FristBuchTageVorgabe, repository.FristGeraeteTageVorgabe)
		}
		if got, want := angaben.ferien.LueckenlosBis(2026), lmfplan.Hessen().LueckenlosBis(2026); got != want {
			t.Errorf("%s: Ferien bis %d, erwartet die des Programms bis %d", name, got, want)
		}
	}
}
