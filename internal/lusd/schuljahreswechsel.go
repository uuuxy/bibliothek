package lusd

import (
	"context"
	"fmt"

	"bibliothek/internal/repository"

	"github.com/jackc/pgx/v5"
)

// Der Schuljahreswechsel über die Datei: Trägt sie die Klassen des neuen Schuljahrs, rücken die
// Klassenleitungen mit auf wie bei der Versetzung im Programm, sonst ginge die Mahnliste jeder
// Klasse an die Lehrkraft des Vorjahrs. Der Eintrag im Protokoll sperrt danach die Versetzung,
// die alle Schüler ein zweites Mal hochsetzte.

// istAufgerueckt sagt, ob mehr als die Hälfte der Schüler einer Gruppe mit der Datei genau einen
// Jahrgang aufrückt. gehoertDazu wählt die Gruppe nach dem bisherigen Stand. Es zählt, wen schon
// ein früherer Abgleich bestätigt hat oder wer älter ist als das Schuljahr
// (repository.LUSDBestandsSchueler). Sonst bliebe offen, ob die Schüler aufrücken oder ob die bisherige Bibliothekssoftware
// Klassen führt, die schon bei der Übernahme ein Jahr alt waren. Zum Schuljahreswechsel rücken
// rund 95 % auf, in jeder anderen Datei höchstens 10 %.
func istAufgerueckt(datei Datei, bestand []bestandsSchueler, z Zuordnung, gehoertDazu func(*bestandsSchueler) bool) bool {
	neueKlasse := make(map[string]string, len(z.zielID)+len(z.adoptionen))
	for i, id := range z.zielID {
		neueKlasse[id] = datei.Zeilen[i].Klasse
	}
	for _, a := range z.adoptionen {
		neueKlasse[a.SchuelerID] = a.NeueKlasse
	}

	verglichen, aufgerueckt := 0, 0
	for i := range bestand {
		s := &bestand[i]
		if (!s.LUSDBestaetigt && !s.AusVorjahr) || !gehoertDazu(s) {
			continue
		}
		alt, _, okAlt := repository.AbschlussJahrgang(s.Klasse)
		neu, _, okNeu := repository.AbschlussJahrgang(neueKlasse[s.ID])
		if !okAlt || !okNeu {
			continue
		}
		verglichen++
		if neu == alt+1 {
			aufgerueckt++
		}
	}
	return verglichen >= mindestbestand && aufgerueckt*2 > verglichen
}

// istAktiver wählt die Schule ohne die Ehemaligen.
func istAktiver(s *bestandsSchueler) bool { return !s.IstAbgaenger }

// warInEinfuehrungsphase wählt die Einführungsphase, auch Ehemalige: Fehlte der ersten Datei die 12,
// wurden ihre Schüler ehemalig, und erst die vollständige Datei setzt sie weiter.
func warInEinfuehrungsphase(s *bestandsSchueler) bool {
	return repository.IstEinfuehrungsphase(s.Klasse)
}

// begleiteSchuljahreswechsel lässt die Klassenleitungen mit aufrücken und trägt den Wechsel ein,
// wenn die Datei die Klassen des neuen Schuljahrs trägt; es liefert, was es an den Zuordnungen
// geändert hat. Steht schon ein Wechsel im Protokoll, nach dem noch keiner geht, sind die
// Klassenleitungen aufgerückt, etwa durch die Versetzung oder dieselbe Datei vor einer
// versehentlich eingespielten alten; dann bleibt es dabei.
//
// Die Einführungsphase zählt für sich: Die Versetzung lässt ihre Schüler stehen, und erst die
// Datei setzt sie in die 12.
func begleiteSchuljahreswechsel(ctx context.Context, tx pgx.Tx, kontoID string, datei Datei, bestand []bestandsSchueler, z Zuordnung) (repository.Klassenleitungswechsel, error) {
	var leitungen repository.Klassenleitungswechsel
	if istAufgerueckt(datei, bestand, z, istAktiver) {
		letzter, err := repository.FindeJuengstenSchuljahreswechsel(ctx, tx)
		if err != nil {
			return leitungen, fmt.Errorf("letzten schuljahreswechsel lesen: %w", err)
		}
		if letzter == nil {
			if leitungen, err = repository.VersetzeKlassenleitungen(ctx, tx); err != nil {
				return leitungen, fmt.Errorf("klassenleitungen versetzen: %w", err)
			}
			if err := repository.SchreibeAdminProtokoll(ctx, tx, kontoID, repository.AktionSchuljahreswechsel,
				`{"weg": "LUSD-Import"}`); err != nil {
				return leitungen, fmt.Errorf("schuljahreswechsel protokollieren: %w", err)
			}
		}
	}

	if istAufgerueckt(datei, bestand, z, warInEinfuehrungsphase) {
		entfernt, err := repository.LoescheKlassenleitungenDerEinfuehrungsphase(ctx, tx)
		if err != nil {
			return leitungen, fmt.Errorf("klassenleitungen der einführungsphase: %w", err)
		}
		leitungen.Entfernt += entfernt
	}
	return leitungen, nil
}
